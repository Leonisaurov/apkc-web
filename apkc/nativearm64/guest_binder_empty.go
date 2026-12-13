package nativearm64

import "fmt"

// API 26 Binder UAPI, restricted to the actual empty Binder namespace.
// No Service Manager, service handle, transaction completion, or reply payload
// is invented. The implementation models rejected transactions and idle loopers.
const (
	guestBCTransaction uint64 = 0x40406300
	guestBCIncrefs     uint64 = 0x40046304
	guestBCAcquire     uint64 = 0x40046305
	guestBCRelease     uint64 = 0x40046306
	guestBCDecrefs     uint64 = 0x40046307
	guestBCEnterLooper uint64 = 0x630c
	guestBCExitLooper  uint64 = 0x630d
	guestBRDeadReply   uint64 = 0x7205
	guestBRNoop        uint64 = 0x720c
	guestBRFailedReply uint64 = 0x7211
)

type guestBinderThreadState struct {
	seen, entered, exited bool
	pending               uint64
}

func (d *guestBinderDevice) threadState(id uint64) *guestBinderThreadState {
	if d.threads == nil {
		d.threads = make(map[uint64]*guestBinderThreadState)
	}
	if d.threads[id] == nil {
		d.threads[id] = new(guestBinderThreadState)
	}
	return d.threads[id]
}

// binderWriteReadEmpty implements only the no-context-manager driver path.
// Return errors are per-thread, write consumption stops at a failed transaction,
// and an idle blocking read must wait rather than spin or claim data was read.
func (d *guestBinderDevice) binderWriteReadEmpty(m *Memory, arg, tid uint64) (errno uint32, wait bool) {
	if m == nil || arg > ^uint64(0)-47 {
		return 14, false
	}
	var f [6]uint64
	for i := range f {
		v, e := m.ReadUint(arg+uint64(i*8), 8)
		if e != nil {
			return 14, false
		}
		f[i] = v
	}
	ws, wc, wb, rs, rc, rb := f[0], f[1], f[2], f[3], f[4], f[5]
	if wc > ws || rc > rs || wb > ^uint64(0)-ws || rb > ^uint64(0)-rs || ws > 1<<20 || rs > 1<<20 {
		return 22, false
	}
	state := d.threadState(tid)
	fresh := !state.seen
	state.seen = true
	// Update the ABI consumption fields even when a later command fails.
	// Never consume an unsupported or truncated command.
	for wc < ws && state.pending == 0 {
		if ws-wc < 4 {
			return 22, false
		}
		cmd, e := m.ReadUint(wb+wc, 4)
		if e != nil {
			return 14, false
		}
		size := (cmd >> 16) & 0x3fff
		if size > ws-wc-4 {
			return 22, false
		}
		switch cmd {
		case guestBCEnterLooper:
			state.entered = true
		case guestBCExitLooper:
			state.exited = true
		case guestBCIncrefs, guestBCAcquire, guestBCRelease, guestBCDecrefs:
			// The kernel ignores refcount changes for nonexistent handles.
			// There are no registered nodes or references in this namespace.
			if _, e := m.ReadUint(wb+wc+4, 4); e != nil {
				return 14, false
			}
		case guestBCTransaction:
			// Validate the entire 64-byte transaction header, not its payload:
			// target resolution fails before any payload can be transferred.
			var target uint64
			for off := uint64(0); off < 64; off += 8 {
				v, e := m.ReadUint(wb+wc+4+off, 8)
				if e != nil {
					return 14, false
				}
				if off == 0 {
					target = uint64(uint32(v))
				}
			}
			state.pending = guestBRFailedReply // invalid nonzero handle
			if target == 0 {
				state.pending = guestBRDeadReply // no context manager
			}
		default:
			return 22, false
		}
		wc += 4 + size
		if e := m.WriteUint(arg+8, 8, wc); e != nil {
			return 14, false
		}
	}
	if rs == 0 {
		return 0, false
	}
	if rc == 0 {
		if rs < 4 {
			return 22, false
		}
		if e := m.WriteUint(rb, 4, guestBRNoop); e != nil {
			return 14, false
		}
		rc = 4
	}
	if state.pending != 0 && rs-rc >= 4 {
		if e := m.WriteUint(rb+rc, 4, state.pending); e != nil {
			return 14, false
		}
		state.pending = 0
		rc += 4
	} else if state.pending == 0 && !fresh {
		if d.nonblocking {
			return 11, false // EAGAIN, no read bytes consumed
		}
		return 0, true // guest scheduler parks the calling thread
	}
	if e := m.WriteUint(arg+32, 8, rc); e != nil {
		return 14, false
	}
	return 0, false
}

func (r *Guest) binderWriteReadImport(c *CPU, d *guestBinderDevice, arg uint64, raw bool) error {
	detail := describeGuestBinderWriteRead(c.Memory, arg)
	errno, wait := d.binderWriteReadEmpty(c.Memory, arg, r.threadID(c))
	r.recordGuestDiagnostic(fmt.Sprintf("binder write_read tid=%#x errno=%d wait=%t %s", r.threadID(c), errno, wait, detail))
	if wait {
		return r.blockThread(c, guestThreadWait{kind: "binder-read", address: arg})
	}
	if errno == 0 {
		c.X[0] = 0
		return nil
	}
	if raw {
		c.X[0] = uint64(-int64(errno))
		return nil
	}
	return r.failGuestSyscall(c, errno)
}

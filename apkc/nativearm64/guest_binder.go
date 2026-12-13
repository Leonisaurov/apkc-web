package nativearm64

import "fmt"

// Android 8.0 64-bit Binder UAPI values. The 64-bit protocol version is 8.
const (
	guestBinderProtocolVersion int32 = 8
	guestBinderVMSize uint64 = (1 << 20) - (4096 * 2)

	guestBinderIoctlWriteRead       uint64 = 0xc0306201
	guestBinderIoctlSetIdleTimeout  uint64 = 0x40086203
	guestBinderIoctlSetMaxThreads   uint64 = 0x40046205
	guestBinderIoctlSetIdlePriority uint64 = 0x40046206
	guestBinderIoctlSetContextMgr   uint64 = 0x40046207
	guestBinderIoctlThreadExit      uint64 = 0x40046208
	guestBinderIoctlVersion         uint64 = 0xc0046209
)

// guestBinderDevice models the API 26 Binder descriptor and its initial driver handshake.
// It deliberately does not claim to implement BINDER_WRITE_READ transactions.
type guestBinderDevice struct {
	path             string
	protocolVersion  int32
	maxThreads       uint32
	idleTimeout      int64
	idlePriority     int32
	mappedBase       uint64
	mappedSize       uint64
	nonblocking      bool
	threads          map[uint64]*guestBinderThreadState
}

func (r *Guest) openGuestBinderDevice(path string, flags uint64) (int, uint32) {
	if r == nil || path != "/dev/binder" {
		return -1, 2 // ENOENT
	}
	allowedFlags := linuxOAccess | linuxOCloexec | linuxONonblock | linuxOLargeFile
	if flags&linuxOAccess != linuxOReadWrite || flags&^allowedFlags != 0 {
		return -1, 22 // EINVAL
	}
	if len(r.fileDescriptors) >= maxGuestFileDescriptors {
		return -1, 24 // EMFILE
	}
	if r.nextFileDescriptor < 3 {
		r.nextFileDescriptor = 64
	}
	for attempts := 0; attempts < maxGuestFileDescriptors; attempts++ {
		fd := r.nextFileDescriptor
		r.nextFileDescriptor++
		if _, exists := r.fileDescriptors[fd]; exists {
			continue
		}
		if _, exists := r.guestProcessState.openFiles[uint64(fd)]; exists {
			continue
		}
		device := &guestBinderDevice{path: path, nonblocking: flags&linuxONonblock != 0}
		r.fileDescriptors[fd] = guestFileDescriptor{kind: "binder", binder: device}
		if r.guestProcessState.openFiles == nil {
			r.guestProcessState.openFiles = map[uint64]*processGuestFile{}
		}
		r.guestProcessState.openFiles[uint64(fd)] = &processGuestFile{
			path: path, mode: 0x2000 | 0o600, readable: true, writable: true, binder: device,
		}
		if flags&linuxOCloexec != 0 {
			processSetCloseOnExec(&r.guestProcessState, uint64(fd), true)
		}
		return fd, 0
	}
	return -1, 24 // EMFILE
}

// ioctl returns a Linux errno (zero on success). Unsupported Binder IPC is not faked.
func (d *guestBinderDevice) ioctl(memory *Memory, request, argument uint64) uint32 {
	if d == nil || memory == nil {
		return 9 // EBADF
	}
	switch request {
	case guestBinderIoctlVersion:
		if err := memory.WriteUint(argument, 4, uint64(uint32(guestBinderProtocolVersion))); err != nil {
			return 14 // EFAULT
		}
		d.protocolVersion = guestBinderProtocolVersion
		return 0
	case guestBinderIoctlSetMaxThreads:
		value, err := memory.ReadUint(argument, 4)
		if err != nil {
			return 14 // EFAULT
		}
		d.maxThreads = uint32(value)
		return 0
	case guestBinderIoctlSetIdleTimeout:
		value, err := memory.ReadUint(argument, 8)
		if err != nil {
			return 14 // EFAULT
		}
		d.idleTimeout = int64(value)
		return 0
	case guestBinderIoctlSetIdlePriority:
		value, err := memory.ReadUint(argument, 4)
		if err != nil {
			return 14 // EFAULT
		}
		d.idlePriority = int32(uint32(value))
		return 0
	case guestBinderIoctlThreadExit:
		return 0
	case guestBinderIoctlSetContextMgr:
		return 1 // EPERM: this app process is not the system context manager
	case guestBinderIoctlWriteRead:
		return 25 // ENOTTY: Binder transaction queues are not implemented yet
	default:
		return 25 // ENOTTY
	}
}

// describeGuestBinderWriteRead decodes only bounded UAPI metadata, never
// transaction payloads or guest addresses as host pointers. This diagnostic
// does not consume commands or change the device's return value.
func describeGuestBinderWriteRead(m *Memory, arg uint64) string {
	if m == nil || arg > ^uint64(0)-47 {
		return "write_read invalid header"
	}
	var fields [6]uint64
	for i := range fields {
		v, err := m.ReadUint(arg+uint64(i*8), 8)
		if err != nil {
			return "write_read unreadable header"
		}
		fields[i] = v
	}
	ws, wc, wb, rs, rc := fields[0], fields[1], fields[2], fields[3], fields[4]
	out := fmt.Sprintf("write_size=%d write_consumed=%d read_size=%d read_consumed=%d", ws, wc, rs, rc)
	if wc > ws || rc > rs || wb > ^uint64(0)-ws {
		return out + " invalid bounds"
	}
	for off, n := wc, 0; off < ws && n < 4; n++ {
		if ws-off < 4 {
			return out + " truncated command"
		}
		cmd, err := m.ReadUint(wb+off, 4)
		if err != nil {
			return out + " unreadable command"
		}
		size := (cmd >> 16) & 0x3fff
		if (cmd>>8)&0xff != 'c' || size > ws-off-4 {
			return out + fmt.Sprintf(" invalid command=%#x", cmd)
		}
		out += fmt.Sprintf(" BC=%#x", cmd)
		if cmd == 0x40406300 || cmd == 0x40486311 {
			handle, he := m.ReadUint(wb+off+4, 4)
			code, ce := m.ReadUint(wb+off+20, 4)
			flags, fe := m.ReadUint(wb+off+24, 4)
			if he == nil && ce == nil && fe == nil {
				out += fmt.Sprintf(" handle=%d code=%#x flags=%#x", handle, code, flags)
			} else {
				out += " unreadable transaction metadata"
			}
		}
		off += 4 + size
		if n == 3 && off < ws {
			out += " more_commands"
		}
	}
	return out
}

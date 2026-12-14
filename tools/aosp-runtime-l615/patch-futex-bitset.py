#!/usr/bin/env python3
"""Isolated Linux futex bitset implementation for the pinned diagnostic engine."""
import pathlib
p=pathlib.Path('engine/apkc/nativearm64/guest_threads.go')
s=p.read_text()
a='deadlineNS uint64 // zero means an untimed wait'
assert s.count(a)==1
s=s.replace(a,a+'\n\tfutexMask uint32 // FUTEX_WAIT uses MATCH_ANY')
start=s.index('\tcase 98: // FUTEX_WAIT / FUTEX_WAKE')
end=s.index('\n\tdefault:',start)
s=s[:start]+'''	case 98: // Linux FUTEX_WAIT/WAKE and WAIT_BITSET/WAKE_BITSET.
		addr, op, val, timeout := c.X[0], c.X[1], c.X[2], c.X[3]
		cmd := op & 127
		if addr&3 != 0 || op&^uint64(255) != 0 {
			c.X[0] = ^uint64(21)
			break
		}
		if cmd != 0 && cmd != 1 && cmd != 9 && cmd != 10 {
			c.X[0] = ^uint64(37)
			break
		}
		mask := ^uint32(0)
		if cmd == 9 || cmd == 10 {
			mask = uint32(c.X[5])
			if mask == 0 {
				c.X[0] = ^uint64(21)
				break
			}
		}
		word, e := r.memory.ReadUint(addr, 4)
		if e != nil {
			c.X[0] = ^uint64(13)
			break
		}
		if cmd == 0 || cmd == 9 {
			if uint32(word) != uint32(val) {
				c.X[0] = ^uint64(10)
				break
			}
			wait := guestThreadWait{kind: "futex", address: addr, futexMask: mask}
			if timeout != 0 {
				ns, errno := readGuestTimespecNS(c.Memory, timeout)
				if errno != 0 { c.X[0] = uint64(-int64(errno)); break }
				if cmd == 9 {
					// WAIT_BITSET uses an absolute CLOCK_MONOTONIC deadline.
					if ns <= r.threads.virtualNS { c.X[0] = ^uint64(109); break }
					wait.deadlineNS = ns
				} else {
					if ns == 0 { c.X[0] = ^uint64(109); break }
					if ns > ^uint64(0)-r.threads.virtualNS { c.X[0] = ^uint64(21); break }
					wait.deadlineNS = r.threads.virtualNS + ns
				}
			}
			c.X[0] = 0
			return true, r.blockThread(c, wait)
		}
		if int32(val) < 0 {
			c.X[0] = ^uint64(21)
			break
		}
		if cmd == 10 {
			c.X[0] = r.wakeThreadsBitset(addr, uint64(uint32(val)), mask)
		} else {
			c.X[0] = r.wakeThreads(addr, uint64(uint32(val)))
		}'''+s[end:]
s+='''
// Match only waiters on this futex word whose requested bits intersect.
func (r *Guest) wakeThreadsBitset(addr, limit uint64, mask uint32) uint64 {
    count := uint64(0)
    r.eachWaiting(func(wc *CPU, w *guestThreadWait) bool {
        if count >= limit { return false }
        if w.kind == "futex" && w.address == addr && w.futexMask & mask != 0 {
            count++
            r.unblockThread(wc)
            wc.X[0] = 0
        }
        return true
    })
    return count
}
'''
p.write_text(s)

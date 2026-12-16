package nativearm64

import "fmt"

// Linux TASK_COMM_LEN includes the terminating NUL. Names are guest state,
// inherited by newly created workers, and never affect the host process.
type guestThreadName struct {
	value       [16]byte
	initialized bool
}

func (r *Guest) threadName(c *CPU) *guestThreadName {
	var n *guestThreadName
	if c == r.cpu {
		n = &r.threads.mainName
	} else if t := r.threadByID(r.threadID(c)); t != nil {
		n = &t.name
	}
	if n != nil && !n.initialized {
		copy(n.value[:], "apkc")
		n.initialized = true
	}
	return n
}

func (r *Guest) threadPrctl(c *CPU) error {
	option, address := uint32(c.X[0]), c.X[1]
	n := r.threadName(c)
	if n == nil {
		return fmt.Errorf("prctl on unknown guest thread")
	}
	switch option {
	case 15: // PR_SET_NAME: truncate at 15 bytes, including non-UTF8 bytes.
		var next [16]byte
		for i := 0; i < len(next)-1; i++ {
			if err := r.memory.Read(address+uint64(i), next[i:i+1]); err != nil {
				c.X[0] = ^uint64(13) // raw Linux -EFAULT, libc wrapper owns errno.
				return nil
			}
			if next[i] == 0 {
				break
			}
		}
		n.value = next
	case 16: // PR_GET_NAME writes the complete NUL-padded task name.
		if err := r.memory.Write(address, n.value[:]); err != nil {
			c.X[0] = ^uint64(13)
			return nil
		}
	default:
		return fmt.Errorf("guest prctl option %d not implemented", option)
	}
	c.X[0] = 0
	return nil
}

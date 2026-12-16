package nativearm64

import "fmt"

// JNI virtual time shares one monotonic clock across threads and calls. It
// follows the existing Linux process convention of one microsecond per step.
// When every thread is blocked, only a real pending timer may advance time.
// The idle budget is an explicit laboratory limit, not a successful sleep.
const (
	guestInstructionNS uint64 = 1000
	guestMaxIdleAdvanceNS uint64 = 30 * 1_000_000_000
)

func readGuestTimespecNS(m *Memory, addr uint64) (uint64, uint32) {
	if addr == 0 || addr > ^uint64(0)-15 { return 0, 14 }
	sec, e := m.ReadUint(addr, 8)
	if e != nil { return 0, 14 }
	ns, e := m.ReadUint(addr+8, 8)
	if e != nil { return 0, 14 }
	if int64(sec) < 0 || ns >= 1_000_000_000 || sec > (^uint64(0)-ns)/1_000_000_000 { return 0, 22 }
	return sec*1_000_000_000+ns, 0
}

func (r *Guest) threadSleep(c *CPU) error {
	addr := c.X[0]
	absolute := false
	clock := int32(1)
	fail := func(errno uint32) error { c.X[0] = uint64(-int64(errno)); return nil }
	if c.X[8] == 115 {
		clock = int32(c.X[0])
		if clock != 0 && clock != 1 && clock != 7 { return fail(95) }
		if c.X[1] &^ 1 != 0 { return fail(22) }
		absolute = c.X[1] == 1
		addr = c.X[2]
	}
	value, errno := readGuestTimespecNS(c.Memory, addr)
	if errno != 0 { return fail(errno) }
	deadline := value
	now := r.threads.virtualNS
	if absolute {
		if clock == 0 {
			epoch := virtualProcessEpochSeconds*1_000_000_000
			if value <= epoch { c.X[0] = 0; return nil }
			deadline -= epoch
		}
	} else {
		if value > ^uint64(0)-now { return fail(22) }
		deadline = now+value
	}
	if deadline <= now { c.X[0] = 0; return nil }
	r.recordGuestDiagnostic(fmt.Sprintf("guest timer tid=%#x syscall=%d deadline_ns=%d now_ns=%d", r.threadID(c), c.X[8], deadline, now))
	// A successful return is written only by refreshThreads at the deadline.
	return r.blockThread(c, guestThreadWait{kind:"sleep", address:addr, deadlineNS:deadline})
}

func (r *Guest) advanceIdleClock() (bool, error) {
	s := &r.threads
	next := ^uint64(0)
	found := false
	r.eachWaiting(func(_ *CPU,w *guestThreadWait) bool {
		if w.deadlineNS != 0 && (!found || w.deadlineNS < next) { next = w.deadlineNS; found = true }
		return true
	})
	if !found { return false, nil }
	if next <= s.virtualNS { return true, nil }
	delta := next-s.virtualNS
	if s.idleAdvanceNS > guestMaxIdleAdvanceNS || delta > guestMaxIdleAdvanceNS-s.idleAdvanceNS {
		return false, fmt.Errorf("guest virtual idle-time budget exhausted (%d ns, next wait %d ns)",s.idleAdvanceNS,delta)
	}
	s.virtualNS = next
	s.idleAdvanceNS += delta
	return true,nil
}

func (r *Guest) threadClock(c *CPU) error {
	ns := r.threads.virtualNS
	var addr, sec, fraction uint64
	if c.X[8] == linuxSysGetTimeOfDay {
		addr = c.X[0]
		sec = virtualProcessEpochSeconds+ns/1_000_000_000
		fraction = ns%1_000_000_000/1000
		if c.X[1] != 0 {
			if e:=c.Memory.Write(c.X[1],make([]byte,8)); e!=nil { c.X[0]=^uint64(13);return nil }
		}
		if addr == 0 { c.X[0]=0;return nil }
	} else {
		addr=c.X[1]
		switch int32(c.X[0]) {
		case 0,5: sec=virtualProcessEpochSeconds
		case 1,4,6,7:
		case 2: ns=r.threads.mainCPUNS+r.threads.workerCPUNS
		case 3:
			if c == r.cpu { ns=r.threads.mainCPUNS } else { ns=c.Steps*guestInstructionNS }
		default: c.X[0]=^uint64(21);return nil
		}
		sec+=ns/1_000_000_000
		fraction=ns%1_000_000_000
	}
	if addr == 0 || addr > ^uint64(0)-15 { c.X[0]=^uint64(13);return nil }
	var data [16]byte
	for i:=0;i<8;i++ { data[i]=byte(sec>>uint(i*8)); data[i+8]=byte(fraction>>uint(i*8)) }
	if e:=c.Memory.Write(addr,data[:]); e!=nil { c.X[0]=^uint64(13);return nil }
	c.X[0]=0
	return nil
}

package nativearm64

import "fmt"

// N10: deterministic single-host-thread scheduler. CPU register banks and TLS are
// separate; guest memory is shared. No host goroutine executes guest instructions.
const (
	guestThreadQuantum           = 128
	guestMaxWorkers              = 16
	guestMaxThreadIDs            = 256 // monotonic handles, never recycled in a guest
	guestThreadRegion            = uint64(0x80000000)
	guestThreadStride            = uint64(0x200000)
	guestThreadStackSize         = uint64(1 << 20)
	guestPthreadPageSize         = uint64(4096)
	guestPthreadStackMin         = uint64(4 * 4096) // Bionic LP64 PTHREAD_STACK_MIN.
	guestPthreadDefaultStackSize = uint64((1 << 20) - (16 << 10))
)

type guestThreadState uint8

const (
	guestThreadReady guestThreadState = iota
	guestThreadRunning
	guestThreadBlocked
	guestThreadExited
)

// Bionic API26 pthread_mutexattr_t uses the low four bits for the type.
// The scheduler owns each mutex and tracks recursive acquisitions.
type guestMutex struct {
	owner       uint64
	kind, depth uint32
}

// Bionic API26 encodes the idle mutex type in the first uint16 of
// pthread_mutex_t. Keep only acquired mutexes in the bounded scheduler table:
// an unlocked mutex's identity and type live in guest memory, not a host map.
// This is the cooperative import adapter, not native/host futex interoperation.
const guestMaxActiveMutexes = 4096
const guestMutexDestroyed = 0xffff

func (r *Guest) idleMutexKind(addr uint64) (uint32, uint64, error) {
	word, err := r.memory.ReadUint(addr, 2)
	if err != nil {
		return 0, 0, err
	}
	switch word {
	case 0:
		return 0, 0, nil
	case 0x4000:
		return 1, 0, nil
	case 0x8000:
		return 2, 0, nil
	default:
		return 0, 22, nil // destroyed, shared or unmanaged state
	}
}

func (r *Guest) mutexHasWaiters(addr uint64) bool {
	busy := false
	r.eachWaiting(func(_ *CPU, w *guestThreadWait) bool {
		if (w.kind == "mutex" || w.kind == "cond-relock") && w.address == addr || w.kind == "cond" && w.mutex == addr {
			busy = true
			return false
		}
		return true
	})
	return busy
}

func (r *Guest) acquireIdleMutex(addr, id uint64) (uint64, error) {
	kind, errno, err := r.idleMutexKind(addr)
	if err != nil || errno != 0 {
		return errno, err
	}
	region, offset, err := r.memory.region(addr, 2)
	if err != nil {
		return 0, err
	}
	if err := region.checkProtection(offset, 2, guestWrite); err != nil {
		return 0, err
	}
	if len(r.pthreadMutexes) >= guestMaxActiveMutexes {
		return 0, fmt.Errorf("guest active mutex limit")
	}
	r.pthreadMutexes[addr] = guestMutex{owner: id, kind: kind, depth: 1}
	r.threads.mutexAcquisitions++
	if n := uint64(len(r.pthreadMutexes)); n > r.threads.mutexPeak {
		r.threads.mutexPeak = n
	}
	return 0, nil
}

type guestThreadWait struct {
	kind                   string
	address, result, mutex uint64
	deadlineNS             uint64 // zero means an untimed wait
}
type guestThread struct {
	id, base, stack, result uint64
	stackSize               uint64
	mappedStack             bool
	cpu                     *CPU
	state                   guestThreadState
	wait                    guestThreadWait
	detached                bool
	joiner                  uint64
	values                  map[uint32]uint64
	name                    guestThreadName
	signalMask              uint64
}
type guestThreadScheduler struct {
	workers                                           []*guestThread // creation order = deterministic wake order
	mainWait                                          guestThreadWait
	mainName                                          guestThreadName
	next, ticks, cursor, budget                       uint64
	virtualNS, idleAdvanceNS, mainCPUNS, workerCPUNS  uint64
	created, executed, exited, switches, waits, wakes uint64
	mutexInits, mutexAcquisitions, mutexPeak          uint64
	fatal                                             error
	scheduling                                        bool
}

func (r *Guest) threadID(c *CPU) uint64 {
	if c == r.cpu {
		if r.bionicStackPointer != 0 {
			return processThreadBase
		}
		return probeTLS
	}
	for _, t := range r.threads.workers {
		if t.cpu == c {
			return t.id
		}
	}
	return 0
}
func (r *Guest) isWorkerCPU(c *CPU) bool { return c != r.cpu && r.threadID(c) != 0 }
func (r *Guest) threadValues(c *CPU) map[uint32]uint64 {
	for _, t := range r.threads.workers {
		if t.cpu == c {
			return t.values
		}
	}
	return r.pthreadValues
}
func (r *Guest) threadErrno(c *CPU) uint64 {
	if c == r.cpu && r.errnoAddress != 0 {
		return r.errnoAddress
	}
	if r.bionicStackPointer != 0 {
		return c.TLS + processTLSErrnoOffset
	}
	return c.TLS + probeErrnoOffset
}
func (r *Guest) threadByID(id uint64) *guestThread {
	for _, t := range r.threads.workers {
		if t.id == id {
			return t
		}
	}
	return nil
}
func (r *Guest) threadWait(c *CPU) *guestThreadWait {
	if c == r.cpu {
		return &r.threads.mainWait
	}
	if t := r.threadByID(r.threadID(c)); t != nil {
		return &t.wait
	}
	return nil
}
func (r *Guest) blockThread(c *CPU, w guestThreadWait) error {
	p := r.threadWait(c)
	if p == nil || p.kind != "" {
		return fmt.Errorf("invalid or already blocked guest thread")
	}
	*p = w
	r.threads.waits++
	if c != r.cpu {
		r.threadByID(r.threadID(c)).state = guestThreadBlocked
	}
	return nil
}
func (r *Guest) unblockThread(c *CPU) {
	*r.threadWait(c) = guestThreadWait{}
	r.threads.wakes++
	if c != r.cpu {
		r.threadByID(r.threadID(c)).state = guestThreadReady
	}
}

type guestPthreadAttributes struct {
	flags         uint32
	stackBase     uint64
	stackSize     uint64
	guardSize     uint64
	schedPolicy   int32
	schedPriority int32
}

const (
	guestPthreadAttrDetached   uint32 = 1 << 0
	guestPthreadAttrKnownFlags        = guestPthreadAttrDetached
)

func (r *Guest) readPthreadAttributes(address uint64) (guestPthreadAttributes, uint32) {
	attributes := guestPthreadAttributes{
		stackSize: guestPthreadDefaultStackSize,
		guardSize: guestPthreadPageSize,
	}
	if address == 0 {
		return attributes, 0
	}
	if address&7 != 0 {
		return guestPthreadAttributes{}, 14 // EFAULT
	}
	read := func(offset uint64, size int) (uint64, bool) {
		value, err := r.memory.ReadUint(address+offset, size)
		return value, err == nil
	}
	flags, ok := read(0, 4)
	if !ok {
		return guestPthreadAttributes{}, 14
	}
	stackBase, ok := read(8, 8)
	if !ok {
		return guestPthreadAttributes{}, 14
	}
	stackSize, ok := read(16, 8)
	if !ok {
		return guestPthreadAttributes{}, 14
	}
	guardSize, ok := read(24, 8)
	if !ok {
		return guestPthreadAttributes{}, 14
	}
	schedPolicy, ok := read(32, 4)
	if !ok {
		return guestPthreadAttributes{}, 14
	}
	schedPriority, ok := read(36, 4)
	if !ok {
		return guestPthreadAttributes{}, 14
	}
	attributes.flags = uint32(flags)
	attributes.stackBase = stackBase
	attributes.stackSize = stackSize
	attributes.guardSize = guardSize
	attributes.schedPolicy = int32(uint32(schedPolicy))
	attributes.schedPriority = int32(uint32(schedPriority))
	return attributes, 0
}

func alignGuestPthreadSize(value uint64) (uint64, bool) {
	if value > ^uint64(0)-(guestPthreadPageSize-1) {
		return 0, false
	}
	return (value + guestPthreadPageSize - 1) &^ (guestPthreadPageSize - 1), true
}

func (r *Guest) threadCreate(c *CPU) error {
	out, attr, entry, arg := c.X[0], c.X[1], c.X[2], c.X[3]
	if out == 0 || entry == 0 {
		c.X[0] = 22 // EINVAL
		return nil
	}
	attributes, errno := r.readPthreadAttributes(attr)
	if errno != 0 {
		c.X[0] = uint64(errno)
		return nil
	}
	if attr != 0 {
		r.recordGuestDiagnostic(fmt.Sprintf(
			"pthread_create attr=%#x flags=%#x stack_base=%#x stack_size=%#x guard_size=%#x sched_policy=%d sched_priority=%d",
			attr, attributes.flags, attributes.stackBase, attributes.stackSize, attributes.guardSize,
			attributes.schedPolicy, attributes.schedPriority))
	}
	if attributes.flags&^guestPthreadAttrKnownFlags != 0 || attributes.stackSize < guestPthreadStackMin {
		c.X[0] = 22 // EINVAL
		return nil
	}
	if attributes.schedPolicy != 0 || attributes.schedPriority != 0 {
		c.X[0] = 95 // ENOTSUP: deterministic guest scheduler only models SCHED_NORMAL.
		return nil
	}
	var opcode [4]byte
	if err := r.memory.readWithProtection(entry, opcode[:], guestExecute); err != nil {
		return fmt.Errorf("pthread entry: %w", err)
	}
	if len(r.threads.workers) >= guestMaxWorkers || r.threads.next >= guestMaxThreadIDs {
		c.X[0] = 11 // EAGAIN
		return nil
	}

	userStack := attributes.stackBase != 0
	stackSize := attributes.stackSize
	guardSize := attributes.guardSize
	if !userStack {
		var ok bool
		stackSize, ok = alignGuestPthreadSize(stackSize)
		if !ok {
			c.X[0] = 11
			return nil
		}
		guardSize, ok = alignGuestPthreadSize(guardSize)
		if !ok || guardSize > guestThreadStride-0x5000 || stackSize > guestThreadStride-0x5000-guardSize {
			c.X[0] = 11
			return nil
		}
	} else {
		if attributes.stackBase&(guestPthreadPageSize-1) != 0 || stackSize&(guestPthreadPageSize-1) != 0 || attributes.stackBase > ^uint64(0)-stackSize {
			c.X[0] = 22
			return nil
		}
		if err := r.memory.Protect(attributes.stackBase, stackSize, guestRead|guestWrite); err != nil {
			c.X[0] = 22
			return nil
		}
	}

	r.threads.next++
	base := guestThreadRegion + (r.threads.next-1)*guestThreadStride
	stack := attributes.stackBase
	mappedStack := !userStack
	if mappedStack {
		stack = base + 0x5000 + guardSize
	}
	if userStack && stack < base+0x5000 && stack+stackSize > base {
		c.X[0] = 22
		return nil
	}
	if err := r.memory.Map(base, make([]byte, 0x5000)); err != nil {
		c.X[0] = 11
		return nil
	}
	if mappedStack {
		if err := r.memory.Map(stack, make([]byte, stackSize)); err != nil {
			_ = r.memory.Unmap(base, 0x5000)
			c.X[0] = 11
			return nil
		}
	}
	cleanup := func() {
		_ = r.memory.Unmap(base, 0x5000)
		if mappedStack {
			_ = r.memory.Unmap(stack, stackSize)
		}
	}
	if err := r.memory.Protect(base, 0x5000, guestRead|guestWrite); err != nil {
		cleanup()
		c.X[0] = 11
		return nil
	}
	if mappedStack {
		if err := r.memory.Protect(stack, stackSize, guestRead|guestWrite); err != nil {
			cleanup()
			c.X[0] = 11
			return nil
		}
	}

	child := NewCPU(r.memory)
	child.Imports = r.cpu.Imports
	child.traceInstruction = r.cpu.traceInstruction
	child.TLS = base
	if r.bionicStackPointer != 0 {
		child.TLS = base + processThreadTLSOffset
		for _, v := range [][3]uint64{{child.TLS, 8, child.TLS}, {child.TLS + 8, 8, base}, {base + processThreadTIDOffset, 4, 1000 + r.threads.next}, {base + processThreadCachedPID, 4, 1000}, {base + processThreadBionicTLS, 8, base + 0x1000}} {
			if err := r.memory.WriteUint(v[0], int(v[1]), v[2]); err != nil {
				cleanup()
				return err
			}
		}
	}
	guard, err := r.memory.ReadUint(r.cpu.TLS+40, 8)
	if err != nil {
		cleanup()
		return err
	}
	if err = r.memory.WriteUint(child.TLS+40, 8, guard); err != nil {
		cleanup()
		return err
	}
	child.SP = stack + stackSize - 0x100
	child.PC = entry
	child.X[0] = arg
	child.X[30] = probeStop
	child.syscallHandler = func(cpu *CPU, imm uint16) (bool, error) {
		if ok, err := r.threadSyscall(cpu, imm); ok {
			return false, err
		}
		r.recordGuestDiagnostic(fmt.Sprintf("worker syscall number=%d args=%#x,%#x,%#x,%#x,%#x,%#x pc=%#x image=%q lr=%#x image=%q",
			cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3], cpu.X[4], cpu.X[5],
			cpu.PC, r.jniFailureLocation(cpu.PC), cpu.X[30], r.jniFailureLocation(cpu.X[30])))
		return false, fmt.Errorf("worker syscall %d not implemented", cpu.X[8])
	}
	if err = r.memory.WriteUint(out, 8, base); err != nil {
		cleanup()
		return err
	}
	r.threads.workers = append(r.threads.workers, &guestThread{
		id: base, base: base, stack: stack, stackSize: stackSize, mappedStack: mappedStack,
		cpu: child, state: guestThreadReady, detached: attributes.flags&guestPthreadAttrDetached != 0,
		values: map[uint32]uint64{}, name: *r.threadName(c), signalMask: r.threadSignalMask(c),
	})
	r.threads.created++
	c.X[0] = 0
	return nil
}
func (r *Guest) reapThread(t *guestThread) {
	for k, v := range r.emulatedTLS {
		if k.thread == t.cpu.TLS {
			r.release(v.raw)
			r.emulatedTLSBytes -= v.charge
			delete(r.emulatedTLS, k)
		}
	}
	_ = r.memory.Unmap(t.base, 0x5000)
	if t.mappedStack {
		_ = r.memory.Unmap(t.stack, t.stackSize)
	}
	for i, v := range r.threads.workers {
		if v == t {
			r.threads.workers = append(r.threads.workers[:i], r.threads.workers[i+1:]...)
			if uint64(i) < r.threads.cursor {
				r.threads.cursor--
			}
			break
		}
	}
}
func (r *Guest) finishThread(t *guestThread) error {
	for key, value := range t.values {
		if value != 0 && r.pthreadKeys[key] != 0 {
			return fmt.Errorf("worker TLS destructor execution not implemented (key %d)", key)
		}
	}
	t.state = guestThreadExited
	r.threads.exited++
	t.result = t.cpu.X[0]
	if t.detached {
		r.reapThread(t)
	}
	return nil
}
func (r *Guest) eachWaiting(fn func(*CPU, *guestThreadWait) bool) {
	if r.threads.mainWait.kind != "" {
		if !fn(r.cpu, &r.threads.mainWait) {
			return
		}
	}
	for _, t := range r.threads.workers {
		if t.wait.kind != "" {
			if !fn(t.cpu, &t.wait) {
				return
			}
		}
	}
}
func (r *Guest) refreshThreads() error {
	var failure error
	r.eachWaiting(func(c *CPU, w *guestThreadWait) bool {
		switch w.kind {
		case "sleep", "futex":
			if w.deadlineNS != 0 && r.threads.virtualNS >= w.deadlineNS {
				kind := w.kind
				r.unblockThread(c)
				c.X[0] = 0
				if kind == "futex" {
					c.X[0] = ^uint64(109)
				} // -ETIMEDOUT
			}
		case "join":
			t := r.threadByID(w.address)
			if t == nil {
				failure = fmt.Errorf("lost guest join target")
				return false
			}
			if t.state != guestThreadExited {
				return true
			}
			if w.result != 0 {
				if failure = r.memory.WriteUint(w.result, 8, t.result); failure != nil {
					return false
				}
			}
			r.unblockThread(c)
			c.X[0] = 0 // defer reaping until iteration ends
		case "mutex", "cond-relock":
			if _, held := r.pthreadMutexes[w.address]; !held {
				var errno uint64
				errno, failure = r.acquireIdleMutex(w.address, r.threadID(c))
				if failure != nil {
					return false
				}
				r.unblockThread(c)
				c.X[0] = errno
			}
		}
		return true
	})
	if failure != nil {
		return failure
	}
	for i := len(r.threads.workers) - 1; i >= 0; i-- {
		t := r.threads.workers[i]
		if t.state == guestThreadExited && t.joiner != 0 {
			r.reapThread(t)
		}
	}
	return nil
}
func (r *Guest) runThreadSlice() (bool, error) {
	if err := r.refreshThreads(); err != nil {
		return false, err
	}
	n := uint64(len(r.threads.workers))
	if n == 0 {
		return false, nil
	}
	for i := uint64(0); i < n; i++ {
		idx := (r.threads.cursor + i) % n
		t := r.threads.workers[idx]
		if t.state != guestThreadReady {
			continue
		}
		r.threads.cursor = (idx + 1) % n
		c := t.cpu
		r.cpu.exclusiveValid = false
		c.exclusiveValid = false
		t.state = guestThreadRunning
		r.threads.switches++
		for j := 0; j < guestThreadQuantum; j++ {
			if c.PC == probeStop {
				return true, r.finishThread(t)
			}
			if r.threads.budget == 0 {
				return false, fmt.Errorf("guest worker instruction/import budget exhausted at %#x", c.PC)
			}
			r.threads.budget--
			if fn := c.Imports[c.PC]; fn != nil {
				if c.traceInstruction != nil {
					c.traceInstruction(c, 0, true)
				}
				if err := fn(c); err != nil {
					return false, fmt.Errorf("guest thread %#x import PC=%#x LR=%#x: %w", t.id, c.PC, c.X[30], err)
				}
				c.PC = c.X[30]
			} else {
				if err := c.step(); err != nil {
					return false, fmt.Errorf("guest thread %#x: %w", t.id, err)
				}
			}
			c.Steps++
			r.threads.virtualNS += guestInstructionNS
			r.threads.workerCPUNS += guestInstructionNS
			r.threads.executed++
			if t.state == guestThreadBlocked || t.state == guestThreadReady {
				return true, nil
			}
			if c.PC == probeStop {
				return true, r.finishThread(t)
			}
		}
		t.state = guestThreadReady
		c.exclusiveValid = false
		return true, nil
	}
	return false, nil
}
func (r *Guest) threadSafePoint(c *CPU) error {
	s := &r.threads
	s.virtualNS += guestInstructionNS
	s.mainCPUNS += guestInstructionNS
	if s.fatal != nil {
		return s.fatal
	}
	if len(s.workers) == 0 && s.mainWait.kind == "" {
		return nil
	}
	if s.scheduling {
		return fmt.Errorf("recursive guest thread scheduler")
	}
	s.ticks++
	if s.ticks < guestThreadQuantum && s.mainWait.kind == "" {
		return nil
	}
	s.ticks = 0
	s.scheduling = true
	defer func() { s.scheduling = false }()
	for {
		progress, err := r.runThreadSlice()
		if err != nil {
			s.fatal = err
			return err
		}
		if s.mainWait.kind == "" {
			return nil
		}
		if !progress {
			advanced, err := r.advanceIdleClock()
			if err != nil {
				s.fatal = err
				return err
			}
			if advanced {
				continue
			}
			s.fatal = fmt.Errorf("guest thread deadlock: main waiting on %s %#x, no runnable worker", s.mainWait.kind, s.mainWait.address)
			return s.fatal
		}
	}
}
func (r *Guest) threadImport(c *CPU, name string) (bool, error) {
	x0, x1 := c.X[0], c.X[1]
	id := r.threadID(c)
	switch name {
	case "pthread_create":
		return true, r.threadCreate(c)
	case "pthread_self":
		c.X[0] = id
	case "pthread_equal":
		c.X[0] = 0
		if x0 == x1 {
			c.X[0] = 1
		}
	case "pthread_exit":
		if c == r.cpu {
			return true, fmt.Errorf("pthread_exit of Java-owned thread not supported")
		}
		c.X[30] = probeStop
	case "pthread_join":
		if x0 == id {
			c.X[0] = 35
			break
		}
		t := r.threadByID(x0)
		if t == nil {
			c.X[0] = 3
			break
		}
		if t.detached || t.joiner != 0 {
			c.X[0] = 22
			break
		}
		if t.state == guestThreadExited {
			if x1 != 0 {
				if err := r.memory.WriteUint(x1, 8, t.result); err != nil {
					return true, err
				}
			}
			r.reapThread(t)
			c.X[0] = 0
			break
		}
		t.joiner = id
		return true, r.blockThread(c, guestThreadWait{kind: "join", address: x0, result: x1})
	case "pthread_detach":
		t := r.threadByID(x0)
		if t == nil {
			c.X[0] = 3
			break
		}
		if t.detached || t.joiner != 0 {
			c.X[0] = 22
			break
		}
		t.detached = true
		if t.state == guestThreadExited {
			r.reapThread(t)
		}
		c.X[0] = 0
	case "sched_yield":
		r.yieldThread(c)
		c.X[0] = 0
	case "pthread_mutex_init", "pthread_mutex_destroy", "pthread_mutex_lock", "pthread_mutex_trylock", "pthread_mutex_unlock":
		if x0 == 0 || x0&3 != 0 {
			c.X[0] = 22
			break
		}
		if _, err := r.memory.ReadUint(x0, 2); err != nil {
			return true, err
		}
		m, held := r.pthreadMutexes[x0]
		switch name {
		case "pthread_mutex_init":
			var kind uint32
			if x1 != 0 {
				v, err := r.memory.ReadUint(x1, 4)
				if err != nil {
					return true, err
				}
				// Reject shared/robust/unsupported flags rather than silently erase them.
				if v > 2 {
					c.X[0] = 22
					break
				}
				kind = uint32(v)
			}
			if held || r.mutexHasWaiters(x0) {
				c.X[0] = 16
				break
			}
			if err := r.memory.WriteUint(x0, 2, uint64(kind)<<14); err != nil {
				return true, err
			}
			r.threads.mutexInits++
			c.X[0] = 0
		case "pthread_mutex_destroy":
			if held || r.mutexHasWaiters(x0) {
				c.X[0] = 16
				break
			}
			_, errno, err := r.idleMutexKind(x0)
			if err != nil {
				return true, err
			}
			if errno != 0 {
				c.X[0] = errno
				break
			}
			if err := r.memory.WriteUint(x0, 2, guestMutexDestroyed); err != nil {
				return true, err
			}
			c.X[0] = 0
		case "pthread_mutex_unlock":
			if !held || m.owner != id || m.depth == 0 {
				c.X[0] = 1
				break
			}
			m.depth--
			if m.depth == 0 {
				delete(r.pthreadMutexes, x0)
			} else {
				r.pthreadMutexes[x0] = m
			}
			c.X[0] = 0
		default:
			if held {
				if m.owner == id && m.kind == 1 {
					if m.depth == 65535 {
						c.X[0] = 11
						break
					}
					m.depth++
					r.pthreadMutexes[x0] = m
					c.X[0] = 0
					break
				}
				if name == "pthread_mutex_trylock" || m.owner == id {
					c.X[0] = 16
					if name != "pthread_mutex_trylock" && m.kind == 2 {
						c.X[0] = 35
					}
					break
				}
				return true, r.blockThread(c, guestThreadWait{kind: "mutex", address: x0})
			}
			var err error
			c.X[0], err = r.acquireIdleMutex(x0, id)
			if err != nil {
				return true, err
			}
		}
	case "pthread_cond_init", "pthread_cond_destroy", "pthread_cond_signal", "pthread_cond_broadcast":
		if x0 == 0 || x0&3 != 0 {
			c.X[0] = 22
			break
		}
		word, err := r.memory.ReadUint(x0, 4)
		if err != nil {
			return true, err
		}
		switch name {
		case "pthread_cond_init":
			if x1 != 0 {
				return true, fmt.Errorf("non-default condition attributes not supported")
			}
			if err = r.memory.WriteUint(x0, 4, 0); err != nil {
				return true, err
			}
		case "pthread_cond_destroy":
			busy := false
			r.eachWaiting(func(_ *CPU, w *guestThreadWait) bool {
				if w.kind == "cond" && w.address == x0 {
					busy = true
					return false
				}
				return true
			})
			if busy {
				c.X[0] = 16
				return true, nil
			}
			if err = r.memory.WriteUint(x0, 4, 0xdeadc04d); err != nil {
				return true, err
			}
		default:
			if word == 0xdeadc04d {
				c.X[0] = 22
				return true, nil
			}
			if err = r.memory.WriteUint(x0, 4, uint64(uint32(word+4))); err != nil {
				return true, err
			}
			limit := uint64(1)
			if name == "pthread_cond_broadcast" {
				limit = guestMaxWorkers + 1
			}
			r.wakeThreads(x0, limit)
		}
		c.X[0] = 0
	case "pthread_cond_wait":
		if x0 == 0 || x1 == 0 || r.pthreadMutexes[x1].owner != id || r.pthreadMutexes[x1].depth != 1 {
			c.X[0] = 22
			break
		}
		if word, err := r.memory.ReadUint(x0, 4); err != nil {
			return true, err
		} else if word == 0xdeadc04d {
			c.X[0] = 22
			break
		}
		if err := r.blockThread(c, guestThreadWait{kind: "cond", address: x0, mutex: x1}); err != nil {
			return true, err
		}
		delete(r.pthreadMutexes, x1)
		return true, nil
	default:
		return false, nil
	}
	return true, nil
}
func (r *Guest) threadSignalMask(c *CPU) uint64 {
	if c == r.cpu {
		return r.guestProcessState.signalMask
	}
	if t := r.threadByID(r.threadID(c)); t != nil {
		return t.signalMask
	}
	return 0
}

func (r *Guest) threadSyscall(c *CPU, immediate uint16) (bool, error) {
	if immediate != 0 {
		return false, nil
	}
	switch c.X[8] {
	case linuxSysRtSigprocmask:
		if c == r.cpu {
			return false, nil
		} // main dispatcher also delivers pending signals
		t := r.threadByID(r.threadID(c))
		if t == nil {
			return true, fmt.Errorf("unknown thread")
		}
		// Mask storage and inheritance are per-thread. Asynchronous delivery to
		// worker threads is not modeled by the cooperative scheduler yet.
		c.X[0] = guestRtSigprocmask(c, &t.signalMask, c.X[0], c.X[1], c.X[2], c.X[3])
		return true, nil
	case 101, 115: // nanosleep / clock_nanosleep
		return true, r.threadSleep(c)
	case linuxSysClockGetTime, linuxSysGetTimeOfDay:
		return true, r.threadClock(c)
	case linuxSysIoctl:
		file, ok := r.fileDescriptors[int(int32(c.X[0]))]
		if !ok || file.binder == nil || c.X[1] != guestBinderIoctlWriteRead {
			return false, nil
		}
		return true, r.binderWriteReadImport(c, file.binder, c.X[2], true)
	case linuxSysChdir, linuxSysGetcwd:
		_, err := handleProcessSyscallWithFilesystem(c, &r.guestProcessState, r.workingDirectoryFS, "/")
		return true, err
	case linuxSysFaccessat, linuxSysFaccessat2:
		// The main Bionic CPU already uses the linked-process dispatcher.
		// Workers share the app's filesystem, credentials and cwd, not the host's.
		if c == r.cpu {
			return false, nil
		}
		number, dirfd, mode, flags := c.X[8], c.X[0], c.X[2], c.X[3]
		if number == linuxSysFaccessat {
			flags = 0 // the legacy kernel ABI has only three arguments
		}
		guestPath, pathErr := readGuestCString(c.Memory, c.X[1], processMaxPathBytes)
		if pathErr != nil {
			guestPath = "<unreadable>"
		}
		_, err := handleProcessSyscallWithFilesystem(c, &r.guestProcessState, r.workingDirectoryFS, "/")
		r.recordGuestDiagnostic(fmt.Sprintf("worker access syscall=%d dirfd=%#x path=%q mode=%#x flags=%#x result=%d",
			number, dirfd, guestPath, mode, flags, int64(c.X[0])))
		return true, err
	case 167: // prctl: preserve the existing main process handler for other options.
		if c.X[0] == 15 || c.X[0] == 16 {
			return true, r.threadPrctl(c)
		}
		if c == r.cpu {
			return false, nil
		}
		if c.X[0] == 0x53564d41 { // Reuse existing PR_SET_VMA advisory metadata behavior.
			_, err := handleProcessSyscall(c, nil)
			return true, err
		}
		return true, fmt.Errorf("guest prctl option %d not implemented", c.X[0])
	case 178: // gettid
		if c == r.cpu {
			return false, nil
		}
		t := r.threadByID(r.threadID(c))
		if t == nil {
			return true, fmt.Errorf("unknown thread")
		}
		if r.bionicStackPointer != 0 {
			v, e := r.memory.ReadUint(t.base+processThreadTIDOffset, 4)
			c.X[0] = v
			return true, e
		}
		c.X[0] = (t.base-guestThreadRegion)/guestThreadStride + 1001
	case linuxSysGetUID, linuxSysGetEUID, linuxSysGetGID, linuxSysGetEGID:
		// Bionic's threads share the process credential record. Do not query
		// host IDs or assign the worker a separate Android identity.
		if c == r.cpu || r.bionicStackPointer == 0 {
			return false, nil
		}
		_, err := handleProcessSyscallWithFilesystem(c, &r.guestProcessState, r.workingDirectoryFS, "/")
		return true, err
	case 172:
		if c == r.cpu {
			return false, nil
		}
		c.X[0] = 1000
	case 140: // getpriority: the Linux syscall returns 20 - nice, unlike libc's wrapper.
		which, who := c.X[0], c.X[1]
		if which > 2 {
			c.X[0] = ^uint64(21) // -EINVAL
			break
		}
		if who != 0 && who != 1000 {
			c.X[0] = ^uint64(2) // -ESRCH
			break
		}
		c.X[0] = 20 // default nice=0, kernel ABI encoding
	case 124:
		r.yieldThread(c)
		c.X[0] = 0
	case 98: // FUTEX_WAIT / FUTEX_WAKE, including PRIVATE. No fake timeout support.
		addr, op, val, timeout := c.X[0], c.X[1], c.X[2], c.X[3]
		if addr&3 != 0 || op&^uint64(129) != 0 {
			c.X[0] = ^uint64(21)
			break
		}
		word, e := r.memory.ReadUint(addr, 4)
		if e != nil {
			c.X[0] = ^uint64(13)
			break
		}
		if op&1 == 0 {
			if uint32(word) != uint32(val) {
				c.X[0] = ^uint64(10)
				break
			}
			wait := guestThreadWait{kind: "futex", address: addr}
			if timeout != 0 {
				duration, errno := readGuestTimespecNS(c.Memory, timeout)
				if errno != 0 {
					c.X[0] = uint64(-int64(errno))
					break
				}
				if duration == 0 {
					c.X[0] = ^uint64(109)
					break
				}
				if duration > ^uint64(0)-r.threads.virtualNS {
					c.X[0] = ^uint64(21)
					break
				}
				wait.deadlineNS = r.threads.virtualNS + duration
			}
			c.X[0] = 0
			return true, r.blockThread(c, wait)
		}
		c.X[0] = r.wakeThreads(addr, val)
	default:
		return false, nil
	}
	return true, nil
}

func (r *Guest) yieldThread(c *CPU) {
	if c == r.cpu {
		r.threads.ticks = guestThreadQuantum
		return
	}
	if t := r.threadByID(r.threadID(c)); t != nil && t.state == guestThreadRunning {
		t.state = guestThreadReady
	}
}
func (r *Guest) wakeThreads(addr, limit uint64) uint64 {
	count := uint64(0)
	r.eachWaiting(func(wc *CPU, w *guestThreadWait) bool {
		if count >= limit {
			return false
		}
		if w.address == addr && (w.kind == "futex" || w.kind == "cond") {
			count++
			if w.kind == "cond" {
				w.kind = "cond-relock"
				w.address = w.mutex
			} else {
				r.unblockThread(wc)
				wc.X[0] = 0
			}
		}
		return true
	})
	return count
}

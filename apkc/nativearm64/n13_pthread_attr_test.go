package nativearm64

import "testing"

func n13ThreadEntry(t *testing.T, g *Guest) uint64 {
	t.Helper()
	const entry = uint64(0x60000000)
	if err := g.memory.Map(entry, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	if err := g.memory.Protect(entry, 4096, guestRead|guestWrite|guestExecute); err != nil {
		t.Fatal(err)
	}
	if err := g.memory.WriteUint(entry, 4, 0xd65f03c0); err != nil { // RET
		t.Fatal(err)
	}
	return entry
}

func n13WritePthreadAttr(t *testing.T, g *Guest, address uint64, flags uint32, stackBase, stackSize, guardSize uint64, policy, priority int32) {
	t.Helper()
	for _, field := range []struct {
		address uint64
		size    int
		value   uint64
	}{
		{address, 4, uint64(flags)},
		{address + 8, 8, stackBase},
		{address + 16, 8, stackSize},
		{address + 24, 8, guardSize},
		{address + 32, 4, uint64(uint32(policy))},
		{address + 36, 4, uint64(uint32(priority))},
	} {
		if err := g.memory.WriteUint(field.address, field.size, field.value); err != nil {
			t.Fatal(err)
		}
	}
}

func TestN13PthreadCreateBionicAttributes(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	entry := n13ThreadEntry(t, g)
	attr, out := probeHeap+0x100, probeHeap+0x200
	n13WritePthreadAttr(t, g, attr, guestPthreadAttrDetached, 0, 512<<10, 8192, 0, 0)
	g.cpu.X[0], g.cpu.X[1], g.cpu.X[2], g.cpu.X[3] = out, attr, entry, 0x1234
	if err := g.threadCreate(g.cpu); err != nil {
		t.Fatal(err)
	}
	if g.cpu.X[0] != 0 {
		t.Fatalf("pthread_create returned %d", g.cpu.X[0])
	}
	id, err := g.memory.ReadUint(out, 8)
	if err != nil {
		t.Fatal(err)
	}
	thread := g.threadByID(id)
	if thread == nil || !thread.detached || !thread.mappedStack {
		t.Fatalf("thread attributes were not applied: %#v", thread)
	}
	if thread.stackSize != 512<<10 || thread.stack != thread.base+0x5000+8192 {
		t.Fatalf("stack layout stack=%#x size=%#x base=%#x", thread.stack, thread.stackSize, thread.base)
	}
	if _, err := g.memory.ReadUint(thread.stack-8, 8); err == nil {
		t.Fatal("guard region unexpectedly mapped")
	}
	if _, err := g.memory.ReadUint(thread.stack, 8); err != nil {
		t.Fatalf("thread stack not mapped: %v", err)
	}
	g.reapThread(thread)
	if _, err := g.memory.ReadUint(thread.stack, 8); err == nil {
		t.Fatal("reaped thread stack remained mapped")
	}
}

func TestN13PthreadCreateUsesCallerStackWithoutOwningIt(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	entry := n13ThreadEntry(t, g)
	const userStack = uint64(0x61000000)
	if err := g.memory.Map(userStack, make([]byte, 64<<10)); err != nil {
		t.Fatal(err)
	}
	if err := g.memory.Protect(userStack, 64<<10, guestRead|guestWrite); err != nil {
		t.Fatal(err)
	}
	attr, out := probeHeap+0x100, probeHeap+0x200
	n13WritePthreadAttr(t, g, attr, 0, userStack, 64<<10, 4096, 0, 0)
	g.cpu.X[0], g.cpu.X[1], g.cpu.X[2], g.cpu.X[3] = out, attr, entry, 0
	if err := g.threadCreate(g.cpu); err != nil {
		t.Fatal(err)
	}
	if g.cpu.X[0] != 0 {
		t.Fatalf("pthread_create returned %d", g.cpu.X[0])
	}
	id, _ := g.memory.ReadUint(out, 8)
	thread := g.threadByID(id)
	if thread == nil || thread.mappedStack || thread.stack != userStack || thread.stackSize != 64<<10 {
		t.Fatalf("caller stack attributes not honored: %#v", thread)
	}
	g.reapThread(thread)
	if _, err := g.memory.ReadUint(userStack, 8); err != nil {
		t.Fatalf("caller-owned stack was unmapped: %v", err)
	}
}

func TestN13PthreadCreateRejectsUnsupportedPolicyAndInvalidStack(t *testing.T) {
	for _, tc := range []struct {
		name string
		stackSize uint64
		policy int32
		want uint64
	}{
		{name: "stack below PTHREAD_STACK_MIN", stackSize: 4096, want: 22},
		{name: "non-normal scheduling policy", stackSize: 64 << 10, policy: 1, want: 95},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := NewGuest(26)
			if err != nil {
				t.Fatal(err)
			}
			entry := n13ThreadEntry(t, g)
			attr, out := probeHeap+0x100, probeHeap+0x200
			n13WritePthreadAttr(t, g, attr, 0, 0, tc.stackSize, 4096, tc.policy, 0)
			g.cpu.X[0], g.cpu.X[1], g.cpu.X[2], g.cpu.X[3] = out, attr, entry, 0
			if err := g.threadCreate(g.cpu); err != nil {
				t.Fatal(err)
			}
			if g.cpu.X[0] != tc.want || len(g.threads.workers) != 0 {
				t.Fatalf("pthread_create result=%d workers=%d, want %d and none", g.cpu.X[0], len(g.threads.workers), tc.want)
			}
		})
	}
}

func TestN13WorkerGetPrioritySyscallKernelEncoding(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	c := NewCPU(g.memory)
	c.X[8], c.X[0], c.X[1] = 140, 0, 0 // getpriority(PRIO_PROCESS, 0)
	handled, err := g.threadSyscall(c, 0)
	if !handled || err != nil || c.X[0] != 20 {
		t.Fatalf("getpriority handled=%v err=%v result=%d, want kernel value 20", handled, err, c.X[0])
	}
	c.X[0], c.X[1] = 3, 0
	handled, err = g.threadSyscall(c, 0)
	if !handled || err != nil || c.X[0] != ^uint64(21) {
		t.Fatalf("invalid getpriority which result=%#x, want -EINVAL", c.X[0])
	}
	c.X[0], c.X[1] = 0, 99999
	handled, err = g.threadSyscall(c, 0)
	if !handled || err != nil || c.X[0] != ^uint64(2) {
		t.Fatalf("unknown getpriority target result=%#x, want -ESRCH", c.X[0])
	}
}

func TestN13PthreadDefaultsMatchAndroid26Bionic(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	attr, errno := g.readPthreadAttributes(0)
	if errno != 0 {
		t.Fatalf("default attr errno=%d", errno)
	}
	if attr.stackSize != (1<<20)-(16<<10) || attr.guardSize != 4096 || guestPthreadStackMin != 4*4096 {
		t.Fatalf("Bionic defaults stack=%#x guard=%#x min=%#x", attr.stackSize, attr.guardSize, guestPthreadStackMin)
	}
}

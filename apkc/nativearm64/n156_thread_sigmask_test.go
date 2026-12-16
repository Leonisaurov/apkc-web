package nativearm64

import "testing"

func TestN156WorkerSignalMask(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	entry := n13ThreadEntry(t, g)
	set, old, out := probeHeap+0x100, probeHeap+0x108, probeHeap+0x110
	g.guestProcessState.signalMask = 4
	create := func(parent *CPU) *guestThread {
		t.Helper()
		parent.X[0], parent.X[1], parent.X[2], parent.X[3] = out, 0, entry, 0
		if e := g.threadCreate(parent); e != nil || parent.X[0] != 0 {
			t.Fatalf("create %v %d", e, parent.X[0])
		}
		id, e := g.memory.ReadUint(out, 8)
		if e != nil {
			t.Fatal(e)
		}
		w := g.threadByID(id)
		if w == nil {
			t.Fatal("missing worker")
		}
		return w
	}
	a := create(g.cpu)
	b := create(g.cpu)
	if a.signalMask != 4 || b.signalMask != 4 {
		t.Fatal("inheritance")
	}
	call := func(w *guestThread, how, addr, prev, size, want uint64) {
		t.Helper()
		c := w.cpu
		c.X[8], c.X[0], c.X[1], c.X[2], c.X[3] = 135, how, addr, prev, size
		stop, e := c.syscallHandler(c, 0)
		if e != nil || stop || c.X[0] != want {
			t.Fatalf("syscall result %x wanted %x stop=%v err=%v", c.X[0], want, stop, e)
		}
	}
	write := func(v uint64) {
		t.Helper()
		if e := g.memory.WriteUint(set, 8, v); e != nil {
			t.Fatal(e)
		}
	}
	readOld := func(want uint64) {
		t.Helper()
		v, e := g.memory.ReadUint(old, 8)
		if e != nil || v != want {
			t.Fatalf("old mask %x want %x err=%v", v, want, e)
		}
	}
	write(2 | 1<<8 | 1<<18)
	call(a, 0, set, old, 8, 0)
	readOld(4)
	if a.signalMask != 6 || b.signalMask != 4 || g.guestProcessState.signalMask != 4 {
		t.Fatal("mask leaked between threads")
	}
	c := create(a.cpu)
	if c.signalMask != 6 {
		t.Fatal("nested inheritance")
	}
	call(a, 1, set, old, 8, 0)
	readOld(6)
	if a.signalMask != 4 {
		t.Fatal("unblock")
	}
	write(0x8000000000000000)
	call(a, 2, set, old, 8, 0)
	readOld(4)
	call(a, 99, 0, old, 8, 0)
	readOld(0x8000000000000000)
	call(a, 2, set, old, 16, ^uint64(21))
	call(a, 99, set, 0, 8, ^uint64(21))
	call(a, 2, 0x123, 0, 8, ^uint64(13))
	call(a, 2, set, 0x123, 8, ^uint64(13))
	if a.signalMask != 0x8000000000000000 || b.signalMask != 4 || c.signalMask != 6 {
		t.Fatal("error or sibling mutated masks")
	}
}

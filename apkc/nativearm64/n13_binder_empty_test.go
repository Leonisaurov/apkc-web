package nativearm64

import "testing"

func TestN13BinderEmptyNamespaceProtocol(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	d := &guestBinderDevice{}
	h, w, read := uint64(probeHeap+0x100), uint64(probeHeap+0x200), uint64(probeHeap+0x400)
	put := func(addr uint64, size int, value uint64) {
		t.Helper()
		if e := g.memory.WriteUint(addr, size, value); e != nil {
			t.Fatal(e)
		}
	}
	get := func(addr uint64, size int) uint64 {
		t.Helper()
		v, e := g.memory.ReadUint(addr, size)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	header := func(ws, rs uint64) {
		for i, v := range []uint64{ws, 0, w, rs, 0, read} {
			put(h+uint64(i*8), 8, v)
		}
	}
	// Exact main-thread PING_TRANSACTION from the APK's trace.
	header(68, 256)
	put(w, 4, guestBCTransaction)
	put(w+4, 8, 0)
	put(w+20, 4, 0x5f504e47)
	put(w+24, 4, 0x10)
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 1); e != 0 || wait {
		t.Fatalf("ping errno=%d wait=%t", e, wait)
	}
	if get(h+8, 8) != 68 || get(h+32, 8) != 8 || get(read, 4) != guestBRNoop || get(read+4, 4) != guestBRDeadReply {
		t.Fatal("missing context manager must return BR_DEAD_REPLY, not a successful PING")
	}
	// Missing nonzero handle is a distinct error.
	header(68, 256)
	put(w+4, 8, 7)
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 1); e != 0 || wait || get(read+4, 4) != guestBRFailedReply {
		t.Fatalf("invalid handle errno=%d wait=%t", e, wait)
	}
	// Write-only failure is retained for the same thread, never another.
	header(68, 0)
	put(w+4, 8, 0)
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 1); e != 0 || wait {
		t.Fatal(e, wait)
	}
	header(4, 256)
	put(w, 4, guestBCEnterLooper)
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 2); e != 0 || wait || get(h+32, 8) != 4 || !d.threadState(2).entered {
		t.Fatalf("looper registration errno=%d wait=%t", e, wait)
	}
	header(0, 256)
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 2); e != 0 || !wait || get(h+32, 8) != 0 {
		t.Fatalf("idle looper errno=%d wait=%t", e, wait)
	}
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 1); e != 0 || wait || get(read+4, 4) != guestBRDeadReply {
		t.Fatalf("retained main failure errno=%d wait=%t", e, wait)
	}
	d.nonblocking = true
	header(0, 256)
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 2); e != 11 || wait {
		t.Fatalf("nonblocking idle errno=%d wait=%t", e, wait)
	}
	header(4, 0)
	put(w, 4, 0xdeadbeef)
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 2); e != 22 || wait || get(h+8, 8) != 0 {
		t.Fatalf("unknown command errno=%d wait=%t", e, wait)
	}
	header(4, 0)
	put(w, 4, guestBCTransaction)
	if e, wait := d.binderWriteReadEmpty(g.memory, h, 2); e != 22 || wait || get(h+8, 8) != 0 {
		t.Fatalf("truncated transaction errno=%d wait=%t", e, wait)
	}
}

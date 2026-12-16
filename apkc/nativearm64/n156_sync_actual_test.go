//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import "testing"

func TestN15ActualSyncObjects(t *testing.T) {
	if _, e := n12TestELF(t); e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	s := new(RenderSurface)
	if e = s.Attach(2, 2); e != nil {
		t.Fatal(e)
	}
	if e = g.OpenRenderSurface(s, newN12TestBackend); e != nil {
		t.Fatal(e)
	}
	defer g.CloseRenderSurface(s)
	p, e := g.allocate(32)
	if e != nil {
		t.Fatal(e)
	}
	call := func(n string, a ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(n), a, nil)
		if e != nil {
			t.Fatal(n, e)
		}
		return v
	}
	reject := func(n string, a ...uint64) {
		t.Helper()
		if _, e := g.Call(g.stub(n), a, nil); e == nil {
			t.Fatal("invalid sync call accepted", n, a)
		}
	}
	store := func(a, v uint64) {
		t.Helper()
		if e := g.memory.WriteUint(a, 4, v); e != nil {
			t.Fatal(e)
		}
	}
	read := func(a uint64) uint64 {
		t.Helper()
		v, e := g.memory.ReadUint(a, 4)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	call("glClear", 0x4000)
	id := call("glFenceSync", 0x9117, 0)
	other := call("glFenceSync", 0x9117, 0)
	if id == 0 || other == 0 || id == other {
		t.Fatal("sync names", id, other)
	}
	query := func(pname uint64) uint64 {
		t.Helper()
		store(p+4, 0x12345678)
		store(p+12, 0x87654321)
		call("glGetSynciv", id, pname, 1, p, p+8)
		if read(p) != 1 || read(p+4) != 0x12345678 || read(p+12) != 0x87654321 {
			t.Fatal("sync query memory guard")
		}
		return read(p + 8)
	}
	if query(0x9112) != 0x9116 || query(0x9113) != 0x9117 || query(0x9115) != 0 {
		t.Fatal("sync metadata incorrect")
	}
	status := query(0x9114)
	if status != 0x9118 && status != 0x9119 {
		t.Fatal("invalid sync status", status)
	}
	first := call("glClientWaitSync", id, 1, 0)
	if first != uint64(syncAlreadySignaled) && first != uint64(syncTimeoutExpired) && first != uint64(syncConditionSatisfied) {
		t.Fatal("unexpected wait status", first)
	}
	// The browser requires event-loop turns before exposing the signal. This
	// exercises the same bounded 100ms guest wait present in the original APK.
	call("glFinish")
	last := first
	for i := 0; i < 5; i++ {
		last = call("glClientWaitSync", id, 1, maxGuestSyncWaitNS)
		if last == uint64(syncAlreadySignaled) || last == uint64(syncConditionSatisfied) {
			break
		}
		if last != uint64(syncTimeoutExpired) {
			t.Fatal("unexpected wait result", last)
		}
	}
	if last != uint64(syncAlreadySignaled) && last != uint64(syncConditionSatisfied) {
		t.Fatal("actual fence did not signal", last)
	}
	if query(0x9114) != 0x9119 {
		t.Fatal("sync did not report signaled")
	}
	store(p+8, 0x11223344)
	call("glGetSynciv", id, 0x9114, 0, p, 0)
	if read(p) != 0 || read(p+8) != 0x11223344 {
		t.Fatal("zero size wrote result")
	}
	reject("glFenceSync", 0x9117, 1)
	reject("glClientWaitSync", id, 0, maxGuestSyncWaitNS+1)
	reject("glGetSynciv", id, 0x9114, 0xffffffff, p, p+8)
	call("glDeleteSync", id)
	reject("glClientWaitSync", id, 0, 0)
	reject("glGetSynciv", id, 0x9114, 1, p, p+8)
	call("glDeleteSync", other)
	call("glDeleteSync", 0)
	t.Logf("N156 GPU sync: actual fences, initial status %#x, first wait %#x, completed wait %#x, metadata and lifetime guards", status, first, last)
}

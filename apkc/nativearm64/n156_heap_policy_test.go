package nativearm64

import (
	"bytes"
	"strings"
	"testing"
)

func TestN156HeapBudgetPolicy(t *testing.T) {
	for _, v := range []string{"63", "257", "-1", "bogus", "64.5"} {
		t.Setenv("APKC_NATIVE_HEAP_MIB", v)
		if _, e := NewGuest(26); e == nil {
			t.Fatalf("accepted invalid host budget %q", v)
		}
	}
	for _, v := range []string{"", "64", "192", "256"} {
		t.Setenv("APKC_NATIVE_HEAP_MIB", v)
		g, e := NewGuest(26)
		if e != nil {
			t.Fatal(e)
		}
		if g.heapExtraLimit != guestExtraHeapBase || g.heapLimit != probeHeap+probeHeapSize {
			t.Fatal("budget eagerly mapped memory")
		}
		if v == "" || v == "64" {
			if g.heapBudget != maxGuestHeapSize {
				t.Fatal("default budget changed")
			}
		}
	}
}

func TestN156ExtendedHeapABI(t *testing.T) {
	// A minimal increase forces the same boundary that Godot reached while
	// preserving the existing cap and proving the extended allocator is bounded.
	t.Setenv("APKC_NATIVE_HEAP_MIB", "65")
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(name), args, nil)
		if e != nil {
			t.Fatalf("%s: %v", name, e)
		}
		return v
	}
	global, e := g.memory.ReadUint(probePlatformGlobalBase+16, 8)
	if e != nil {
		t.Fatal(e)
	}
	low := call("malloc", maxGuestHeapSize-64)
	if low != probeHeap {
		t.Fatal("low arena", low)
	}
	p := call("malloc", 64)
	if p != probeHeap+maxGuestHeapSize-64 {
		t.Fatal("low tail", p)
	}
	if e := g.memory.WriteUint(p, 8, 0x1122334455667788); e != nil {
		t.Fatal(e)
	}
	// This is the C allocation/copy path, not an invented successful address.
	q := call("realloc", p, 96)
	if q != guestExtraHeapBase || g.heapAllocs[p] != 0 {
		t.Fatal("realloc did not cross arena", q)
	}
	if v, e := g.memory.ReadUint(q, 8); e != nil || v != 0x1122334455667788 {
		t.Fatal("realloc payload", v, e)
	}
	// Fill the small low free block so the next calloc must use the high arena.
	if v := call("malloc", 64); v != p {
		t.Fatal("low block not reclaimed", v)
	}
	call("free", q)
	q = call("calloc", 96, 1)
	if q != guestExtraHeapBase {
		t.Fatal("extra block not reclaimed", q)
	}
	buf := make([]byte, 96)
	if e := g.memory.Read(q, buf); e != nil || !bytes.Equal(buf, make([]byte, 96)) {
		t.Fatal("calloc not zero", e)
	}
	// Execute the exact STRB instruction at the AY barrier, with a real
	// non-null pointer returned by calloc, and verify post-index writeback.
	const code = uint64(0x4000000)
	if e := g.memory.Map(code, []byte{0xe0, 0x16, 0x00, 0x38}); e != nil {
		t.Fatal(e)
	}
	c := NewCPU(g.memory)
	c.PC, c.X[0], c.X[23] = code, 0x4d, q
	if e := c.step(); e != nil {
		t.Fatal(e)
	}
	if v, e := g.memory.ReadUint(q, 1); e != nil || v != 0x4d || c.X[23] != q+1 {
		t.Fatal("STRB at extended heap", v, e)
	}
	if v := call("malloc", (1<<20)-96); v != q+96 {
		t.Fatal("extra tail", v)
	}
	if v := call("calloc", 1, 1); v != 0 {
		t.Fatal("budget exceeded", v)
	}
	if v, e := g.memory.ReadUint(g.errnoAddress, 4); e != nil || v != 12 {
		t.Fatal("ENOMEM", v, e)
	}
	if v := call("realloc", q, 128); v != 0 {
		t.Fatal("failed realloc", v)
	}
	if v, e := g.memory.ReadUint(q, 1); e != nil || v != 0x4d || g.heapAllocs[q] != 96 {
		t.Fatal("lost allocation", v, e)
	}
	if v, e := g.memory.ReadUint(probePlatformGlobalBase+16, 8); e != nil || v != global {
		t.Fatal("platform globals overwritten", v, e)
	}
	var out bytes.Buffer
	g.writeHeapDiagnostics(&out)
	if !strings.Contains(out.String(), "budget=68157440 committed=68157440 live=68157440") || !strings.Contains(out.String(), "failures=2") {
		t.Fatal(out.String())
	}
	t.Log(out.String())
	call("free", q)
	if v := call("calloc", 96, 1); v != q {
		t.Fatal("re-use after OOM", v)
	}
}

func TestN156HeapMappingCollision(t *testing.T) {
	t.Setenv("APKC_NATIVE_HEAP_MIB", "128")
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	if e := g.memory.Map(guestExtraHeapBase, make([]byte, 4096)); e != nil {
		t.Fatal(e)
	}
	if e := g.memory.WriteUint(guestExtraHeapBase, 8, 0xabcdef); e != nil {
		t.Fatal(e)
	}
	if p, e := g.allocate(maxGuestHeapSize + 1); e == nil || p != 0 {
		t.Fatal("overlarge allocation", p, e)
	}
	if p, e := g.allocateExtraHeap(16); e == nil || p != 0 || g.heapExtraNext != guestExtraHeapBase || g.heapExtraLimit != guestExtraHeapBase {
		t.Fatal("overlap accepted", p, e)
	}
	if v, e := g.memory.ReadUint(guestExtraHeapBase, 8); e != nil || v != 0xabcdef {
		t.Fatal("overlap corrupted data", v, e)
	}
}

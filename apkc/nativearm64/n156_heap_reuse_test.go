package nativearm64

import (
	"bytes"
	"math/rand"
	"sort"
	"testing"
)

func TestN156HeapReallocAndTailReuse(t *testing.T) {
	t.Setenv("APKC_NATIVE_HEAP_MIB", "64")
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	call := func(n string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(n), args, nil)
		if e != nil {
			t.Fatal(n, e)
		}
		return v
	}
	a := call("malloc", 48<<20)
	b := call("malloc", 8<<20)
	if a != probeHeap || b != a+(48<<20) {
		t.Fatal(a, b)
	}
	call("free", b)
	if g.heapNext != b {
		t.Fatal("tail not reclaimed", g.heapNext, b)
	}
	// 16MiB requires the released 8MiB tail plus the remaining 8MiB of capacity.
	c := call("malloc", 16<<20)
	if c != b {
		t.Fatal("false OOM at frontier", c)
	}
	call("free", c)
	if e := g.memory.WriteUint(a, 8, 0xabcdef); e != nil {
		t.Fatal(e)
	}
	// Old implementation needed two allocations and failed here.
	if v := call("realloc", a, 64<<20); v != a {
		t.Fatal("in-place growth", v)
	}
	if v, e := g.memory.ReadUint(a, 8); e != nil || v != 0xabcdef {
		t.Fatal(v, e)
	}
	if v := call("realloc", a, 32<<20); v != a || g.heapAllocs[a] != 32<<20 || g.heapNext != a+(32<<20) {
		t.Fatal("shrink", v, g.heapNext)
	}
	b = call("malloc", 16<<20)
	c = call("malloc", 16<<20)
	if b != a+(32<<20) || c != b+(16<<20) {
		t.Fatal(b, c)
	}
	call("free", b)
	if v := call("realloc", a, 48<<20); v != a {
		t.Fatal("adjacent growth", v)
	}
	if v := call("realloc", a, 49<<20); v != 0 || g.heapAllocs[a] != 48<<20 {
		t.Fatal("failed growth lost allocation", v)
	}
	if v, e := g.memory.ReadUint(a, 8); e != nil || v != 0xabcdef {
		t.Fatal(v, e)
	}
	call("free", c)
	call("free", a)
	if g.heapNext != probeHeap || len(g.freeHeap) != 0 || len(g.heapAllocs) != 0 {
		t.Fatal("heap did not return to empty state")
	}
	t.Log("64MiB default: tail reuse, in-place grow/shrink, adjacent growth, failure atomicity, empty frontier")
}

func TestN156HeapExtraArenaReuse(t *testing.T) {
	t.Setenv("APKC_NATIVE_HEAP_MIB", "65")
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	low, e := g.allocate(maxGuestHeapSize)
	if e != nil {
		t.Fatal(e)
	}
	a, e := g.allocate(128)
	if e != nil {
		t.Fatal(e)
	}
	b, e := g.allocate(256)
	if e != nil {
		t.Fatal(e)
	}
	if a != guestExtraHeapBase || b != a+128 {
		t.Fatal(a, b)
	}
	g.release(b)
	if g.heapExtraNext != b || !g.resizeHeapInPlace(a, 128, 1<<20) {
		t.Fatal("extra frontier growth")
	}
	if !g.resizeHeapInPlace(a, 1<<20, 16) || g.heapExtraNext != a+16 {
		t.Fatal("extra shrink")
	}
	g.release(a)
	g.release(low)
	if g.heapExtraNext != guestExtraHeapBase || g.heapNext != probeHeap || len(g.freeHeap) != 0 {
		t.Fatal("arena tail not reclaimed")
	}
}

func TestN156HeapReuseRandomized(t *testing.T) {
	t.Setenv("APKC_NATIVE_HEAP_MIB", "64")
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	rng := rand.New(rand.NewSource(156))
	live := map[uint64][]byte{}
	for step := 0; step < 2000; step++ {
		keys := make([]uint64, 0, len(live))
		for p := range live {
			keys = append(keys, p)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		action := rng.Intn(3)
		if len(keys) == 0 {
			action = 0
		}
		size := uint64(rng.Intn(512) + 1)
		if action == 0 {
			p, e := g.allocate(size)
			if e != nil {
				t.Fatal(step, e)
			}
			b := bytes.Repeat([]byte{byte(step)}, int(size))
			if e := g.memory.Write(p, b); e != nil {
				t.Fatal(e)
			}
			live[p] = b
		} else {
			p := keys[rng.Intn(len(keys))]
			old := live[p]
			if action == 1 {
				g.release(p)
				delete(live, p)
			} else {
				v, e := g.Call(g.stub("realloc"), []uint64{p, size}, nil)
				if e != nil || v == 0 {
					t.Fatal(step, v, e)
				}
				keep := min(len(old), int(size))
				b := make([]byte, keep)
				if e := g.memory.Read(v, b); e != nil || !bytes.Equal(b, old[:keep]) {
					t.Fatal("payload", step, e)
				}
				delete(live, p)
				data := bytes.Repeat([]byte{byte(step)}, int(size))
				if e := g.memory.Write(v, data); e != nil {
					t.Fatal(e)
				}
				live[v] = data
			}
		}
		// Check all ranges, including the free list, exactly cover the frontier.
		ranges := make([]heapBlock, 0, len(g.heapAllocs)+len(g.freeHeap))
		var total uint64
		for p, n := range g.heapAllocs {
			if _, ok := live[p]; !ok {
				t.Fatal("unknown live block", p)
			}
			ranges = append(ranges, heapBlock{p, n})
			total += n
		}
		for i, b := range g.freeHeap {
			if i > 0 && g.freeHeap[i-1].base+g.freeHeap[i-1].size >= b.base {
				t.Fatal("unordered or unmerged free blocks")
			}
			ranges = append(ranges, b)
			total += b.size
		}
		sort.Slice(ranges, func(i, j int) bool { return ranges[i].base < ranges[j].base })
		next := probeHeap
		for _, b := range ranges {
			if b.base != next || b.size == 0 || b.base%16 != 0 || b.size%16 != 0 {
				t.Fatal("invalid coverage", step, b, next)
			}
			next += b.size
		}
		if next != g.heapNext || total != g.heapNext-probeHeap || len(live) != len(g.heapAllocs) {
			t.Fatal("accounting", step)
		}
	}
	for p, b := range live {
		v := make([]byte, len(b))
		if e := g.memory.Read(p, v); e != nil || !bytes.Equal(v, b) {
			t.Fatal("live payload corrupted", p, e)
		}
		g.release(p)
	}
	if len(g.freeHeap) != 0 || g.heapNext != probeHeap {
		t.Fatal("final frontier")
	}
	t.Log("2000 deterministic mixed malloc/realloc/free operations, exact interval accounting and payload validation")
}

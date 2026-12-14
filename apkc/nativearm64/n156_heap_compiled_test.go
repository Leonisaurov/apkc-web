package nativearm64

import (
	"testing"
)

func TestN156CompiledHeapLifecycle(t *testing.T) {
	t.Setenv("APKC_NATIVE_HEAP_MIB", "65")
	for _, bionic := range []bool{false, true} {
		n := "probe"
		if bionic {
			n = "api26-tls-layout"
		}
		t.Run(n, func(t *testing.T) {
			g, img := n10Guest(t, bionic)
			entry, ok := img.ExportedSymbols["n10_heap_lifecycle"]
			if !ok {
				t.Fatal("rebuild N10 fixture for current heap ABI test")
			}
			start := g.heapNext
			count := len(g.heapAllocs)
			v, e := g.Call(entry, []uint64{probeHeap + maxGuestHeapSize - start}, nil)
			if e != nil || v != 42 {
				t.Fatalf("compiled guest returned %d: %v", v, e)
			}
			if g.heapNext != start || g.heapExtraNext != guestExtraHeapBase || len(g.heapAllocs) != count || g.heapFailures != 1 {
				t.Fatal("heap accounting", g.heapNext, start, g.heapExtraNext, len(g.heapAllocs), count, g.heapFailures)
			}
			t.Logf("compiled AArch64: %d guest instructions, both arenas reclaimed, expected ENOMEM", g.cpu.Steps)
		})
	}
}

package nativearm64

import "testing"

func TestN156CompiledMutexLifecycle(t *testing.T) {
	for _, bionic := range []bool{false, true} {
		name := "probe"
		if bionic {
			name = "api26-tls-layout"
		}
		t.Run(name, func(t *testing.T) {
			g, img := n10Guest(t, bionic)
			entry, ok := img.ExportedSymbols["n10_mutex_lifecycle"]
			if !ok {
				t.Fatal("rebuild the current N10 fixture")
			}
			v, e := g.Call(entry, nil, nil)
			if e != nil || v != 42 {
				t.Fatalf("guest result=%d error=%v", v, e)
			}
			if len(g.pthreadMutexes) != 0 || g.threads.mutexPeak != 1 || g.threads.mutexInits != 16384 || g.threads.mutexAcquisitions != 16384 {
				t.Fatalf("active=%d peak=%d inits=%d acquisitions=%d", len(g.pthreadMutexes), g.threads.mutexPeak, g.threads.mutexInits, g.threads.mutexAcquisitions)
			}
			t.Logf("8192 live objects reused, 16384 init and acquisition calls, peak active=1, final active=0, guest instructions=%d", g.cpu.Steps)
		})
	}
}

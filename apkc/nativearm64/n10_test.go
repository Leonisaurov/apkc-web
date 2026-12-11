package nativearm64

import (
	"os"
	"strings"
	"testing"
)

func n10Guest(t *testing.T, bionic bool) (*Guest, *Image) {
	t.Helper()
	path := os.Getenv("APKC_N10_FIXTURE")
	if path == "" {
		t.Skip("set APKC_N10_FIXTURE to compiled ARM64 ELF")
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	if bionic {
		if e = g.initializeBionicGuestState(); e != nil {
			t.Fatal(e)
		}
	}
	img, _, e := g.LoadLibrary("libn10.so", raw)
	if e != nil {
		t.Fatal(e)
	}
	return g, img
}
func TestN10CompiledThreads(t *testing.T) {
	for _, bionic := range []bool{false, true} {
		name := "probe"
		if bionic {
			name = "api26-tls-layout"
		}
		t.Run(name, func(t *testing.T) {
			g, img := n10Guest(t, bionic)
			v, e := g.Call(img.ExportedSymbols["n10_probe"], nil, nil)
			if e != nil || v != 42 {
				t.Fatalf("probe=%d error=%v main=%d workers=%d", v, e, g.cpu.Steps, len(g.threads.workers))
			}
			if len(g.threads.workers) != 0 {
				t.Fatalf("leaked %d thread records", len(g.threads.workers))
			}
			t.Logf("compiled ARM64 returned 42, created %d workers, no leaked records; main instructions=%d", g.threads.next, g.cpu.Steps)
		})
	}
}
func TestN10ThreadLimits(t *testing.T) {
	g, img := n10Guest(t, false)
	out, e := g.allocate(16)
	if e != nil {
		t.Fatal(e)
	}
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(name), args, nil)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	start := img.ExportedSymbols["n10_child"]
	if v := call("pthread_create", out, 0, start, 0); v != 0 {
		t.Fatal(v)
	}
	id, e := g.memory.ReadUint(out, 8)
	if e != nil {
		t.Fatal(e)
	}
	if g.threadByID(id).cpu.Steps != 0 {
		t.Fatal("creation executed worker synchronously")
	}
	if v := call("pthread_join", id, out+8); v != 0 {
		t.Fatal(v)
	}
	v, e := g.memory.ReadUint(out+8, 8)
	if e != nil || v != 42 {
		t.Fatal(v, e)
	}
	if g.memory.Covers(id, 1) {
		t.Fatal("joined worker TLS still mapped")
	}
	if v = call("pthread_join", id, 0); v != 3 {
		t.Fatal(v)
	}
	for i := 0; i < guestMaxWorkers; i++ {
		if v = call("pthread_create", out, 0, start, 0); v != 0 {
			t.Fatal(i, v)
		}
	}
	if v = call("pthread_create", out, 0, start, 0); v != 11 {
		t.Fatalf("quota=%d", v)
	}
}
func TestN10DeadlockAndBudget(t *testing.T) {
	for _, mode := range []string{"deadlock", "budget"} {
		t.Run(mode, func(t *testing.T) {
			g, img := n10Guest(t, false)
			g.cpu.MaxSteps = 300
			out, e := g.allocate(16)
			if e != nil {
				t.Fatal(e)
			}
			entry := img.ExportedSymbols["n10_infinite"]
			want := "budget exhausted"
			if mode == "deadlock" {
				entry = img.ExportedSymbols["n10_futex_waiter"]
				want = "deadlock"
			}
			v, e := g.Call(g.stub("pthread_create"), []uint64{out, 0, entry, out + 8}, nil)
			if v != 0 || e != nil {
				t.Fatal(v, e)
			}
			id, e := g.memory.ReadUint(out, 8)
			if e != nil {
				t.Fatal(e)
			}
			_, e = g.Call(g.stub("pthread_join"), []uint64{id, 0}, nil)
			if e == nil || !strings.Contains(e.Error(), want) {
				t.Fatalf("want %s: %v", want, e)
			}
			if _, e = g.Call(g.stub("pthread_self"), nil, nil); e == nil {
				t.Fatal("failed scheduler silently resumed")
			}
			t.Log(e)
		})
	}
}

// Use actual Bionic cond_signal code to wake a thread blocked in the guest.
// The supplied libc must be the API26-compatible fixture used in N5/N6.
func TestN10RealBionicWake(t *testing.T) {
	path := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if path == "" {
		t.Skip("set actual Bionic libc fixture")
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	g, img := n10Guest(t, true)
	libc, e := LoadAtVersioned(raw, 0x18000000, func(req ImportRequirement) (uint64, bool) { return 0x30000000, req.Library == "libdl.so" })
	if e != nil {
		t.Fatal(e)
	}
	if e = g.memory.MapImage(libc); e != nil {
		t.Fatal(e)
	}
	out, e := g.allocate(64)
	if e != nil {
		t.Fatal(e)
	}
	call := func(entry uint64, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(entry, args, nil)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	if v := call(g.stub("pthread_create"), out, 0, img.ExportedSymbols["n10_futex_waiter"], out+16); v != 0 {
		t.Fatal(v)
	}
	id, e := g.memory.ReadUint(out, 8)
	if e != nil {
		t.Fatal(e)
	}
	call(g.stub("sched_yield"))
	if th := g.threadByID(id); th == nil || th.state != guestThreadBlocked || th.wait.kind != "futex" {
		t.Fatalf("worker did not block: %+v", th)
	}
	if v := call(libc.ExportedSymbols["pthread_cond_signal"], out+16); v != 0 {
		t.Fatal(v)
	}
	if v := call(g.stub("pthread_join"), id, out+8); v != 0 {
		t.Fatal(v)
	}
	if v, e := g.memory.ReadUint(out+8, 8); e != nil || v != 0 {
		t.Fatal(v, e)
	}
	if g.threads.wakes == 0 {
		t.Fatal("actual libc did not wake the futex")
	}
	t.Logf("actual Bionic cond_signal -> SVC futex -> guest wake: %+v", g.threads)
}

// Reproduce the original Godot constructor: real Bionic attribute bytes
// (type 1), then acquire twice and ensure another guest thread cannot enter
// until both acquisitions are released.
func TestN10RecursiveMutex(t *testing.T) {
	g, img := n10Guest(t, true)
	p, e := g.allocate(64)
	if e != nil {
		t.Fatal(e)
	}
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(name), args, nil)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	if e = g.memory.WriteUint(p+16, 8, 1); e != nil {
		t.Fatal(e)
	}
	if call("pthread_mutex_init", p, p+16) != 0 || call("pthread_mutex_lock", p) != 0 || call("pthread_mutex_trylock", p) != 0 {
		t.Fatal("recursive acquisition")
	}
	if m := g.pthreadMutexes[p]; m.depth != 2 || m.kind != 1 {
		t.Fatal(m)
	}
	if call("pthread_create", p+24, 0, img.ExportedSymbols["n10_mutex_worker"], p) != 0 {
		t.Fatal("create")
	}
	id, e := g.memory.ReadUint(p+24, 8)
	if e != nil {
		t.Fatal(e)
	}
	call("sched_yield")
	if g.threadByID(id).state != guestThreadBlocked {
		t.Fatal("worker must block")
	}
	if call("pthread_mutex_unlock", p) != 0 {
		t.Fatal("unlock 1")
	}
	call("sched_yield")
	if g.threadByID(id).state != guestThreadBlocked {
		t.Fatal("partial unlock released owner")
	}
	if call("pthread_mutex_unlock", p) != 0 || call("pthread_join", id, p+32) != 0 {
		t.Fatal("unlock 2/join")
	}
	if v, e := g.memory.ReadUint(p+32, 8); v != 42 || e != nil {
		t.Fatal(v, e)
	}
	if call("pthread_mutex_destroy", p) != 0 {
		t.Fatal("destroy")
	}
	if e = g.memory.WriteUint(p+16, 8, 2); e != nil {
		t.Fatal(e)
	}
	if call("pthread_mutex_init", p, p+16) != 0 || call("pthread_mutex_lock", p) != 0 || call("pthread_mutex_lock", p) != 35 || call("pthread_mutex_unlock", p) != 0 {
		t.Fatal("error-check mutex")
	}
}

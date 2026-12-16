package nativearm64

import (
	"strings"
	"testing"
)

func TestN156MutexLifecycle(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	const count = 8192
	base, err := g.allocate(count*40 + 64)
	if err != nil {
		t.Fatal(err)
	}
	attr := base + count*40
	call := func(c *CPU, name string, a, b uint64) uint64 {
		t.Helper()
		c.X[0], c.X[1] = a, b
		ok, e := g.threadImport(c, name)
		if !ok || e != nil {
			t.Fatalf("%s: %v %v", name, ok, e)
		}
		return c.X[0]
	}
	must := func(c *CPU, name string, a, b uint64, want uint64) {
		t.Helper()
		if got := call(c, name, a, b); got != want {
			t.Fatalf("%s %#x: %d want %d", name, a, got, want)
		}
	}
	main := g.cpu
	t.Run("8192-idle-and-reused", func(t *testing.T) {
		for i := uint64(0); i < count; i++ {
			if err := g.memory.WriteUint(attr, 4, i%3); err != nil {
				t.Fatal(err)
			}
			must(main, "pthread_mutex_init", base+i*40, attr, 0)
		}
		if len(g.pthreadMutexes) != 0 {
			t.Fatal("idle mutexes charged")
		}
		for i := uint64(0); i < count; i++ {
			p := base + i*40
			must(main, "pthread_mutex_lock", p, 0, 0)
			if m := g.pthreadMutexes[p]; m.kind != uint32(i%3) || m.depth != 1 {
				t.Fatal(m)
			}
			if i%3 == 1 {
				must(main, "pthread_mutex_trylock", p, 0, 0)
				must(main, "pthread_mutex_unlock", p, 0, 0)
			}
			must(main, "pthread_mutex_unlock", p, 0, 0)
			if len(g.pthreadMutexes) != 0 {
				t.Fatal("released mutex leaked")
			}
		}
		for i := uint64(0); i < count; i++ {
			p := base + i*40
			must(main, "pthread_mutex_destroy", p, 0, 0)
			must(main, "pthread_mutex_lock", p, 0, 22)
			must(main, "pthread_mutex_init", p, 0, 0)
		}
	})
	t.Run("active-limit-reclaims", func(t *testing.T) {
		for i := uint64(0); i < guestMaxActiveMutexes; i++ {
			must(main, "pthread_mutex_lock", base+i*40, 0, 0)
		}
		if len(g.pthreadMutexes) != guestMaxActiveMutexes {
			t.Fatal("active count")
		}
		main.X[0] = base + guestMaxActiveMutexes*40
		ok, e := g.threadImport(main, "pthread_mutex_lock")
		if !ok || e == nil || !strings.Contains(e.Error(), "active mutex limit") {
			t.Fatalf("limit: %v %v", ok, e)
		}
		must(main, "pthread_mutex_unlock", base, 0, 0)
		must(main, "pthread_mutex_lock", base+guestMaxActiveMutexes*40, 0, 0)
		for i := uint64(1); i <= guestMaxActiveMutexes; i++ {
			must(main, "pthread_mutex_unlock", base+i*40, 0, 0)
		}
		if len(g.pthreadMutexes) != 0 {
			t.Fatal("leaked after capacity")
		}
	})
	t.Run("static-type-and-cond-relock", func(t *testing.T) {
		p, cond := base, attr+16
		if err := g.memory.WriteUint(p, 2, 0x4000); err != nil {
			t.Fatal(err)
		}
		worker := NewCPU(g.memory)
		w := &guestThread{id: guestThreadRegion, cpu: worker, state: guestThreadReady}
		g.threads.workers = append(g.threads.workers, w)
		must(main, "pthread_cond_init", cond, 0, 0)
		must(worker, "pthread_mutex_lock", p, 0, 0)
		must(worker, "pthread_mutex_trylock", p, 0, 0)
		must(worker, "pthread_mutex_unlock", p, 0, 0)
		worker.X[0], worker.X[1] = cond, p
		ok, e := g.threadImport(worker, "pthread_cond_wait")
		if !ok || e != nil || w.wait.kind != "cond" || len(g.pthreadMutexes) != 0 {
			t.Fatalf("wait: %v %v %+v", ok, e, w.wait)
		}
		must(main, "pthread_mutex_destroy", p, 0, 16)
		must(main, "pthread_mutex_init", p, 0, 16)
		must(main, "pthread_mutex_lock", p, 0, 0)
		must(main, "pthread_cond_signal", cond, 0, 0)
		if e := g.refreshThreads(); e != nil {
			t.Fatal(e)
		}
		if w.wait.kind != "cond-relock" {
			t.Fatal(w.wait)
		}
		must(main, "pthread_mutex_unlock", p, 0, 0)
		if e := g.refreshThreads(); e != nil {
			t.Fatal(e)
		}
		if m := g.pthreadMutexes[p]; m.owner != w.id || m.depth != 1 || m.kind != 1 || worker.X[0] != 0 || w.wait.kind != "" {
			t.Fatalf("relock: %+v %+v", m, w.wait)
		}
		must(worker, "pthread_mutex_trylock", p, 0, 0)
		must(worker, "pthread_mutex_unlock", p, 0, 0)
		must(worker, "pthread_mutex_unlock", p, 0, 0)
		must(main, "pthread_mutex_destroy", p, 0, 0)
		if len(g.pthreadMutexes) != 0 {
			t.Fatal("leaked relock")
		}
	})
}

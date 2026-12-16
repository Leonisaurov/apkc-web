package nativearm64

import (
	"strings"
	"testing"
)

func TestN11ThreadPrctl(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.initializeBionicGuestState(); err != nil {
		t.Fatal(err)
	}
	// SVC #0; RET. Real AArch64 syscall through the registered handler.
	const code = 0x78000000
	if err = g.memory.Map(code, []byte{1, 0, 0, 0xd4, 0xc0, 3, 0x5f, 0xd6}); err != nil {
		t.Fatal(err)
	}
	p, err := g.allocate(128)
	if err != nil {
		t.Fatal(err)
	}
	syscall := func(c *CPU, option, address uint64) (uint64, error) {
		c.PC = code
		c.X[8] = 167
		c.X[0] = option
		c.X[1] = address
		e := c.step()
		return c.X[0], e
	}
	call := func(c *CPU, option, address uint64, want uint64) {
		t.Helper()
		v, e := syscall(c, option, address)
		if v != want || e != nil {
			t.Fatalf("prctl(%d) got %#x %v want %#x", option, v, e, want)
		}
	}
	set := func(c *CPU, name string) {
		t.Helper()
		if err := g.memory.Write(p+32, append([]byte(name), 0)); err != nil {
			t.Fatal(err)
		}
		call(c, 15, p+32, 0)
	}
	get := func(c *CPU, want string) {
		t.Helper()
		call(c, 16, p+64, 0)
		var v, w [16]byte
		copy(w[:], want)
		if err := g.memory.Read(p+64, v[:]); err != nil || v != w {
			t.Fatalf("name got %q want %q err=%v", v, w, err)
		}
	}
	create := func(out uint64) *CPU {
		t.Helper()
		g.cpu.X[0], g.cpu.X[1], g.cpu.X[2], g.cpu.X[3] = out, 0, code, 0
		if err := g.threadCreate(g.cpu); err != nil || g.cpu.X[0] != 0 {
			t.Fatal(err, g.cpu.X[0])
		}
		id, err := g.memory.ReadUint(out, 8)
		if err != nil {
			t.Fatal(err)
		}
		return g.threadByID(id).cpu
	}
	get(g.cpu, "apkc")
	set(g.cpu, "main-renamed")
	a := create(p)
	b := create(p + 8)
	get(a, "main-renamed")
	get(b, "main-renamed")
	set(a, "abcdefghijklmnopq")
	get(a, "abcdefghijklmno")
	get(b, "main-renamed")
	get(g.cpu, "main-renamed")
	call(a, 15, 0, ^uint64(13))
	get(a, "abcdefghijklmno")
	call(a, 16, 0, ^uint64(13))
	set(a, "")
	get(a, "")
	get(b, "main-renamed")
	// A short NUL-terminated name at a mapping boundary must not read beyond it.
	if err = g.memory.Map(0x78001000, []byte{'x', 0}); err != nil {
		t.Fatal(err)
	}
	call(a, 15, 0x78001000, 0)
	get(a, "x")
	// Existing PR_SET_VMA support must remain reachable on the main CPU.
	// A worker uses the same advisory metadata path without host syscalls.
	for _, c := range []*CPU{g.cpu, a} {
		c.X[4] = 0x78001000
		call(c, 0x53564d41, 0, 0)
		c.X[4] = 0
		call(c, 0x53564d41, 0, ^uint64(13))
	}
	call(g.cpu, 99, p, ^uint64(21))
	if _, err = syscall(a, 99, p); err == nil || !strings.Contains(err.Error(), "option 99") {
		t.Fatalf("unsupported option: %v", err)
	}
}

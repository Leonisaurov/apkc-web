package nativearm64

import "testing"

func TestN11GuestWorkingDirectory(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.initializeBionicGuestState(); err != nil {
		t.Fatal(err)
	}
	g.SetWorkingDirectoryFilesystem(testProcessAccessFS{
		"/": {IsDir: true}, "/data": {IsDir: true}, "/data/files": {IsDir: true},
		"/data/file": {IsDir: false},
	})
	p, err := g.allocate(128)
	if err != nil {
		t.Fatal(err)
	}
	const code = 0x78000000
	if err = g.memory.Map(code, []byte{1, 0, 0, 0xd4, 0xc0, 3, 0x5f, 0xd6}); err != nil {
		t.Fatal(err)
	}
	path := func(s string) {
		t.Helper()
		if err := g.memory.Write(p, append([]byte(s), 0)); err != nil {
			t.Fatal(err)
		}
	}
	libc := func(s string, want uint64, errno uint64) {
		t.Helper()
		path(s)
		v, e := g.Call(g.stub("chdir"), []uint64{p}, nil)
		if e != nil || v != want {
			t.Fatalf("chdir(%q)=%#x,%v want %#x", s, v, e, want)
		}
		if errno != 0 {
			v, e = g.memory.ReadUint(g.threadErrno(g.cpu), 4)
			if e != nil || v != errno {
				t.Fatalf("errno=%d,%v want %d", v, e, errno)
			}
		}
	}
	raw := func(c *CPU, n, a, b, want uint64) {
		t.Helper()
		c.PC = code
		c.X[8] = n
		c.X[0] = a
		c.X[1] = b
		if e := c.step(); e != nil || c.X[0] != want {
			t.Fatalf("syscall %d=%#x,%v want %#x", n, c.X[0], e, want)
		}
	}
	get := func(c *CPU, want string) {
		t.Helper()
		raw(c, linuxSysGetcwd, p+64, 64, uint64(len(want)+1))
		v, e := readCStringLimit(g.memory, p+64, 64)
		if e != nil || v != want {
			t.Fatalf("cwd=%q,%v want %q", v, e, want)
		}
	}
	get(g.cpu, "/")
	libc("/data", 0, 0)
	libc("files", 0, 0)
	get(g.cpu, "/data/files")
	libc("../file", 0xffffffff, 20)
	libc("/no-such-path", 0xffffffff, 2)
	get(g.cpu, "/data/files")
	raw(g.cpu, linuxSysGetcwd, p+64, 1, ^uint64(34))
	raw(g.cpu, linuxSysChdir, 0, 0, ^uint64(13))
	get(g.cpu, "/data/files")
	g.cpu.X[0], g.cpu.X[1], g.cpu.X[2], g.cpu.X[3] = p+32, 0, code, 0
	if err = g.threadCreate(g.cpu); err != nil || g.cpu.X[0] != 0 {
		t.Fatal(err, g.cpu.X[0])
	}
	id, err := g.memory.ReadUint(p+32, 8)
	if err != nil {
		t.Fatal(err)
	}
	worker := g.threadByID(id).cpu
	get(worker, "/data/files")
	path("..")
	raw(worker, linuxSysChdir, p, 0, 0)
	get(g.cpu, "/data")
	g.SetWorkingDirectoryFilesystem(nil)
	libc("/", 0xffffffff, 2)
	get(g.cpu, "/data")
}

package nativearm64

import "testing"

// Exercise the real AArch64 SVC dispatcher installed by threadCreate, not just
// the process helper: N13.9 failed here despite having processFaccessAt.
func TestN13WorkerFaccessatVirtualNamespace(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.initializeBionicGuestState(); err != nil {
		t.Fatal(err)
	}
	g.SetWorkingDirectoryFilesystem(testProcessAccessFS{
		"/":             {IsDir: true},
		"/data":         {IsDir: true},
		"/data/owned":   {Mode: 0x8000 | 0o600, UID: 10000, GID: 10000},
		"/data/group":   {Mode: 0x8000 | 0o640, UID: 20000, GID: 10000},
		"/data/private": {Mode: 0x8000 | 0o600, UID: 20000, GID: 20000},
	})
	g.guestProcessState.WorkingDirectory = "/data"
	p, err := g.allocate(256)
	if err != nil {
		t.Fatal(err)
	}
	const code = 0x78000000
	if err = g.memory.Map(code, []byte{1, 0, 0, 0xd4, 0xc0, 3, 0x5f, 0xd6}); err != nil {
		t.Fatal(err)
	}
	g.cpu.X[0], g.cpu.X[1], g.cpu.X[2], g.cpu.X[3] = p+128, 0, code, 0
	if err = g.threadCreate(g.cpu); err != nil || g.cpu.X[0] != 0 {
		t.Fatal(err, g.cpu.X[0])
	}
	id, err := g.memory.ReadUint(p+128, 8)
	if err != nil {
		t.Fatal(err)
	}
	worker := g.threadByID(id).cpu
	for _, tc := range []struct {
		name, path           string
		number, fd, mode, fl uint64
		badPointer          bool
		want                int64
	}{
		{"relative F_OK observed ABI", "owned", linuxSysFaccessat, linuxATFDCWDTruncated, 0, 0, false, 0},
		{"owner read write", "owned", linuxSysFaccessat, linuxATFDCWDTruncated, 6, 0, false, 0},
		{"group read", "group", linuxSysFaccessat, linuxATFDCWDTruncated, 4, 0, false, 0},
		{"group write denied", "group", linuxSysFaccessat, linuxATFDCWDTruncated, 2, 0, false, -13},
		{"private exists", "private", linuxSysFaccessat, linuxATFDCWDTruncated, 0, 0, false, 0},
		{"private read denied", "private", linuxSysFaccessat, linuxATFDCWDTruncated, 4, 0, false, -13},
		{"missing", "absent", linuxSysFaccessat, linuxATFDCWDTruncated, 0, 0, false, -2},
		{"bad pointer", "", linuxSysFaccessat, linuxATFDCWDTruncated, 0, 0, true, -14},
		{"invalid mode", "owned", linuxSysFaccessat, linuxATFDCWDTruncated, 8, 0, false, -22},
		{"invalid relative fd", "owned", linuxSysFaccessat, 999, 0, 0, false, -9},
		{"absolute ignores fd", "/data/owned", linuxSysFaccessat, 999, 0, 0, false, 0},
		{"legacy ignores fourth register", "owned", linuxSysFaccessat, linuxATFDCWDTruncated, 0, 1, false, 0},
		{"faccessat2 valid", "owned", linuxSysFaccessat2, linuxATFDCWDTruncated, 4, 0x200, false, 0},
		{"faccessat2 invalid flags", "owned", linuxSysFaccessat2, linuxATFDCWDTruncated, 4, 1, false, -22},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if e := g.memory.Write(p, append([]byte(tc.path), 0)); e != nil {
				t.Fatal(e)
			}
			addr := p
			if tc.badPointer {
				addr = 0
			}
			worker.PC = code
			worker.X[8], worker.X[0], worker.X[1], worker.X[2], worker.X[3] = tc.number, tc.fd, addr, tc.mode, tc.fl
			if e := worker.step(); e != nil || int64(worker.X[0]) != tc.want {
				t.Fatalf("syscall %d returned %d, error %v; want %d", tc.number, int64(worker.X[0]), e, tc.want)
			}
			if g.guestProcessState.WorkingDirectory != "/data" {
				t.Fatal("access changed shared working directory")
			}
		})
	}
}

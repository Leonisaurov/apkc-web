package nativearm64

import (
	"debug/elf"
	"os"
	"testing"
)

func TestN13RealBionicStrerror(t *testing.T) {
	p := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if p == "" {
		t.Skip("set original Android API26 libc")
	}
	data, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	libc, e := LoadAtVersioned(data, 0x10000000, func(req ImportRequirement) (uint64, bool) { return 0x30000000, req.Library == "libdl.so" })
	if e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	if e = g.initializeBionicGuestState(); e != nil {
		t.Fatal(e)
	}
	if e = g.memory.MapImage(libc); e != nil {
		t.Fatal(e)
	}
	g.systemProfile = &AndroidGuestSystemProfile{version: 2, libraries: map[string][]byte{"libc.so": data}}
	g.loaded["libc.so"] = libc
	client := &pendingGuestLibrary{name: "libclient.so", needed: []string{"libc.so"}}
	req := ImportRequirement{Name: "strerror", Version: "LIBC", Library: "libc.so", Type: elf.STT_FUNC}
	entry, ok, e := g.resolveLibraryImport(client, req, nil)
	if e != nil || !ok || entry == 0 || entry != libc.ExportedSymbols["strerror"] {
		t.Fatalf("actual strerror binding %#x %v %v", entry, ok, e)
	}
	for _, tc := range []struct {
		n    uint64
		want string
	}{{0, "Success"}, {1, "Operation not permitted"}, {2, "No such file or directory"}, {13, "Permission denied"}, {22, "Invalid argument"}} {
		ptr, e := g.Call(entry, []uint64{tc.n}, nil)
		if e != nil {
			t.Fatalf("errno %d: %v", tc.n, e)
		}
		got, e := readCString(g.memory, ptr)
		if e != nil || got != tc.want {
			t.Fatalf("errno %d = %q want %q (%v)", tc.n, got, tc.want, e)
		}
		t.Logf("actual Bionic strerror(%d) = %q (%d instructions)", tc.n, got, g.InstructionCount())
	}
	req.Version = "LIBC_NONEXISTENT"
	if entry, ok, e := g.resolveLibraryImport(client, req, nil); e != nil || ok || entry != 0 {
		t.Fatalf("wrong version resolved: %#x %v %v", entry, ok, e)
	}
}

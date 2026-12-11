package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"strings"
	"testing"
)

func TestN4APS2LegacyPadding(t *testing.T) {
	valid := append([]byte("APS2"), 1, 0, 1, 3, 8, 1)
	expected, err := decodeAndroidAPS2(valid)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 1, 3267, 4095, 16383} {
		input := append(append([]byte(nil), valid...), make([]byte, n)...)
		got, err := decodeAndroidAPS2(input)
		if err != nil || !bytes.Equal(got, expected) {
			t.Fatalf("padding %d: %x %v", n, got, err)
		}
	}
	for _, n := range []int{1, 3267, 16383} {
		input := append(append([]byte(nil), valid...), make([]byte, n)...)
		input[len(input)-1] = 1
		if _, err := decodeAndroidAPS2(input); err == nil {
			t.Fatalf("accepted nonzero padding %d", n)
		}
	}
	if _, err := decodeAndroidAPS2(append(valid, make([]byte, 16384)...)); err == nil {
		t.Fatal("accepted oversized padding")
	}
}

func TestN4ELFPageProtection(t *testing.T) {
	f := &elf.File{Progs: []*elf.Prog{
		{ProgHeader: elf.ProgHeader{Type: elf.PT_LOAD, Vaddr: 0, Memsz: pageSize, Flags: elf.PF_R | elf.PF_X}},
		{ProgHeader: elf.ProgHeader{Type: elf.PT_LOAD, Vaddr: 2 * pageSize, Memsz: 2 * pageSize, Flags: elf.PF_R | elf.PF_W}},
		{ProgHeader: elf.ProgHeader{Type: elf.PT_GNU_RELRO, Vaddr: 2 * pageSize, Memsz: pageSize}},
	}}
	perms, e := imagePageProtections(f, 0, 4*pageSize)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(perms, []byte{guestRead | guestExecute, 0, guestRead, guestRead | guestWrite}) {
		t.Fatalf("ELF pages %v", perms)
	}
	image := &Image{Base: 0x10000000, MaxVAddr: 4 * pageSize, Memory: make([]byte, 4*pageSize), pageProtections: perms}
	binary.LittleEndian.PutUint32(image.Memory, 0xd65f03c0) // RET
	m := NewMemory()
	if e = m.MapImage(image); e != nil {
		t.Fatal(e)
	}
	if _, e = NewCPU(m).Call(image.Base, 0x20000000, 0, nil, nil); e != nil {
		t.Fatal(e)
	}
	for _, off := range []uint64{0, pageSize, 2 * pageSize} {
		if e = m.WriteUint(image.Base+off, 8, 42); e == nil {
			t.Fatalf("write accepted at %#x", off)
		}
	}
	if _, e = m.ReadUint(image.Base+pageSize, 8); e == nil {
		t.Fatal("ELF hole readable")
	}
	if e = m.WriteUint(image.Base+3*pageSize, 8, 42); e != nil {
		t.Fatal(e)
	}
	if _, e = NewCPU(m).Call(image.Base+3*pageSize, 0x20000000, 0, nil, nil); e == nil || !strings.Contains(e.Error(), "protection denies") {
		t.Fatalf("NX result %v", e)
	}
	if e = m.Write(image.Base+3*pageSize-1, []byte{1, 2}); e == nil {
		t.Fatal("cross-page write into RELRO succeeded")
	}
	f.Progs[2].Vaddr = pageSize
	if _, e = imagePageProtections(f, 0, 4*pageSize); e == nil {
		t.Fatal("RELRO over unmapped hole accepted")
	}
}
func TestN4ProtectCloneAndUnmap(t *testing.T) {
	const base = 0x74000000
	m := NewMemory()
	if e := m.Reserve(base, 3*pageSize); e != nil {
		t.Fatal(e)
	}
	if e := m.Protect(base, pageSize, guestRead); e != nil {
		t.Fatal(e)
	}
	if e := m.Protect(base+2*pageSize, pageSize, 0); e != nil {
		t.Fatal(e)
	}
	clone, e := m.Clone()
	if e != nil {
		t.Fatal(e)
	}
	if e = clone.Protect(base, pageSize, guestRead|guestWrite); e != nil {
		t.Fatal(e)
	}
	if e = clone.WriteUint(base, 8, 42); e != nil {
		t.Fatal(e)
	}
	if e = m.WriteUint(base, 8, 42); e == nil {
		t.Fatal("clone changed parent protection")
	}
	if e = m.Protect(base, 4*pageSize, guestAll); e == nil {
		t.Fatal("unmapped range accepted")
	}
	if e = m.Unmap(base+pageSize, pageSize); e != nil {
		t.Fatal(e)
	}
	if e = m.WriteUint(base, 8, 1); e == nil {
		t.Fatal("left protection lost")
	}
	if _, e = m.ReadUint(base+2*pageSize, 8); e == nil {
		t.Fatal("right protection lost")
	}
	if e = m.Reserve(base+pageSize, pageSize); e != nil {
		t.Fatal(e)
	}
	if e = m.WriteUint(base+pageSize, 8, 7); e != nil {
		t.Fatal(e)
	}
	if e = m.Protect(0xab00000074000000, pageSize, guestAll); e == nil {
		t.Fatal("tagged protect range accepted")
	}
}
func TestN4MmapPermissions(t *testing.T) {
	m := NewMemory()
	cpu := NewCPU(m)
	r := &ProcessResult{}
	cpu.X[8], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysMmap, 2*pageSize, 0, linuxMAPPrivate|linuxMAPAnonymous
	if _, e := handleProcessSyscall(cpu, r); e != nil {
		t.Fatal(e)
	}
	base := cpu.X[0]
	if _, e := m.ReadUint(base, 8); e == nil {
		t.Fatal("PROT_NONE read accepted")
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysMprotect, base, pageSize, 3
	if _, e := handleProcessSyscall(cpu, r); e != nil || cpu.X[0] != 0 {
		t.Fatalf("mprotect %x %v", cpu.X[0], e)
	}
	if e := m.WriteUint(base, 8, 9); e != nil {
		t.Fatal(e)
	}
	if _, e := m.ReadUint(base+pageSize, 8); e == nil {
		t.Fatal("adjacent PROT_NONE changed")
	}
}
func TestN4SystemBreadthFirst(t *testing.T) {
	provider := func(name string, address uint64, version string) *Image {
		return &Image{SONAME: name, DynamicSymbols: map[SymbolVersion]DynamicSymbol{{Name: "shared", Version: version}: {Address: address, Binding: elf.STB_GLOBAL, Type: elf.STT_OBJECT}}}
	}
	profile := &AndroidGuestSystemProfile{version: 2, libraries: map[string][]byte{"libOpenSLES.so": {1}, "liba.so": {1}, "libb.so": {1}, "libcdep.so": {1}}}
	g := &Guest{systemProfile: profile, loaded: map[string]*Image{"libb.so": provider("libb.so", 0x2222, ""), "libcdep.so": provider("libcdep.so", 0x3333, "V1")}, libraryNeeded: map[string][]string{"liba.so": {"libcdep.so"}}}
	current := &pendingGuestLibrary{name: "libOpenSLES.so", needed: []string{"liba.so", "libb.so"}}
	pending := map[string]*pendingGuestLibrary{"liba.so": {name: "liba.so", image: &Image{SONAME: "liba.so"}, needed: []string{"libcdep.so"}}}
	req := ImportRequirement{Name: "shared", Type: elf.STT_OBJECT}
	if a, ok, e := g.resolveLibraryImport(current, req, pending); a != 0x2222 || !ok || e != nil {
		t.Fatalf("BFS %x %v %v", a, ok, e)
	}
	req.Library, req.Version = "libcdep.so", "V1"
	if a, ok, e := g.resolveLibraryImport(current, req, pending); a != 0x3333 || !ok || e != nil {
		t.Fatalf("exact version %x %v %v", a, ok, e)
	}
	req.Version = "missing"
	req.Binding = elf.STB_WEAK
	if a, ok, e := g.resolveLibraryImport(current, req, pending); a != 0 || !ok || e != nil {
		t.Fatalf("undefined weak %x %v %v", a, ok, e)
	}
	req.Binding = elf.STB_GLOBAL
	if a, ok, e := g.resolveLibraryImport(current, req, pending); a != 0 || ok || e != nil {
		t.Fatalf("undefined strong %x %v %v", a, ok, e)
	}
}

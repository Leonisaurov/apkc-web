package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

func TestLoadRealAndroidXARM64Image(t *testing.T) {
	path := os.Getenv("APKC_NATIVE_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_NATIVE_ELF_FIXTURE to the Android ARM64 .so extracted from navigation-fixture.apk")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	wantedImports := map[string]uint64{
		"__cxa_finalize":        0x20000000,
		"__cxa_atexit":          0x20000004,
		"__stack_chk_fail":      0x20000008,
		"__system_property_get": 0x2000000c,
		"atoi":                  0x20000010,
		"malloc":                0x20000014,
		"free":                  0x20000018,
	}
	image, err := Load(data, func(name string) (uint64, bool) {
		addr, ok := wantedImports[name]
		return addr, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := image.Relocations.Relative, uint32(48); got != want {
		t.Errorf("relative relocations=%d, want %d", got, want)
	}
	if got, want := image.Relocations.JumpSlot, uint32(7); got != want {
		t.Errorf("jump slot relocations=%d, want %d", got, want)
	}
	if image.Relocations.GlobDat != 0 || image.Relocations.Abs64 != 0 {
		t.Errorf("unexpected relocation counts: %+v", image.Relocations)
	}
	if got, want := image.Imports, []string{
		"__cxa_atexit", "__cxa_finalize", "__stack_chk_fail", "__system_property_get", "atoi", "free", "malloc",
	}; !equalStrings(got, want) {
		t.Errorf("imports=%v, want %v", got, want)
	}
	if got := image.Symbols["JNI_OnLoad"]; got != image.Base+0x16c8 {
		t.Errorf("JNI_OnLoad=%#x, want %#x", got, image.Base+0x16c8)
	}
	if got := image.ExportedSymbols["JNI_OnLoad"]; got != image.Base+0x16c8 {
		t.Errorf("exported JNI_OnLoad=%#x, want %#x", got, image.Base+0x16c8)
	}
	second, err := LoadAt(data, 0x12000000, func(name string) (uint64, bool) {
		addr, ok := wantedImports[name]
		return addr, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := second.Symbols["JNI_OnLoad"], uint64(0x120016c8); got != want {
		t.Errorf("JNI_OnLoad at a second guest base=%#x, want %#x", got, want)
	}
}

func TestLoadRealAndroidXARM64ImageWithoutSectionHeaders(t *testing.T) {
	path := os.Getenv("APKC_NATIVE_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_NATIVE_ELF_FIXTURE to the Android ARM64 .so extracted from navigation-fixture.apk")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = withoutELFSectionHeaders(data)
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ELF without section headers is malformed: %v", err)
	}
	if len(f.Sections) != 0 {
		t.Fatalf("stripped fixture still exposes %d sections", len(f.Sections))
	}
	strippedImports := map[string]uint64{
		"__cxa_finalize":        0x20000000,
		"__cxa_atexit":          0x20000004,
		"__stack_chk_fail":      0x20000008,
		"__system_property_get": 0x2000000c,
		"atoi":                  0x20000010,
		"malloc":                0x20000014,
		"free":                  0x20000018,
	}
	image, err := Load(data, func(name string) (uint64, bool) {
		addr, ok := strippedImports[name]
		return addr, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	if image.Relocations.Relative != 48 || image.Relocations.JumpSlot != 7 {
		t.Fatalf("sectionless dynamic relocations=%+v, want 48 relative and 7 jump slots", image.Relocations)
	}
	if got, want := image.ExportedSymbols["JNI_OnLoad"], image.Base+0x16c8; got != want {
		t.Fatalf("sectionless JNI_OnLoad=%#x, want %#x", got, want)
	}
	dynamic, err := readDynamicInfo(f.Progs)
	if err != nil {
		t.Fatal(err)
	}
	delete(dynamic, elf.DT_HASH)
	symbols, err := readDynamicSymbols(image, dynamic)
	if err != nil {
		t.Fatalf("GNU hash fallback failed: %v", err)
	}
	found := false
	for _, symbol := range symbols {
		if symbol.name == "JNI_OnLoad" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("GNU hash fallback lost JNI_OnLoad")
	}
}

func TestOnlyVisibleGlobalFunctionsAreJNIExports(t *testing.T) {
	for _, test := range []struct {
		name string
		sym  dynSymbol
		want bool
	}{
		{name: "global default function", sym: dynSymbol{info: byte(elf.STB_GLOBAL)<<4 | byte(elf.STT_FUNC), visibility: elf.STV_DEFAULT}, want: true},
		{name: "weak protected function", sym: dynSymbol{info: byte(elf.STB_WEAK)<<4 | byte(elf.STT_FUNC), visibility: elf.STV_PROTECTED}, want: true},
		{name: "local function", sym: dynSymbol{info: byte(elf.STB_LOCAL)<<4 | byte(elf.STT_FUNC), visibility: elf.STV_DEFAULT}},
		{name: "hidden function", sym: dynSymbol{info: byte(elf.STB_GLOBAL)<<4 | byte(elf.STT_FUNC), visibility: elf.STV_HIDDEN}},
		{name: "object data", sym: dynSymbol{info: byte(elf.STB_GLOBAL)<<4 | byte(elf.STT_OBJECT), visibility: elf.STV_DEFAULT}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.sym.isExportedFunction(); got != test.want {
				t.Fatalf("isExportedFunction()=%v, want %v", got, test.want)
			}
		})
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestAbsoluteELFSymbolIsNotRebased(t *testing.T) {
	sym := dynSymbol{name: "absolute", value: 0x12345678, shndx: shnAbs}
	if got := symbolAddress(0x10000000, sym); got != sym.value {
		t.Fatalf("SHN_ABS address=%#x, want %#x", got, sym.value)
	}
	sym.shndx = 3
	if got := symbolAddress(0x10000000, sym); got != 0x22345678 {
		t.Fatalf("defined symbol address=%#x, want %#x", got, uint64(0x22345678))
	}
}

func TestMalformedELFRelocationsReturnErrors(t *testing.T) {
	path := os.Getenv("APKC_NATIVE_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_NATIVE_ELF_FIXTURE to exercise malformed real ELF tables")
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := elf.NewFile(bytes.NewReader(original))
	if err != nil {
		t.Fatal(err)
	}
	dynamic, err := readDynamicInfo(parsed.Progs)
	if err != nil {
		t.Fatal(err)
	}
	relaAddress, hasRela := dynamic[elf.DT_RELA]
	relaSize, hasRelaSize := dynamic[elf.DT_RELASZ]
	if !hasRela || !hasRelaSize || relaSize == 0 {
		t.Fatal("fixture lacks PT_DYNAMIC DT_RELA/DT_RELASZ")
	}
	relaOffset, err := fileOffsetForVirtual(parsed, relaAddress)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("truncated_rela", func(t *testing.T) {
		data := append([]byte(nil), original...)
		if !setDynamicTag(t, parsed, data, elf.DT_RELASZ, relaSize-1) {
			t.Fatal("fixture has no DT_RELASZ entry to corrupt")
		}
		assertELFLoadErrors(t, data, "invalid RELA table size")
	})
	t.Run("high_bit_symbol_index", func(t *testing.T) {
		data := append([]byte(nil), original...)
		found := false
		tables := []struct{ address, size uint64 }{{relaAddress, relaSize}}
		if address, ok := dynamic[elf.DT_JMPREL]; ok {
			tables = append(tables, struct{ address, size uint64 }{address, dynamic[elf.DT_PLTRELSZ]})
		}
		for _, table := range tables {
			tableOffset := relaOffset
			if table.address != relaAddress {
				tableOffset, err = fileOffsetForVirtual(parsed, table.address)
				if err != nil {
					t.Fatal(err)
				}
			}
			for off := uint64(0); off+24 <= table.size; off += 24 {
				infoOffset := tableOffset + off + 8
				info := binary.LittleEndian.Uint64(data[infoOffset : infoOffset+8])
				kind := uint32(info)
				if kind != 1025 && kind != 1026 && kind != 257 {
					continue
				}
				binary.LittleEndian.PutUint64(data[infoOffset:infoOffset+8], uint64(0x80000000)<<32|uint64(kind))
				found = true
				break
			}
			if found {
				break
			}
		}
		if !found {
			t.Fatal("fixture PT_DYNAMIC RELA table has no symbol relocation to corrupt")
		}
		assertELFLoadErrors(t, data, "dynsym")
	})
}

func withoutELFSectionHeaders(data []byte) []byte {
	stripped := append([]byte(nil), data...)
	if len(stripped) < 64 || !bytes.HasPrefix(stripped, []byte{0x7f, 'E', 'L', 'F'}) {
		return stripped
	}
	binary.LittleEndian.PutUint64(stripped[40:48], 0) // e_shoff
	binary.LittleEndian.PutUint16(stripped[58:60], 0) // e_shentsize
	binary.LittleEndian.PutUint16(stripped[60:62], 0) // e_shnum
	binary.LittleEndian.PutUint16(stripped[62:64], 0) // e_shstrndx
	return stripped
}

func fileOffsetForVirtual(f *elf.File, address uint64) (uint64, error) {
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD && address >= p.Vaddr && address-p.Vaddr < p.Filesz {
			return p.Off + (address - p.Vaddr), nil
		}
	}
	return 0, fmt.Errorf("virtual address %#x has no file-backed PT_LOAD segment", address)
}

func setDynamicTag(t *testing.T, f *elf.File, data []byte, wanted elf.DynTag, value uint64) bool {
	t.Helper()
	for _, p := range f.Progs {
		if p.Type != elf.PT_DYNAMIC {
			continue
		}
		for off := uint64(0); off+16 <= p.Filesz; off += 16 {
			at := p.Off + off
			tag := elf.DynTag(int64(binary.LittleEndian.Uint64(data[at : at+8])))
			if tag == elf.DT_NULL {
				break
			}
			if tag == wanted {
				binary.LittleEndian.PutUint64(data[at+8:at+16], value)
				return true
			}
		}
	}
	return false
}

func assertELFLoadErrors(t *testing.T, data []byte, want string) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("malformed ELF panicked: %v", recovered)
		}
	}()
	_, err := Load(data, func(string) (uint64, bool) { return 0x20000000, true })
	if err == nil || !bytes.Contains([]byte(err.Error()), []byte(want)) {
		t.Fatalf("Load error=%v, want text containing %q", err, want)
	}
}

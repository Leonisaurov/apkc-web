package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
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
	dynsym := -1
	for i, sec := range parsed.Sections {
		if sec.Name == ".dynsym" {
			dynsym = i
			break
		}
	}
	rela := -1
	for i, sec := range parsed.Sections {
		if sec.Type == elf.SHT_RELA && int(sec.Link) == dynsym {
			rela = i
			break
		}
	}
	if dynsym < 0 || rela < 0 {
		t.Fatal("fixture lacks linked .dynsym and RELA sections")
	}
	shoff := binary.LittleEndian.Uint64(original[40:48])
	shentsize := uint64(binary.LittleEndian.Uint16(original[58:60]))
	sh := shoff + uint64(rela)*shentsize
	if sh+64 > uint64(len(original)) {
		t.Fatal("invalid section header table in fixture")
	}

	t.Run("truncated_rela", func(t *testing.T) {
		data := append([]byte(nil), original...)
		binary.LittleEndian.PutUint64(data[sh+32:sh+40], 1)
		assertELFLoadErrors(t, data, "truncated RELA")
	})
	t.Run("high_bit_symbol_index", func(t *testing.T) {
		data := append([]byte(nil), original...)
		found := false
		for _, sec := range parsed.Sections {
			if sec.Type != elf.SHT_RELA || int(sec.Link) != dynsym {
				continue
			}
			entries, err := sec.Data()
			if err != nil {
				t.Fatal(err)
			}
			for off := 0; off+24 <= len(entries); off += 24 {
				info := binary.LittleEndian.Uint64(entries[off+8:])
				kind := uint32(info)
				if kind != 1025 && kind != 1026 && kind != 257 {
					continue
				}
				fileOff := sec.Offset + uint64(off+8)
				binary.LittleEndian.PutUint64(data[fileOff:fileOff+8], uint64(0x80000000)<<32|uint64(kind))
				found = true
				break
			}
			if found {
				break
			}
		}
		if !found {
			t.Fatal("fixture has no symbol relocation to corrupt")
		}
		assertELFLoadErrors(t, data, "dynsym")
	})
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

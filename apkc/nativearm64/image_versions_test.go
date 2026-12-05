package nativearm64

import (
	"debug/elf"
	"encoding/binary"
	"strings"
	"testing"
)

func TestReadDynamicSymbolVersions(t *testing.T) {
	image := &Image{Base: 0x10000000, MinVAddr: 0, MaxVAddr: 0x1000, Memory: make([]byte, 0x1000)}
	stringsData := []byte("\x00libc.so\x00LIBC\x00APKC_1\x00")
	putStringOffset := func(value string) uint32 {
		t.Helper()
		index := strings.Index(string(stringsData), "\x00"+value+"\x00")
		if index < 0 {
			t.Fatalf("missing fixture string %q", value)
		}
		return uint32(index + 1)
	}
	if err := image.write(image.Base+0x500, stringsData); err != nil {
		t.Fatal(err)
	}
	var versym [4]byte
	binary.LittleEndian.PutUint16(versym[0:2], 2)
	binary.LittleEndian.PutUint16(versym[2:4], versionHiddenBit|2)
	if err := image.write(image.Base+0x100, versym[:]); err != nil {
		t.Fatal(err)
	}

	var verneed [32]byte
	binary.LittleEndian.PutUint16(verneed[0:2], 1) // vn_version
	binary.LittleEndian.PutUint16(verneed[2:4], 1) // vn_cnt
	binary.LittleEndian.PutUint32(verneed[4:8], putStringOffset("libc.so"))
	binary.LittleEndian.PutUint32(verneed[8:12], 16) // vn_aux
	binary.LittleEndian.PutUint16(verneed[20:22], 0) // vna_flags
	binary.LittleEndian.PutUint16(verneed[22:24], 2) // vna_other
	binary.LittleEndian.PutUint32(verneed[24:28], putStringOffset("LIBC"))
	if err := image.write(image.Base+0x200, verneed[:]); err != nil {
		t.Fatal(err)
	}

	var verdef [28]byte
	binary.LittleEndian.PutUint16(verdef[0:2], 1)    // vd_version
	binary.LittleEndian.PutUint16(verdef[4:6], 2)    // vd_ndx
	binary.LittleEndian.PutUint16(verdef[6:8], 1)    // vd_cnt
	binary.LittleEndian.PutUint32(verdef[12:16], 20) // vd_aux
	binary.LittleEndian.PutUint32(verdef[20:24], putStringOffset("APKC_1"))
	if err := image.write(image.Base+0x300, verdef[:]); err != nil {
		t.Fatal(err)
	}

	dynamic := dynamicInfo{
		elf.DT_VERSYM: 0x100, elf.DT_VERNEED: 0x200, elf.DT_VERNEEDNUM: 1,
		elf.DT_VERDEF: 0x300, elf.DT_VERDEFNUM: 1, elf.DT_STRTAB: 0x500, elf.DT_STRSZ: uint64(len(stringsData)),
	}
	symbols := []dynSymbol{
		{name: "malloc", shndx: 0, info: byte(elf.STB_GLOBAL)<<4 | byte(elf.STT_FUNC), visibility: elf.STV_DEFAULT},
		{name: "fixture_export", shndx: 1, value: 0x550,
			info: byte(elf.STB_GLOBAL)<<4 | byte(elf.STT_OBJECT), visibility: elf.STV_DEFAULT},
	}
	if err := readDynamicSymbolVersions(image, dynamic, symbols); err != nil {
		t.Fatal(err)
	}
	if symbols[0].version != "LIBC" || symbols[0].versionLib != "libc.so" || symbols[0].versionIdx != 2 ||
		symbols[0].versionHidden || symbols[0].versionFlags != 0 {
		t.Fatalf("undefined symbol version metadata=%+v", symbols[0])
	}
	if symbols[1].version != "APKC_1" || symbols[1].versionLib != "" || symbols[1].versionIdx != 2 || !symbols[1].versionHidden {
		t.Fatalf("defined symbol version metadata=%+v", symbols[1])
	}
	image.DynamicSymbols = map[SymbolVersion]DynamicSymbol{}
	image.Symbols = map[string]uint64{}
	image.ExportedSymbols = map[string]uint64{}
	recordDynamicSymbols(image, symbols)
	if got, want := image.DynamicSymbols[SymbolVersion{Name: "fixture_export", Version: "APKC_1", Index: 2, Hidden: true}], (DynamicSymbol{
		Address: image.Base + 0x550, Type: elf.STT_OBJECT, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT,
	}); got != want {
		t.Fatalf("versioned object export=%+v, want %+v", got, want)
	}

	t.Run("undefined index without provider record", func(t *testing.T) {
		bad := *image
		bad.Memory = append([]byte(nil), image.Memory...)
		var raw [2]byte
		binary.LittleEndian.PutUint16(raw[:], 3)
		if err := bad.write(bad.Base+0x100, raw[:]); err != nil {
			t.Fatal(err)
		}
		if err := readDynamicSymbolVersions(&bad, dynamic, append([]dynSymbol(nil), symbols...)); err == nil ||
			!strings.Contains(err.Error(), "missing DT_VERNEED index 3") {
			t.Fatalf("missing provider version error=%v", err)
		}
	})
}

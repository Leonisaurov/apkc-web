package nativearm64

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestApplyRELRDirectAndBitmapEntries(t *testing.T) {
	img := newRELRTestImage()
	for _, target := range []uint64{0x100, 0x108, 0x118, 0x300} {
		var word [8]byte
		binary.LittleEndian.PutUint64(word[:], target+0x1000)
		if err := img.Write(img.Base+target, word[:]); err != nil {
			t.Fatal(err)
		}
	}
	// The direct entry relocates 0x100 and positions the bitmap at 0x108. Bits
	// 1 and 3 then select 0x108 and 0x118; the last direct entry relocates 0x300.
	data := relrWords(0x100, 1|(1<<1)|(1<<3), 0x300)
	count, err := applyRELR(img, data)
	if err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatalf("relocated %d words, want 4", count)
	}
	for _, target := range []uint64{0x100, 0x108, 0x118, 0x300} {
		var got [8]byte
		if err := img.Read(img.Base+target, got[:]); err != nil {
			t.Fatal(err)
		}
		want := target + 0x1000 + img.Base
		if value := binary.LittleEndian.Uint64(got[:]); value != want {
			t.Errorf("target %#x = %#x, want %#x", target, value, want)
		}
	}
}

func TestDynamicRelocationTablesReadsBoundedRELR(t *testing.T) {
	img := newRELRTestImage()
	data := relrWords(0x100, 1|(1<<1))
	if err := img.Write(img.Base+0x200, data); err != nil {
		t.Fatal(err)
	}
	dynamic := dynamicInfo{35: uint64(len(data)), 36: 0x200, 37: 8}
	_, got, err := dynamicRelocationTables(img, dynamic)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Fatalf("DT_RELR bytes = %x, want %x", got, data)
	}
}

func TestLoadAppliesDynamicRELRWithoutSectionHeaders(t *testing.T) {
	data := minimalRELRSharedObject()
	image, err := Load(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if image.Relocations.Relative != 2 || image.Relocations.RELR != 2 {
		t.Fatalf("RELR relocation counts = %+v, want two relative/RELR relocations", image.Relocations)
	}
	for _, target := range []struct {
		address uint64
		initial uint64
	}{{0x200, 0x500}, {0x208, 0x600}} {
		var got [8]byte
		if err := image.Read(image.Base+target.address, got[:]); err != nil {
			t.Fatal(err)
		}
		if value, want := binary.LittleEndian.Uint64(got[:]), target.initial+image.Base; value != want {
			t.Errorf("relocated address %#x = %#x, want %#x", target.address, value, want)
		}
	}
}

func TestDynamicRelocationTablesRejectsMalformedRELRMetadata(t *testing.T) {
	img := newRELRTestImage()
	for _, tc := range []struct {
		name    string
		dynamic dynamicInfo
		want    string
	}{
		{name: "incomplete", dynamic: dynamicInfo{36: 0x200, 37: 8}, want: "incomplete ELF RELR"},
		{name: "wrong_entry_size", dynamic: dynamicInfo{35: 8, 36: 0x200, 37: 16}, want: "unsupported RELR entry size"},
		{name: "misaligned_size", dynamic: dynamicInfo{35: 9, 36: 0x200, 37: 8}, want: "invalid RELR table size"},
		{name: "out_of_range_table", dynamic: dynamicInfo{35: 8, 36: 0xffc, 37: 8}, want: "read DT_RELR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := dynamicRelocationTables(img, tc.dynamic)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestApplyRELRRejectsMalformedStreamsAndTargets(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{name: "truncated_entry", data: []byte{1}, want: "invalid RELR table length"},
		{name: "bitmap_before_direct", data: relrWords(1 | (1 << 1)), want: "bitmap appears before"},
		{name: "unaligned_direct", data: relrWords(0x102), want: "unaligned RELR relocation address"},
		{name: "unmapped_target", data: relrWords(0x1000), want: "outside loaded ELF"},
		{name: "relocated_value_overflow", data: relrWords(0x100), want: "relocated value overflows"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := newRELRTestImage()
			if tc.name == "relocated_value_overflow" {
				var word [8]byte
				binary.LittleEndian.PutUint64(word[:], ^uint64(0))
				if err := img.Write(img.Base+0x100, word[:]); err != nil {
					t.Fatal(err)
				}
			}
			_, err := applyRELR(img, tc.data)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func newRELRTestImage() *Image {
	return &Image{
		Base:     imageBase,
		MinVAddr: 0,
		MaxVAddr: 0x1000,
		Memory:   make([]byte, 0x1000),
	}
}

func relrWords(words ...uint64) []byte {
	data := make([]byte, len(words)*8)
	for i, word := range words {
		binary.LittleEndian.PutUint64(data[i*8:], word)
	}
	return data
}

func minimalRELRSharedObject() []byte {
	const (
		fileSize    = 0x210
		programOff  = 64
		loadOff     = 0
		dynamicOff  = 0x100
		dynamicSize = 9 * 16
		hashOff     = 0x190
		symbolOff   = 0x1a0
		stringsOff  = 0x1b8
		relrOff     = 0x1c0
	)
	data := make([]byte, fileSize)
	copy(data, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	binary.LittleEndian.PutUint16(data[16:], 3)   // ET_DYN
	binary.LittleEndian.PutUint16(data[18:], 183) // EM_AARCH64
	binary.LittleEndian.PutUint32(data[20:], 1)
	binary.LittleEndian.PutUint64(data[32:], programOff)
	binary.LittleEndian.PutUint16(data[52:], 64)
	binary.LittleEndian.PutUint16(data[54:], 56)
	binary.LittleEndian.PutUint16(data[56:], 2)
	putProgram := func(index int, typ, flags uint32, offset, vaddr, filesz, memsz, align uint64) {
		row := data[programOff+index*56 : programOff+(index+1)*56]
		binary.LittleEndian.PutUint32(row, typ)
		binary.LittleEndian.PutUint32(row[4:], flags)
		binary.LittleEndian.PutUint64(row[8:], offset)
		binary.LittleEndian.PutUint64(row[16:], vaddr)
		binary.LittleEndian.PutUint64(row[24:], vaddr)
		binary.LittleEndian.PutUint64(row[32:], filesz)
		binary.LittleEndian.PutUint64(row[40:], memsz)
		binary.LittleEndian.PutUint64(row[48:], align)
	}
	putProgram(0, 1, 7, loadOff, 0, fileSize, fileSize, 0x1000)              // PT_LOAD
	putProgram(1, 2, 6, dynamicOff, dynamicOff, dynamicSize, dynamicSize, 8) // PT_DYNAMIC
	dynamic := []struct{ tag, value uint64 }{
		{4, hashOff},    // DT_HASH: one null symbol
		{6, symbolOff},  // DT_SYMTAB
		{11, 24},        // DT_SYMENT
		{5, stringsOff}, // DT_STRTAB
		{10, 1},         // DT_STRSZ
		{36, relrOff},   // DT_RELR
		{35, 16},        // DT_RELRSZ
		{37, 8},         // DT_RELRENT
		{0, 0},          // DT_NULL
	}
	for i, entry := range dynamic {
		at := dynamicOff + i*16
		binary.LittleEndian.PutUint64(data[at:], entry.tag)
		binary.LittleEndian.PutUint64(data[at+8:], entry.value)
	}
	// SysV hash table: one bucket, one null dynsym entry.
	binary.LittleEndian.PutUint32(data[hashOff:], 1)
	binary.LittleEndian.PutUint32(data[hashOff+4:], 1)
	binary.LittleEndian.PutUint32(data[hashOff+8:], 0)
	binary.LittleEndian.PutUint32(data[hashOff+12:], 0)
	copy(data[relrOff:], relrWords(0x200, 1|(1<<1)))
	binary.LittleEndian.PutUint64(data[0x200:], 0x500)
	binary.LittleEndian.PutUint64(data[0x208:], 0x600)
	return data
}

func TestAndroidRELRWithoutSectionHeaders(t *testing.T) {
	data := minimalRELRSharedObject()
	for i, tag := range []uint64{0x6fffe000, 0x6fffe001, 0x6fffe003} {
		binary.LittleEndian.PutUint64(data[0x100+(5+i)*16:], tag)
	}
	image, err := Load(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if image.Relocations.RELR != 2 {
		t.Fatalf("RELR count = %d", image.Relocations.RELR)
	}
	var got [8]byte
	if err := image.Read(image.Base+0x200, got[:]); err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint64(got[:]) != image.Base+0x500 {
		t.Fatal("Android RELR did not relocate target")
	}
}

func TestAndroidRELRMetadata(t *testing.T) {
	img := newRELRTestImage()
	for _, tc := range []struct {
		name    string
		dynamic dynamicInfo
		want    string
	}{
		{"incomplete", dynamicInfo{0x6fffe000: 0x200, 0x6fffe003: 8}, "incomplete Android RELR"},
		{"conflict", dynamicInfo{36: 0x200, 35: 8, 37: 8, 0x6fffe000: 0x300, 0x6fffe001: 8, 0x6fffe003: 8}, "conflicting"},
		{"identical", dynamicInfo{36: 0x200, 35: 8, 37: 8, 0x6fffe000: 0x200, 0x6fffe001: 8, 0x6fffe003: 8}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, got, err := dynamicRelocationTables(img, tc.dynamic)
			if tc.want == "" {
				if err != nil || len(got) != 8 {
					t.Fatalf("identical table: %x %v", got, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want %q", err, tc.want)
			}
		})
	}
}

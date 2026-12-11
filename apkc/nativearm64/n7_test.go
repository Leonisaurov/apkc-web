package nativearm64

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestN7SIMDCopy(t *testing.T) {
	// Clang's AArch64 assembler encodings, including the original Godot opcode.
	var src Vector
	for i := range src {
		src[i] = byte(0x80 + i)
	}
	for shift := 0; shift < 4; shift++ {
		width := 1 << shift
		for lane := 0; lane < 16/width; lane++ {
			imm := uint32((lane << (shift + 1)) | width)
			for _, q := range []uint32{0, 1} {
				if width == 8 && q == 0 {
					continue
				}
				n := 8 + 8*int(q)
				w := uint32(0x0e000400) | q<<30 | imm<<16 | 1<<5 | 2
				t.Run(fmt.Sprintf("dup/%d/%d/%d", width, lane, n), func(t *testing.T) {
					c := NewCPU(NewMemory())
					c.V[1] = src
					c.V[2] = Vector{255, 255}
					if ok, e := c.exec(w, "DUP", 0); !ok || e != nil {
						t.Fatalf("%#x %v", w, e)
					}
					var want Vector
					for i := 0; i < n; i++ {
						want[i] = src[lane*width+i%width]
					}
					if c.V[2] != want {
						t.Fatalf("got %x want %x", c.V[2], want)
					}
				})
			}
			t.Run(fmt.Sprintf("scalar/%d/%d", width, lane), func(t *testing.T) {
				c := NewCPU(NewMemory())
				c.V[1] = src
				w := uint32(0x5e000400) | imm<<16 | 1<<5 | 1
				if ok, e := c.exec(w, "MOV", 0); !ok || e != nil {
					t.Fatal(e)
				}
				var want Vector
				copy(want[:width], src[lane*width:(lane+1)*width])
				if c.V[1] != want {
					t.Fatalf("got %x want %x", c.V[1], want)
				}
			})
			t.Run(fmt.Sprintf("insert/%d/%d", width, lane), func(t *testing.T) {
				c := NewCPU(NewMemory())
				c.V[2] = src
				c.X[1] = 0x123456789abcdef0
				w := uint32(0x4e001c00) | imm<<16 | 1<<5 | 2
				if ok, e := c.exec(w, "MOV", 0); !ok || e != nil {
					t.Fatal(e)
				}
				want := src
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], c.X[1])
				copy(want[lane*width:(lane+1)*width], b[:width])
				if c.V[2] != want {
					t.Fatal("GPR insert changed adjacent lanes")
				}
			})
			for source := 0; source < 16/width; source++ {
				c := NewCPU(NewMemory())
				c.V[1] = src
				w := uint32(0x6e000400) | imm<<16 | uint32(source<<shift)<<11 | 1<<5 | 1
				if ok, e := c.exec(w, "MOV", 0); !ok || e != nil {
					t.Fatalf("lane insert %#x: %v", w, e)
				}
				want := src
				copy(want[lane*width:(lane+1)*width], src[source*width:(source+1)*width])
				if c.V[1] != want {
					t.Fatal("self insert changed other bytes")
				}
			}
		}
	}
	c := NewCPU(NewMemory())
	c.V[1] = src
	if ok, e := c.exec(0x4e180422, "DUP", 0); !ok || e != nil {
		t.Fatal(e)
	}
	if c.V[2] != (Vector{0x88, 0x89, 0x8a, 0x8b, 0x8c, 0x8d, 0x8e, 0x8f, 0x88, 0x89, 0x8a, 0x8b, 0x8c, 0x8d, 0x8e, 0x8f}) {
		t.Fatal("Godot opcode")
	}
	// Reserved copy forms must fail without touching the destination.
	for _, w := range []uint32{0x4e000422, 0x0e080c22, 0x4e180c22, 0x4e103c22, 0x0e083c22, 0x4e082c22} {
		c.V[2] = src
		if ok, e := c.exec(w, "DUP", 0); !ok || e == nil || c.V[2] != src {
			t.Fatalf("reserved %#x: %v %v", w, ok, e)
		}
	}
}
func TestN7SIMDPermuteLogic(t *testing.T) {
	a := Vector{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	b := Vector{16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31}
	for _, tc := range []struct {
		word uint32
		op   string
		want Vector
	}{
		{0x2e033822, "EXT", Vector{7, 16, 17, 18, 19, 20, 21, 22}},
		{0x6e037822, "EXT", Vector{15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30}},
		{0x4e033822, "ZIP1", Vector{0, 16, 1, 17, 2, 18, 3, 19, 4, 20, 5, 21, 6, 22, 7, 23}},
		{0x4e437822, "ZIP2", Vector{8, 9, 24, 25, 10, 11, 26, 27, 12, 13, 28, 29, 14, 15, 30, 31}},
		{0x4e831822, "UZP1", Vector{0, 1, 2, 3, 8, 9, 10, 11, 16, 17, 18, 19, 24, 25, 26, 27}},
		{0x4ec35822, "UZP2", Vector{8, 9, 10, 11, 12, 13, 14, 15, 24, 25, 26, 27, 28, 29, 30, 31}},
		{0x0e032822, "TRN1", Vector{0, 16, 2, 18, 4, 20, 6, 22}},
		{0x0e436822, "TRN2", Vector{2, 3, 18, 19, 6, 7, 22, 23}},
		{0x4e200822, "REV64", Vector{7, 6, 5, 4, 3, 2, 1, 0, 15, 14, 13, 12, 11, 10, 9, 8}},
		{0x6e600822, "REV32", Vector{2, 3, 0, 1, 6, 7, 4, 5, 10, 11, 8, 9, 14, 15, 12, 13}},
		{0x0e201822, "REV16", Vector{1, 0, 3, 2, 5, 4, 7, 6}},
		{0x4ea21c42, "MOV", a},
	} {
		t.Run(tc.op+fmt.Sprintf("/%x", tc.word), func(t *testing.T) {
			c := NewCPU(NewMemory())
			c.V[1] = a
			c.V[3] = b
			c.V[2] = a
			ok, e := c.exec(tc.word, tc.op, 0)
			if !ok || e != nil || c.V[2] != tc.want {
				t.Fatalf("got %x want %x %v %v", c.V[2], tc.want, ok, e)
			}
		})
	}
	// Destination mask is an input for BSL/BIT/BIF, including register aliases.
	for i := 0; i < 16; i++ {
		a[i] = 0xaa
		b[i] = 0x55
	}
	for _, tc := range []struct {
		word uint32
		want byte
	}{{0x4e631c22, 0xaa}, {0x4ee31c22, 0xaa}, {0x6e631c22, 0x5a}, {0x6ea31c22, 0x0a}, {0x6ee31c22, 0xaf}} {
		c := NewCPU(NewMemory())
		c.V[1] = a
		c.V[3] = b
		for i := range c.V[2] {
			c.V[2][i] = 0x0f
		}
		ok, e := c.exec(tc.word, "logic", 0)
		if !ok || e != nil {
			t.Fatal(e)
		}
		for _, v := range c.V[2] {
			if v != tc.want {
				t.Fatalf("%#x got %#x want %#x", tc.word, v, tc.want)
			}
		}
	}
}
func TestN7SIMDImmediate(t *testing.T) {
	for _, tc := range []struct {
		word  uint32
		op    string
		value uint64
	}{{0x6f05e542, "MOVI", 0xff00ff00ff00ff00}, {0x4f02a482, "MOVI", 0x4400440044004400}, {0x6f0266a2, "MVNI", 0xaaffffffaaffffff}, {0x4f02d482, "MOVI", 0x0044ffff0044ffff}, {0x6f00f402, "FMOV", 0x4000000000000000}} {
		c := NewCPU(NewMemory())
		ok, e := c.exec(tc.word, tc.op, 0)
		if !ok || e != nil || binary.LittleEndian.Uint64(c.V[2][:8]) != tc.value || binary.LittleEndian.Uint64(c.V[2][8:]) != tc.value {
			t.Fatalf("%#x got %x want %#x %v", tc.word, c.V[2], tc.value, e)
		}
	}
}

// Exercise the decoder, ELF mapper, linker and JNI with a compiled assembly corpus.
func TestN7CompiledSIMD(t *testing.T) {
	dir := os.Getenv("APKC_N7_FIXTURES")
	if dir == "" {
		t.Skip("set compiled N7 ARM64 fixture")
	}
	data, e := os.ReadFile(filepath.Join(dir, "libn7consumer.so"))
	if e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	img, version, e := g.LoadLibrary("libn7consumer.so", data)
	if e != nil || version != 0x10006 {
		t.Fatalf("load version=%#x error=%v", version, e)
	}
	got, e := g.Call(img.ExportedSymbols["Java_apkc_N7_probe"], nil, nil)
	if e != nil || got != 42 {
		t.Fatalf("JNI result=%d error=%v", int32(got), e)
	}
	raw, e := os.ReadFile("testdata/n7-expected.inc")
	if e != nil {
		t.Fatal(e)
	}
	want := []byte{}
	for _, s := range strings.Split(strings.TrimSpace(string(raw)), ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		n, e := strconv.Atoi(s)
		if e != nil || n < 0 || n > 255 {
			t.Fatalf("invalid expected byte %q", s)
		}
		want = append(want, byte(n))
	}
	if len(want) != 432 {
		t.Fatalf("want length=%d", len(want))
	}
	out, e := g.allocate(432)
	if e != nil {
		t.Fatal(e)
	}
	a, e := g.allocate(16)
	if e != nil {
		t.Fatal(e)
	}
	b, e := g.allocate(16)
	if e != nil {
		t.Fatal(e)
	}
	var av, bv Vector
	for i := range av {
		av[i] = byte(i)
		bv[i] = byte(i + 16)
	}
	if e = g.memory.Write(a, av[:]); e != nil {
		t.Fatal(e)
	}
	if e = g.memory.Write(b, bv[:]); e != nil {
		t.Fatal(e)
	}
	if _, e = g.Call(img.ExportedSymbols["n7_vectors"], []uint64{out, a, b}, nil); e != nil {
		t.Fatal(e)
	}
	actual := make([]byte, 432)
	if e = g.memory.Read(out, actual); e != nil {
		t.Fatal(e)
	}
	for i, v := range want {
		if actual[i] != v {
			t.Fatalf("output byte %d = %d want %d", i, actual[i], v)
		}
	}
	if p := os.Getenv("APKC_N7_QEMU_ORACLE"); p != "" {
		oracle, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if string(oracle) != string(actual) {
			t.Fatal("QEMU output differs")
		}
	}
	t.Logf("JNI=42; 27 SIMD blocks, 432 verified bytes, %d instructions in assembly probe", g.InstructionCount())
}

func TestN7RealBionicSyscall(t *testing.T) {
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
	req := ImportRequirement{Name: "syscall", Version: "LIBC", Library: "libc.so", Type: elf.STT_FUNC}
	entry, ok, e := g.resolveLibraryImport(&pendingGuestLibrary{name: "libclient.so", needed: []string{"libc.so"}}, req, nil)
	if e != nil || !ok || entry != libc.ExportedSymbols["syscall"] || entry == 0 {
		t.Fatalf("actual syscall binding %#x %v %v", entry, ok, e)
	}
	for _, tc := range []struct{ n, arg, want uint64 }{{178, 0, 1000}, {172, 0, 1000}, {173, 0, 1}, {174, 0, 10000}, {176, 0, 10000}, {155, 0, 1000}} {
		got, e := g.Call(entry, []uint64{tc.n, tc.arg}, nil)
		if e != nil || got != tc.want {
			t.Fatalf("syscall %d=%#x want %#x %v", tc.n, got, tc.want, e)
		}
		t.Logf("original syscall %d returned guest %d (%d instructions)", tc.n, got, g.InstructionCount())
	}
	if _, e = g.Call(entry, []uint64{0x7fffffff}, nil); e == nil {
		t.Fatal("unsupported syscall did not trap")
	}
}

func TestN7NativeTLSDescriptor(t *testing.T) {
	dir := os.Getenv("APKC_N7_FIXTURES")
	if dir == "" {
		t.Skip("set N7 compiled fixtures")
	}
	data, e := os.ReadFile(filepath.Join(dir, "libn7tls.so"))
	if e != nil {
		t.Fatal(e)
	}
	data2, e := os.ReadFile(filepath.Join(dir, "libn7tls2.so"))
	if e != nil {
		t.Fatal(e)
	}
	// The API26 profile and plain process linker must not pretend to support API29 TLS.
	if _, e = Load(data, nil); e == nil || !strings.Contains(e.Error(), "PT_TLS") {
		t.Fatalf("generic loader accepted unsupported TLS: %v", e)
	}
	old, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = old.LoadLibrary("libn7tls.so", data); e == nil || len(old.loaded) != 0 {
		t.Fatalf("API26 accepted TLS: %v", e)
	}
	g, e := NewGuest(29)
	if e != nil {
		t.Fatal(e)
	}
	img, v, e := g.LoadLibrary("libn7tls.so", data)
	if e != nil || v != 0x10006 {
		t.Fatalf("native TLS constructor: %#x %v", v, e)
	}
	if img.nativeTLS == nil || img.Relocations.TLSDesc < 2 {
		t.Fatal("no native TLS descriptors")
	}
	call := func(img *Image, name string) uint64 {
		t.Helper()
		v, e := g.Call(img.ExportedSymbols[name], nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	for _, want := range []uint64{42, 44} {
		if got := call(img, "n7_tls_probe"); got != want {
			t.Fatalf("TLS result=%d want=%d", got, want)
		}
	}
	addr := call(img, "n7_tls_address")
	zero := call(img, "n7_tls_zeroaddr")
	if addr%64 != 0 || zero <= addr || zero-addr >= img.nativeTLS.memsz {
		t.Fatalf("TLS offsets %#x %#x", addr, zero)
	}
	img2, _, e := g.loadLibraryResolved("libn7tls2.so", data2, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	if call(img2, "n7_tls_probe") != 42 || call(img, "n7_tls_probe") != 46 {
		t.Fatal("TLS modules alias")
	}
	addr2 := call(img2, "n7_tls_address")
	if addr == addr2 {
		t.Fatal("TLS modules share address")
	}
	for descriptor := range img.nativeTLS.descriptors {
		if e = g.memory.WriteUint(descriptor, 8, 0); e == nil {
			t.Fatal("TLSDESC not protected by RELRO")
		}
	}
	if _, e = g.Call(g.stubs[guestTLSDescName], []uint64{addr}, nil); e == nil {
		t.Fatal("unregistered TLS descriptor accepted")
	}
	if e = g.unloadLibrary("libn7tls2.so"); e != nil {
		t.Fatal(e)
	}
	if _, e = g.memory.ReadUint(addr2, 8); e == nil {
		t.Fatal("TLS block retained after unmap")
	}
	img2, _, e = g.loadLibraryResolved("libn7tls2.so", data2, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	if call(img2, "n7_tls_probe") != 42 {
		t.Fatal("TLS reloaded with stale state")
	}
	t.Logf("native ELF TLSDESC: %d descriptors, initialized tdata=%d bytes tbss=%d bytes, two independent modules, reload resets state", img.Relocations.TLSDesc, img.nativeTLS.filesz, img.nativeTLS.memsz-img.nativeTLS.filesz)
}

func TestN7MalformedTLS(t *testing.T) {
	dir := os.Getenv("APKC_N7_FIXTURES")
	if dir == "" {
		t.Skip("set N7 compiled fixtures")
	}
	data, e := os.ReadFile(filepath.Join(dir, "libn7tls.so"))
	if e != nil {
		t.Fatal(e)
	}
	phoff := binary.LittleEndian.Uint64(data[32:])
	entsz := uint64(binary.LittleEndian.Uint16(data[54:]))
	count := uint64(binary.LittleEndian.Uint16(data[56:]))
	var pos uint64
	for i := uint64(0); i < count; i++ {
		off := phoff + i*entsz
		if binary.LittleEndian.Uint32(data[off:]) == uint32(elf.PT_TLS) {
			pos = off
			break
		}
	}
	if pos == 0 {
		t.Fatal("missing PT_TLS")
	}
	for _, tc := range []struct{ field, value uint64 }{{48, 3}, {48, 8192}, {40, 1 << 21}, {32, 1 << 22}, {8, ^uint64(0)}} {
		b := append([]byte(nil), data...)
		binary.LittleEndian.PutUint64(b[pos+tc.field:], tc.value)
		g, e := NewGuest(29)
		if e != nil {
			t.Fatal(e)
		}
		if _, _, e = g.LoadLibrary("libn7tls.so", b); e == nil || len(g.loaded) != 0 {
			t.Fatalf("malformed TLS accepted field=%d value=%d", tc.field, tc.value)
		}
	}
}

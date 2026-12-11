package nativearm64

import (
	"debug/elf"
	"encoding/binary"
	"math"
	"os"
	"testing"
)

// Independent compact stream construction: values are signed LEB128.
func n5Packed(values ...int64) []byte {
	b := []byte("APS2")
	for _, v := range values {
		for {
			c := byte(v & 127)
			v >>= 7
			done := v == 0 && c&64 == 0 || v == -1 && c&64 != 0
			if !done {
				c |= 128
			}
			b = append(b, c)
			if done {
				break
			}
		}
	}
	return b
}
func TestN5APS2GroupedAddend(t *testing.T) {
	// 3 entries share one group delta +64; 2 individually encoded addends
	// build on it; a no-addend group resets state; next grouped delta is -16.
	stream := n5Packed(7, 0, 3, 15, 8, 1027, 64, 2, 11, 8, 1027, 4, -8, 1, 3, 8, 1027, 1, 15, 8, 1027, -16)
	decoded, e := decodeAndroidAPS2(stream)
	if e != nil {
		t.Fatal(e)
	}
	want := []int64{64, 64, 64, 68, 60, 0, -16}
	if len(decoded) != len(want)*24 {
		t.Fatalf("length %d", len(decoded))
	}
	for i, w := range want {
		p := decoded[i*24:]
		if int64(binary.LittleEndian.Uint64(p[16:])) != w || binary.LittleEndian.Uint64(p) != uint64((i+1)*8) || binary.LittleEndian.Uint64(p[8:]) != 1027 {
			t.Fatalf("reloc %d: %x want addend %d", i, p[:24], w)
		}
	}
	t.Logf("7 relocation addends %v", want)
	// The second grouped delta overflows; repeating a MaxInt64 addend is legal.
	if _, e = decodeAndroidAPS2(n5Packed(2, 0, 2, 15, 8, 1027, math.MaxInt64)); e != nil {
		t.Fatal(e)
	}
	if _, e = decodeAndroidAPS2(n5Packed(2, 0, 1, 15, 8, 1027, math.MaxInt64, 1, 15, 8, 1027, 1)); e == nil {
		t.Fatal("group addend overflow accepted")
	}
}

func TestN5RealBionicThreadState(t *testing.T) {
	p := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if p == "" {
		t.Skip("set original Android API26 libc")
	}
	data, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	// Unused libdl imports point to an unmapped trap. These isolated functions
	// are called directly; no simulated successful libc initialization.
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
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		a := libc.ExportedSymbols[name]
		if a == 0 {
			t.Fatalf("missing %s", name)
		}
		v, e := g.Call(a, args, nil)
		if e != nil {
			t.Fatalf("%s: %v", name, e)
		}
		return v
	}
	errno := call("__errno")
	shim, e := g.Call(g.stub("__errno"), nil, nil)
	if e != nil || errno != processTLSBase+0x10 || shim != errno {
		t.Fatalf("real errno=%#x shim=%#x err=%v", errno, shim, e)
	}
	if self := call("pthread_self"); self != processThreadBase {
		t.Fatalf("pthread_self=%#x", self)
	}
	const keyData = processThreadBase + 0xe0
	if e = g.memory.WriteUint(keyData+0xb8, 8, 0x1122334455667788); e != nil {
		t.Fatal(e)
	}
	if _, e = g.Call(g.stub("close"), []uint64{999}, nil); e != nil {
		t.Fatal(e)
	}
	if v, e := g.memory.ReadUint(errno, 4); e != nil || v != 9 {
		t.Fatalf("real errno after guest EBADF=%d %v", v, e)
	}
	if v, e := g.memory.ReadUint(keyData+0xb8, 8); e != nil || v != 0x1122334455667788 {
		t.Fatalf("pthread key_data overwritten %#x %v", v, e)
	}
	if e = g.memory.WriteUint(errno, 4, 22); e != nil {
		t.Fatal(e)
	}
	if v, e := g.memory.ReadUint(shim, 4); e != nil || v != 22 {
		t.Fatalf("shared errno=%d %v", v, e)
	}
	t.Logf("real __errno + shim: %#x; real pthread_self: %#x; EBADF and EINVAL shared without touching pthread key_data", errno, processThreadBase)
}

func TestN5RealBionicOnce(t *testing.T) {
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
	// ADR x8, count; LDR w9,[x8]; ADD w9,w9,#1; STR w9,[x8]; RET.
	// Counter resides in a separate RW page, code in RX.
	const code = uint64(0x18000000)
	const state = code + pageSize
	words := []uint32{0xb0000008, 0xb9400909, 0x11000529, 0xb9000909, 0xd65f03c0}
	// ADRP x8, +4096; LDR w9, [x8,#8] (base register x8).
	words[1] = 0xb9400909&^(31<<5) | (8 << 5)
	words[3] = 0xb9000909&^(31<<5) | (8 << 5)
	raw := make([]byte, pageSize)
	for i, w := range words {
		binary.LittleEndian.PutUint32(raw[i*4:], w)
	}
	if e = g.memory.Map(code, raw); e != nil {
		t.Fatal(e)
	}
	if e = g.memory.Protect(code, pageSize, guestRead|guestExecute); e != nil {
		t.Fatal(e)
	}
	if e = g.memory.Map(state, make([]byte, pageSize)); e != nil {
		t.Fatal(e)
	}
	addr := libc.ExportedSymbols["pthread_once"]
	if addr == 0 {
		t.Fatal("no real pthread_once")
	}
	for i := 0; i < 3; i++ {
		v, e := g.Call(addr, []uint64{state, code}, nil)
		if e != nil || v != 0 {
			t.Fatalf("once %d %d %v", i, v, e)
		}
	}
	flag, e := g.memory.ReadUint(state, 4)
	if e != nil || flag != 2 {
		t.Fatalf("flag=%d %v", flag, e)
	}
	count, e := g.memory.ReadUint(state+8, 4)
	if e != nil || count != 1 {
		t.Fatalf("callback count=%d %v", count, e)
	}
	// No shim/host call: binding to exact libc symbol version is mandatory.
	g.systemProfile = &AndroidGuestSystemProfile{version: 2, libraries: map[string][]byte{"libc.so": data}}
	g.loaded["libc.so"] = libc
	req := ImportRequirement{Name: "pthread_once", Version: "LIBC", Library: "libc.so", Type: elf.STT_FUNC}
	target, ok, e := g.resolveLibraryImport(&pendingGuestLibrary{name: "libclient.so", needed: []string{"libc.so"}}, req, nil)
	if e != nil || !ok || target != addr {
		t.Fatalf("real pthread_once binding %#x %v %v want %#x", target, ok, e, addr)
	}
	req.Version = "MISSING"
	if _, ok, e = g.resolveLibraryImport(&pendingGuestLibrary{name: "libclient.so", needed: []string{"libc.so"}}, req, nil); ok || e != nil {
		t.Fatalf("wrong version bound: %v %v", ok, e)
	}
	t.Logf("real pthread_once: three invocations, callback count %d, state %d, exact version binding %#x", count, flag, addr)
}

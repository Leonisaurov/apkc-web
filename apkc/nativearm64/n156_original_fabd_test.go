package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

// This is the complete leaf routine containing the observed Godot FABD PC.
// Its two float32 components are supplied as pointers; branches are internal.
// The original APK is verified by loadN156OriginalGodot, not patched.
func TestN156OriginalApproxPair(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const entry = 0x38e195c
	const end = 0x38e19e0
	code := b[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code[0x18:]) != 0x7ea1d400 || binary.LittleEndian.Uint32(code[0x58:]) != 0x7ea1d400 {
		t.Fatal("original FABD offsets changed")
	}
	type testCase struct {
		name string
		a, b [2]float32
		want byte
	}
	cases := []testCase{
		{"equal", [2]float32{1, 2}, [2]float32{1, 2}, 1},
		{"near-first", [2]float32{1, 2}, [2]float32{1.000005, 2}, 1},
		{"far-first", [2]float32{1, 2}, [2]float32{1.00002, 2}, 0},
		{"near-second", [2]float32{1, 2}, [2]float32{1, 2.00001}, 1},
		{"far-second", [2]float32{1, 2}, [2]float32{1, 2.00005}, 0},
		{"near-both", [2]float32{-1000, 1000}, [2]float32{-1000.005, 1000.005}, 1},
		{"near-zero", [2]float32{0, 0}, [2]float32{0.000005, -0.000005}, 1},
		{"strict-threshold", [2]float32{0, 0}, [2]float32{0.00001, 0}, 0},
		{"negative-zero", [2]float32{math.Float32frombits(0x80000000), 0}, [2]float32{0, 0}, 1},
		{"subnormal", [2]float32{math.Float32frombits(1), 0}, [2]float32{math.Float32frombits(0x80000001), 0}, 1},
		{"infinity-equal", [2]float32{float32(math.Inf(1)), float32(math.Inf(-1))}, [2]float32{float32(math.Inf(1)), float32(math.Inf(-1))}, 1},
		{"infinity-different", [2]float32{float32(math.Inf(1)), 0}, [2]float32{float32(math.Inf(-1)), 0}, 0},
		{"nan-first", [2]float32{math.Float32frombits(0x7fc00123), 0}, [2]float32{math.Float32frombits(0x7fc00123), 0}, 0},
		{"nan-second", [2]float32{1, math.Float32frombits(0xffc00456)}, [2]float32{1, 0}, 0},
	}
	m := NewMemory()
	for addr, data := range map[uint64][]byte{entry: code, 0x10000: make([]byte, 4096), 0x20000: make([]byte, 4096)} {
		if e := m.Map(addr, data); e != nil {
			t.Fatal(e)
		}
	}
	c := NewCPU(m)
	c.MaxSteps = 1000
	var got []byte
	var steps uint64
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	for _, tc := range cases {
		var p [16]byte
		for i, x := range tc.a {
			binary.LittleEndian.PutUint32(p[i*4:], math.Float32bits(x))
		}
		for i, x := range tc.b {
			binary.LittleEndian.PutUint32(p[8+i*4:], math.Float32bits(x))
		}
		t.Run(tc.name, func(t *testing.T) {
			if e := m.Write(0x10000, p[:]); e != nil {
				t.Fatal(e)
			}
			v, _, e := c.CallWithFP(entry, 0x4000000, 0x21000, []uint64{0x10000, 0x10008}, nil)
			if e != nil {
				t.Fatal(e)
			}
			if v != uint64(tc.want) {
				t.Fatalf("got %d want %d", v, tc.want)
			}
			steps += c.Steps
			got = append(got, byte(v))
		})
		asm.WriteString(" mov x0,x19\n add x1,x19,#8\n bl original\n strb w0,[x20],#1\n add x19,x19,#16\n")
		fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(p[:8]), binary.LittleEndian.Uint64(p[8:]))
	}
	t.Logf("original routine %#x..%#x sha256=%x: %d cases, %d instructions", entry, end, sha256.Sum256(code), len(got), steps)
	if p := os.Getenv("APKC_N156_ORIGINAL_APPROX_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("QEMU mismatch %x != %x", got, want)
		}
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_APPROX_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.balign 4\noriginal:\n", len(got))
		for _, v := range code {
			fmt.Fprintf(&asm, " .byte %d\n", v)
		}
		fmt.Fprintf(&asm, ".section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

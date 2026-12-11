package nativearm64

import (
	"encoding/binary"
	"fmt"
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

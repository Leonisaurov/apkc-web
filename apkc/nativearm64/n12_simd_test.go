package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestN12SIMDRightImmediate(t *testing.T) {
	for _, tc := range []struct {
		name          string
		word          uint32
		width, n      int
		src, expected uint64
	}{
		{"Godot USHR B7", 0x2f090421, 1, 8, 0xff, 1},
		{"SSHR B8", 0x4f080420, 1, 16, 0x80, 0xff},
		{"USHR H16", 0x6f100420, 2, 16, 0xffff, 0},
		{"SSHR H1", 0x0f1f0420, 2, 8, 0x8001, 0xc000},
		{"USHR S31", 0x6f210420, 4, 16, 0x80000000, 1},
		{"SSHR S32", 0x4f200420, 4, 16, 0x7fffffff, 0},
		{"USHR D64", 0x6f400420, 8, 16, 0xffffffffffffffff, 0},
		{"SSHR D64", 0x4f400420, 8, 16, 0x8000000000000000, 0xffffffffffffffff},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMemory()
			var code [4]byte
			binary.LittleEndian.PutUint32(code[:], tc.word)
			if e := m.Map(0x1000, code[:]); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = 0x1000
			var want Vector
			for i := 0; i < 16; i += tc.width {
				writeVectorLane(&c.V[1], i, tc.width, tc.src)
				if i < tc.n {
					writeVectorLane(&want, i, tc.width, tc.expected)
				}
			}
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			if got := c.V[tc.word&31]; got != want {
				t.Fatalf("got %x want %x", got, want)
			}
		})
	}
}

package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestN12SIMDTableLookup(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		word                 uint32
		count, n, rd, rn, rm int
		extend               bool
	}{
		{"Godot TBL", 0x4e020022, 1, 16, 2, 1, 2, false},
		{"TBL two registers Q0", 0x0e0523e0, 2, 8, 0, 31, 5, false},
		{"TBX four registers wraps", 0x4e0673e3, 4, 16, 3, 31, 6, true},
		{"TBX one Q0", 0x0e041082, 1, 8, 2, 4, 4, true},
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
			for r := range c.V {
				for i := 0; i < 16; i++ {
					c.V[r][i] = byte(r*7 + i + 13)
				}
			}
			for i := 0; i < 16; i++ {
				c.V[tc.rm][i] = []byte{0, 15, 16, 31, 32, 47, 48, 63, 64, 255, 3, 5, 7, 10, 11, 1}[i]
			}
			var want Vector
			for i := 0; i < tc.n; i++ {
				idx := int(c.V[tc.rm][i])
				if idx < tc.count*16 {
					want[i] = c.V[(tc.rn+idx/16)&31][idx%16]
				} else if tc.extend {
					want[i] = c.V[tc.rd][i]
				}
			}
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			if c.V[tc.rd] != want {
				t.Fatalf("got %x want %x", c.V[tc.rd], want)
			}
		})
	}
}

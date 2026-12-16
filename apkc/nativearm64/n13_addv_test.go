package nativearm64

import (
	"encoding/binary"
	"testing"
)

// Machine words independently assembled with clang --target=aarch64-linux-gnu.
func TestN13ADDV(t *testing.T) {
	for _, tc := range []struct {
		name             string
		word             uint32
		rd, rn, n, width int
		value, want      uint64
		fail             bool
	}{
		{"8B wrap", 0x0e31b820, 0, 1, 8, 1, 255, 248, false},
		{"16B wrap", 0x4e31b862, 2, 3, 16, 1, 255, 240, false},
		{"4H wrap", 0x0e71b8a4, 4, 5, 8, 2, 65535, 65532, false},
		{"8H wrap", 0x4e71b8e6, 6, 7, 16, 2, 65535, 65528, false},
		{"AOSP exact alias 4S", 0x4eb1b821, 1, 1, 16, 4, 0xffffffff, 0xfffffffc, false},
		{"reserved 2S", 0x0eb1b821, 1, 1, 8, 4, 1, 0, true},
		{"reserved 2D", 0x4ef1b821, 1, 1, 16, 8, 1, 0, true},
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
			c.N = true
			c.C = true
			for i := range c.V[tc.rd] {
				c.V[tc.rd][i] = 0xcc
			}
			for i := 0; i < tc.n; i += tc.width {
				writeVectorLane(&c.V[tc.rn], i, tc.width, tc.value)
			}
			before := c.V[tc.rd]
			e := c.step()
			if tc.fail {
				if e == nil || c.V[tc.rd] != before {
					t.Fatalf("reserved arrangement modified destination: %v", e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			var want Vector
			writeVectorLane(&want, 0, tc.width, tc.want)
			if c.V[tc.rd] != want || !c.N || !c.C || c.Z || c.VFlag {
				t.Fatalf("dest=%x want=%x or NZCV changed", c.V[tc.rd], want)
			}
		})
	}
}

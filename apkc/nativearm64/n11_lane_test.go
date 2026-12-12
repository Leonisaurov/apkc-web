package nativearm64

import (
	"encoding/binary"
	"testing"
)

// All machine words independently assembled with clang. The first load is
// the exact ARM64 opcode found in the AOSP L6.3 runtime comparison.
func TestN115SIMDSingleLane(t *testing.T) {
	cases := []struct {
		name                   string
		load, store            uint32
		rd, rn, rm, off, width int
		increment              uint64
	}{
		{"L63 exact S1", 0x0d409161, 0x0d009161, 1, 11, 0, 4, 4, 0},
		{"B15 SP immediate", 0x4ddf1fff, 0x4d9f1fff, 31, 31, 31, 15, 1, 1},
		{"H7 register post", 0x4dc55883, 0x4d855883, 3, 4, 5, 14, 2, 13},
		{"D1 immediate", 0x4ddf84c5, 0x4d9f84c5, 5, 6, 31, 8, 8, 8},
		{"B0", 0x0d400107, 0x0d000107, 7, 8, 0, 0, 1, 0},
		{"H0", 0x0d404149, 0x0d004149, 9, 10, 0, 0, 2, 0},
		{"S3 immediate", 0x4ddf916a, 0x4d9f916a, 10, 11, 31, 12, 4, 4},
		{"D0", 0x0d40858b, 0x0d00858b, 11, 12, 0, 0, 8, 0},
	}
	for _, tc := range cases {
		for _, store := range []bool{false, true} {
			mode, word := "load", tc.load
			if store {
				mode, word = "store", tc.store
			}
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				m := NewMemory()
				var code [4]byte
				binary.LittleEndian.PutUint32(code[:], word)
				if e := m.Map(0x1000, code[:]); e != nil {
					t.Fatal(e)
				}
				initial := Vector{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
				data := Vector{0x81, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89, 0x8a, 0x8b, 0x8c, 0x8d, 0x8e, 0x8f, 0x90}
				if e := m.Map(0x3000, append([]byte(nil), data[:]...)); e != nil {
					t.Fatal(e)
				}
				c := NewCPU(m)
				c.PC = 0x1000
				c.V[tc.rd] = initial
				if tc.rn == 31 {
					c.SP = 0x3000
				} else {
					c.X[tc.rn] = 0x3000
				}
				if tc.rm != 0 && tc.rm != 31 {
					c.X[tc.rm] = tc.increment
				}
				wantV, wantM := initial, data
				if store {
					copy(wantM[:tc.width], initial[tc.off:tc.off+tc.width])
				} else {
					copy(wantV[tc.off:tc.off+tc.width], data[:tc.width])
				}
				if e := c.step(); e != nil {
					t.Fatal(e)
				}
				var gotM Vector
				if e := m.Read(0x3000, gotM[:]); e != nil {
					t.Fatal(e)
				}
				if c.V[tc.rd] != wantV || gotM != wantM {
					t.Fatalf("vector=%x want=%x memory=%x want=%x", c.V[tc.rd], wantV, gotM, wantM)
				}
				base := c.SP
				if tc.rn != 31 {
					base = c.X[tc.rn]
				}
				if base != 0x3000+tc.increment {
					t.Fatalf("base=%#x", base)
				}
				// Faulting access must not change the lane or perform writeback.
				c.PC = 0x1000
				if tc.rn == 31 {
					c.SP = 0x9000
				} else {
					c.X[tc.rn] = 0x9000
				}
				if e := c.step(); e == nil {
					t.Fatal("unmapped access succeeded")
				}
				base = c.SP
				if tc.rn != 31 {
					base = c.X[tc.rn]
				}
				if base != 0x9000 || c.V[tc.rd] != wantV {
					t.Fatal("fault changed register or lane")
				}
			})
		}
	}
}

package nativearm64

import (
	"encoding/binary"
	"testing"
)

// Machine words from clang --target=aarch64-linux-gnu. The first is the
// exact FCSEL instruction reached by the original Godot APK in N10.3a.
func TestN11FCSEL(t *testing.T) {
	cases := []struct {
		name              string
		word              uint32
		rd, rn, rm, width int
		flags             uint8
		takeN             bool
		reject            bool
	}{
		{"Godot GT true", 0x1e20cc21, 1, 1, 0, 4, 0, true, false},
		{"Godot GT false Z", 0x1e20cc21, 1, 1, 0, 4, 4, false, false},
		{"Godot GT false NV", 0x1e20cc21, 1, 1, 0, 4, 8, false, false},
		{"double EQ true", 0x1e640c62, 2, 3, 4, 8, 4, true, false},
		{"double EQ false", 0x1e640c62, 2, 3, 4, 8, 0, false, false},
		{"single VS true", 0x1e276cc5, 5, 6, 7, 4, 1, true, false},
		{"single VS false", 0x1e276cc5, 5, 6, 7, 4, 0, false, false},
		{"double NE alias", 0x1e691d08, 8, 8, 9, 8, 0, true, false},
		{"double NE false", 0x1e691d08, 8, 8, 9, 8, 4, false, false},
		{"half unsupported", 0x1ee30c41, 1, 2, 3, 2, 4, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMemory()
			code := make([]byte, 4)
			binary.LittleEndian.PutUint32(code, tc.word)
			if err := m.Map(0x1000, code); err != nil {
				t.Fatal(err)
			}
			c := NewCPU(m)
			c.PC = 0x1000
			c.N, c.Z, c.C, c.VFlag = tc.flags&8 != 0, tc.flags&4 != 0, tc.flags&2 != 0, tc.flags&1 != 0
			// Raw NaN payloads and negative zero, with nonzero upper lanes.
			a := Vector{0x35, 0x12, 0x80, 0x7f, 0, 0, 0xf0, 0x7f, 1, 2, 3, 4, 5, 6, 7, 8}
			b := Vector{0, 0, 0, 0x80, 0, 0, 0, 0x80, 9, 8, 7, 6, 5, 4, 3, 2}
			c.V[tc.rn] = a
			c.V[tc.rm] = b
			before := c.V[tc.rd]
			err := c.step()
			if tc.reject {
				if err == nil || c.V[tc.rd] != before {
					t.Fatalf("unsupported half: err=%v dest=%x", err, c.V[tc.rd])
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			src := b
			if tc.takeN {
				src = a
			}
			var want Vector
			copy(want[:tc.width], src[:tc.width])
			if c.V[tc.rd] != want {
				t.Fatalf("got %x want %x", c.V[tc.rd], want)
			}
			if c.N != (tc.flags&8 != 0) || c.Z != (tc.flags&4 != 0) || c.C != (tc.flags&2 != 0) || c.VFlag != (tc.flags&1 != 0) {
				t.Fatal("NZCV changed")
			}
		})
	}
}

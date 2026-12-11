package nativearm64

import (
	"encoding/binary"
	"testing"
)

// Machine words independently assembled by clang. Include original Godot UXTL,
// signed/unsigned widening, shifted forms, upper lanes, and aliasing destination.
func TestN10SIMDWiden(t *testing.T) {
	src := Vector{0x80, 0x01, 0xff, 0x7f, 0x55, 0xaa, 0x00, 0x42, 0x81, 0x11, 0xfe, 0x02, 0xcc, 0x33, 0x90, 0x71}
	cases := []struct {
		name                string
		word                uint32
		width, shift, start int
		signed              bool
	}{
		{"Godot UXTL v0.8h,v0.8b", 0x2f08a400, 1, 0, 0, false},
		{"UXTL2", 0x6f08a420, 1, 0, 8, false},
		{"SXTL", 0x0f08a420, 1, 0, 0, true},
		{"SXTL2", 0x4f08a420, 1, 0, 8, true},
		{"USHLL h to s", 0x2f1fa420, 2, 15, 0, false},
		{"SSHLL2 h to s", 0x4f1fa420, 2, 15, 8, true},
		{"USHLL2 s to d", 0x6f3fa420, 4, 31, 8, false},
		{"SSHLL s to d", 0x0f3fa420, 4, 31, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMemory()
			code := make([]byte, 4)
			binary.LittleEndian.PutUint32(code, tc.word)
			if e := m.Map(0x1000, code); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = 0x1000
			c.V[0] = src
			c.V[1] = src
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			var want Vector
			for i := 0; i < 8/tc.width; i++ {
				off := tc.start + i*tc.width
				var x int64
				switch tc.width {
				case 1:
					if tc.signed {
						x = int64(int8(src[off]))
					} else {
						x = int64(src[off])
					}
				case 2:
					u := binary.LittleEndian.Uint16(src[off:])
					if tc.signed {
						x = int64(int16(u))
					} else {
						x = int64(u)
					}
				case 4:
					u := binary.LittleEndian.Uint32(src[off:])
					if tc.signed {
						x = int64(int32(u))
					} else {
						x = int64(u)
					}
				}
				v := uint64(x) << tc.shift
				switch tc.width {
				case 1:
					binary.LittleEndian.PutUint16(want[i*2:], uint16(v))
				case 2:
					binary.LittleEndian.PutUint32(want[i*4:], uint32(v))
				case 4:
					binary.LittleEndian.PutUint64(want[i*8:], v)
				}
			}
			if c.V[0] != want {
				t.Fatalf("got %x want %x", c.V[0], want)
			}
		})
	}
}

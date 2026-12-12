package nativearm64

import "testing"

// Exercise the actual import, including strings at the end of mappings.
func TestN116StrncmpBoundedReads(t *testing.T) {
	cases := []struct {
		name        string
		left, right []byte
		n           uint64
		want        int64
		fail        bool
	}{
		{"Godot 3 byte prefix", []byte("abc"), []byte("abc"), 3, 0, false},
		{"different last byte", []byte("abc"), []byte("abd"), 3, -1, false},
		{"unsigned bytes", []byte{255}, []byte{1}, 1, 254, false},
		{"stop on mismatch", []byte{'a'}, []byte{'b'}, 100, -1, false},
		{"stop on NUL", []byte{'a', 0}, []byte{'a', 0}, 100, 0, false},
		{"shorter string", []byte{'a', 0}, []byte{'a', 'b'}, 100, -98, false},
		{"zero length null pointers", nil, nil, 0, 0, false},
		{"equal prefix too short", []byte("ab"), []byte("ab"), 3, 0, true},
		{"left unreadable", nil, []byte("a"), 1, 0, true},
		{"right unreadable", []byte("a"), nil, 1, 0, true},
		{"oversize", []byte("a"), []byte("a"), maxGuestMemoryOperation + 1, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, e := NewGuest(26)
			if e != nil {
				t.Fatal(e)
			}
			const left, right = 0x78000000, 0x78001000
			var l, r uint64
			if tc.left != nil {
				if e = g.memory.Map(left, tc.left); e != nil {
					t.Fatal(e)
				}
				l = left
			}
			if tc.right != nil {
				if e = g.memory.Map(right, tc.right); e != nil {
					t.Fatal(e)
				}
				r = right
			}
			got, e := g.Call(g.stub("strncmp"), []uint64{l, r, tc.n}, nil)
			if tc.fail {
				if e == nil {
					t.Fatal("invalid read succeeded")
				}
				return
			}
			if e != nil || int64(got) != tc.want {
				t.Fatalf("got %d err=%v want %d", int64(got), e, tc.want)
			}
		})
	}
	// An unbounded C string still requires a NUL; do not weaken the shared reader.
	m := NewMemory()
	if e := m.Map(0x1000, []byte("abc")); e != nil {
		t.Fatal(e)
	}
	if _, e := readCStringLimit(m, 0x1000, 3); e == nil {
		t.Fatal("strict C string reader accepted unterminated input")
	}
}

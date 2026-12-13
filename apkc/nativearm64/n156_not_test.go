package nativearm64

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

func TestN156SIMDNot(t *testing.T) {
	src := Vector{0, 255, 1, 128, 127, 85, 170, 16, 240, 3, 12, 15, 51, 204, 254, 129}
	var results []byte
	for _, tc := range []struct {
		name string
		word uint32
		n    int
	}{
		{"not8", 0x2e205820, 8},
		{"not16", 0x6e205820, 16},
		{"alias8", 0x2e205884, 8},
		{"godot_exact", 0x6e205884, 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMemory()
			var code [4]byte
			binary.LittleEndian.PutUint32(code[:], tc.word)
			if err := m.Map(0x1000, code[:]); err != nil {
				t.Fatal(err)
			}
			c := NewCPU(m)
			c.PC = 0x1000
			rd, rn := tc.word&31, (tc.word>>5)&31
			c.V[rd] = Vector{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
			c.V[rn] = src
			before := c.V
			flags := [4]bool{c.N, c.Z, c.C, c.VFlag}
			var want Vector
			for i := 0; i < tc.n; i++ {
				want[i] = ^src[i]
			}
			if err := c.step(); err != nil {
				t.Fatal(err)
			}
			if c.V[rd] != want {
				t.Fatalf("got %x want %x", c.V[rd], want)
			}
			for i, v := range before {
				if uint32(i) != rd && c.V[i] != v {
					t.Fatalf("register %d changed", i)
				}
			}
			if ([4]bool{c.N, c.Z, c.C, c.VFlag}) != flags {
				t.Fatal("flags changed")
			}
			results = append(results, c.V[rd][:]...)
		})
	}
	if path := os.Getenv("APKC_N156_NOT_ORACLE"); path != "" {
		want, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(results, want) {
			t.Fatalf("QEMU mismatch %x != %x", results, want)
		}
		t.Logf("QEMU exact match %d bytes", len(want))
	}
}

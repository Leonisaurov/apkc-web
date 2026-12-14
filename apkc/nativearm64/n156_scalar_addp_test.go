package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

func TestN156ScalarADDP(t *testing.T) {
	cases := []struct {
		rd, rn     int
		a, b, want uint64
	}{
		{0, 0, 3, 7, 10}, // exact Godot instruction, aliased source
		{1, 0, ^uint64(0), 1, 0},
		{31, 31, 0x8000000000000000, 0x8000000000000000, 0},
		{0, 31, 0x7fffffffffffffff, 1, 0x8000000000000000},
		{17, 9, 0xfedcba9876543210, 0x0123456789abcdef, ^uint64(0)},
		{9, 17, 0, 0, 0},
	}
	var got []byte
	for _, tc := range cases {
		word := uint32(0x5ef1b800 | tc.rn<<5 | tc.rd)
		t.Run(fmt.Sprintf("%08x", word), func(t *testing.T) {
			m := NewMemory()
			var code [4]byte
			binary.LittleEndian.PutUint32(code[:], word)
			if e := m.Map(0x1000, code[:]); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = 0x1000
			for i := range c.V {
				for j := range c.V[i] {
					c.V[i][j] = byte(i + j + 1)
				}
			}
			binary.LittleEndian.PutUint64(c.V[tc.rn][:8], tc.a)
			binary.LittleEndian.PutUint64(c.V[tc.rn][8:], tc.b)
			before := c.V
			c.N, c.Z, c.C, c.VFlag = true, false, true, false
			var want Vector
			binary.LittleEndian.PutUint64(want[:8], tc.want)
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			if c.V[tc.rd] != want {
				t.Fatalf("got %x want %x", c.V[tc.rd], want)
			}
			for i, v := range before {
				if i != tc.rd && c.V[i] != v {
					t.Fatalf("modified V%d", i)
				}
			}
			if !c.N || c.Z || !c.C || c.VFlag {
				t.Fatal("NZCV modified")
			}
			got = append(got, c.V[tc.rd][:]...)
		})
	}
	if len(got) != 96 {
		t.Fatalf("result bytes %d", len(got))
	}
	if path := os.Getenv("APKC_N156_SCALAR_ADDP_ORACLE"); path != "" {
		want, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("QEMU mismatch: %x != %x", got, want)
		}
	}
}

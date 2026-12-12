package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestN115SIMDPopcountAndWideningSum(t *testing.T) {
	cases := []struct {
		name      string
		word      uint32
		rd, rn    int
		src, want Vector
	}{
		{"Godot CNT alias 8B", 0x0e205800, 0, 0, Vector{0, 1, 3, 7, 15, 31, 127, 255, 255, 255, 255, 255, 255, 255, 255, 255}, Vector{0, 1, 2, 3, 4, 5, 7, 8}},
		{"CNT 16B", 0x4e205883, 3, 4, Vector{0, 1, 3, 7, 15, 31, 63, 127, 255, 128, 64, 32, 16, 8, 4, 2}, Vector{0, 1, 2, 3, 4, 5, 6, 7, 8, 1, 1, 1, 1, 1, 1, 1}},
		{"Godot UADDLV alias 8B", 0x2e303800, 0, 0, Vector{0, 1, 2, 3, 4, 5, 7, 8, 255, 255}, Vector{30}},
		{"UADDLV 16B", 0x6e303841, 1, 2, Vector{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}, Vector{0xf0, 0x0f}},
		{"UADDLV 4H", 0x2e703883, 3, 4, Vector{255, 255, 255, 255, 255, 255, 255, 255, 255}, Vector{0xfc, 0xff, 3}},
		{"UADDLV 8H", 0x6e7038c5, 5, 6, Vector{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}, Vector{0xf8, 0xff, 7}},
		{"UADDLV 4S", 0x6eb03907, 7, 8, Vector{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}, Vector{0xfc, 0xff, 0xff, 0xff, 3}},
		{"SADDLV 8B", 0x0e303949, 9, 10, Vector{0x80, 0xff, 0x7f, 1, 0xfe, 2, 0, 0, 127}, Vector{0xff, 0xff}},
		{"SADDLV 16B", 0x4e30398b, 11, 12, Vector{128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128}, Vector{0, 0xf8}},
		{"SADDLV 4H", 0x0e7039cd, 13, 14, Vector{0, 128, 0, 128, 0, 128, 0, 128, 255}, Vector{0, 0, 0xfe, 0xff}},
		{"SADDLV 8H", 0x4e703a0f, 15, 16, Vector{0, 128, 0, 128, 0, 128, 0, 128, 0, 128, 0, 128, 0, 128, 0, 128}, Vector{0, 0, 0xfc, 0xff}},
		{"SADDLV 4S", 0x4eb03a51, 17, 18, Vector{0, 0, 0, 128, 0, 0, 0, 128, 0, 0, 0, 128, 0, 0, 0, 128}, Vector{0, 0, 0, 0, 0xfe, 0xff, 0xff, 0xff}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMemory()
			var code [4]byte
			binary.LittleEndian.PutUint32(code[:], tc.word)
			if e := m.Map(0x1000, code[:]); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = 0x1000
			c.V[tc.rd] = Vector{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}
			c.V[tc.rn] = tc.src
			c.N, c.C = true, true
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			if c.V[tc.rd] != tc.want {
				t.Fatalf("got %x want %x", c.V[tc.rd], tc.want)
			}
			if !c.N || !c.C || c.Z || c.VFlag {
				t.Fatal("NZCV changed")
			}
		})
	}
}

package nativearm64

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestAArch64AdvSIMDUMOV(t *testing.T) {
	cases := []struct {
		name        string
		elementSize int
		lane        int
	}{
		{name: "byte lane", elementSize: 1, lane: 3},
		{name: "halfword lane", elementSize: 2, lane: 1},
		{name: "word lane", elementSize: 4, lane: 1},
		{name: "doubleword lane", elementSize: 8, lane: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const entry = uint64(0x1000)
			imm5 := tc.elementSize | tc.lane<<(1+trailingZeros(tc.elementSize))
			base := uint32(0x0e003c00) // W destination for B/H/S lanes.
			if tc.elementSize == 8 {
				base = 0x4e003c00 // X destination for D lanes.
			}
			word := base | uint32(imm5<<16) | (1 << 5) // MOV X0/W0, V1.T[lane]
			code := make([]byte, 4)
			binary.LittleEndian.PutUint32(code, word)
			memory := NewMemory()
			if err := memory.Map(entry, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			cpu.PC = entry
			cpu.X[0] = math.MaxUint64
			for i := range cpu.V[1] {
				cpu.V[1][i] = byte(0x81 + i*13)
			}
			want := vectorLane(cpu.V[1], tc.lane*tc.elementSize, tc.elementSize)
			if tc.elementSize < 8 {
				want = uint64(uint32(want))
			}
			if err := cpu.step(); err != nil {
				t.Fatal(err)
			}
			if cpu.X[0] != want {
				t.Fatalf("UMOV result = %#x, want %#x", cpu.X[0], want)
			}
		})
	}
}

func trailingZeros(value int) int {
	zeros := 0
	for value&1 == 0 {
		zeros++
		value >>= 1
	}
	return zeros
}

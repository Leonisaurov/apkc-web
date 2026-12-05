package nativearm64

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestAArch64AdvSIMDAddByLane(t *testing.T) {
	cases := []struct {
		name        string
		elementSize int
		vectorBytes int
	}{
		{name: "8-bit lanes", elementSize: 1, vectorBytes: 16},
		{name: "16-bit lanes", elementSize: 2, vectorBytes: 16},
		{name: "32-bit lanes", elementSize: 4, vectorBytes: 16},
		{name: "64-bit lanes", elementSize: 8, vectorBytes: 16},
		{name: "64-bit container zeros upper half", elementSize: 4, vectorBytes: 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const entry = uint64(0x1000)
			sizeCode := uint32(0)
			for 1<<sizeCode < tc.elementSize {
				sizeCode++
			}
			word := uint32(0x0e208400) | (sizeCode << 22) | (2 << 16) | (1 << 5)
			if tc.vectorBytes == 16 {
				word |= 1 << 30
			}
			code := make([]byte, 4)
			binary.LittleEndian.PutUint32(code, word)
			memory := NewMemory()
			if err := memory.Map(entry, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			cpu.PC = entry
			for i := range cpu.V[1] {
				cpu.V[1][i] = byte(0x80 + i*11)
				cpu.V[2][i] = byte(0xf0 - i*9)
			}
			want := Vector{}
			mask := uint64(math.MaxUint64)
			if tc.elementSize < 8 {
				mask = (uint64(1) << (tc.elementSize * 8)) - 1
			}
			for offset := 0; offset < tc.vectorBytes; offset += tc.elementSize {
				value := vectorLane(cpu.V[1], offset, tc.elementSize) + vectorLane(cpu.V[2], offset, tc.elementSize)
				writeVectorLane(&want, offset, tc.elementSize, value&mask)
			}
			if err := cpu.step(); err != nil {
				t.Fatal(err)
			}
			if cpu.V[0] != want {
				t.Fatalf("ADD result = %x, want %x", cpu.V[0], want)
			}
		})
	}
}

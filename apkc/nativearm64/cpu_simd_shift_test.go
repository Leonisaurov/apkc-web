package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestAArch64AdvSIMDShiftLeftImmediate(t *testing.T) {
	cases := []struct {
		name        string
		elementBits uint
		shift       uint
		vectorBytes int
	}{
		{name: "8-bit lanes", elementBits: 8, shift: 3, vectorBytes: 16},
		{name: "16-bit lanes", elementBits: 16, shift: 13, vectorBytes: 16},
		{name: "32-bit lanes", elementBits: 32, shift: 31, vectorBytes: 16},
		{name: "64-bit lanes", elementBits: 64, shift: 63, vectorBytes: 16},
		{name: "64-bit container zeros upper half", elementBits: 8, shift: 3, vectorBytes: 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const entry = uint64(0x1000)
			encodedShift := uint32(tc.elementBits + tc.shift)
			word := uint32(0x0f005400) | (encodedShift << 16) | (1 << 5) // SHL V0, V1, #shift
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
				cpu.V[1][i] = byte(0x91 + i*7)
			}
			want := Vector{}
			elementBytes := int(tc.elementBits / 8)
			mask := ^uint64(0)
			if tc.elementBits < 64 {
				mask = (uint64(1) << tc.elementBits) - 1
			}
			for offset := 0; offset < tc.vectorBytes; offset += elementBytes {
				value := readVectorLane(cpu.V[1], offset, elementBytes)
				writeVectorLane(&want, offset, elementBytes, (value<<tc.shift)&mask)
			}
			if err := cpu.step(); err != nil {
				t.Fatal(err)
			}
			if cpu.V[0] != want {
				t.Fatalf("SHL result = %x, want %x", cpu.V[0], want)
			}
		})
	}
}

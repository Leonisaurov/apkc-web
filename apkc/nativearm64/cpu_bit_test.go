package nativearm64

import (
	"encoding/binary"
	"math/bits"
	"testing"
)

func TestAArch64RBIT(t *testing.T) {
	for _, tc := range []struct {
		name  string
		word  uint32
		input uint64
		want  uint64
	}{
		{name: "X", word: 0xdac00000 | (1 << 5), input: 0x0123456789abcdef, want: bits.Reverse64(0x0123456789abcdef)},
		{name: "W zero extends", word: 0x5ac00000 | (1 << 5), input: 0xfeedface01234567, want: uint64(bits.Reverse32(0x01234567))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const entry = uint64(0x1000)
			code := make([]byte, 4)
			binary.LittleEndian.PutUint32(code, tc.word)
			memory := NewMemory()
			if err := memory.Map(entry, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			cpu.PC = entry
			cpu.X[1] = tc.input
			if err := cpu.step(); err != nil {
				t.Fatal(err)
			}
			if cpu.X[0] != tc.want {
				t.Fatalf("RBIT result = %#x, want %#x", cpu.X[0], tc.want)
			}
		})
	}
}

package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestAArch64AdvSIMDBitwiseLogic(t *testing.T) {
	for _, op := range []struct {
		name string
		base uint32
		fn   func(byte, byte) byte
	}{
		{name: "AND", base: 0x0e201c00, fn: func(a, b byte) byte { return a & b }},
		{name: "ORR", base: 0x0ea01c00, fn: func(a, b byte) byte { return a | b }},
		{name: "EOR", base: 0x2e201c00, fn: func(a, b byte) byte { return a ^ b }},
	} {
		for _, vectorBytes := range []int{8, 16} {
			t.Run(op.name+map[int]string{8: "/64-bit", 16: "/128-bit"}[vectorBytes], func(t *testing.T) {
				const entry = uint64(0x1000)
				word := op.base | (2 << 16) | (1 << 5)
				if vectorBytes == 16 {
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
					cpu.V[1][i] = byte(0x11 + i)
					cpu.V[2][i] = byte(0x80 + i*3)
				}
				var want Vector
				for i := 0; i < vectorBytes; i++ {
					want[i] = op.fn(cpu.V[1][i], cpu.V[2][i])
				}
				if err := cpu.step(); err != nil {
					t.Fatal(err)
				}
				if cpu.V[0] != want {
					t.Fatalf("%s result = %x, want %x", op.name, cpu.V[0], want)
				}
			})
		}
	}
}

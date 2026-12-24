package nativearm64

import (
	"encoding/binary"
	"math/big"
	"math/bits"
	"testing"
)

func TestAArch64MultiplyHighInstructions(t *testing.T) {
	cases := []struct {
		name  string
		base  uint32
		want  func(uint64, uint64) uint64
		pairs [][2]uint64
	}{
		{
			name: "UMULH",
			base: 0x9bc00000,
			want: func(left, right uint64) uint64 {
				high, _ := bits.Mul64(left, right)
				return high
			},
			pairs: [][2]uint64{
				{0, ^uint64(0)},
				{1, ^uint64(0)},
				{^uint64(0), ^uint64(0)},
				{0xaaaaaaaaaaaaaaaa, 0x8000000000000000},
			},
		},
		{
			name: "SMULH",
			base: 0x9b400000,
			want: func(left, right uint64) uint64 {
				l := big.NewInt(int64(left))
				r := big.NewInt(int64(right))
				product := new(big.Int).Mul(l, r)
				product.Rsh(product, 64)
				return uint64(product.Int64())
			},
			pairs: [][2]uint64{
				{0, ^uint64(0)},
				{^uint64(0), ^uint64(0)},
				{0x8000000000000000, 2},
				{0x7fffffffffffffff, 0x7fffffffffffffff},
				{0xaaaaaaaaaaaaaaaa, 0x8000000000000000},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, pair := range tc.pairs {
				got := runMultiplyHigh(t, tc.base, pair[0], pair[1])
				if want := tc.want(pair[0], pair[1]); got != want {
					t.Fatalf("%s(%#x, %#x) = %#x, want %#x", tc.name, pair[0], pair[1], got, want)
				}
			}
		})
	}
}

func runMultiplyHigh(t *testing.T, instruction uint32, left, right uint64) uint64 {
	t.Helper()
	const entry = uint64(0x1000)
	code := make([]byte, 12)
	word := instruction | (2 << 16) | (1 << 5) | 3 // X3, X1, X2
	binary.LittleEndian.PutUint32(code[0:4], word)
	binary.LittleEndian.PutUint32(code[4:8], 0xaa0303e0)  // MOV X0, X3
	binary.LittleEndian.PutUint32(code[8:12], 0xd65f03c0) // RET
	memory := NewMemory()
	if err := memory.Map(entry, code); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result, err := cpu.Call(entry, entry+uint64(len(code)), 0x8000, []uint64{0, left, right}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

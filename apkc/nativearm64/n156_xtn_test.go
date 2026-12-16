package nativearm64

import (
	"encoding/binary"
	"fmt"
	"testing"
)

func TestN156SIMDXTN(t *testing.T) {
	for sz := 0; sz < 3; sz++ {
		for q := 0; q < 2; q++ {
			for _, rn := range []int{0, 1} {
				w := uint32(0x0e212800 | sz<<22 | q<<30 | rn<<5)
				t.Run(fmt.Sprintf("%08x", w), func(t *testing.T) {
					m := NewMemory()
					var code [4]byte
					binary.LittleEndian.PutUint32(code[:], w)
					if e := m.Map(0x1000, code[:]); e != nil {
						t.Fatal(e)
					}
					c := NewCPU(m)
					c.PC = 0x1000
					c.N = true
					c.C = true
					c.V[0] = Vector{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
					c.V[1] = Vector{255, 254, 253, 252, 251, 250, 249, 248, 247, 246, 245, 244, 243, 242, 241, 240}
					before := c.V
					var want Vector
					n := 1 << sz
					start := 8 * q
					if q == 1 {
						copy(want[:8], before[0][:8])
					}
					for i := 0; i < 8; i++ {
						want[start+i] = before[rn][2*(i/n)*n+i%n]
					}
					if e := c.step(); e != nil {
						t.Fatal(e)
					}
					if c.V[0] != want || c.V[1] != before[1] || !c.N || !c.C || c.Z || c.VFlag {
						t.Fatalf("result=%x expected=%x or state changed", c.V[0], want)
					}
				})
			}
		}
	}
}

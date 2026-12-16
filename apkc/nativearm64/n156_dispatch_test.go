package nativearm64

import (
	"encoding/binary"
	"testing"
)

// Benchmark a fixed instruction stream representative of the original table
// search loops: integer shift/add/sub/multiply/compare/select and branch.
// No guest instruction is bypassed. The result is checked every iteration.
func BenchmarkN156ScalarDispatch(b *testing.B) {
	// mov w8,#7; mov w15,#0; mov w17,#0; mov w13,#0xffff; ...
	// See the exact assembly in testdata/n156-scalar-dispatch.S.
	words := []uint32{0x528000e8, 0x2a1f03ef, 0x2a1f03f1, 0x529fffed, 0x53067e20, 0x1100aa31, 0x4b080000, 0x1b007c00, 0x6b2d201f, 0x1a8d300d, 0x110005ef, 0x710201ff, 0x54ffff01, 0x2a0d03e0, 0xd65f03c0}
	code := make([]byte, len(words)*4)
	for i, w := range words {
		binary.LittleEndian.PutUint32(code[i*4:], w)
	}
	m := NewMemory()
	if e := m.Map(0x1000, code); e != nil {
		b.Fatal(e)
	}
	c := NewCPU(m)
	c.MaxSteps = 10000
	// Check first, then time repeated identical runs.
	val, _, e := c.CallWithFP(0x1000, 0x2000, 0x3000, nil, nil)
	if e != nil || val != 0 {
		b.Fatal(val, e)
	}
	steps := c.Steps
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, _, e := c.CallWithFP(0x1000, 0x2000, 0x3000, nil, nil)
		if e != nil || v != 0 || c.Steps != steps {
			b.Fatal(v, e, c.Steps, steps)
		}
	}
	b.ReportMetric(float64(b.N)*float64(steps)/b.Elapsed().Seconds()/1e6, "Mguest-insn/s")
}

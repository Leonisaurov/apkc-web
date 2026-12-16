package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

// Original four-instruction WebP predictor, including the load and store.
func TestN156OriginalHalving(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const entry = 0x1ec53cc
	const end = 0x1ec53dc
	code := b[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code) != 0x6e200420 || binary.LittleEndian.Uint32(code[12:]) != 0x3c8105a0 {
		t.Fatal("original block identity changed")
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for sample := 0; sample < 64; sample++ {
		var a, b, residual, want Vector
		for i := 0; i < 16; i++ {
			a[i] = byte(sample*37 + i*19)
			b[i] = byte(sample*11 + i*41)
			residual[i] = byte(sample*29 + i*7)
			want[i] = byte((int(a[i])+int(b[i]))/2) + residual[i]
		}
		t.Run(fmt.Sprint(sample), func(t *testing.T) {
			m := NewMemory()
			if e := m.Map(entry, code); e != nil {
				t.Fatal(e)
			}
			if e := m.Map(0x1000, residual[:]); e != nil {
				t.Fatal(e)
			}
			out := make([]byte, 16)
			if e := m.Map(0x2000, out); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = entry
			c.V[0] = a
			c.V[1] = b
			c.X[12] = 0x1000
			c.X[13] = 0x2000
			for i := 0; i < 4; i++ {
				if e := c.step(); e != nil {
					t.Fatal(e)
				}
			}
			if c.PC != end || c.X[12] != 0x1010 || c.X[13] != 0x2010 || !bytes.Equal(out, want[:]) {
				t.Fatalf("got %x want %x", out, want)
			}
			got = append(got, out...)
		})
		asm.WriteString(" ldr q0,[x19],#16\n ldr q1,[x19],#16\n mov x12,x19\n add x19,x19,#16\n mov x13,x20\n")
		for i := 0; i < len(code); i += 4 {
			fmt.Fprintf(&asm, " .inst %#08x\n", binary.LittleEndian.Uint32(code[i:]))
		}
		asm.WriteString(" mov x20,x13\n")
		for _, v := range []Vector{a, b, residual} {
			fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[:8]), binary.LittleEndian.Uint64(v[8:]))
		}
	}
	t.Logf("original WebP predictor %#x..%#x sha256=%x, %d cases", entry, end, sha256.Sum256(code), len(got)/16)
	checkHalvingOracle(t, "ORIGINAL_HALVING", got, &asm, &data)
}

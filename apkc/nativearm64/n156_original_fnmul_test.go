package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

// Original Godot multiply/negate/conditional-compare block. The caller's
// three FP input registers are supplied; no surrounding object state is mocked.
func TestN156OriginalNegativeMultiplyCompare(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const entry = 0x248f978
	const end = 0x248f988
	code := b[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code[4:]) != 0x1e628822 {
		t.Fatal("original FNMUL offset changed")
	}
	m := NewMemory()
	if e := m.Map(entry, code); e != nil {
		t.Fatal(e)
	}
	inputs := [][3]float64{{0, 2, 3}, {6, 2, 3}, {-6, 2, 3}, {7, 2, 3}, {-7, 2, 3}, {0, -2, 3}, {0, 0, 1}, {math.Copysign(0, -1), -1, 0}, {1, math.Inf(1), 2}, {math.Inf(1), 2, 3}, {math.Float64frombits(1), 1, 2}, {0, 1, -2}}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	flags := func(a, b float64) uint64 {
		switch {
		case math.IsNaN(a) || math.IsNaN(b):
			return 3
		case a < b:
			return 8
		case a == b:
			return 6
		default:
			return 2
		}
	}
	for i, p := range inputs {
		t.Run(fmt.Sprintf("case%d", i), func(t *testing.T) {
			c := NewCPU(m)
			c.PC = entry
			for j, v := range p {
				binary.LittleEndian.PutUint64(c.V[j][:8], math.Float64bits(v))
				fmt.Fprintf(&data, " .quad %#x\n", math.Float64bits(v))
			}
			for j := 0; j < len(code)/4; j++ {
				if e := c.step(); e != nil {
					t.Fatal(e)
				}
			}
			if c.PC != end {
				t.Fatal("unexpected PC", c.PC)
			}
			product := p[1] * p[2]
			neg := math.Float64bits(product) ^ uint64(1)<<63
			wantFlags := flags(product, p[0])
			if wantFlags&8 == 0 {
				wantFlags = flags(math.Float64frombits(neg), p[0])
			} else {
				wantFlags = 0
			}
			f := uint64(0)
			if c.N {
				f |= 8
			}
			if c.Z {
				f |= 4
			}
			if c.C {
				f |= 2
			}
			if c.VFlag {
				f |= 1
			}
			var result [24]byte
			binary.LittleEndian.PutUint64(result[:8], binary.LittleEndian.Uint64(c.V[2][:8]))
			binary.LittleEndian.PutUint64(result[8:16], binary.LittleEndian.Uint64(c.V[3][:8]))
			binary.LittleEndian.PutUint64(result[16:], f)
			if binary.LittleEndian.Uint64(result[:8]) != neg || binary.LittleEndian.Uint64(result[8:16]) != math.Float64bits(product) || f != wantFlags {
				t.Fatalf("got %x flags=%d want product=%x neg=%x flags=%d", result, f, math.Float64bits(product), neg, wantFlags)
			}
			got = append(got, result[:]...)
		})
		asm.WriteString(" ldp d0,d1,[x19],#16\n ldr d2,[x19],#8\n bl original\n stp d2,d3,[x20],#16\n mrs x8,nzcv\n lsr x8,x8,#28\n str x8,[x20],#8\n")
	}
	t.Logf("original arithmetic block %#x..%#x sha256=%x, %d cases, %d instructions", entry, end, sha256.Sum256(code), len(inputs), len(inputs)*len(code)/4)
	if len(got) != 288 {
		t.Fatalf("result length %d", len(got))
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_FNMUL_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("QEMU mismatch: %x != %x", got, want)
		}
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_FNMUL_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.balign 4\noriginal:\n", len(got))
		for _, v := range code {
			fmt.Fprintf(&asm, " .byte %d\n", v)
		}
		fmt.Fprintf(&asm, " ret\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

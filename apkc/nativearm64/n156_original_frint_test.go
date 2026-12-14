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

// Execute the unmodified straight-line arithmetic blocks containing the two
// FRINTX instructions at the observed Godot load barrier. Object writes and
// stack-canary checks outside these blocks are not part of this diagnostic.
func TestN156OriginalScaleRound(t *testing.T) {
	b := loadN156OriginalGodot(t)
	inputs := []float32{0, 0.1, 0.3, 0.5, 0.7, 0.9, 1, -0.5, 100, 50, 150, 255, math.Float32frombits(1), math.Float32frombits(0x80000000)}
	var got []byte
	var asm, data, funcs strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	var steps uint64
	for i, f := range []struct {
		start, end  uint64
		factor      float32
		frintOffset int
	}{{0x13be548, 0x13be55c, 255, 12}, {0x13be578, 0x13be590, math.Float32frombits(0x40233333), 16}} {
		code := b[f.start-0x4000 : f.end-0x4000]
		if binary.LittleEndian.Uint32(code[f.frintOffset:]) != 0x1e274000 {
			t.Fatal("original FRINTX offset changed")
		}
		m := NewMemory()
		if e := m.Map(f.start, code); e != nil {
			t.Fatal(e)
		}
		c := NewCPU(m)
		c.MaxSteps = 32
		fmt.Fprintf(&funcs, ".balign 4\noriginal%d:\n", i)
		for _, v := range code {
			fmt.Fprintf(&funcs, " .byte %d\n", v)
		}
		funcs.WriteString(" ret\n")
		for j, v := range inputs {
			t.Run(fmt.Sprintf("scale%d/%d", i, j), func(t *testing.T) {
				_, bits, e := c.CallWithFP(f.start, f.end, 0x20000, nil, []ScalarFloatArgument{Float32Argument(v)})
				if e != nil {
					t.Fatal(e)
				}
				rounded := math.RoundToEven(float64(v * f.factor))
				want := uint64(int64(rounded))
				if c.X[8] != want {
					t.Fatalf("x8=%#x want %#x", c.X[8], want)
				}
				if uint32(bits) != math.Float32bits(float32(rounded)) {
					t.Fatalf("s0=%#x want %#x", bits, math.Float32bits(float32(rounded)))
				}
				var p [16]byte
				binary.LittleEndian.PutUint64(p[:8], c.X[8])
				binary.LittleEndian.PutUint64(p[8:], bits)
				got = append(got, p[:]...)
				steps += c.Steps
			})
			fmt.Fprintf(&asm, " ldr s0,[x19],#4\n bl original%d\n str x8,[x20],#8\n str d0,[x20],#8\n", i)
			fmt.Fprintf(&data, " .word %#x\n", math.Float32bits(v))
		}
		t.Logf("original block %#x..%#x sha256=%x", f.start, f.end, sha256.Sum256(code))
	}
	t.Logf("%d original cases, %d instructions", len(got)/16, steps)
	if len(got) != 448 {
		t.Fatalf("result bytes %d", len(got))
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_SCALE_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("QEMU mismatch: %x != %x", got, want)
		}
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_SCALE_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n%s.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), funcs.String(), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

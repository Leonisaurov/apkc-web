package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

// FRINTI and FRINTX use nearest-even with default FPCR. FPSR is not
// modeled; this test compares result registers, not exception status.
func TestN156FRINTCurrent(t *testing.T) {
	type pair struct{ in, out float64 }
	pairs := []pair{{-2.5, -2}, {-1.5, -2}, {-0.5, math.Copysign(0, -1)}, {0.5, 0}, {1.5, 2}, {2.5, 2}, {3.5, 4}, {-2.1, -2}, {2.9, 3}, {math.Copysign(0, -1), math.Copysign(0, -1)}, {math.Inf(1), math.Inf(1)}, {math.Inf(-1), math.Inf(-1)}}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	for _, op := range []struct {
		name           string
		scalar, vector uint32
	}{{"frintx", 0x1e274000, 0x2e219800}, {"frinti", 0x1e27c000, 0x2ea19800}} {
		for _, form := range []struct {
			bits        uint32
			width, size int
			name        string
			scalar      bool
		}{{0, 4, 4, "s", true}, {0x400000, 8, 8, "d", true}, {0, 4, 8, "2s", false}, {0x40000000, 4, 16, "4s", false}, {0x40400000, 8, 16, "2d", false}} {
			var vals [][2]uint64
			for _, p := range pairs {
				if form.width == 4 {
					vals = append(vals, [2]uint64{uint64(math.Float32bits(float32(p.in))), uint64(math.Float32bits(float32(p.out)))})
				} else {
					vals = append(vals, [2]uint64{math.Float64bits(p.in), math.Float64bits(p.out)})
				}
			}
			if form.width == 4 {
				vals = append(vals, [2]uint64{1, 0}, [2]uint64{0x80000001, 0x80000000}, [2]uint64{0x7f800123, 0x7fc00123}, [2]uint64{0xffc00456, 0xffc00456}, [2]uint64{0x7f7fffff, 0x7f7fffff})
			} else {
				vals = append(vals, [2]uint64{1, 0}, [2]uint64{0x8000000000000001, 0x8000000000000000}, [2]uint64{0x7ff0000000000123, 0x7ff8000000000123}, [2]uint64{0xfff8000000000456, 0xfff8000000000456}, [2]uint64{0x7fefffffffffffff, 0x7fefffffffffffff})
			}
			for i := range vals {
				for _, rd := range []int{0, 31} {
					base := op.vector
					if form.scalar {
						base = op.scalar
					}
					word := base | form.bits | uint32(rd)
					var in, want Vector
					for off := 0; off < 16; off += form.width {
						p := vals[(i+off/form.width)%len(vals)]
						writeVectorLane(&in, off, form.width, p[0])
						if off < form.size {
							writeVectorLane(&want, off, form.width, p[1])
						}
					}
					t.Run(fmt.Sprintf("%08x/%d", word, i), func(t *testing.T) {
						m := NewMemory()
						var code [4]byte
						binary.LittleEndian.PutUint32(code[:], word)
						if e := m.Map(0x1000, code[:]); e != nil {
							t.Fatal(e)
						}
						c := NewCPU(m)
						c.PC = 0x1000
						c.V[0] = in
						for j := range c.V[31] {
							c.V[31][j] = 255
						}
						before := c.V
						c.N, c.Z, c.C, c.VFlag = true, false, true, false
						if e := c.step(); e != nil {
							t.Fatal(e)
						}
						if c.V[rd] != want {
							t.Fatalf("got %x want %x", c.V[rd], want)
						}
						for j, v := range before {
							if j != rd && c.V[j] != v {
								t.Fatalf("V%d changed", j)
							}
						}
						if !c.N || c.Z || !c.C || c.VFlag {
							t.Fatal("NZCV changed")
						}
						got = append(got, c.V[rd][:]...)
					})
					reg := func(n int) string {
						if form.scalar {
							return fmt.Sprintf("%s%d", form.name, n)
						}
						return fmt.Sprintf("v%d.%s", n, form.name)
					}
					fmt.Fprintf(&asm, " ldr q0,[x19],#16\n movi v31.16b,#255\n %s %s,%s\n str q%d,[x20],#16\n", op.name, reg(rd), reg(0), rd)
					fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(in[:8]), binary.LittleEndian.Uint64(in[8:]))
				}
			}
		}
	}
	if len(got) != 5440 {
		t.Fatalf("result length %d", len(got))
	}
	if p := os.Getenv("APKC_N156_FRINT_CURRENT_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("QEMU output differs")
		}
	}
	if p := os.Getenv("APKC_N156_FRINT_CURRENT_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

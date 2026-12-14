package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestN156IntegerCompare(t *testing.T) {
	type operation struct {
		base      uint32
		name, rel string
		zero      bool
	}
	ops := []operation{{0x2e208c00, "cmeq", "eq", false}, {0x0e203c00, "cmge", "ge", false}, {0x0e203400, "cmgt", "gt", false}, {0x2e203400, "cmhi", "hi", false}, {0x2e203c00, "cmhs", "hs", false}, {0x0e208c00, "cmtst", "tst", false}, {0x0e209800, "cmeq", "eq", true}, {0x2e208800, "cmge", "ge", true}, {0x0e208800, "cmgt", "gt", true}, {0x2e209800, "cmle", "le", true}, {0x0e20a800, "cmlt", "lt", true}}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	for _, o := range ops {
		for _, f := range []struct {
			bits        uint32
			width, size int
			name        string
			scalar      bool
		}{{0x50c00000, 8, 8, "d", true}, {0, 1, 8, "8b", false}, {0x40000000, 1, 16, "16b", false}, {0x00400000, 2, 8, "4h", false}, {0x40400000, 2, 16, "8h", false}, {0x00800000, 4, 8, "2s", false}, {0x40800000, 4, 16, "4s", false}, {0x40c00000, 8, 16, "2d", false}} {
			sign := uint64(1) << uint(f.width*8-1)
			max := sign | (sign - 1)
			pairs := [][2]uint64{{0, 0}, {0, 1}, {1, 0}, {max, 0}, {sign, 0}, {max, sign}, {sign, max}, {max, max}, {sign - 1, sign}, {sign, sign - 1}, {0x55, 0xaa}, {0x33, 0x11}}
			for i := range pairs {
				for _, regs := range [][3]int{{0, 0, 1}, {1, 0, 1}, {16, 0, 4}} {
					rd, rn, rm := regs[0], regs[1], regs[2]
					word := o.base | f.bits | uint32(rd|rn<<5)
					if !o.zero {
						word |= uint32(rm << 16)
					}
					var a, b, want Vector
					for off := 0; off < 16; off += f.width {
						p := pairs[(i+off/f.width)%len(pairs)]
						x, y := p[0], p[1]
						writeVectorLane(&a, off, f.width, x)
						writeVectorLane(&b, off, f.width, y)
						if o.zero {
							y = 0
						}
						sx, sy := x^sign, y^sign
						yes := false
						switch o.rel {
						case "eq":
							yes = x == y
						case "ge":
							yes = sx >= sy
						case "gt":
							yes = sx > sy
						case "le":
							yes = sx <= sy
						case "lt":
							yes = sx < sy
						case "hi":
							yes = x > y
						case "hs":
							yes = x >= y
						case "tst":
							yes = x&y != 0
						}
						if yes && off < f.size {
							writeVectorLane(&want, off, f.width, max)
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
						c.V[rn] = a
						c.V[rm] = b
						for j := range c.V[16] {
							c.V[16][j] = 255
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
						if f.scalar {
							return fmt.Sprintf("d%d", n)
						}
						return fmt.Sprintf("v%d.%s", n, f.name)
					}
					third := reg(rm)
					if o.zero {
						third = "#0"
					}
					fmt.Fprintf(&asm, " ldp q%d,q%d,[x19],#32\n movi v16.16b,#255\n %s %s,%s,%s\n str q%d,[x20],#16\n", rn, rm, o.name, reg(rd), reg(rn), third, rd)
					fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", binary.LittleEndian.Uint64(a[:8]), binary.LittleEndian.Uint64(a[8:]), binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:]))
				}
			}
		}
	}
	if len(got) != 50688 {
		t.Fatalf("result length %d", len(got))
	}
	if p := os.Getenv("APKC_N156_ICOMPARE_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			for i := range got {
				if i >= len(want) || got[i] != want[i] {
					t.Fatalf("QEMU mismatch at byte %d (case %d)", i, i/16)
				}
			}
			t.Fatal("QEMU length differs")
		}
	}
	if p := os.Getenv("APKC_N156_ICOMPARE_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

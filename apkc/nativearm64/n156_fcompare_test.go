package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestN156SIMDFCompare(t *testing.T) {
	// Raw IEEE operands and independently specified ordered relations. 2 means unordered.
	type pair struct {
		a32, b32, a64, b64 uint64
		rel, abs, zero     int
	}
	pairs := []pair{
		{0x3f800000, 0x40000000, 0x3ff0000000000000, 0x4000000000000000, -1, -1, 1},
		{0xc0000000, 0x3f800000, 0xc000000000000000, 0x3ff0000000000000, -1, 1, -1},
		{0x40000000, 0xbf800000, 0x4000000000000000, 0xbff0000000000000, 1, 1, 1},
		{0x80000000, 0, 0x8000000000000000, 0, 0, 0, 0},
		{1, 0x80000001, 1, 0x8000000000000001, 1, 0, 1},
		{0x80000001, 0, 0x8000000000000001, 0, -1, 1, -1},
		{0x7f800000, 0xff800000, 0x7ff0000000000000, 0xfff0000000000000, 1, 0, 1},
		{0xff800000, 0xff800000, 0xfff0000000000000, 0xfff0000000000000, 0, 0, -1},
		{0x7fc00123, 0x3f800000, 0x7ff8000000000123, 0x3ff0000000000000, 2, 2, 2},
		{0x3f800000, 0xff800456, 0x3ff0000000000000, 0xfff0000000000456, 2, 2, 1},
		{0xff800123, 0x7fc00456, 0xfff0000000000123, 0x7ff8000000000456, 2, 2, 2},
		{0xbf800000, 0xbf800000, 0xbff0000000000000, 0xbff0000000000000, 0, 0, -1},
	}
	type operation struct {
		base      uint32
		name, rel string
		abs, zero bool
	}
	ops := []operation{
		{0x0e20e400, "fcmeq", "eq", false, false}, {0x2e20e400, "fcmge", "ge", false, false}, {0x2ea0e400, "fcmgt", "gt", false, false}, {0x2e20ec00, "facge", "ge", true, false}, {0x2ea0ec00, "facgt", "gt", true, false},
		{0x0ea0d800, "fcmeq", "eq", false, true}, {0x2ea0c800, "fcmge", "ge", false, true}, {0x0ea0c800, "fcmgt", "gt", false, true}, {0x2ea0d800, "fcmle", "le", false, true}, {0x0ea0e800, "fcmlt", "lt", false, true},
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	for _, o := range ops {
		for _, f := range []struct {
			bits        uint32
			width, size int
			name        string
		}{{0x50000000, 4, 4, "s"}, {0x50400000, 8, 8, "d"}, {0, 4, 8, "2s"}, {0x40000000, 4, 16, "4s"}, {0x40400000, 8, 16, "2d"}} {
			regs := [][3]int{{0, 0, 1}, {1, 0, 1}, {2, 1, 0}}
			if o.zero {
				regs = regs[:2]
			}
			for i := range pairs {
				for _, r := range regs {
					rd, rn, rm := r[0], r[1], r[2]
					word := o.base | f.bits | uint32(rn<<5|rd)
					if !o.zero {
						word |= uint32(rm << 16)
					}
					var a, b, want Vector
					for off := 0; off < 16; off += f.width {
						p := pairs[(i+off/f.width)%len(pairs)]
						x, y := p.a32, p.b32
						if f.width == 8 {
							x, y = p.a64, p.b64
						}
						writeVectorLane(&a, off, f.width, x)
						writeVectorLane(&b, off, f.width, y)
						rel := p.rel
						if o.abs {
							rel = p.abs
						}
						if o.zero {
							rel = p.zero
						}
						yes := rel != 2 && (o.rel == "eq" && rel == 0 || o.rel == "ge" && rel >= 0 || o.rel == "gt" && rel > 0 || o.rel == "le" && rel <= 0 || o.rel == "lt" && rel < 0)
						if yes && off < f.size {
							writeVectorLane(&want, off, f.width, ^uint64(0))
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
						c.V[2] = Vector{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}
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
						if f.size == f.width {
							return fmt.Sprintf("%s%d", f.name, n)
						}
						return fmt.Sprintf("v%d.%s", n, f.name)
					}
					third := reg(rm)
					if o.zero {
						third = "#0.0"
					}
					fmt.Fprintf(&asm, " ldp q%d,q%d,[x19],#32\n movi v2.16b,#255\n %s %s,%s,%s\n str q%d,[x20],#16\n", rn, rm, o.name, reg(rd), reg(rn), third, rd)
					fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", binary.LittleEndian.Uint64(a[:8]), binary.LittleEndian.Uint64(a[8:]), binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:]))
				}
			}
		}
	}
	if len(got) != 24000 {
		t.Fatalf("result length %d", len(got))
	}
	if p := os.Getenv("APKC_N156_FCOMPARE_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			for i := range got {
				if i >= len(want) || got[i] != want[i] {
					t.Fatalf("QEMU difference at byte %d (case %d)", i, i/16)
				}
			}
			t.Fatal("QEMU length differs")
		}
	}
	if p := os.Getenv("APKC_N156_FCOMPARE_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

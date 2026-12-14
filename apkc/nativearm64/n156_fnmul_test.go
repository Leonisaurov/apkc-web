package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestN156FNMUL(t *testing.T) {
	// Raw expected bits independent of the interpreter implementation.
	single := [][3]uint64{{0x3f800000, 0x40000000, 0xc0000000}, {0xc0000000, 0x40400000, 0x40c00000}, {0x80000000, 0x3f800000, 0}, {0, 0x3f800000, 0x80000000}, {0, 0xbf800000, 0}, {1, 0x40000000, 0x80000002}, {1, 0x3f000000, 0x80000000}, {0x7f7fffff, 0x40000000, 0xff800000}, {0x7f800000, 0xbf800000, 0x7f800000}, {0x7f800000, 0, 0xffc00000}, {0xffc00123, 0x3f800000, 0x7fc00123}, {0x3f800000, 0x7fc00456, 0xffc00456}, {0x7fc00123, 0xff800456, 0x7fc00456}, {0xff800123, 0x7f800456, 0x7fc00123}, {0x3f800001, 0x3f800001, 0xbf800002}, {0xff800000, 0x80000000, 0xffc00000}}
	double := [][3]uint64{{0x3ff0000000000000, 0x4000000000000000, 0xc000000000000000}, {0xc000000000000000, 0x4008000000000000, 0x4018000000000000}, {0x8000000000000000, 0x3ff0000000000000, 0}, {0, 0x3ff0000000000000, 0x8000000000000000}, {0, 0xbff0000000000000, 0}, {1, 0x4000000000000000, 0x8000000000000002}, {1, 0x3fe0000000000000, 0x8000000000000000}, {0x7fefffffffffffff, 0x4000000000000000, 0xfff0000000000000}, {0x7ff0000000000000, 0xbff0000000000000, 0x7ff0000000000000}, {0x7ff0000000000000, 0, 0xfff8000000000000}, {0xfff8000000000123, 0x3ff0000000000000, 0x7ff8000000000123}, {0x3ff0000000000000, 0x7ff8000000000456, 0xfff8000000000456}, {0x7ff8000000000123, 0xfff0000000000456, 0x7ff8000000000456}, {0xfff0000000000123, 0x7ff0000000000456, 0x7ff8000000000123}, {0x3ff0000000000001, 0x3ff0000000000001, 0xbff0000000000002}, {0xfff0000000000000, 0x8000000000000000, 0xfff8000000000000}}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	for _, f := range []struct {
		base  uint32
		width int
		name  string
		pairs [][3]uint64
	}{{0x1e208800, 4, "s", single}, {0x1e608800, 8, "d", double}} {
		for i, p := range f.pairs {
			for _, regs := range [][3]int{{0, 0, 1}, {1, 0, 1}, {31, 0, 1}, {2, 1, 2}} {
				rd, rn, rm := regs[0], regs[1], regs[2]
				word := f.base | uint32(rd|rn<<5|rm<<16)
				var a, b, want Vector
				for j := range a {
					a[j] = 0xa5
					b[j] = 0x5a
				}
				writeVectorLane(&a, 0, f.width, p[0])
				writeVectorLane(&b, 0, f.width, p[1])
				writeVectorLane(&want, 0, f.width, p[2])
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
				fmt.Fprintf(&asm, " ldp q%d,q%d,[x19],#32\n movi v31.16b,#255\n fnmul %s%d,%s%d,%s%d\n str q%d,[x20],#16\n", rn, rm, f.name, rd, f.name, rn, f.name, rm, rd)
				fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", binary.LittleEndian.Uint64(a[:8]), binary.LittleEndian.Uint64(a[8:]), binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:]))
			}
		}
	}
	if len(got) != 2048 {
		t.Fatalf("result length %d", len(got))
	}
	if p := os.Getenv("APKC_N156_FNMUL_ORACLE"); p != "" {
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
	if p := os.Getenv("APKC_N156_FNMUL_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

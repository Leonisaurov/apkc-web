package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestN156FABD(t *testing.T) {
	// Expected raw results are specified independently of host FP arithmetic.
	singles := [][3]uint64{
		{0x3f800000, 0x40000000, 0x3f800000}, {0xc0000000, 0x3f800000, 0x40400000},
		{0x80000000, 0, 0}, {1, 0x80000001, 2}, {0x7f7fffff, 0xff7fffff, 0x7f800000},
		{0x7f800000, 0x7f800000, 0x7fc00000}, {0xff800000, 0x7f800000, 0x7f800000},
		{0xffc00123, 0x3f800000, 0x7fc00123}, {0x3f800000, 0xffc00456, 0x7fc00456},
		{0x7fc00123, 0xff800456, 0x7fc00456}, {0xff800123, 0x7f800456, 0x7fc00123},
		{0x3f800000, 0x33000000, 0x3f800000},
	}
	doubles := [][3]uint64{
		{0x3ff0000000000000, 0x4000000000000000, 0x3ff0000000000000}, {0xc000000000000000, 0x3ff0000000000000, 0x4008000000000000},
		{0x8000000000000000, 0, 0}, {1, 0x8000000000000001, 2}, {0x7fefffffffffffff, 0xffefffffffffffff, 0x7ff0000000000000},
		{0x7ff0000000000000, 0x7ff0000000000000, 0x7ff8000000000000}, {0xfff0000000000000, 0x7ff0000000000000, 0x7ff0000000000000},
		{0xfff8000000000123, 0x3ff0000000000000, 0x7ff8000000000123}, {0x3ff0000000000000, 0xfff8000000000456, 0x7ff8000000000456},
		{0x7ff8000000000123, 0xfff0000000000456, 0x7ff8000000000456}, {0xfff0000000000123, 0x7ff0000000000456, 0x7ff8000000000123},
		{0x3ff0000000000000, 0x3c90000000000000, 0x3ff0000000000000},
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	for _, form := range []struct {
		base        uint32
		width, size int
		name        string
	}{
		{0x7ea0d400, 4, 4, "s"}, {0x7ee0d400, 8, 8, "d"}, {0x2ea0d400, 4, 8, "2s"}, {0x6ea0d400, 4, 16, "4s"}, {0x6ee0d400, 8, 16, "2d"},
	} {
		pairs := singles
		if form.width == 8 {
			pairs = doubles
		}
		for i := range pairs {
			for _, r := range [][3]int{{0, 0, 1}, {1, 0, 1}, {31, 0, 1}} {
				rd, rn, rm := r[0], r[1], r[2]
				word := form.base | uint32(rm<<16|rn<<5|rd)
				var a, b, want Vector
				for off := 0; off < 16; off += form.width {
					p := pairs[(i+off/form.width)%len(pairs)]
					writeVectorLane(&a, off, form.width, p[0])
					writeVectorLane(&b, off, form.width, p[1])
					if off < form.size {
						writeVectorLane(&want, off, form.width, p[2])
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
					c.V[31] = Vector{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}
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
					if form.size == form.width {
						return fmt.Sprintf("%s%d", form.name, n)
					}
					return fmt.Sprintf("v%d.%s", n, form.name)
				}
				fmt.Fprintf(&asm, " ldp q0,q1,[x19],#32\n movi v31.16b,#255\n fabd %s,%s,%s\n str q%d,[x20],#16\n", reg(rd), reg(rn), reg(rm), rd)
				fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", binary.LittleEndian.Uint64(a[:8]), binary.LittleEndian.Uint64(a[8:]), binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:]))
			}
		}
	}
	if len(got) != 2880 {
		t.Fatalf("result length %d", len(got))
	}
	if p := os.Getenv("APKC_N156_FABD_ORACLE"); p != "" {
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
	if p := os.Getenv("APKC_N156_FABD_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

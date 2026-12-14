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

// Expected pairs generated with Python's IEEE binary16/32/64 struct conversions;
// signaling NaNs use the architectural quiet bit and preserve high payload bits.
func TestN156FPResize(t *testing.T) {
	type pair struct{ a, b uint64 }
	n32 := []pair{
		{0x0, 0x0},
		{0x80000000, 0x8000},
		{0x1, 0x0},
		{0x80000001, 0x8000},
		{0x7fffff, 0x0},
		{0x800000, 0x0},
		{0x7f7fffff, 0x7c00},
		{0x7f800000, 0x7c00},
		{0xff800000, 0xfc00},
		{0x7fc12345, 0x7e09},
		{0xff800123, 0xfe00},
		{0x7f800001, 0x7e00},
		{0x3f800000, 0x3c00},
		{0xbf800000, 0xbc00},
		{0x3f801000, 0x3c00},
		{0x3f803000, 0x3c02},
		{0x33000000, 0x0},
		{0x33000001, 0x1},
		{0x33800000, 0x1},
		{0x387fc000, 0x3ff},
		{0x38800000, 0x400},
		{0x477fe000, 0x7bff},
		{0x477ff000, 0x7c00},
		{0xc77ff000, 0xfc00},
		{0x0, 0x0},
		{0x80000000, 0x8000},
		{0x1, 0x0},
		{0x80000001, 0x8000},
		{0x7fffff, 0x0},
		{0x800000, 0x0},
		{0x7f7fffff, 0x7c00},
		{0x7f800000, 0x7c00},
	}
	n64 := []pair{
		{0x0, 0x0},
		{0x8000000000000000, 0x80000000},
		{0x1, 0x0},
		{0x8000000000000001, 0x80000000},
		{0xfffffffffffff, 0x0},
		{0x10000000000000, 0x0},
		{0x7fefffffffffffff, 0x7f800000},
		{0x7ff0000000000000, 0x7f800000},
		{0xfff0000000000000, 0xff800000},
		{0x7ff8123456789abc, 0x7fc091a2},
		{0xfff0000012345678, 0xffc00000},
		{0x7ff0000000000001, 0x7fc00000},
		{0x3ff0000000000000, 0x3f800000},
		{0xbff0000000000000, 0xbf800000},
		{0x3ff0000010000000, 0x3f800000},
		{0x3ff0000030000000, 0x3f800002},
		{0x3690000000000000, 0x0},
		{0x3690000000000001, 0x1},
		{0x36a0000000000000, 0x1},
		{0x380fffffc0000000, 0x7fffff},
		{0x3810000000000000, 0x800000},
		{0x47efffffe0000000, 0x7f7fffff},
		{0x47effffff0000000, 0x7f800000},
		{0xc7effffff0000000, 0xff800000},
		{0x0, 0x0},
		{0x8000000000000000, 0x80000000},
		{0x1, 0x0},
		{0x8000000000000001, 0x80000000},
		{0xfffffffffffff, 0x0},
		{0x10000000000000, 0x0},
		{0x7fefffffffffffff, 0x7f800000},
		{0x7ff0000000000000, 0x7f800000},
	}
	l16 := []pair{
		{0x0, 0x0},
		{0x8000, 0x80000000},
		{0x1, 0x33800000},
		{0x8001, 0xb3800000},
		{0x3ff, 0x387fc000},
		{0x400, 0x38800000},
		{0x7bff, 0x477fe000},
		{0x7c00, 0x7f800000},
		{0xfc00, 0xff800000},
		{0x7e00, 0x7fc00000},
		{0xfe01, 0xffc02000},
		{0x7c01, 0x7fc02000},
		{0x3c00, 0x3f800000},
		{0xbc00, 0xbf800000},
		{0x3555, 0x3eaaa000},
		{0x7fff, 0x7fffe000},
		{0x0, 0x0},
		{0x8000, 0x80000000},
		{0x1, 0x33800000},
		{0x8001, 0xb3800000},
		{0x3ff, 0x387fc000},
		{0x400, 0x38800000},
		{0x7bff, 0x477fe000},
		{0x7c00, 0x7f800000},
		{0xfc00, 0xff800000},
		{0x7e00, 0x7fc00000},
		{0xfe01, 0xffc02000},
		{0x7c01, 0x7fc02000},
		{0x3c00, 0x3f800000},
		{0xbc00, 0xbf800000},
		{0x3555, 0x3eaaa000},
		{0x7fff, 0x7fffe000},
	}
	l32 := []pair{
		{0x0, 0x0},
		{0x80000000, 0x8000000000000000},
		{0x1, 0x36a0000000000000},
		{0x80000001, 0xb6a0000000000000},
		{0x7fffff, 0x380fffffc0000000},
		{0x800000, 0x3810000000000000},
		{0x7f7fffff, 0x47efffffe0000000},
		{0x7f800000, 0x7ff0000000000000},
		{0xff800000, 0xfff0000000000000},
		{0x7fc12345, 0x7ff82468a0000000},
		{0xff800123, 0xfff8002460000000},
		{0x7f800001, 0x7ff8000020000000},
		{0x3f800000, 0x3ff0000000000000},
		{0xbf800000, 0xbff0000000000000},
		{0x3f801000, 0x3ff0020000000000},
		{0x3f803000, 0x3ff0060000000000},
		{0x33000000, 0x3e60000000000000},
		{0x33000001, 0x3e60000020000000},
		{0x33800000, 0x3e70000000000000},
		{0x387fc000, 0x3f0ff80000000000},
		{0x38800000, 0x3f10000000000000},
		{0x477fe000, 0x40effc0000000000},
		{0x477ff000, 0x40effe0000000000},
		{0xc77ff000, 0xc0effe0000000000},
		{0x0, 0x0},
		{0x80000000, 0x8000000000000000},
		{0x1, 0x36a0000000000000},
		{0x80000001, 0xb6a0000000000000},
		{0x7fffff, 0x380fffffc0000000},
		{0x800000, 0x3810000000000000},
		{0x7f7fffff, 0x47efffffe0000000},
		{0x7f800000, 0x7ff0000000000000},
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for _, f := range []struct {
		name          string
		word          uint32
		wide          int
		narrow, upper bool
		src, dst      string
		pairs         []pair
	}{
		{"fcvtn", 0x0e216800, 4, true, false, "4s", "4h", n32}, {"fcvtn2", 0x4e216800, 4, true, true, "4s", "8h", n32},
		{"fcvtn", 0x0e616800, 8, true, false, "2d", "2s", n64}, {"fcvtn2", 0x4e616800, 8, true, true, "2d", "4s", n64},
		{"fcvtl", 0x0e217800, 4, false, false, "4h", "4s", l16}, {"fcvtl2", 0x4e217800, 4, false, true, "8h", "4s", l16},
		{"fcvtl", 0x0e617800, 8, false, false, "2s", "2d", l32}, {"fcvtl2", 0x4e617800, 8, false, true, "4s", "2d", l32},
	} {
		for i := 0; i < 32; i++ {
			for _, rd := range []int{0, 1, 31} {
				var src, dst, want Vector
				size := f.wide
				if !f.narrow {
					size /= 2
				}
				for off := 0; off < 16; off += size {
					writeVectorLane(&src, off, size, f.pairs[(i+off/size)%len(f.pairs)].a)
				}
				for j := range dst {
					dst[j] = byte(0xa0 + j)
				}
				if rd == 0 {
					dst = src
				}
				upper := 0
				if f.upper {
					upper = 8
				}
				if f.narrow {
					if f.upper {
						want = dst
					}
					for off := 0; off < 16; off += size {
						writeVectorLane(&want, upper+off/2, size/2, f.pairs[(i+off/size)%len(f.pairs)].b)
					}
				} else {
					for off := 0; off < 8; off += size {
						writeVectorLane(&want, off*2, size*2, f.pairs[(i+(upper+off)/size)%len(f.pairs)].b)
					}
				}
				t.Run(fmt.Sprintf("%08x/%d/%d", f.word, i, rd), func(t *testing.T) {
					m := NewMemory()
					var code [4]byte
					binary.LittleEndian.PutUint32(code[:], f.word|uint32(rd))
					if e := m.Map(0x1000, code[:]); e != nil {
						t.Fatal(e)
					}
					c := NewCPU(m)
					c.PC = 0x1000
					c.V[0] = src
					c.V[rd] = dst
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
							t.Fatal("other register modified", j)
						}
					}
					if !c.N || c.Z || !c.C || c.VFlag {
						t.Fatal("NZCV modified")
					}
					got = append(got, c.V[rd][:]...)
				})
				fmt.Fprintf(&asm, " ldr q0,[x19],#16\n ldr q%d,[x19],#16\n %s v%d.%s,v0.%s\n str q%d,[x20],#16\n", rd, f.name, rd, f.dst, f.src, rd)
				fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", binary.LittleEndian.Uint64(src[:8]), binary.LittleEndian.Uint64(src[8:]), binary.LittleEndian.Uint64(dst[:8]), binary.LittleEndian.Uint64(dst[8:]))
			}
		}
	}
	checkResizeOracle(t, "FP_RESIZE", got, asm.String(), data.String())
}

func checkResizeOracle(t *testing.T, tag string, got []byte, asm, data string) {
	if p := os.Getenv("APKC_N156_" + tag + "_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(want, got) {
			t.Fatal("QEMU mismatch")
		}
	}
	if p := os.Getenv("APKC_N156_" + tag + "_ASM"); p != "" {
		asm += fmt.Sprintf(" mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data, len(got))
		if e := os.WriteFile(p, []byte(asm), 0644); e != nil {
			t.Fatal(e)
		}
	}
	t.Logf("%d oracle bytes", len(got))
}

func TestN156OriginalFPResize(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const entry = 0x11f3a40
	const end = 0x11f3a58
	code := b[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code[8:]) != 0x0e616800 {
		t.Fatal("original FCVTN offset changed")
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	vals := []int64{0, 1, -1, 1023, 1024, -1024, 1 << 24, -1 << 24, 1 << 40, -1 << 40, math.MaxInt64, math.MinInt64}
	for i := 0; i < 32; i++ {
		a, b := vals[i%len(vals)], vals[(i+3)%len(vals)]
		scale := float64(i-16) / 8
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := NewMemory()
			if e := m.Map(entry, code); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = entry
			writeVectorLane(&c.V[0], 0, 8, uint64(a))
			writeVectorLane(&c.V[0], 8, 8, uint64(b))
			for j := 0; j < 2; j++ {
				writeVectorLane(&c.V[1], j*4, 4, 0x3c800000)
			}
			writeVectorLane(&c.V[2], 0, 8, math.Float64bits(scale))
			for j := 0; j < len(code)/4; j++ {
				if e := c.step(); e != nil {
					t.Fatal(e)
				}
			}
			var want Vector
			for j, v := range []int64{a, b} {
				f := float32(float64(v>>10)) * float32(1.0/64) * float32(scale)
				writeVectorLane(&want, j*4, 4, uint64(math.Float32bits(f)))
			}
			if c.V[9] != want {
				t.Fatalf("got %x want %x", c.V[9], want)
			}
			got = append(got, c.V[9][:]...)
		})
		fmt.Fprintf(&data, " .quad %#x,%#x,0x3c8000003c800000,0,%#x,0\n", uint64(a), uint64(b), math.Float64bits(scale))
		asm.WriteString(" ldr q0,[x19],#16\n ldr q1,[x19],#16\n ldr q2,[x19],#16\n bl original\n str q9,[x20],#16\n")
	}
	// Branch over the raw original sequence on the way to the exit syscall.
	asm.WriteString(" b finish\n.balign 4\noriginal:\n")
	for _, v := range code {
		fmt.Fprintf(&asm, " .byte %d\n", v)
	}
	asm.WriteString(" ret\nfinish:\n")
	checkResizeOracle(t, "ORIGINAL_FP_RESIZE", got, asm.String(), data.String())
}

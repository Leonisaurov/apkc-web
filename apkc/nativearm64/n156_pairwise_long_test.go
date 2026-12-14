package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
)

func TestN156PairwiseLong(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for _, op := range []struct {
		name string
		bits uint32
		u, a bool
	}{{"saddlp", 0, false, false}, {"uaddlp", 0x20000000, true, false}, {"sadalp", 0x4000, false, true}, {"uadalp", 0x20004000, true, true}} {
		for _, f := range []struct {
			bits        uint32
			width, size int
			src, dst    string
		}{{0, 1, 8, "8b", "4h"}, {0x40000000, 1, 16, "16b", "8h"}, {0x400000, 2, 8, "4h", "2s"}, {0x40400000, 2, 16, "8h", "4s"}, {0x800000, 4, 8, "2s", "1d"}, {0x40800000, 4, 16, "4s", "2d"}} {
			sign := uint64(1) << (8*f.width - 1)
			mask := 2*sign - 1
			values := []uint64{0, 1, mask, sign, sign - 1, 2, mask - 1, sign + 1, 3, 0x55, 0xaa, 0x12, 0x34, 0x56, 0x78, 0x9a}
			mod := new(big.Int).Lsh(big.NewInt(1), uint(16*f.width))
			asInt := func(v uint64) *big.Int {
				b := new(big.Int).SetUint64(v)
				if !op.u && v&sign != 0 {
					b.Sub(b, new(big.Int).SetUint64(2*sign))
				}
				return b
			}
			for i := range values {
				for _, rd := range []int{0, 1, 31} {
					word := uint32(0x0e202800) | op.bits | f.bits | uint32(rd)
					var src, dst, want Vector
					for off := 0; off < 16; off += f.width {
						writeVectorLane(&src, off, f.width, values[(i+off/f.width)%len(values)])
					}
					for j := range dst {
						dst[j] = byte(255 - ((j + i) % 7))
					}
					if rd == 0 {
						dst = src
					}
					for off := 0; off < f.size; off += 2 * f.width {
						v := asInt(readVectorLane(src, off, f.width))
						v.Add(v, asInt(readVectorLane(src, off+f.width, f.width)))
						if op.a {
							v.Add(v, new(big.Int).SetUint64(readVectorLane(dst, off, 2*f.width)))
						}
						v.Mod(v, mod)
						writeVectorLane(&want, off, 2*f.width, v.Uint64())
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
								t.Fatalf("V%d modified", j)
							}
						}
						if !c.N || c.Z || !c.C || c.VFlag {
							t.Fatal("NZCV changed")
						}
						got = append(got, c.V[rd][:]...)
					})
					fmt.Fprintf(&asm, " ldr q0,[x19],#16\n ldr q%d,[x19],#16\n %s v%d.%s,v0.%s\n str q%d,[x20],#16\n", rd, op.name, rd, f.dst, f.src, rd)
					fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", binary.LittleEndian.Uint64(src[:8]), binary.LittleEndian.Uint64(src[8:]), binary.LittleEndian.Uint64(dst[:8]), binary.LittleEndian.Uint64(dst[8:]))
				}
			}
		}
	}
	if len(got) != 18432 {
		t.Fatalf("result bytes %d", len(got))
	}
	if p := os.Getenv("APKC_N156_PAIRWISE_LONG_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("QEMU mismatch")
		}
	}
	if p := os.Getenv("APKC_N156_PAIRWISE_LONG_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

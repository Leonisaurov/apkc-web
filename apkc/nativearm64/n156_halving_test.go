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

func TestN156Halving(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for _, unsigned := range []bool{false, true} {
		for _, operation := range []uint32{0x400, 0x1400, 0x2400} {
			for _, width := range []int{1, 2, 4} {
				bits := uint(width * 8)
				mod := new(big.Int).Lsh(big.NewInt(1), bits)
				mask := uint64(1)<<bits - 1
				half := uint64(1) << (bits - 1)
				values := []uint64{0, 1, 2, 3, half - 1, half, half + 1, mask - 1, mask}
				for _, length := range []int{8, 16} {
					for _, rd := range []int{4, 5, 31} {
						for i, a0 := range values {
							for j, b0 := range values {
								var a, b, want Vector
								for off := 0; off < 16; off += width {
									av, bv := a0, b0
									if off != 0 {
										av = values[(i+off/width)%len(values)]
										bv = values[(j+off/width*3)%len(values)]
									}
									writeVectorLane(&a, off, width, av)
									writeVectorLane(&b, off, width, bv)
									if off >= length {
										continue
									}
									x, y := new(big.Int).SetUint64(av), new(big.Int).SetUint64(bv)
									if !unsigned {
										if av >= half {
											x.Sub(x, mod)
										}
										if bv >= half {
											y.Sub(y, mod)
										}
									}
									if operation == 0x2400 {
										x.Sub(x, y)
									} else {
										x.Add(x, y)
										if operation == 0x1400 {
											x.Add(x, big.NewInt(1))
										}
									}
									x.Div(x, big.NewInt(2))
									x.Mod(x, mod)
									writeVectorLane(&want, off, width, x.Uint64())
								}
								word := uint32(0x0e200000) | operation | uint32(width/2)<<22 | 31<<16 | 5<<5 | uint32(rd)
								if unsigned {
									word |= 1 << 29
								}
								if length == 16 {
									word |= 1 << 30
								}
								t.Run(fmt.Sprintf("%08x/%d/%d", word, i, j), func(t *testing.T) {
									var code [4]byte
									binary.LittleEndian.PutUint32(code[:], word)
									m := NewMemory()
									if e := m.Map(0x1000, code[:]); e != nil {
										t.Fatal(e)
									}
									c := NewCPU(m)
									c.PC = 0x1000
									c.V[5] = a
									c.V[31] = b
									c.QC = true
									c.N = true
									c.C = true
									before := c.V
									if e := c.step(); e != nil {
										t.Fatal(e)
									}
									if c.V[rd] != want || !c.QC || !c.N || !c.C || c.Z || c.VFlag {
										t.Fatalf("got %x want %x; flags changed=%v", c.V[rd], want, !c.QC || !c.N || !c.C || c.Z || c.VFlag)
									}
									for k, v := range before {
										if k != rd && c.V[k] != v {
											t.Fatalf("V%d changed", k)
										}
									}
									got = append(got, c.V[rd][:]...)
								})
								fmt.Fprintf(&asm, " ldr q5,[x19],#16\n ldr q31,[x19],#16\n .inst %#08x\n str q%d,[x20],#16\n", word, rd)
								fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", binary.LittleEndian.Uint64(a[:8]), binary.LittleEndian.Uint64(a[8:]), binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:]))
							}
						}
					}
				}
			}
		}
	}
	if len(got) != 139968 {
		t.Fatalf("matrix length %d", len(got))
	}
	t.Logf("%d cases, %d bytes", len(got)/16, len(got))
	checkHalvingOracle(t, "HALVING", got, &asm, &data)
}

func checkHalvingOracle(t *testing.T, tag string, got []byte, asm, data *strings.Builder) {
	t.Helper()
	if p := os.Getenv("APKC_N156_" + tag + "_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("QEMU mismatch")
		}
		t.Log("QEMU exact match")
	}
	if p := os.Getenv("APKC_N156_" + tag + "_ASM"); p != "" {
		fmt.Fprintf(asm, " mov x0,#1\n adr x1,outputs\n ldr x2,=%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.ltorg\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

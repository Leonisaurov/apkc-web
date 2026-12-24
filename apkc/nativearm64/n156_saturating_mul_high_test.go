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

// The oracle calculates the doubled product in arbitrary precision rather
// than using the implementation's reduced-width integer arithmetic.
func mulHighReference(a, b int64, bits uint, rounded bool) (uint64, bool) {
	x := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	x.Lsh(x, 1)
	if rounded {
		x.Add(x, new(big.Int).Lsh(big.NewInt(1), bits-1))
	}
	x.Rsh(x, bits)
	limit := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), bits-1), big.NewInt(1))
	saturated := x.Cmp(limit) > 0
	if saturated {
		x.Set(limit)
	}
	x.Mod(x, new(big.Int).Lsh(big.NewInt(1), bits))
	return x.Uint64(), saturated
}

func TestN156SaturatingMulHigh(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	count := 0
	for _, rounded := range []bool{false, true} {
		for _, width := range []int{2, 4} {
			bits := uint(width * 8)
			sign := int64(1) << (bits - 1)
			values := []int64{-sign, -sign + 1, -sign / 2, -3, -1, 0, 1, 3, sign / 2, sign - 1}
			size := uint32(width/2) << 22
			for _, length := range []int{width, 8, 16} {
				// -1 selects a vector/scalar register; each valid indexed element follows.
				for index := -1; index < 16/width; index++ {
					rn, rm := 5, 1
					if width == 4 {
						rm = 31
					}
					form := uint32(0x0e20b400)
					if index >= 0 {
						form = 0x0f00c000
						if rounded {
							form |= 0x1000
						}
						if width == 2 {
							form |= uint32(index&1)<<20 | uint32((index>>1)&1)<<21 | uint32(index>>2)<<11
						} else {
							form |= uint32(index&1)<<21 | uint32(index>>1)<<11
						}
					} else if rounded {
						form |= 0x20000000
					}
					if length == width {
						form |= 0x50000000
					} else if length == 16 {
						form |= 0x40000000
					}
					for _, rd := range []int{4, rn, rm} {
						word := form | size | uint32(rm)<<16 | uint32(rn)<<5 | uint32(rd)
						for sample := range values {
							var a, b, want Vector
							for off := 0; off < 16; off += width {
								writeVectorLane(&a, off, width, uint64(values[(sample+off/width)%len(values)]))
								writeVectorLane(&b, off, width, uint64(values[(sample+3*off/width)%len(values)]))
							}
							// Exercise sticky QC in nonsaturating as well as saturating cases.
							initialQC := sample == 5
							qc := initialQC
							for off := 0; off < length; off += width {
								other := off
								if index >= 0 {
									other = index * width
								}
								expected, sat := mulHighReference(signExtend(readVectorLane(a, off, width), bits), signExtend(readVectorLane(b, other, width), bits), bits, rounded)
								writeVectorLane(&want, off, width, expected)
								qc = qc || sat
							}
							t.Run(fmt.Sprintf("%08x/%d", word, sample), func(t *testing.T) {
								m := NewMemory()
								var code [4]byte
								binary.LittleEndian.PutUint32(code[:], word)
								if err := m.Map(0x1000, code[:]); err != nil {
									t.Fatal(err)
								}
								c := NewCPU(m)
								c.PC = 0x1000
								c.V[rn] = a
								c.V[rm] = b
								c.QC = initialQC
								c.N, c.C = true, true
								before := c.V
								if err := c.step(); err != nil {
									t.Fatal(err)
								}
								if c.V[rd] != want || c.QC != qc {
									t.Fatalf("word %08x got %x QC=%v want %x QC=%v", word, c.V[rd], c.QC, want, qc)
								}
								for j, v := range before {
									if j != rd && c.V[j] != v {
										t.Fatalf("V%d modified", j)
									}
								}
								if !c.N || c.Z || !c.C || c.VFlag {
									t.Fatal("NZCV modified")
								}
								got = append(got, c.V[rd][:]...)
								var status [8]byte
								if c.QC {
									binary.LittleEndian.PutUint64(status[:], 1<<27)
								}
								got = append(got, status[:]...)
							})
							fmt.Fprintf(&asm, " ldr q%d,[x19],#16\n ldr q%d,[x19],#16\n", rn, rm)
							if initialQC {
								asm.WriteString(" mov x9,#0x8000000\n msr fpsr,x9\n")
							} else {
								asm.WriteString(" msr fpsr,xzr\n")
							}
							fmt.Fprintf(&asm, " .inst 0x%08x\n str q%d,[x20],#16\n mrs x9,fpsr\n str x9,[x20],#8\n", word, rd)
							fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", binary.LittleEndian.Uint64(a[:8]), binary.LittleEndian.Uint64(a[8:]), binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:]))
							count++
						}
					}
				}
			}
		}
	}
	if len(got) != count*24 || count != 2520 {
		t.Fatalf("unexpected coverage %d/%d", count, len(got))
	}
	t.Logf("%d cases, %d result bytes including FPSR.QC", count, len(got))
	if p := os.Getenv("APKC_N156_MUL_HIGH_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			for i := 0; i < len(got) && i < len(want); i++ {
				if got[i] != want[i] {
					t.Fatalf("QEMU mismatch case %d byte %d: got %x want %x", i/24, i, got[i], want[i])
				}
			}
			t.Fatal("QEMU length mismatch")
		}
		t.Log("QEMU exact match")
	}
	if p := os.Getenv("APKC_N156_MUL_HIGH_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n ldr x2,=%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.ltorg\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

func TestN156MulHighFPSR(t *testing.T) {
	c := NewCPU(NewMemory())
	c.V[1][1] = 0x80
	c.V[2][1] = 0x80
	// Original saturating operation (same opcode, scalar variant), then MRS, MSR.
	if handled, e := c.exec(0x5e62b420, "SQDMULH", 0); !handled || e != nil || !c.QC {
		t.Fatal("saturation", handled, e, c.QC)
	}
	if handled, e := c.exec(0xd53b4423, "MRS", 0); !handled || e != nil || c.X[3] != 1<<27 {
		t.Fatal("FPSR read", handled, e, c.X[3])
	}
	saved := cpuSnapshot(c)
	if handled, e := c.exec(0xd51b443f, "MSR", 0); !handled || e != nil || c.QC {
		t.Fatal("FPSR clear", handled, e, c.QC)
	}
	restoreCPUSnapshot(c, saved)
	if !c.QC {
		t.Fatal("snapshot lost QC")
	}
}

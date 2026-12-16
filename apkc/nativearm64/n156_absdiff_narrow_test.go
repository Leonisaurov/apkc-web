package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"
	"testing"
)

func TestN156AbsDiff(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for _, unsigned := range []bool{false, true} {
		for _, acc := range []bool{false, true} {
			for _, width := range []int{1, 2, 4} {
				bits := uint(width * 8)
				mod := new(big.Int).Lsh(big.NewInt(1), bits)
				half := uint64(1) << (bits - 1)
				mask := half*2 - 1
				values := []uint64{0, 1, 2, 3, half - 1, half, half + 1, mask - 1, mask}
				for _, length := range []int{8, 16} {
					for _, rd := range []int{4, 5, 31} {
						for i, av := range values {
							for j, bv := range values {
								var a, b, old, want Vector
								for off := 0; off < 16; off += width {
									x, y := av, bv
									if off != 0 {
										x = values[(i+off/width)%9]
										y = values[(j+off/width*3)%9]
									}
									writeVectorLane(&a, off, width, x)
									writeVectorLane(&b, off, width, y)
									writeVectorLane(&old, off, width, values[(i+j+off/width)%9])
								}
								if rd == 5 {
									old = a
								} else if rd == 31 {
									old = b
								}
								for off := 0; off < length; off += width {
									u, v := readVectorLane(a, off, width), readVectorLane(b, off, width)
									x, y := new(big.Int).SetUint64(u), new(big.Int).SetUint64(v)
									if !unsigned {
										if u >= half {
											x.Sub(x, mod)
										}
										if v >= half {
											y.Sub(y, mod)
										}
									}
									x.Sub(x, y)
									x.Abs(x)
									if acc {
										x.Add(x, new(big.Int).SetUint64(readVectorLane(old, off, width)))
									}
									x.Mod(x, mod)
									writeVectorLane(&want, off, width, x.Uint64())
								}
								word := uint32(0x0e207400) | uint32(width/2)<<22 | 31<<16 | 5<<5 | uint32(rd)
								if unsigned {
									word |= 1 << 29
								}
								if length == 16 {
									word |= 1 << 30
								}
								if acc {
									word |= 0x800
								}
								t.Run(fmt.Sprintf("%08x/%d/%d", word, i, j), func(t *testing.T) {
									m := NewMemory()
									c := NewCPU(m)
									c.V[rd] = old
									c.V[5] = a
									c.V[31] = b
									c.QC = i == 0
									c.N, c.C = true, true
									before := c.V
									var code [4]byte
									binary.LittleEndian.PutUint32(code[:], word)
									if e := m.Map(0x1000, code[:]); e != nil {
										t.Fatal(e)
									}
									c.PC = 0x1000
									if e := c.step(); e != nil {
										t.Fatal(e)
									}
									if c.V[rd] != want || c.QC != (i == 0) || !c.N || !c.C || c.Z || c.VFlag {
										t.Fatalf("got %x want %x or flags changed", c.V[rd], want)
									}
									for k, v := range before {
										if k != rd && c.V[k] != v {
											t.Fatal("register changed")
										}
									}
									got = append(got, c.V[rd][:]...)
								})
								fmt.Fprintf(&asm, " ldr q%d,[x19],#16\n ldr q5,[x19],#16\n ldr q31,[x19],#16\n .inst %#08x\n str q%d,[x20],#16\n", rd, word, rd)
								for _, v := range []Vector{old, a, b} {
									fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[:8]), binary.LittleEndian.Uint64(v[8:]))
								}
							}
						}
					}
				}
			}
		}
	}
	if len(got) != 93312 {
		t.Fatalf("matrix length %d", len(got))
	}
	t.Logf("%d cases", len(got)/16)
	checkHalvingOracle(t, "ABSDIFF", got, &asm, &data)
}

func TestN156SaturatingNarrow(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for kind, base := range []uint32{0x0e214800, 0x2e212800, 0x2e214800} {
		for _, width := range []int{1, 2, 4} {
			bits := uint(width * 8)
			sourceBits := 2 * bits
			mod := new(big.Int).Lsh(big.NewInt(1), sourceBits)
			sourceSign := uint64(1) << (sourceBits - 1)
			sourceMask := sourceSign*2 - 1
			half := uint64(1) << (bits - 1)
			max := half*2 - 1
			values := []uint64{0, 1, half - 1, half, half + 1, max, max + 1, sourceSign - 1, sourceSign, sourceMask - half, sourceMask - half + 1, sourceMask - 1, sourceMask, sourceSign + 1}
			for _, form := range []uint32{0, 0x40000000, 0x50000000} {
				for _, rd := range []int{4, 5} {
					for sample := range values {
						var src, old, want Vector
						for j := range old {
							old[j] = byte(j*11 + sample*23)
						}
						for off := 0; off < 16; off += width * 2 {
							writeVectorLane(&src, off, width*2, values[(sample+off/(width*2))%len(values)])
						}
						if rd == 5 {
							old = src
						}
						start, length := 0, 8
						if form == 0x40000000 {
							start = 8
							want = old
						} else if form == 0x50000000 {
							length = width
						}
						qc := sample == 0
						for off := 0; off < length; off += width {
							v := readVectorLane(src, off*2, width*2)
							x := new(big.Int).SetUint64(v)
							if kind != 2 && v >= sourceSign {
								x.Sub(x, mod)
							}
							lo, hi := big.NewInt(0), new(big.Int).SetUint64(max)
							if kind == 0 {
								lo = big.NewInt(-int64(half))
								hi = big.NewInt(int64(half) - 1)
							}
							if x.Cmp(lo) < 0 {
								x.Set(lo)
								qc = true
							} else if x.Cmp(hi) > 0 {
								x.Set(hi)
								qc = true
							}
							x.Mod(x, new(big.Int).Lsh(big.NewInt(1), bits))
							writeVectorLane(&want, start+off, width, x.Uint64())
						}
						word := base | form | uint32(width/2)<<22 | 5<<5 | uint32(rd)
						t.Run(fmt.Sprintf("%08x/%d", word, sample), func(t *testing.T) {
							m := NewMemory()
							var code [4]byte
							binary.LittleEndian.PutUint32(code[:], word)
							if e := m.Map(0x1000, code[:]); e != nil {
								t.Fatal(e)
							}
							c := NewCPU(m)
							c.PC = 0x1000
							c.V[rd] = old
							c.V[5] = src
							c.QC = sample == 0
							c.N, c.C = true, true
							before := c.V
							if e := c.step(); e != nil {
								t.Fatal(e)
							}
							if c.V[rd] != want || c.QC != qc || !c.N || !c.C || c.Z || c.VFlag {
								t.Fatalf("got %x QC=%v want %x QC=%v", c.V[rd], c.QC, want, qc)
							}
							for k, v := range before {
								if k != rd && c.V[k] != v {
									t.Fatal("register changed")
								}
							}
							got = append(got, c.V[rd][:]...)
							var flag [8]byte
							if c.QC {
								binary.LittleEndian.PutUint64(flag[:], 1<<27)
							}
							got = append(got, flag[:]...)
						})
						fmt.Fprintf(&asm, " ldr q%d,[x19],#16\n ldr q5,[x19],#16\n", rd)
						if sample == 0 {
							asm.WriteString(" mov x9,#0x8000000\n msr fpsr,x9\n")
						} else {
							asm.WriteString(" msr fpsr,xzr\n")
						}
						fmt.Fprintf(&asm, " .inst %#08x\n str q%d,[x20],#16\n mrs x9,fpsr\n str x9,[x20],#8\n", word, rd)
						for _, v := range []Vector{old, src} {
							fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[:8]), binary.LittleEndian.Uint64(v[8:]))
						}
					}
				}
			}
		}
	}
	if len(got) != 18144 {
		t.Fatalf("matrix length %d", len(got))
	}
	t.Logf("%d cases including FPSR.QC", len(got)/24)
	checkHalvingOracle(t, "SAT_NARROW", got, &asm, &data)
}

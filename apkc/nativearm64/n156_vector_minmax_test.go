package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"testing"
)

// Independent reference using numerical comparisons only for non-NaNs.
func vectorMinMaxReference(a, b uint64, n int, min, numeric bool) uint64 {
	exp, frac, quiet, sign := uint64(0x7ff0000000000000), uint64(0xfffffffffffff), uint64(1<<51), uint64(1<<63)
	if n == 4 {
		exp, frac, quiet, sign = 0x7f800000, 0x7fffff, 1<<22, 1<<31
	}
	nan := func(v uint64) bool { return v&exp == exp && v&frac != 0 }
	if nan(a) && a&quiet == 0 {
		return a | quiet
	}
	if nan(b) && b&quiet == 0 {
		return b | quiet
	}
	if nan(a) {
		if numeric && !nan(b) {
			return b
		}
		return a
	}
	if nan(b) {
		if numeric {
			return a
		}
		return b
	}
	if a&^sign == 0 && b&^sign == 0 {
		if min {
			return a | b
		}
		return a & b
	}
	fa, fb := math.Float64frombits(a), math.Float64frombits(b)
	if n == 4 {
		fa, fb = float64(math.Float32frombits(uint32(a))), float64(math.Float32frombits(uint32(b)))
	}
	if (min && fa <= fb) || (!min && fa >= fb) {
		return a
	}
	return b
}
func TestN156VectorFPMinMax(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adrp x19,inputs\n add x19,x19,:lo12:inputs\n adrp x20,outputs\n add x20,x20,:lo12:outputs\n")
	for _, shape := range []struct {
		width, size int
		flags       uint32
		scalar      bool
	}{{4, 8, 0, false}, {4, 16, 1 << 30, false}, {8, 16, 1<<30 | 1<<22, false}, {4, 4, 0, true}, {8, 8, 1 << 22, true}} {
		n, size := shape.width, shape.size
		vals := []uint64{0, 0x8000000000000000, 0x3ff0000000000000, 0xbff0000000000000, 0x7ff0000000000000, 0xfff0000000000000, 1, 0x8000000000000001, 0x7ff8000000001234, 0xfff8000000004321, 0x7ff0000000000101, 0xfff0000000000202}
		if n == 4 {
			vals = []uint64{0, 0x80000000, 0x3f800000, 0xbf800000, 0x7f800000, 0xff800000, 1, 0x80000001, 0x7fc01234, 0xffc04321, 0x7f800101, 0xff800202}
		}
		for op := 0; op < 4; op++ {
			min, numeric := op&1 != 0, op&2 != 0
			for pair := 0; pair < 2; pair++ {
				if shape.scalar && pair == 0 {
					continue
				}
				for i := range vals {
					for j := range vals {
						for alias := 0; alias < 3; alias++ {
							rd, rn, rm := 7, 8, 9
							if alias == 1 {
								rn = rd
							}
							if alias == 2 {
								rm = rd
							}
							if shape.scalar && alias == 2 {
								continue
							}
							var a, b, want Vector
							for off := 0; off < 16; off += n {
								x, y := i, j
								if off/n%2 == 1 {
									x, y = j, i
								}
								writeVectorLane(&a, off, n, vals[x])
								writeVectorLane(&b, off, n, vals[y])
							}
							w := uint32(0x0e20f400) | shape.flags | uint32(rd|rn<<5|rm<<16)
							if numeric {
								w ^= 0x3000
							}
							if min {
								w |= 1 << 23
							}
							if pair != 0 {
								w |= 1 << 29
							}
							if shape.scalar {
								w = 0x7e30f800 | shape.flags | uint32(rd|rn<<5)
								if numeric {
									w ^= 0x3000
								}
								if min {
									w |= 1 << 23
								}
							}
							calc := func(x, y uint64) uint64 { return vectorMinMaxReference(x, y, n, min, numeric) }
							if shape.scalar {
								writeVectorLane(&want, 0, n, calc(readVectorLane(a, 0, n), readVectorLane(a, n, n)))
							} else if pair != 0 {
								for k := 0; k < size/n; k++ {
									src := a
									if k >= size/n/2 {
										src = b
									}
									off := (k % (size / n / 2)) * 2 * n
									writeVectorLane(&want, k*n, n, calc(readVectorLane(src, off, n), readVectorLane(src, off+n, n)))
								}
							} else {
								for off := 0; off < size; off += n {
									writeVectorLane(&want, off, n, calc(readVectorLane(a, off, n), readVectorLane(b, off, n)))
								}
							}
							var code [4]byte
							binary.LittleEndian.PutUint32(code[:], w)
							m := NewMemory()
							if e := m.Map(0x1000, code[:]); e != nil {
								t.Fatal(e)
							}
							c := NewCPU(m)
							c.PC = 0x1000
							c.V[rn] = a
							c.V[rm] = b
							c.N, c.C, c.QC = true, true, true
							if e := c.step(); e != nil {
								t.Fatalf("word=%08x: %v", w, e)
							}
							if c.V[rd] != want || !c.N || !c.C || !c.QC || c.Z || c.VFlag || (rd != rn && c.V[rn] != a) || (rd != rm && c.V[rm] != b) {
								t.Fatalf("word=%08x i=%d j=%d got=%x want=%x", w, i, j, c.V[rd], want)
							}
							got = append(got, c.V[rd][:]...)
							fmt.Fprintf(&asm, " ldr q%d,[x19],#16\n ldr q%d,[x19],#16\n .inst %#08x\n str q%d,[x20],#16\n", rn, rm, w, rd)
							for _, v := range []Vector{a, b} {
								fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[:8]), binary.LittleEndian.Uint64(v[8:]))
							}
						}
					}
				}
			}
		}
	}
	t.Logf("%d cases, %d bytes", len(got)/16, len(got))
	checkHalvingOracle(t, "VECTOR_MINMAX", got, &asm, &data)
}

func TestN156OriginalVectorFPMinMax(t *testing.T) {
	elf := loadN156OriginalGodot(t)
	const entry = 0x2d16cbc
	code := elf[entry-0x4000 : entry-0x4000+8]
	if binary.LittleEndian.Uint32(code) != 0x0eb0c400 || binary.LittleEndian.Uint32(code[4:]) != 0x0eb0c421 {
		t.Fatal("original instructions changed")
	}
	for i := 0; i < 32; i++ {
		m := NewMemory()
		if e := m.Map(entry, code); e != nil {
			t.Fatal(e)
		}
		c := NewCPU(m)
		c.PC = entry
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				writeVectorLane(&c.V[j], k*4, 4, uint64(math.Float32bits(float32(i+j-k)-16)))
			}
		}
		for k := 0; k < 2; k++ {
			writeVectorLane(&c.V[16], k*4, 4, uint64(math.Float32bits(float32(3-k))))
		}
		a, b, limit := c.V[0], c.V[1], c.V[16]
		if e := c.step(); e != nil {
			t.Fatal(e)
		}
		if e := c.step(); e != nil {
			t.Fatal(e)
		}
		for j, src := range []Vector{a, b} {
			var want Vector
			for k := 0; k < 2; k++ {
				writeVectorLane(&want, k*4, 4, vectorMinMaxReference(readVectorLane(src, k*4, 4), readVectorLane(limit, k*4, 4), 4, true, true))
			}
			if c.V[j] != want {
				t.Fatalf("case %d register %d got=%x want=%x", i, j, c.V[j], want)
			}
		}
	}
	t.Log("32 cases of both original FMINNM instructions")
}

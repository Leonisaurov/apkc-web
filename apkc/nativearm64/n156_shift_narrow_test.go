package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"
	"testing"
)

func TestN156ShiftNarrow(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adrp x19,inputs\n add x19,x19,:lo12:inputs\n adrp x20,outputs\n add x20,x20,:lo12:outputs\n")
	for _, form := range []uint32{0x0f008400, 0x0f008c00, 0x0f009400, 0x0f009c00, 0x2f008400, 0x2f008c00, 0x2f009400, 0x2f009c00} {
		sat := form != 0x0f008400 && form != 0x0f008c00
		unsigned := form&(1<<29) != 0
		signed := sat && (!unsigned || form&0x1000 == 0)
		for _, width := range []int{1, 2, 4} {
			n := width * 8
			for shift := 1; shift <= n; shift++ {
				for _, mode := range []uint32{0, 1 << 30, 0x50000000} {
					if mode == 0x50000000 && !sat {
						continue
					}
					for _, rd := range []int{5, 7} {
						for sample := 0; sample < 8; sample++ {
							var src, old, want Vector
							for i := range old {
								old[i] = byte(0xA0 + i)
							}
							for off := 0; off < 16; off += width * 2 {
								max := bitRangeMask(2 * n)
								vals := []uint64{0, 1, max, max >> 1, (max >> 1) + 1, 1 << uint(shift-1), (uint64(sample*137+off*97) * 0xabcdef123456789) & max, (uint64(1) << uint(n)) - 1}
								v := vals[(sample+off/(2*width))%len(vals)]
								writeVectorLane(&src, off, width*2, v)
							}
							if rd == 5 {
								old = src
							}
							scalar := mode == 0x50000000
							start, length := 0, 8
							if scalar {
								length = width
							} else if mode != 0 {
								start = 8
								want = old
							}
							qc := sample%2 == 1
							expectedQC := qc
							for off := 0; off < length; off += width {
								raw := readVectorLane(src, 2*off, 2*width)
								z := new(big.Int).SetUint64(raw)
								if signed && z.Bit(2*n-1) != 0 {
									z.Sub(z, new(big.Int).Lsh(big.NewInt(1), uint(2*n)))
								}
								if form&0x800 != 0 {
									z.Add(z, new(big.Int).Lsh(big.NewInt(1), uint(shift-1)))
								}
								z.Rsh(z, uint(shift))
								modulus := new(big.Int).Lsh(big.NewInt(1), uint(n))
								if sat {
									lo := big.NewInt(0)
									hi := new(big.Int).Sub(modulus, big.NewInt(1))
									if !unsigned {
										lo.Neg(new(big.Int).Rsh(new(big.Int).Set(modulus), 1))
										hi.Sub(new(big.Int).Neg(lo), big.NewInt(1))
									}
									if z.Cmp(lo) < 0 {
										z.Set(lo)
										expectedQC = true
									} else if z.Cmp(hi) > 0 {
										z.Set(hi)
										expectedQC = true
									}
								}
								z.Mod(z, modulus)
								writeVectorLane(&want, start+off, width, z.Uint64())
							}
							word := form | mode | uint32(2*n-shift)<<16 | 5<<5 | uint32(rd)
							var code [4]byte
							binary.LittleEndian.PutUint32(code[:], word)
							m := NewMemory()
							if e := m.Map(0x1000, code[:]); e != nil {
								t.Fatal(e)
							}
							c := NewCPU(m)
							c.PC = 0x1000
							c.V[5] = src
							c.V[rd] = old
							c.QC = qc
							c.N = true
							c.C = true
							if e := c.step(); e != nil {
								t.Fatal(e)
							}
							if c.V[rd] != want || c.QC != expectedQC || !c.N || !c.C || c.Z || c.VFlag {
								t.Fatalf("%08x sample=%d got=%x want=%x QC=%v want=%v", word, sample, c.V[rd], want, c.QC, expectedQC)
							}
							got = append(got, c.V[rd][:]...)
							var qcBytes [8]byte
							if c.QC {
								binary.LittleEndian.PutUint64(qcBytes[:], 1<<27)
							}
							got = append(got, qcBytes[:]...)
							fmt.Fprintf(&asm, " ldr q5,[x19],#16\n ldr q%d,[x19],#16\n mov x0,#%d\n msr fpsr,x0\n .inst %#08x\n str q%d,[x20],#16\n mrs x0,fpsr\n str x0,[x20],#8\n", rd, map[bool]int{true: 1 << 27}[qc], word, rd)
							for _, v := range []Vector{src, old} {
								fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[:8]), binary.LittleEndian.Uint64(v[8:]))
							}
						}
					}
				}
			}
		}
	}
	t.Logf("%d cases, %d bytes", len(got)/24, len(got))
	checkHalvingOracle(t, "SHIFT_NARROW", got, &asm, &data)
}

func TestN156OriginalShiftNarrow(t *testing.T) {
	elf := loadN156OriginalGodot(t)
	const entry = 0x1406b5c
	const end = 0x1406b94
	code := elf[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code[0x1c:]) != 0x0f3e8421 {
		t.Fatal("original loop identity changed")
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adrp x19,inputs\n add x19,x19,:lo12:inputs\n adrp x20,outputs\n add x20,x20,:lo12:outputs\n sub sp,sp,#256\n")
	for _, n := range []int{8, 16, 24} {
		for sample := 0; sample < 32; sample++ {
			src := make([]byte, n*8)
			dst := make([]byte, n*4)
			want := make([]byte, n*4)
			base := uint64(0x1234000000000000) + uint64(sample)*0x1000
			for i := 0; i < n; i++ {
				delta := uint64(uint32(sample*371+i*137)) * 4
				binary.LittleEndian.PutUint64(src[i*8:], base+delta)
				binary.LittleEndian.PutUint32(want[i*4:], uint32(delta>>2))
			}
			m := NewMemory()
			for a, b := range map[uint64][]byte{entry: code, 0x1000: src, 0x2000: dst} {
				if e := m.Map(a, b); e != nil {
					t.Fatal(e)
				}
			}
			c := NewCPU(m)
			c.PC = entry
			c.X[9] = 0x1020
			c.X[10] = 0x2010
			c.X[11] = uint64(n)
			for i := 0; i < 16; i += 8 {
				binary.LittleEndian.PutUint64(c.V[0][i:], base)
			}
			for steps := 0; c.PC != end; steps++ {
				if steps > 1000 {
					t.Fatal("loop timeout")
				}
				if e := c.step(); e != nil {
					t.Fatal(e)
				}
			}
			if !bytes.Equal(dst, want) || c.X[11] != 0 {
				t.Fatalf("n=%d sample=%d got %x want %x", n, sample, dst, want)
			}
			got = append(got, dst...)
			fmt.Fprintf(&asm, " ldr q0,[x19],#16\n")
			fmt.Fprintf(&data, " .quad %#x,%#x\n", base, base)
			for i := 0; i < len(src); i += 16 {
				fmt.Fprintf(&asm, " ldr q6,[x19],#16\n str q6,[sp,#%d]\n", i)
				fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(src[i:]), binary.LittleEndian.Uint64(src[i+8:]))
			}
			fmt.Fprintf(&asm, " add x9,sp,#32\n add x10,x20,#16\n mov x11,#%d\n", n)
			for i := 0; i < len(code); i += 4 {
				fmt.Fprintf(&asm, " .inst %#08x\n", binary.LittleEndian.Uint32(code[i:]))
			}
			fmt.Fprintf(&asm, " add x20,x20,#%d\n", n*4)
		}
	}
	t.Logf("96 cases, %d bytes, original loop SHA256=%x", len(got), sha256.Sum256(code))
	checkHalvingOracle(t, "ORIGINAL_SHIFT_NARROW", got, &asm, &data)
}

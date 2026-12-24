package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"
	"testing"
)

// Compare every legal shift for each scalar/vector arrangement with an
// unbounded arithmetic oracle, including full-width shifts and aliasing.
func TestN156RoundingShift(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adrp x19,inputs\n add x19,x19,:lo12:inputs\n adrp x20,outputs\n add x20,x20,:lo12:outputs\n")
	for _, shape := range []struct {
		width, n int
		flags    uint32
	}{{1, 8, 0}, {1, 16, 1 << 30}, {2, 8, 0}, {2, 16, 1 << 30}, {4, 8, 0}, {4, 16, 1 << 30}, {8, 16, 1 << 30}, {8, 8, 0x50000000}} {
		width, n := shape.width, shape.n
		laneBits := width * 8
		mask := uint64(1)<<uint(laneBits) - 1
		values := []uint64{0, 1, 2, mask, mask - 1, mask >> 1, (mask >> 1) + 1, (mask >> 1) + 2, 0x5555555555555555 & mask, 0xaaaaaaaaaaaaaaaa & mask}
		for u := 0; u < 2; u++ {
			for acc := 0; acc < 2; acc++ {
				for shift := 1; shift <= laneBits; shift++ {
					for sample := 0; sample < len(values); sample++ {
						for alias := 0; alias < 2; alias++ {
							rd, rn := 7, 8
							if alias != 0 {
								rn = rd
							}
							var old, src, want Vector
							for off := 0; off < 16; off += width {
								writeVectorLane(&old, off, width, values[(sample+off/width+3)%len(values)])
								writeVectorLane(&src, off, width, values[(sample+off/width)%len(values)])
							}
							if alias != 0 {
								old = src
							}
							for off := 0; off < n; off += width {
								val := readVectorLane(src, off, width)
								x := new(big.Int).SetUint64(val)
								if u == 0 && val>>(laneBits-1) != 0 {
									x.Sub(x, new(big.Int).Lsh(big.NewInt(1), uint(laneBits)))
								}
								x.Add(x, new(big.Int).Lsh(big.NewInt(1), uint(shift-1)))
								x.Rsh(x, uint(shift))
								if acc != 0 {
									x.Add(x, new(big.Int).SetUint64(readVectorLane(old, off, width)))
								}
								x.And(x, new(big.Int).SetUint64(mask))
								writeVectorLane(&want, off, width, x.Uint64())
							}
							w := uint32(0x0f002400) | shape.flags | uint32(u<<29) | uint32(acc<<12) | uint32(2*laneBits-shift)<<16 | uint32(rn<<5|rd)
							var code [4]byte
							binary.LittleEndian.PutUint32(code[:], w)
							m := NewMemory()
							if e := m.Map(0x1000, code[:]); e != nil {
								t.Fatal(e)
							}
							c := NewCPU(m)
							c.PC = 0x1000
							c.V[rd] = old
							c.V[rn] = src
							c.N, c.C, c.QC = true, true, true
							if e := c.step(); e != nil {
								t.Fatalf("word=%08x: %v", w, e)
							}
							if c.V[rd] != want || (alias == 0 && c.V[rn] != src) || !c.N || !c.C || !c.QC || c.Z || c.VFlag {
								t.Fatalf("word=%08x got=%x want=%x", w, c.V[rd], want)
							}
							got = append(got, c.V[rd][:]...)
							fmt.Fprintf(&asm, " ldr q7,[x19],#16\n ldr q%d,[x19],#16\n .inst %#08x\n str q7,[x20],#16\n", rn, w)
							for _, v := range []Vector{old, src} {
								fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[:8]), binary.LittleEndian.Uint64(v[8:]))
							}
						}
					}
				}
			}
		}
	}
	t.Logf("%d cases, %d bytes", len(got)/16, len(got))
	checkHalvingOracle(t, "ROUND_SHIFT", got, &asm, &data)
}

// Execute the actual encodings found in the original Godot ELF. The
// architectural matrix above covers the arithmetic; these preserve the
// original register arrangements and verify identity of the extracted bytes.
func TestN156OriginalRoundingShift(t *testing.T) {
	elf := loadN156OriginalGodot(t)
	for _, entry := range []uint64{0x1ebeecc, 0x1ebefe0, 0x1ebf0e8, 0x1ebf8b0, 0x1ebfd1c, 0x1ec0234, 0x1ebe900, 0x1ebe904, 0x1ebe9f8, 0x1ebe9fc, 0x1ebeab0, 0x1ebeab4, 0x1ebeaf8, 0x1ebeafc, 0x1f05398, 0x1f0539c, 0x1f05498, 0x1f0549c} {
		code := elf[entry-0x4000 : entry-0x4000+4]
		w := binary.LittleEndian.Uint32(code)
		if w&0x9f80ec00 != 0x0f002400 {
			t.Fatalf("original instruction changed at %#x: %08x", entry, w)
		}
		rd, rn := int(w&31), int(w>>5&31)
		width := 1
		imm := int(w >> 16 & 127)
		if imm >= 16 {
			width = 2
		}
		shift := uint(width*16 - imm)
		for sample := 0; sample < 16; sample++ {
			m := NewMemory()
			if e := m.Map(entry, code); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = entry
			for r := 0; r < 32; r++ {
				for i := range c.V[r] {
					c.V[r][i] = byte(sample*19 + r*17 + i*31)
				}
			}
			before := c.V
			var want Vector
			for off := 0; off < 16; off += width {
				v := int64(signExtend(readVectorLane(before[rn], off, width), uint(width*8)))
				v = (v + (1 << (shift - 1))) >> shift
				if w&0x1000 != 0 {
					v += int64(readVectorLane(before[rd], off, width))
				}
				writeVectorLane(&want, off, width, uint64(v))
			}
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			if c.V[rd] != want {
				t.Fatalf("%#x sample %d got %x want %x", entry, sample, c.V[rd], want)
			}
		}
	}
	t.Log("288 original instruction cases")
}

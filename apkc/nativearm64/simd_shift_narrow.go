package nativearm64

import (
	"fmt"
	"math/bits"
)

// AdvSIMD right shift and narrow: the immediate describes destination width,
// source lanes are twice as wide. Rounding uses the discarded top bit instead
// of adding to the full source (which could overflow a 64-bit source lane).
func (c *CPU) execSIMDShiftNarrow(w uint32, rd, rn int) (bool, error) {
	form := w & 0x8f80fc00
	if form != 0x0f008400 && form != 0x0f008c00 && form != 0x0f009400 && form != 0x0f009c00 {
		return false, nil
	}
	// Bit 31 must be clear; scalar encodings have bits 30 and 28 both set.
	scalar := w&(1<<28) != 0
	high := w&(1<<30) != 0
	unsigned := w&(1<<29) != 0
	sat := unsigned || form == 0x0f009400 || form == 0x0f009c00
	if scalar && (!high || !sat) {
		return false, nil
	}
	imm := int((w >> 16) & 127)
	// immh=0 is the separate modified-immediate instruction class.
	if imm < 8 {
		return false, nil
	}
	if imm >= 64 {
		return true, fmt.Errorf("reserved SIMD narrowing shift immediate")
	}
	width := 1 << (bits.Len32(uint32(imm>>3)) - 1)
	n := uint(width * 8)
	shift := 2*n - uint(imm)
	round := w&(1<<11) != 0
	signed := sat && (!unsigned || form == 0x0f008400 || form == 0x0f008c00)
	unsignedDest := unsigned
	src := c.V[rn]
	var out Vector
	start, length := 0, 8
	if scalar {
		length = width
	} else if high {
		start = 8
		out = c.V[rd]
	}
	for off := 0; off < length; off += width {
		raw := readVectorLane(src, 2*off, 2*width)
		r := uint64(0)
		if round {
			r = (raw >> (shift - 1)) & 1
		}
		v := (raw >> shift) + r
		if signed {
			x := (signExtend(raw, 2*n) >> shift) + int64(r)
			lo, hi := -(int64(1) << (n - 1)), (int64(1)<<(n-1))-1
			if unsignedDest {
				lo = 0
				hi = int64(bitRangeMask(int(n)))
			}
			if x < lo {
				x = lo
				c.QC = true
			} else if x > hi {
				x = hi
				c.QC = true
			}
			v = uint64(x)
		} else if sat && v > bitRangeMask(int(n)) {
			v = bitRangeMask(int(n))
			c.QC = true
		}
		writeVectorLane(&out, start+off, width, v)
	}
	c.V[rd] = out
	return true, nil
}

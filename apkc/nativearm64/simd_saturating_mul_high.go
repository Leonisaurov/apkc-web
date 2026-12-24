package nativearm64

import "fmt"

// SQDMULH/SQRDMULH: signed doubling multiply returning the high half.
// The intermediate is computed without doubling in int64, which would
// overflow for the signed 32-bit minimum times itself. FPSR.QC is sticky;
// other FPSR exception flags and FPCR modes are not modeled here.
func (c *CPU) execSIMDSaturatingMulHigh(w uint32, op string, rd, rn, rm int) (bool, error) {
	if op != "SQDMULH" && op != "SQRDMULH" {
		return false, nil
	}
	size := (w >> 22) & 3
	if size != 1 && size != 2 {
		return true, fmt.Errorf("reserved %s arrangement", op)
	}
	width := 1 << size
	bits := uint(width * 8)
	scalar := w&(1<<28) != 0
	indexed := w&(1<<24) != 0
	length := 8 * (1 + int((w>>30)&1))
	if scalar {
		length = width
	}
	index := 0
	if indexed {
		h, l := int((w>>11)&1), int((w>>21)&1)
		if size == 1 {
			index = h*4 + l*2 + (rm >> 4)
			rm &= 15
		} else {
			index = h*2 + l
		}
	}
	left, right := c.V[rn], c.V[rm]
	var out Vector
	for off := 0; off < length; off += width {
		other := off
		if indexed {
			other = index * width
		}
		a := signExtend(readVectorLane(left, off, width), bits)
		b := signExtend(readVectorLane(right, other, width), bits)
		product := a * b
		if op == "SQRDMULH" {
			product += int64(1) << (bits - 2)
		}
		result := product >> (bits - 1)
		max := (int64(1) << (bits - 1)) - 1
		if result > max {
			result = max
			c.QC = true
		}
		writeVectorLane(&out, off, width, uint64(result))
	}
	c.V[rd] = out
	return true, nil
}

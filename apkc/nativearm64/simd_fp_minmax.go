package nativearm64

import "fmt"

// Elementwise and pairwise FP min/max, including numeric NaN variants.
// Like scalar fpMinMaxBits, this models default FPCR, not exception flags.
func (c *CPU) execSIMDFPMinMax(w uint32, rd, rn, rm int) (bool, error) {
	form := w & 0x9fa0fc00
	scalar := w & 0xffbffc00
	numeric := false
	scalarPair := false
	switch form {
	case 0x0e20c400, 0x0ea0c400:
		numeric = true
	case 0x0e20f400, 0x0ea0f400:
	default:
		switch scalar {
		case 0x7e30c800, 0x7eb0c800:
			numeric, scalarPair = true, true
		case 0x7e30f800, 0x7eb0f800:
			scalarPair = true
		default:
			return false, nil
		}
	}
	width, size := 4, 8
	if w&(1<<22) != 0 {
		width = 8
	}
	if w&(1<<30) != 0 {
		size = 16
	}
	if !scalarPair && width == 8 && size == 8 {
		return true, fmt.Errorf("reserved SIMD FP min/max arrangement")
	}
	min := w&(1<<23) != 0
	a, b := c.V[rn], c.V[rm]
	var out Vector
	calc := func(x, y uint64) uint64 { return fpMinMaxBits(x, y, width, min, numeric) }
	if scalarPair {
		writeVectorLane(&out, 0, width, calc(readVectorLane(a, 0, width), readVectorLane(a, width, width)))
	} else if w&(1<<29) != 0 {
		for i := 0; i < size/width; i++ {
			src := a
			if i >= size/width/2 {
				src = b
			}
			off := (i % (size / width / 2)) * 2 * width
			writeVectorLane(&out, i*width, width, calc(readVectorLane(src, off, width), readVectorLane(src, off+width, width)))
		}
	} else {
		for off := 0; off < size; off += width {
			writeVectorLane(&out, off, width, calc(readVectorLane(a, off, width), readVectorLane(b, off, width)))
		}
	}
	c.V[rd] = out
	return true, nil
}

package nativearm64

import (
	"fmt"
	"math"
)

// FABD: FPAbs(FPSub(a,b)) with default FPCR. Preserve the ARM NaN
// selection rules explicitly so Go native and WASM agree on raw bits.
func (c *CPU) execSIMDFABD(w uint32, rd, rn, rm int) (bool, error) {
	scalar := w&0xffa0fc00 == 0x7ea0d400
	vector := w&0xbfa0fc00 == 0x2ea0d400
	if !scalar && !vector {
		return false, nil
	}
	width, size := 4, 8
	if w&(1<<22) != 0 {
		width = 8
	}
	if w&(1<<30) != 0 {
		size = 16
	}
	if scalar {
		size = width
	} else if width == 8 && size == 8 {
		return true, fmt.Errorf("reserved SIMD FABD arrangement")
	}
	a, b := c.V[rn], c.V[rm]
	var out Vector
	for off := 0; off < size; off += width {
		writeVectorLane(&out, off, width, fpAbsDiffBits(readVectorLane(a, off, width), readVectorLane(b, off, width), width))
	}
	c.V[rd] = out
	return true, nil
}

func fpAbsDiffBits(a, b uint64, width int) uint64 {
	sign, exp, frac, quiet := uint64(1)<<63, uint64(0x7ff)<<52, uint64(1)<<52-1, uint64(1)<<51
	if width == 4 {
		sign, exp, frac, quiet = 1<<31, 0xff<<23, 1<<23-1, 1<<22
	}
	nan := func(x uint64) bool { return x&exp == exp && x&frac != 0 }
	// Signaling NaNs take precedence over quiet NaNs, then operand order.
	for _, x := range []uint64{a, b} {
		if nan(x) && x&quiet == 0 {
			return (x | quiet) &^ sign
		}
	}
	for _, x := range []uint64{a, b} {
		if nan(x) {
			return x &^ sign
		}
	}
	if a == b && a&^sign == exp {
		return exp | quiet
	}
	if width == 4 {
		return uint64(math.Float32bits(math.Float32frombits(uint32(a))-math.Float32frombits(uint32(b)))) &^ sign
	}
	return math.Float64bits(math.Float64frombits(a)-math.Float64frombits(b)) &^ sign
}

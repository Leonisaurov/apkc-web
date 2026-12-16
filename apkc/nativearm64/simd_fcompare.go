package nativearm64

import (
	"fmt"
	"math"
)

// Default-FPCR Advanced SIMD floating-point comparisons produce lane masks,
// not NZCV. This covers scalar S/D and vector 2S/4S/2D, not FP16.
func (c *CPU) execSIMDFCompare(w uint32, rd, rn, rm int) (bool, error) {
	scalar := w&0xdf000000 == 0x5e000000
	key := w
	if scalar {
		key &^= 0x10000000
	}
	op := ""
	abs, zero := false, false
	switch key & 0xbfa0fc00 {
	case 0x0e20e400:
		op = "eq"
	case 0x2e20e400:
		op = "ge"
	case 0x2ea0e400:
		op = "gt"
	case 0x2e20ec00:
		op, abs = "ge", true
	case 0x2ea0ec00:
		op, abs = "gt", true
	}
	if op == "" {
		zero = true
		switch key & 0xbfbffc00 {
		case 0x0ea0d800:
			op = "eq"
		case 0x2ea0c800:
			op = "ge"
		case 0x0ea0c800:
			op = "gt"
		case 0x2ea0d800:
			op = "le"
		case 0x0ea0e800:
			op = "lt"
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
	if scalar {
		size = width
	} else if width == 8 && size == 8 {
		return true, fmt.Errorf("reserved SIMD floating comparison arrangement")
	}
	a, b := c.V[rn], c.V[rm]
	var out Vector
	toFloat := func(x uint64) float64 {
		if width == 4 {
			return float64(math.Float32frombits(uint32(x)))
		}
		return math.Float64frombits(x)
	}
	for off := 0; off < size; off += width {
		x, y := toFloat(readVectorLane(a, off, width)), 0.0
		if !zero {
			y = toFloat(readVectorLane(b, off, width))
		}
		if abs {
			x, y = math.Abs(x), math.Abs(y)
		}
		yes := false
		switch op {
		case "eq":
			yes = x == y
		case "ge":
			yes = x >= y
		case "gt":
			yes = x > y
		case "le":
			yes = x <= y
		case "lt":
			yes = x < y
		}
		if yes {
			writeVectorLane(&out, off, width, ^uint64(0))
		}
	}
	c.V[rd] = out
	return true, nil
}

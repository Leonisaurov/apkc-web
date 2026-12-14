package nativearm64

import "fmt"

// Integer Advanced SIMD comparisons write all-one/zero lane masks and do
// not update NZCV. Scalar forms only permit D registers.
func (c *CPU) execSIMDIntegerCompare(w uint32, rd, rn, rm int) (bool, error) {
	scalar := w&0xdf000000 == 0x5e000000
	key := w
	if scalar {
		key &^= 0x10000000
	}
	op := ""
	zero := false
	switch key & 0xbf20fc00 {
	case 0x2e208c00:
		op = "eq"
	case 0x0e203c00:
		op = "ge"
	case 0x0e203400:
		op = "gt"
	case 0x2e203400:
		op = "hi"
	case 0x2e203c00:
		op = "hs"
	case 0x0e208c00:
		op = "tst"
	}
	if op == "" {
		zero = true
		switch key & 0xbf3ffc00 {
		case 0x0e209800:
			op = "eq"
		case 0x2e208800:
			op = "ge"
		case 0x0e208800:
			op = "gt"
		case 0x2e209800:
			op = "le"
		case 0x0e20a800:
			op = "lt"
		default:
			return false, nil
		}
	}
	width := 1 << ((w >> 22) & 3)
	size := 8
	if w&(1<<30) != 0 {
		size = 16
	}
	if scalar {
		if width != 8 {
			return true, fmt.Errorf("reserved scalar SIMD integer comparison arrangement")
		}
		size = 8
	} else if width == 8 && size == 8 {
		return true, fmt.Errorf("reserved vector SIMD integer comparison arrangement")
	}
	a, b := c.V[rn], c.V[rm]
	var out Vector
	for off := 0; off < size; off += width {
		x, y := readVectorLane(a, off, width), uint64(0)
		if !zero {
			y = readVectorLane(b, off, width)
		}
		sx, sy := signExtend(x, uint(width*8)), signExtend(y, uint(width*8))
		yes := false
		switch op {
		case "eq":
			yes = x == y
		case "ge":
			yes = sx >= sy
		case "gt":
			yes = sx > sy
		case "le":
			yes = sx <= sy
		case "lt":
			yes = sx < sy
		case "hi":
			yes = x > y
		case "hs":
			yes = x >= y
		case "tst":
			yes = x&y != 0
		}
		if yes {
			writeVectorLane(&out, off, width, ^uint64(0))
		}
	}
	c.V[rd] = out
	return true, nil
}

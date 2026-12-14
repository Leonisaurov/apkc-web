package nativearm64

import "fmt"

// ADDL/SUBL widen both sources; ADDW/SUBW widen only Vm. Q selects
// the upper half of narrow operands, never the already-wide Vn.
func (c *CPU) execSIMDWidenAddSub(w uint32, rd, rn, rm int) (bool, error) {
	form := w & 0x9f20fc00
	switch form {
	case 0x0e200000, 0x0e201000, 0x0e202000, 0x0e203000:
	default:
		return false, nil
	}
	width := 1 << ((w >> 22) & 3)
	if width == 8 {
		return true, fmt.Errorf("reserved SIMD add/sub-long arrangement")
	}
	start := int((w>>30)&1) * 8
	unsigned := w&(1<<29) != 0
	wide := form&0x1000 != 0
	sub := form&0x2000 != 0
	left, right := c.V[rn], c.V[rm]
	var out Vector
	for off := 0; off < 8; off += width {
		b := readVectorLane(right, start+off, width)
		if !unsigned {
			b = uint64(signExtend(b, uint(width*8)))
		}
		var a uint64
		if wide {
			a = readVectorLane(left, off*2, width*2)
		} else {
			a = readVectorLane(left, start+off, width)
			if !unsigned {
				a = uint64(signExtend(a, uint(width*8)))
			}
		}
		if sub {
			a -= b
		} else {
			a += b
		}
		writeVectorLane(&out, off*2, width*2, a)
	}
	c.V[rd] = out
	return true, nil
}

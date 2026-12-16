package nativearm64

import "fmt"

// Three-register integer multiply-long. Q chooses the lower or upper 64 bits
// of BOTH narrow sources; the full 128-bit accumulator is always used.
func (c *CPU) execSIMDWidenMultiply(w uint32, rd, rn, rm int) (bool, error) {
	form := w & 0x9f20fc00
	if form != 0x0e208000 && form != 0x0e20a000 && form != 0x0e20c000 {
		return false, nil
	}
	width := 1 << ((w >> 22) & 3)
	if width == 8 {
		return true, fmt.Errorf("reserved SIMD multiply-long arrangement")
	}
	start := int((w>>30)&1) * 8
	unsigned := w&(1<<29) != 0
	old, left, right := c.V[rd], c.V[rn], c.V[rm]
	var out Vector
	for off := 0; off < 8; off += width {
		a := readVectorLane(left, start+off, width)
		b := readVectorLane(right, start+off, width)
		if !unsigned {
			a = uint64(signExtend(a, uint(width*8)))
			b = uint64(signExtend(b, uint(width*8)))
		}
		product := a * b
		acc := readVectorLane(old, off*2, width*2)
		switch form {
		case 0x0e208000:
			product = acc + product
		case 0x0e20a000:
			product = acc - product
		}
		writeVectorLane(&out, off*2, width*2, product)
	}
	c.V[rd] = out
	return true, nil
}

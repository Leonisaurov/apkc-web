package nativearm64

import "fmt"

// SABD/UABD and SABA/UABA compute the difference in extended precision.
// Accumulation is non-saturating and wraps at the destination width.
func (c *CPU) execSIMDAbsDiff(w uint32, rd, rn, rm int) (bool, error) {
	form := w & 0xbf20fc00
	base := form &^ 0x20000000
	if base != 0x0e207400 && base != 0x0e207c00 {
		return false, nil
	}
	size := (w >> 22) & 3
	if size == 3 {
		return true, fmt.Errorf("reserved SIMD absolute difference arrangement")
	}
	width := 1 << size
	length := 8 * (1 + int((w>>30)&1))
	a, b, old := c.V[rn], c.V[rm], c.V[rd]
	var out Vector
	for off := 0; off < length; off += width {
		x, y := int64(readVectorLane(a, off, width)), int64(readVectorLane(b, off, width))
		if form&0x20000000 == 0 {
			x, y = signExtend(uint64(x), uint(width*8)), signExtend(uint64(y), uint(width*8))
		}
		d := x - y
		if d < 0 {
			d = -d
		}
		v := uint64(d)
		if base == 0x0e207c00 {
			v += readVectorLane(old, off, width)
		}
		writeVectorLane(&out, off, width, v)
	}
	c.V[rd] = out
	return true, nil
}

// SQXTN/SQXTUN/UQXTN, including scalar forms and high-half forms (2).
// The source is always twice the destination width. Preserve the destination
// low half only for vector high-half operations, including aliased operands.
func (c *CPU) execSIMDSaturatingNarrow(w uint32, rd, rn int) (bool, error) {
	form := w & 0xff3ffc00
	var kind int
	switch form {
	case 0x0e214800, 0x4e214800, 0x5e214800:
		kind = 0 // signed -> signed
	case 0x2e212800, 0x6e212800, 0x7e212800:
		kind = 1 // signed -> unsigned
	case 0x2e214800, 0x6e214800, 0x7e214800:
		kind = 2 // unsigned -> unsigned
	default:
		return false, nil
	}
	size := (w >> 22) & 3
	if size == 3 {
		return true, fmt.Errorf("reserved SIMD saturating narrow arrangement")
	}
	width := 1 << size
	bits := uint(width * 8)
	scalar := w&(1<<28) != 0
	start, length := 0, 8
	src := c.V[rn]
	var out Vector
	if scalar {
		length = width
	} else if w&(1<<30) != 0 {
		start = 8
		out = c.V[rd]
	}
	unsignedMax := (uint64(1) << bits) - 1
	signedMax := int64(1)<<(bits-1) - 1
	signedMin := -signedMax - 1
	for off := 0; off < length; off += width {
		v := readVectorLane(src, off*2, width*2)
		if kind == 2 {
			if v > unsignedMax {
				v = unsignedMax
				c.QC = true
			}
		} else {
			x := signExtend(v, bits*2)
			lo, hi := signedMin, signedMax
			if kind == 1 {
				lo, hi = 0, int64(unsignedMax)
			}
			if x < lo {
				x = lo
				c.QC = true
			} else if x > hi {
				x = hi
				c.QC = true
			}
			v = uint64(x)
		}
		writeVectorLane(&out, start+off, width, v)
	}
	c.V[rd] = out
	return true, nil
}

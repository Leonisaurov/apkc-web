package nativearm64

import "fmt"

// AdvSIMD halving add/subtract: retain the carry/sign bit before halving.
// Even unsigned subtraction needs a signed extended intermediate when a < b.
func (c *CPU) execSIMDHalving(w uint32, rd, rn, rm int) (bool, error) {
	form := w & 0xbf20fc00
	base := form &^ 0x20000000
	if base != 0x0e200400 && base != 0x0e201400 && base != 0x0e202400 {
		return false, nil
	}
	size := (w >> 22) & 3
	if size == 3 {
		return true, fmt.Errorf("reserved SIMD halving arrangement")
	}
	width := 1 << size
	length := 8 * (1 + int((w>>30)&1))
	left, right := c.V[rn], c.V[rm]
	var out Vector
	for off := 0; off < length; off += width {
		a, b := int64(readVectorLane(left, off, width)), int64(readVectorLane(right, off, width))
		if form&0x20000000 == 0 {
			a, b = signExtend(uint64(a), uint(width*8)), signExtend(uint64(b), uint(width*8))
		}
		var x int64
		if base == 0x0e202400 {
			x = a - b
		} else {
			x = a + b
			if base == 0x0e201400 {
				x++
			}
		}
		writeVectorLane(&out, off, width, uint64(x>>1))
	}
	c.V[rd] = out
	return true, nil
}

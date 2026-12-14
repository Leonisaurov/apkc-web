package nativearm64

import "fmt"

// Pairwise widening integer sums and accumulations. Each adjacent pair of
// narrow lanes produces one double-width lane; Q=0 clears upper 64 bits.
func (c *CPU) execSIMDPairwiseLong(w uint32, rd, rn int) (bool, error) {
	form := w & 0x9f3ffc00
	if form != 0x0e202800 && form != 0x0e206800 {
		return false, nil
	}
	width := 1 << ((w >> 22) & 3)
	if width == 8 {
		return true, fmt.Errorf("reserved pairwise widening size")
	}
	size := 8
	if w&(1<<30) != 0 {
		size = 16
	}
	unsigned := w&(1<<29) != 0
	accumulate := form == 0x0e206800
	src, dst := c.V[rn], c.V[rd]
	var out Vector
	for off := 0; off < size; off += 2 * width {
		a, b := readVectorLane(src, off, width), readVectorLane(src, off+width, width)
		if !unsigned {
			a, b = uint64(signExtend(a, uint(width*8))), uint64(signExtend(b, uint(width*8)))
		}
		sum := a + b
		if accumulate {
			sum += readVectorLane(dst, off, width*2)
		}
		writeVectorLane(&out, off, width*2, sum)
	}
	c.V[rd] = out
	return true, nil
}

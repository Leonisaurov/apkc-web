package nativearm64

import "fmt"

// execSIMDSingleLane handles LD1/ST1 of one element, not a whole vector.
// Q:S:size select a lane; other vector bits (even the upper half) are preserved.
// Multi-register LD2/3/4 and replicate encodings are deliberately not accepted.
func (c *CPU) execSIMDSingleLane(w uint32, op string, rn, rm, rd int) (bool, error) {
	if (op != "LD1" && op != "ST1") || w&0xbf200000 != 0x0d000000 {
		return false, nil
	}
	q, s, size := int((w>>30)&1), int((w>>12)&1), int((w>>10)&3)
	width, lane := 0, 0
	switch (w >> 13) & 7 {
	case 0:
		width, lane = 1, q*8+s*4+size
	case 2:
		if size&1 == 0 {
			width, lane = 2, q*4+s*2+size/2
		}
	case 4:
		if size == 0 {
			width, lane = 4, q*2+s
		} else if size == 1 && s == 0 {
			width, lane = 8, q
		}
	default:
		return false, nil
	}
	post := w&(1<<23) != 0
	if width == 0 || (!post && rm != 0) {
		return true, fmt.Errorf("reserved %s single-lane encoding %#08x", op, w)
	}
	address := c.SP
	if rn != 31 {
		address = c.X[rn]
	}
	off := lane * width
	if op == "LD1" {
		var element [8]byte
		if err := c.Memory.Read(address, element[:width]); err != nil {
			return true, fmt.Errorf("LD1 lane %d read at %#x: %w", lane, address, err)
		}
		copy(c.V[rd][off:off+width], element[:width])
	} else if err := c.Memory.Write(address, c.V[rd][off:off+width]); err != nil {
		return true, fmt.Errorf("ST1 lane %d write at %#x: %w", lane, address, err)
	}
	if post {
		increment := uint64(width)
		if rm != 31 {
			increment = c.X[rm]
		}
		if rn == 31 {
			c.SP = address + increment
		} else {
			c.X[rn] = address + increment
		}
	}
	return true, nil
}

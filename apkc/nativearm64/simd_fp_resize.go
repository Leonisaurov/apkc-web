package nativearm64

import (
	"math"
	"math/bits"
)

// IEEE binary16/binary32/binary64 conversion under default FPCR. Preserve
// NaN sign/payload and quiet signaling NaNs explicitly across host targets.
// FPSR and alternate FPCR rounding/flush modes are not modeled.
func fp32ToHalf(raw uint32) uint16 {
	sign := uint16(raw >> 16 & 0x8000)
	e := int(raw >> 23 & 255)
	f := raw & 0x7fffff
	if e == 255 {
		if f == 0 {
			return sign | 0x7c00
		}
		return sign | 0x7e00 | uint16(f>>13)
	}
	if e == 0 {
		return sign
	}
	e -= 127
	if e > 15 {
		return sign | 0x7c00
	}
	if e < -25 {
		return sign
	}
	sig := f | 0x800000
	shift := 13
	if e < -14 {
		shift += -14 - e
	}
	q := sig >> shift
	rem := sig & (1<<shift - 1)
	half := uint32(1) << (shift - 1)
	if rem > half || (rem == half && q&1 != 0) {
		q++
	}
	if e < -14 {
		return sign | uint16(q)
	}
	// The implicit bit contributes one to the exponent field. Carry from
	// rounding also naturally promotes the exponent, including infinity.
	return sign | (uint16((e+14)<<10) + uint16(q))
}

func halfToFP32(raw uint16) uint32 {
	sign := uint32(raw&0x8000) << 16
	e := uint32(raw >> 10 & 31)
	f := uint32(raw & 1023)
	if e == 31 {
		if f == 0 {
			return sign | 0x7f800000
		}
		return sign | 0x7fc00000 | f<<13
	}
	if e == 0 {
		if f == 0 {
			return sign
		}
		shift := 11 - bits.Len32(f)
		return sign | uint32(113-shift)<<23 | (f<<shift&1023)<<13
	}
	return sign | (e+112)<<23 | f<<13
}

func fp64ToFP32(raw uint64) uint32 {
	if raw&0x7ff0000000000000 == 0x7ff0000000000000 && raw&0xfffffffffffff != 0 {
		return uint32(raw>>32)&0x80000000 | 0x7fc00000 | uint32(raw>>29)&0x7fffff
	}
	return math.Float32bits(float32(math.Float64frombits(raw)))
}

func fp32ToFP64(raw uint32) uint64 {
	if raw&0x7f800000 == 0x7f800000 && raw&0x7fffff != 0 {
		return uint64(raw&0x80000000)<<32 | 0x7ff8000000000000 | uint64(raw&0x7fffff)<<29
	}
	return math.Float64bits(float64(math.Float32frombits(raw)))
}

func (c *CPU) execSIMDFPResize(w uint32, rd, rn int) (bool, error) {
	form := w & 0xbfbffc00
	if form != 0x0e216800 && form != 0x0e217800 {
		return false, nil
	}
	wide := 4
	if w&(1<<22) != 0 {
		wide = 8
	}
	src := c.V[rn]
	var out Vector
	upper := 0
	if w&(1<<30) != 0 {
		upper = 8
	}
	if form == 0x0e216800 {
		if upper != 0 {
			out = c.V[rd]
		}
		for off := 0; off < 16; off += wide {
			v := readVectorLane(src, off, wide)
			if wide == 4 {
				v = uint64(fp32ToHalf(uint32(v)))
			} else {
				v = uint64(fp64ToFP32(v))
			}
			writeVectorLane(&out, upper+off/2, wide/2, v)
		}
	} else {
		for off := 0; off < 8; off += wide / 2 {
			v := readVectorLane(src, upper+off, wide/2)
			if wide == 4 {
				v = uint64(halfToFP32(uint16(v)))
			} else {
				v = fp32ToFP64(uint32(v))
			}
			writeVectorLane(&out, off*2, wide, v)
		}
	}
	c.V[rd] = out
	return true, nil
}

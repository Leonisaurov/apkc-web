package nativearm64

import (
	"fmt"
	"math"
)

// Conversion under default FPCR rounding. Saturation and NaNs follow the
// AArch64 integer result rules; exception flags are not modeled yet.
func floatToInteger(value float64, width int, op string) uint64 {
	switch op[4] {
	case 'Z':
		value = math.Trunc(value)
	case 'P':
		value = math.Ceil(value)
	case 'M':
		value = math.Floor(value)
	case 'N':
		value = math.RoundToEven(value)
	case 'A':
		value = math.Round(value)
	}
	if math.IsNaN(value) {
		return 0
	}
	if op[5] == 'U' {
		if value <= 0 {
			return 0
		}
		if value >= math.Ldexp(1, width*8) {
			return bitRangeMask(width * 8)
		}
		return uint64(value)
	}
	limit := math.Ldexp(1, width*8-1)
	if value >= limit {
		return bitRangeMask(width*8 - 1)
	}
	if value <= -limit {
		return uint64(1) << uint(width*8-1)
	}
	return uint64(int64(value)) & bitRangeMask(width*8)
}
func integerToFloat(x uint64, iw, fw int, signed bool, fbits int) uint64 {
	// Convert directly to the destination precision, avoiding double-rounding
	// for 64-bit integers converted to float32. Power-of-two scaling is exact
	// over the supported integer ranges (no subnormal result is possible).
	x &= bitRangeMask(iw * 8)
	if fw == 4 {
		var f float32
		if signed {
			f = float32(signExtend(x, uint(iw*8)))
		} else {
			f = float32(x)
		}
		return uint64(math.Float32bits(float32(math.Ldexp(float64(f), -fbits))))
	}
	var f float64
	if signed {
		f = float64(signExtend(x, uint(iw*8)))
	} else {
		f = float64(x)
	}
	return math.Float64bits(math.Ldexp(f, -fbits))
}
func (c *CPU) execSIMDExtendedFP(w uint32, op string, rd, rn, rm int) (bool, error) {
	if handled, err := c.execSIMDFPResize(w, rd, rn); handled {
		return true, err
	}
	width := 4
	if w&(1<<22) != 0 {
		width = 8
	}
	n := 8
	if w&(1<<30) != 0 {
		n = 16
	}
	// FMUL by vector element: M is part of Vm, H:L select S lane;
	// D lane uses H and requires L=0.
	if w&0xbf80f400 == 0x0f809000 {
		if width == 8 && (n == 8 || w&(1<<21) != 0) {
			return true, fmt.Errorf("reserved FMUL by-element arrangement")
		}
		lane := int((w >> 11) & 1)
		if width == 4 {
			lane = lane*2 + int((w>>21)&1)
		}
		a, b := c.V[rn], c.V[rm]
		var out Vector
		v := readVectorLane(b, lane*width, width)
		for off := 0; off < n; off += width {
			x := readVectorLane(a, off, width)
			if width == 4 {
				x = uint64(math.Float32bits(math.Float32frombits(uint32(x)) * math.Float32frombits(uint32(v))))
			} else {
				x = math.Float64bits(math.Float64frombits(x) * math.Float64frombits(v))
			}
			writeVectorLane(&out, off, width, x)
		}
		c.V[rd] = out
		return true, nil
	}
	// Two-register miscellaneous vector conversions, with exact encoding guard.
	form := w & 0x9fbffc00
	// Scalar AdvSIMD uses the same conversion function field but writes
	// one S/D element, zeroing the remainder of Vd. Do not confuse this
	// with scalar FP-to-GPR (which writes Wd/Xd instead).
	scalar := w&0xdf000000 == 0x5e000000
	if scalar {
		form &^= 0x10000000
		n = width
	}
	toInt := false
	toFP := false
	switch form {
	case 0x0ea1b800, 0x0ea1a800, 0x0e21b800, 0x0e21a800, 0x0e21c800:
		toInt = true
	case 0x0e21d800:
		toFP = true
	}
	if !toInt && !toFP {
		return false, nil
	}
	if !scalar && width == 8 && n == 8 {
		return true, fmt.Errorf("reserved SIMD conversion arrangement")
	}
	a := c.V[rn]
	var out Vector
	for off := 0; off < n; off += width {
		x := readVectorLane(a, off, width)
		var v uint64
		if toInt {
			if len(op) != 6 {
				return true, fmt.Errorf("invalid vector convert %s", op)
			}
			f := math.Float64frombits(x)
			if width == 4 {
				f = float64(math.Float32frombits(uint32(x)))
			}
			v = floatToInteger(f, width, op)
		} else {
			v = integerToFloat(x, width, width, w&(1<<29) == 0, 0)
		}
		writeVectorLane(&out, off, width, v)
	}
	c.V[rd] = out
	return true, nil
}

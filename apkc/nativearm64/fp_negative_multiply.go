package nativearm64

import "math"

// FNMUL is FPNeg(FPMul(a,b)): round the product first, then flip its
// sign bit. Default FPCR only; FPSR/traps and FP16 are not modeled.
func fpNegativeMultiplyBits(a, b uint64, width int) uint64 {
	sign, exp, frac, quiet := uint64(1)<<63, uint64(0x7ff)<<52, uint64(1)<<52-1, uint64(1)<<51
	if width == 4 {
		sign, exp, frac, quiet = 1<<31, 0xff<<23, 1<<23-1, 1<<22
	}
	nan := func(x uint64) bool { return x&exp == exp && x&frac != 0 }
	for _, x := range []uint64{a, b} {
		if nan(x) && x&quiet == 0 {
			return (x | quiet) ^ sign
		}
	}
	for _, x := range []uint64{a, b} {
		if nan(x) {
			return x ^ sign
		}
	}
	if (a&^sign == exp && b&^sign == 0) || (b&^sign == exp && a&^sign == 0) {
		return (exp | quiet) ^ sign
	}
	if width == 4 {
		return uint64(math.Float32bits(math.Float32frombits(uint32(a))*math.Float32frombits(uint32(b)))) ^ sign
	}
	return math.Float64bits(math.Float64frombits(a)*math.Float64frombits(b)) ^ sign
}

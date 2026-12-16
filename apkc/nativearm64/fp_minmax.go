package nativearm64

// ARM default FPCR scalar minimum/maximum semantics. Handle raw IEEE bits so
// NaN payloads, signaling-NaN priority, signed zeros and subnormals survive
// identically on native Go and WASM. No FP exception trap model is assumed.
func fpMinMaxBits(a, b uint64, size int, min, numeric bool) uint64 {
	sign, exp, frac, quiet := uint64(1)<<63, uint64(0x7ff)<<52, uint64(1)<<52-1, uint64(1)<<51
	if size == 4 {
		sign, exp, frac, quiet = 1<<31, 0xff<<23, 1<<23-1, 1<<22
		a &= 0xffffffff
		b &= 0xffffffff
	}
	nan := func(x uint64) bool { return x&exp == exp && x&frac != 0 }
	na, nb := nan(a), nan(b)
	if na && a&quiet == 0 {
		return a | quiet
	}
	if nb && b&quiet == 0 {
		return b | quiet
	}
	if na || nb {
		if numeric && na != nb {
			if na {
				return b
			}
			return a
		}
		if na {
			return a
		}
		return b
	}
	// Monotonic integer ordering on non-NaN IEEE encodings, including -0/+0.
	if a == b {
		return a
	}
	less := false
	if a&sign != b&sign {
		less = a&sign != 0
	} else if a&sign != 0 {
		less = a > b
	} else {
		less = a < b
	}
	if less == min {
		return a
	}
	return b
}

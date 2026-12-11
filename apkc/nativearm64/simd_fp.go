package nativearm64

import (
	"fmt"
	"math"
)

// FP vector arithmetic for the interpreter's current default IEEE rounding.
// The destination is never modified until all lanes have been evaluated.
// FPCR modes, FPSR exception flags, half precision and fused vector ops are
// not implemented here; don't conflate scalar, vector, and by-element forms.
func (c *CPU) execSIMDFP(w uint32, op string, rd, rn, rm int) (bool, error) {
	form := w & 0xbfa0fc00
	scalarPair := w&0xffbffc00 == 0x7e30d800
	pair := form == 0x2e20d400
	binaryOp := ""
	switch form {
	case 0x0e20d400:
		binaryOp = "add"
	case 0x0ea0d400:
		binaryOp = "sub"
	case 0x2e20dc00:
		binaryOp = "mul"
	case 0x2e20fc00:
		binaryOp = "div"
	}
	unary := ""
	switch w & 0xbfbffc00 {
	case 0x0ea0f800:
		unary = "abs"
	case 0x2ea0f800:
		unary = "neg"
	case 0x2ea1f800:
		unary = "sqrt"
	}
	if !scalarPair && !pair && binaryOp == "" && unary == "" {
		return false, nil
	}
	width := 4
	if w&(1<<22) != 0 {
		width = 8
	}
	size := 8
	if w&(1<<30) != 0 {
		size = 16
	}
	if !scalarPair && width == 8 && size == 8 {
		return true, fmt.Errorf("reserved SIMD FP arrangement")
	}
	a, b := c.V[rn], c.V[rm]
	var out Vector
	calc := func(x, y uint64, op string) uint64 {
		switch op {
		case "abs":
			return x &^ (uint64(1) << uint(width*8-1))
		case "neg":
			return x ^ (uint64(1) << uint(width*8-1))
		}
		if width == 4 {
			l, r := math.Float32frombits(uint32(x)), math.Float32frombits(uint32(y))
			var v float32
			switch op {
			case "add":
				v = l + r
			case "sub":
				v = l - r
			case "mul":
				v = l * r
			case "div":
				v = l / r
			case "sqrt":
				v = float32(math.Sqrt(float64(l)))
			}
			return uint64(math.Float32bits(v))
		}
		l, r := math.Float64frombits(x), math.Float64frombits(y)
		var v float64
		switch op {
		case "add":
			v = l + r
		case "sub":
			v = l - r
		case "mul":
			v = l * r
		case "div":
			v = l / r
		case "sqrt":
			v = math.Sqrt(l)
		}
		return math.Float64bits(v)
	}
	if scalarPair {
		writeVectorLane(&out, 0, width, calc(readVectorLane(a, 0, width), readVectorLane(a, width, width), "add"))
	} else if pair {
		for i := 0; i < size/width; i++ {
			src := a
			if i >= size/width/2 {
				src = b
			}
			off := (i % (size / width / 2)) * 2 * width
			writeVectorLane(&out, i*width, width, calc(readVectorLane(src, off, width), readVectorLane(src, off+width, width), "add"))
		}
	} else {
		for off := 0; off < size; off += width {
			o := binaryOp
			if unary != "" {
				o = unary
			}
			writeVectorLane(&out, off, width, calc(readVectorLane(a, off, width), readVectorLane(b, off, width), o))
		}
	}
	c.V[rd] = out
	return true, nil
}

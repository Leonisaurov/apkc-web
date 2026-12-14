package nativearm64

import (
	"fmt"
	"math/bits"
)

// Ordinary AdvSIMD modified immediates have immh=0 and o2=0. Decode
// the entire class before shift instructions, which reuse some cmode bits.
// FP16 (o2=1) is outside this subset; Q=0,U=1,cmode=15 is reserved.
func (c *CPU) execSIMDModifiedImmediate(w uint32, rd int) (bool, error) {
	if w&0x9ff80c00 != 0x0f000400 {
		return false, nil
	}
	cmode := (w >> 12) & 15
	imm := uint64(((w>>16)&7)<<5 | ((w >> 5) & 31))
	u := w&(1<<29) != 0
	n := 8
	if w&(1<<30) != 0 {
		n = 16
	}
	width := 4
	value := uint64(0)
	logical := cmode < 12 && cmode&1 != 0
	switch {
	case cmode < 8:
		value = imm << uint((cmode/2)*8)
	case cmode < 12:
		width = 2
		value = imm << uint(((cmode-8)/2)*8)
	case cmode < 14:
		shift := uint((cmode - 11) * 8)
		value = imm<<shift | ((uint64(1) << shift) - 1)
	case cmode == 14 && !u:
		width = 1
		value = imm
	case cmode == 14:
		width = 8
		for i := uint(0); i < 8; i++ {
			if imm>>i&1 != 0 {
				value |= uint64(0xff) << (8 * i)
			}
		}
	case !u:
		value = uint64(expandFPImmediate(uint32(imm)))
	default:
		if n != 16 {
			return true, fmt.Errorf("reserved vector FMOV double arrangement")
		}
		width = 8
		value = expandFPImmediate64(uint32(imm))
	}
	old := c.V[rd]
	var out Vector
	for off := 0; off < n; off += width {
		v := value
		if logical {
			orig := readVectorLane(old, off, width)
			if u {
				v = orig &^ value
			} else {
				v = orig | value
			}
		} else if u && cmode < 14 {
			v = ^value
		}
		writeVectorLane(&out, off, width, v)
	}
	c.V[rd] = out
	return true, nil
}

// Integer lane arithmetic and comparisons. The encoding mask excludes scalar,
// widening and saturating instructions, whose semantics are different.
func (c *CPU) execSIMDInteger(w uint32, rd, rn, rm int) (bool, error) {
	// SLI/SRI preserve the untouched bits of each destination lane.
	// Scalar D and vector arrangements share the immh:immb lane encoding.
	formInsert := w & 0xbf80fc00
	scalarInsert := w & 0xff80fc00
	if formInsert == 0x2f005400 || formInsert == 0x2f004400 || scalarInsert == 0x7f005400 || scalarInsert == 0x7f004400 {
		imm := int((w >> 16) & 127)
		if imm < 8 { return true,fmt.Errorf("reserved SIMD insert immediate") }
		width := 1 << (bits.Len32(uint32(imm >> 3))-1)
		laneBits := width*8
		n := 8
		if w&(1<<30)!=0 {n=16}
		scalar := w&(1<<28)!=0
		if scalar {if width!=8{return true,fmt.Errorf("reserved scalar shift insert")};n=8}
		if !scalar && width==8 && n==8{return true,fmt.Errorf("reserved vector shift insert")}
		left := w&0x1000!=0
		shift := 2*laneBits-imm
		if left {shift=imm-laneBits}
		old,src:=c.V[rd],c.V[rn]
		var out Vector
		for off:=0;off<n;off+=width{
			d,v:=readVectorLane(old,off,width),readVectorLane(src,off,width)
			var preserved uint64
			if left { preserved=(uint64(1)<<uint(shift))-1;v<<=uint(shift) } else {
				preserved=bitRangeMask(laneBits)&^bitRangeMask(laneBits-shift);v>>=uint(shift)
			}
			writeVectorLane(&out,off,width,d&preserved|v)
		}
		c.V[rd]=out
		return true,nil
	}
	// SRSHR/URSHR and SRSRA/URSRA round before optionally accumulating.
	// Split the quotient and rounding bit to avoid overflowing a 64-bit lane.
	vectorRound := w&0x9f80ec00 == 0x0f002400
	scalarRound := w&0xdf80ec00 == 0x5f002400
	if (vectorRound || scalarRound) && w&0x00780000 != 0 {
		imm := int((w >> 16) & 127)
		width := 1 << (bits.Len32(uint32(imm>>3)) - 1)
		laneBits := width * 8
		shift := uint(2*laneBits - imm)
		n := 8
		if w&(1<<30) != 0 {
			n = 16
		}
		if scalarRound {
			if width != 8 {
				return true, fmt.Errorf("reserved scalar rounding shift")
			}
			n = 8
		}
		if !scalarRound && width == 8 && n == 8 {
			return true, fmt.Errorf("reserved vector rounding shift")
		}
		old, src := c.V[rd], c.V[rn]
		var out Vector
		for off := 0; off < n; off += width {
			v := readVectorLane(src, off, width)
			round := (v >> (shift - 1)) & 1
			if w&(1<<29) == 0 {
				v = uint64(signExtend(v, uint(laneBits)) >> shift)
			} else {
				v >>= shift
			}
			v += round
			if w&0x1000 != 0 {
				v += readVectorLane(old, off, width)
			}
			writeVectorLane(&out, off, width, v)
		}
		c.V[rd] = out
		return true, nil
	}
	// USRA/SSRA accumulate a shifted source into the old destination, modulo
	// the element width. Vector and scalar D use separate encodings.
	vectorAcc := w&0x9f80fc00 == 0x0f001400
	scalarAcc := w&0xdf80fc00 == 0x5f001400
	if vectorAcc || scalarAcc {
		imm := int((w >> 16) & 127)
		if imm < 8 { return true,fmt.Errorf("reserved SIMD shift accumulate immediate") }
		width := 1 << (bits.Len32(uint32(imm>>3))-1)
		laneBits := width*8
		shift := uint(2*laneBits-imm)
		n := 8
		if w&(1<<30)!=0 { n=16 }
		if scalarAcc { if width!=8 { return true,fmt.Errorf("reserved scalar shift accumulate") }; n=8 }
		if !scalarAcc && width==8 && n==8 { return true,fmt.Errorf("reserved vector shift accumulate") }
		old,src:=c.V[rd],c.V[rn]
		var out Vector
		for off:=0;off<n;off+=width {
			v:=readVectorLane(src,off,width)
			if w&(1<<29)==0 { v=uint64(signExtend(v,uint(laneBits))>>shift) } else { v>>=shift }
			writeVectorLane(&out,off,width,readVectorLane(old,off,width)+v)
		}
		c.V[rd]=out
		return true,nil
	}
	// USHR/SSHR immediate, including full-lane shifts. Q=0 clears upper half.
	// The immediate field is twice the element width minus the shift amount.
	if w&0x9f80fc00 == 0x0f000400 && w&0x00780000 != 0 {
		imm := int((w >> 16) & 127)
		width := 1 << (bits.Len32(uint32(imm>>3)) - 1)
		laneBits := width * 8
		shift := uint(2*laneBits - imm)
		n := 8
		if w&(1<<30) != 0 {
			n = 16
		}
		if shift == 0 || shift > uint(laneBits) || (width == 8 && n == 8) {
			return true, fmt.Errorf("reserved SIMD immediate right shift")
		}
		src := c.V[rn]
		var out Vector
		for off := 0; off < n; off += width {
			v := readVectorLane(src, off, width)
			if w&(1<<29) == 0 {
				v = uint64(signExtend(v, uint(laneBits)) >> shift)
			} else {
				v >>= shift
			}
			writeVectorLane(&out, off, width, v)
		}
		c.V[rd] = out
		return true, nil
	}

	// CNT counts set bits independently in each byte lane.
	if w&0xbffffc00 == 0x0e205800 {
		n := 8
		if w&(1<<30) != 0 {
			n = 16
		}
		src := c.V[rn]
		var out Vector
		for i := 0; i < n; i++ {
			out[i] = byte(bits.OnesCount8(src[i]))
		}
		c.V[rd] = out
		return true, nil
	}
	// ADDV reduces lanes modulo the original lane width (unlike ADDLV).
	// Snapshot the source for aliasing and clear the scalar destination's upper bits.
	if w&0xbf3ffc00 == 0x0e31b800 {
		width := 1 << ((w >> 22) & 3)
		n := 8
		if w&(1<<30) != 0 {
			n = 16
		}
		if width == 8 || (width == 4 && n == 8) {
			return true, fmt.Errorf("reserved ADDV arrangement")
		}
		src := c.V[rn]
		var sum uint64
		for off := 0; off < n; off += width {
			sum += readVectorLane(src, off, width)
		}
		var out Vector
		writeVectorLane(&out, 0, width, sum)
		c.V[rd] = out
		return true, nil
	}
	// Widening horizontal sum. Godot uses CNT + UADDLV for a 64-bit popcount.
	formReduction := w & 0xbf3ffc00
	if formReduction == 0x2e303800 || formReduction == 0x0e303800 {
		width := 1 << ((w >> 22) & 3)
		n := 8
		if w&(1<<30) != 0 {
			n = 16
		}
		if width == 8 || (width == 4 && n == 8) {
			return true, fmt.Errorf("reserved ADDLV arrangement")
		}
		src := c.V[rn]
		var sum uint64
		for off := 0; off < n; off += width {
			v := readVectorLane(src, off, width)
			if formReduction == 0x0e303800 {
				v = uint64(signExtend(v, uint(width*8)))
			}
			sum += v
		}
		var out Vector
		writeVectorLane(&out, 0, width*2, sum)
		c.V[rd] = out
		return true, nil
	}
	// SSHLL/USHLL and upper-half variants, including SXTL/UXTL aliases.
	// Each source lane is sign/zero extended before shifting into twice its width.
	if w&0x9f80fc00 == 0x0f00a400 && w&0x00780000 != 0 {
		imm := int((w >> 16) & 127)
		width := 0
		switch {
		case imm >= 32 && imm < 64:
			width = 4
		case imm >= 16 && imm < 32:
			width = 2
		case imm >= 8 && imm < 16:
			width = 1
		default:
			return true, fmt.Errorf("reserved SIMD widening shift")
		}
		shift := uint(imm - width*8)
		src := c.V[rn]
		var out Vector
		start := 0
		if w&(1<<30) != 0 {
			start = 8
		}
		for i := 0; i < 8; i += width {
			v := readVectorLane(src, start+i, width)
			if w&(1<<29) == 0 {
				v = uint64(signExtend(v, uint(width*8)))
			}
			writeVectorLane(&out, i*2, width*2, v<<shift)
		}
		c.V[rd] = out
		return true, nil
	}
	zero := w & 0xbf3ffc00
	switch zero {
	case 0x0e20a800, 0x2e209800, 0x2e208800, 0x0e208800:
		width := 1 << ((w >> 22) & 3)
		n := 8
		if w&(1<<30) != 0 {
			n = 16
		}
		if width == 8 && n == 8 {
			return true, fmt.Errorf("reserved compare-zero arrangement")
		}
		a := c.V[rn]
		var out Vector
		for off := 0; off < n; off += width {
			x := signExtend(readVectorLane(a, off, width), uint(width*8))
			ok := zero == 0x0e20a800 && x < 0 || zero == 0x2e209800 && x <= 0 || zero == 0x2e208800 && x >= 0 || zero == 0x0e208800 && x > 0
			if ok {
				writeVectorLane(&out, off, width, ^uint64(0))
			}
		}
		c.V[rd] = out
		return true, nil
	}

	form := w & 0xbf20fc00
	switch form {
	case 0x0e208400, 0x2e208400, 0x0e209c00, 0x0e209400, 0x2e209400, 0x0e203400, 0x2e203400, 0x0e203c00, 0x2e203c00:
	default:
		return false, nil
	}
	width := 1 << ((w >> 22) & 3)
	n := 8
	if w&(1<<30) != 0 {
		n = 16
	}
	if width == 8 && (n == 8 || form == 0x0e209c00 || form == 0x0e209400 || form == 0x2e209400) {
		return true, fmt.Errorf("reserved integer vector arrangement")
	}
	a, b, d := c.V[rn], c.V[rm], c.V[rd]
	var out Vector
	for off := 0; off < n; off += width {
		x, y := readVectorLane(a, off, width), readVectorLane(b, off, width)
		var v uint64
		switch form {
		case 0x0e208400:
			v = x + y
		case 0x2e208400:
			v = x - y
		case 0x0e209c00:
			v = x * y
		case 0x0e209400:
			v = readVectorLane(d, off, width) + x*y
		case 0x2e209400:
			v = readVectorLane(d, off, width) - x*y
		case 0x0e203400:
			if signExtend(x, uint(width*8)) > signExtend(y, uint(width*8)) {
				v = ^uint64(0)
			}
		case 0x2e203400:
			if x > y {
				v = ^uint64(0)
			}
		case 0x0e203c00:
			if signExtend(x, uint(width*8)) >= signExtend(y, uint(width*8)) {
				v = ^uint64(0)
			}
		case 0x2e203c00:
			if x >= y {
				v = ^uint64(0)
			}
		}
		writeVectorLane(&out, off, width, v)
	}
	c.V[rd] = out
	return true, nil
}

package nativearm64

import (
	"fmt"
	"math/bits"
)

// execSIMDCopy covers the AdvSIMD copy group. Decode the actual encoding,
// not the disassembler alias: MOV can denote several unrelated operations.
func (c *CPU) execSIMDCopy(w uint32, rd, rn int) (bool, error) {
	form := w & 0xffe0fc00
	isLaneInsert := w&0xffe08400 == 0x6e000400
	isVectorDup := w&0xbfe0fc00 == 0x0e000400
	isGPRDup := w&0xbfe0fc00 == 0x0e000c00
	isScalarDup := form == 0x5e000400
	isGPRInsert := form == 0x4e001c00
	isUMov := w&0xbfe0fc00 == 0x0e003c00
	isSMov := w&0xbfe0fc00 == 0x0e002c00
	if !(isLaneInsert || isVectorDup || isGPRDup || isScalarDup || isGPRInsert || isUMov || isSMov) {
		return false, nil
	}
	imm5 := (w >> 16) & 31
	if imm5 == 0 {
		return true, fmt.Errorf("invalid AdvSIMD copy imm5")
	}
	shift := bits.TrailingZeros32(imm5)
	if shift > 3 {
		return true, fmt.Errorf("invalid AdvSIMD copy element width")
	}
	width := 1 << shift
	lane := int(imm5 >> uint(shift+1))
	q := w&(1<<30) != 0
	vecBytes := 8
	if q {
		vecBytes = 16
	}
	src := c.V[rn] // snapshot before any write; supports Vd==Vn
	val := readVectorLane(src, lane*width, width)
	readGPR := func() uint64 {
		if rn == 31 {
			return 0
		}
		return c.X[rn]
	}
	switch {
	case isVectorDup || isGPRDup:
		if width == 8 && !q {
			return true, fmt.Errorf("reserved 64-bit vector DUP arrangement")
		}
		if isGPRDup {
			if lane != 0 {
				return true, fmt.Errorf("reserved GPR DUP lane bits")
			}
			val = readGPR()
		}
		var out Vector
		for off := 0; off < vecBytes; off += width {
			writeVectorLane(&out, off, width, val)
		}
		c.V[rd] = out
	case isScalarDup:
		var out Vector
		writeVectorLane(&out, 0, width, val)
		c.V[rd] = out
	case isGPRInsert:
		writeVectorLane(&c.V[rd], lane*width, width, readGPR())
	case isLaneInsert:
		imm4 := int((w >> 11) & 15)
		if imm4&((1<<shift)-1) != 0 {
			return true, fmt.Errorf("reserved INS source lane bits")
		}
		sourceLane := imm4 >> shift
		writeVectorLane(&c.V[rd], lane*width, width, readVectorLane(src, sourceLane*width, width))
	case isUMov || isSMov:
		if isUMov && ((q && width != 8) || (!q && width == 8)) {
			return true, fmt.Errorf("reserved UMOV width")
		}
		if isSMov && ((q && width == 8) || (!q && width >= 4)) {
			return true, fmt.Errorf("reserved SMOV width")
		}
		if isSMov {
			val = uint64(signExtend(val, uint(width*8)))
		}
		if !q {
			val = uint64(uint32(val))
		}
		if rd != 31 {
			c.X[rd] = val
		}
	}
	return true, nil
}

// Byte-preserving shuffles. The lower 64-bit arrangement must clear upper
// bits, and all sources are captured before writing the destination.
func (c *CPU) execSIMDPermute(w uint32, op string, rd, rn, rm int) (bool, error) {
	n := 8
	if w&(1<<30) != 0 {
		n = 16
	}
	a, b := c.V[rn], c.V[rm]
	var out Vector
	switch op {
	case "TBL", "TBX":
		if w&0xbfe08c00 != 0x0e000000 {
			return false, nil
		}
		count := int((w>>13)&3) + 1
		var table [64]byte
		for i := 0; i < count; i++ {
			v := c.V[(rn+i)&31]
			copy(table[i*16:(i+1)*16], v[:])
		}
		// All table registers and indices are snapshotted before overwriting rd.
		old := c.V[rd]
		for i := 0; i < n; i++ {
			index := int(b[i])
			if index < count*16 {
				out[i] = table[index]
			} else if op == "TBX" {
				out[i] = old[i]
			}
		}
	case "EXT":
		if w&0xbfe08400 != 0x2e000000 {
			return false, nil
		}
		off := int((w >> 11) & 15)
		if off >= n {
			return true, fmt.Errorf("reserved EXT offset")
		}
		var joined [32]byte
		copy(joined[:n], a[:n])
		copy(joined[n:2*n], b[:n])
		copy(out[:n], joined[off:off+n])
	case "ZIP1", "ZIP2", "UZP1", "UZP2", "TRN1", "TRN2":
		if w&0xbf208400 != 0x0e000000 {
			return false, nil
		}
		width := 1 << ((w >> 22) & 3)
		lanes := n / width
		if lanes < 2 {
			return true, fmt.Errorf("reserved permutation arrangement")
		}
		second := 0
		if op[len(op)-1] == '2' {
			second = 1
		}
		for i := 0; i < lanes; i++ {
			var v Vector
			var index int
			switch op[:3] {
			case "ZIP":
				v = a
				if i%2 != 0 {
					v = b
				}
				index = second*(lanes/2) + i/2
			case "UZP":
				v = a
				if i >= lanes/2 {
					v = b
				}
				index = 2*(i%(lanes/2)) + second
			case "TRN":
				v = a
				if i%2 != 0 {
					v = b
				}
				index = 2*(i/2) + second
			}
			copy(out[i*width:(i+1)*width], v[index*width:(index+1)*width])
		}
	case "REV64", "REV32", "REV16":
		// Exclude GPR REV instructions (which use an unrelated encoding).
		if w&0x9f200400 != 0x0e200000 {
			return false, nil
		}
		block := 8
		if op == "REV32" {
			block = 4
		}
		if op == "REV16" {
			block = 2
		}
		width := 1 << ((w >> 22) & 3)
		if width >= block {
			return true, fmt.Errorf("reserved REV element width")
		}
		for i := 0; i < n; i += width {
			j := (i/block)*block + block - width - i%block
			copy(out[i:i+width], a[j:j+width])
		}
	default:
		return false, nil
	}
	c.V[rd] = out
	return true, nil
}

func (c *CPU) execSIMDLogic(w uint32, rd, rn, rm int) (bool, error) {
	form := w & 0xbfe0fc00
	switch form {
	case 0x0e201c00, 0x0e601c00, 0x0ea01c00, 0x0ee01c00, 0x2e201c00, 0x2e601c00, 0x2ea01c00, 0x2ee01c00:
	default:
		return false, nil
	}
	n := 8
	if w&(1<<30) != 0 {
		n = 16
	}
	a, b, d := c.V[rn], c.V[rm], c.V[rd]
	var out Vector
	for i := 0; i < n; i++ {
		switch form {
		case 0x0e201c00:
			out[i] = a[i] & b[i]
		case 0x0e601c00:
			out[i] = a[i] &^ b[i]
		case 0x0ea01c00:
			out[i] = a[i] | b[i]
		case 0x0ee01c00:
			out[i] = a[i] | ^b[i]
		case 0x2e201c00:
			out[i] = a[i] ^ b[i]
		case 0x2e601c00:
			out[i] = (d[i] & a[i]) | (^d[i] & b[i])
		case 0x2ea01c00:
			out[i] = (d[i] &^ b[i]) | (a[i] & b[i])
		case 0x2ee01c00:
			out[i] = (d[i] & b[i]) | (a[i] &^ b[i])
		}
	}
	c.V[rd] = out
	return true, nil
}

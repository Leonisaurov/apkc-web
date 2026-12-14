package nativearm64

import "fmt"

// Full-vector LD1/ST1 lists are contiguous; LD2/3/4 and ST2/3/4
// interleave elements. Single-lane and replicate forms use separate decoders.
func (c *CPU) execSIMDMultipleStructures(w uint32, op string, rn, rm, rt int) (bool, error) {
	if w&0xbf200000 != 0x0c000000 {
		return false, nil
	}
	var count, interleave int
	switch (w >> 12) & 15 {
	case 7:
		count, interleave = 1, 1
	case 10:
		count, interleave = 2, 1
	case 6:
		count, interleave = 3, 1
	case 2:
		count, interleave = 4, 1
	case 8:
		count, interleave = 2, 2
	case 4:
		count, interleave = 3, 3
	case 0:
		count, interleave = 4, 4
	default:
		return false, nil
	}
	load := w&(1<<22) != 0
	prefix := "ST"
	if load {
		prefix = "LD"
	}
	if op != prefix+string(rune('0'+interleave)) {
		return false, nil
	}
	post := w&(1<<23) != 0
	width := 8
	if w&(1<<30) != 0 {
		width = 16
	}
	elem := 1 << ((w >> 10) & 3)
	if (!post && rm != 0) || (width == 8 && elem == 8 && interleave != 1) {
		return true, fmt.Errorf("reserved multiple structure encoding")
	}
	address := c.SP
	if rn != 31 {
		address = c.X[rn]
	}
	var mem [64]byte
	data := mem[:width*count]
	if load {
		if err := structureMemoryTransfer(c.Memory, address, data, true); err != nil {
			return true, err
		}
	}
	var vectors [4]Vector
	if !load {
		for i := 0; i < count; i++ {
			vectors[i] = c.V[(rt+i)&31]
		}
	}
	if interleave == 1 {
		for i := 0; i < count; i++ {
			if load {
				copy(vectors[i][:width], data[i*width:(i+1)*width])
			} else {
				copy(data[i*width:(i+1)*width], vectors[i][:width])
			}
		}
	} else {
		for j := 0; j < width; j += elem {
			for i := 0; i < count; i++ {
				off := j*count + i*elem
				if load {
					copy(vectors[i][j:j+elem], data[off:off+elem])
				} else {
					copy(data[off:off+elem], vectors[i][j:j+elem])
				}
			}
		}
	}
	if load {
		for i := 0; i < count; i++ {
			c.V[(rt+i)&31] = vectors[i]
		}
	} else if err := structureMemoryTransfer(c.Memory, address, data, false); err != nil {
		return true, err
	}
	if post {
		inc := uint64(len(data))
		if rm != 31 {
			inc = c.X[rm]
		}
		if rn == 31 {
			c.SP = address + inc
		} else {
			c.X[rn] = address + inc
		}
	}
	return true, nil
}

// The common case is one mapping. A structure can straddle two adjacent
// mappings, so preflight every segment with normal guest permissions before
// copying. Do not silently turn a fault into a partial successful store.
func structureMemoryTransfer(m *Memory, addr uint64, data []byte, read bool) error {
	transfer := m.Write
	if read {
		transfer = m.Read
	}
	if _, _, err := m.region(addr, len(data)); err == nil {
		return transfer(addr, data)
	}
	if !m.Covers(addr, uint64(len(data))) {
		return fmt.Errorf("unmapped SIMD structure at %#x+%d", addr, len(data))
	}
	perm := guestWrite
	if read {
		perm = guestRead
	}
	var spans [64]int
	for i := 0; i < len(data); {
		r, off, e := m.region(addr+uint64(i), 1)
		if e != nil {
			return e
		}
		n := len(data) - i
		if uint64(n) > r.size-off {
			n = int(r.size - off)
		}
		if e = r.checkProtection(off, uint64(n), perm); e != nil {
			return e
		}
		spans[i] = n
		i += n
	}
	for i := 0; i < len(data); {
		n := spans[i]
		if e := transfer(addr+uint64(i), data[i:i+n]); e != nil {
			return e
		}
		i += n
	}
	return nil
}

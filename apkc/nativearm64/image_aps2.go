package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Android's APS2 RELA format groups signed LEB128 deltas. Bound expansion
// independently of the compressed table length (groups may encode millions
// of entries in a few bytes). The result feeds the existing AArch64 RELA engine.
const maxAPS2Relocations = 1 << 20

// Legacy AOSP relocation_packer pads APS2 to a page boundary. Do not interpret
// trailing padding as another group, and do not accept arbitrary trailing bytes.
const maxAPS2Padding = 16383

func decodeAndroidAPS2(data []byte) ([]byte, error) {
	if len(data) < 4 || string(data[:4]) != "APS2" {
		return nil, fmt.Errorf("invalid Android APS2 magic")
	}
	pos := 4
	read := func() (int64, error) {
		var value uint64
		for i := 0; i < 10; i++ {
			if pos >= len(data) {
				return 0, fmt.Errorf("truncated APS2 SLEB128")
			}
			b := data[pos]
			pos++
			if i == 9 && b != 0 && b != 0x7f {
				return 0, fmt.Errorf("APS2 SLEB128 overflow")
			}
			value |= uint64(b&0x7f) << uint(7*i)
			if b&0x80 == 0 {
				if i < 9 && b&0x40 != 0 {
					value |= ^uint64(0) << uint(7*(i+1))
				}
				return int64(value), nil
			}
		}
		return 0, fmt.Errorf("APS2 SLEB128 overflow")
	}
	count, err := read()
	if err != nil {
		return nil, err
	}
	if count < 0 || count > maxAPS2Relocations {
		return nil, fmt.Errorf("APS2 relocation count %d exceeds limit", count)
	}
	offset, err := read()
	if err != nil {
		return nil, err
	}
	if offset < 0 {
		return nil, fmt.Errorf("negative APS2 initial offset")
	}
	add := func(a, b int64) (int64, error) {
		if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
			return 0, fmt.Errorf("APS2 signed delta overflow")
		}
		return a + b, nil
	}
	out := make([]byte, int(count)*24)
	var done, addend int64
	for done < count {
		size, e := read()
		if e != nil {
			return nil, e
		}
		flags, e := read()
		if e != nil {
			return nil, e
		}
		if size <= 0 || size > count-done || flags < 0 || flags&^15 != 0 || flags&4 != 0 && flags&8 == 0 {
			return nil, fmt.Errorf("invalid APS2 group size=%d flags=%#x", size, flags)
		}
		var delta, info, addDelta int64
		if flags&2 != 0 {
			delta, e = read()
			if e != nil {
				return nil, e
			}
		}
		if flags&1 != 0 {
			info, e = read()
			if e != nil {
				return nil, e
			}
		}
		if flags&8 == 0 {
			addend = 0
		} else if flags&4 != 0 {
			addDelta, e = read()
			if e != nil {
				return nil, e
			}
			// Bionic applies a grouped addend delta once per group, not once
			// per relocation. All entries in this group share the new addend.
			addend, e = add(addend, addDelta)
			if e != nil {
				return nil, e
			}
		}
		for i := int64(0); i < size; i++ {
			if flags&2 == 0 {
				delta, e = read()
				if e != nil {
					return nil, e
				}
			}
			offset, e = add(offset, delta)
			if e != nil {
				return nil, e
			}
			if offset < 0 {
				return nil, fmt.Errorf("negative APS2 relocation offset")
			}
			if flags&1 == 0 {
				info, e = read()
				if e != nil {
					return nil, e
				}
			}
			if info < 0 {
				return nil, fmt.Errorf("negative APS2 relocation info")
			}
			if flags&8 != 0 && flags&4 == 0 {
				addDelta, e = read()
				if e != nil {
					return nil, e
				}
				addend, e = add(addend, addDelta)
				if e != nil {
					return nil, e
				}
			}
			p := out[done*24:]
			binary.LittleEndian.PutUint64(p, uint64(offset))
			binary.LittleEndian.PutUint64(p[8:], uint64(info))
			binary.LittleEndian.PutUint64(p[16:], uint64(addend))
			done++
		}
	}
	if len(data)-pos > maxAPS2Padding {
		return nil, fmt.Errorf("excessive APS2 padding: %d bytes", len(data)-pos)
	}
	for _, b := range data[pos:] {
		if b != 0 {
			return nil, fmt.Errorf("nonzero trailing APS2 data: %d bytes", len(data)-pos)
		}
	}
	return out, nil
}

package nativearm64

import "fmt"

// Texture transfers use guest bytes, never a guest pointer as a host pointer.
// Only tightly packed or alignment-padded uncompressed client arrays are
// implemented. Other pixel-store layouts and PBO offsets fail explicitly.
type textureUpload struct {
	target, format, kind                           uint32
	level, internal, width, height, depth, x, y, z int32
	sub, layered                                   bool
	data                                           []byte
}
type textureUploadBackend interface {
	ActiveTexture(uint32) error
	PixelStore(uint32, int32) error
	GenerateMipmap(uint32) error
	UnpackBufferBound() (bool, error)
	UploadTexture(textureUpload) error
}

func textureUploadImport(n string) bool {
	switch n {
	case "glActiveTexture", "glPixelStorei", "glGenerateMipmap", "glTexImage2D", "glTexSubImage2D", "glTexImage3D", "glTexSubImage3D":
		return true
	}
	return false
}
func textureElement(format, kind uint32) (uint64, uint64, error) {
	// Packed pixel types encode a complete pixel in one integer element.
	// Counting them as one element per channel would overread guest memory.
	var packed uint64
	var valid bool
	switch kind {
	case 0x8368: // UNSIGNED_INT_2_10_10_10_REV
		packed, valid = 4, format == 0x1908 || format == 0x8d99
	case 0x8c3b, 0x8c3e: // UNSIGNED_INT_10F_11F_11F_REV, UNSIGNED_INT_5_9_9_9_REV
		packed, valid = 4, format == 0x1907
	case 0x8363: // UNSIGNED_SHORT_5_6_5
		packed, valid = 2, format == 0x1907
	case 0x8033, 0x8034: // UNSIGNED_SHORT_4_4_4_4, UNSIGNED_SHORT_5_5_5_1
		packed, valid = 2, format == 0x1908
	case 0x84fa: // UNSIGNED_INT_24_8
		packed, valid = 4, format == 0x84f9 // DEPTH_STENCIL
	}
	if packed != 0 {
		if !valid {
			return 0, 0, fmt.Errorf("packed texture type %#x incompatible with format %#x", kind, format)
		}
		return packed, packed, nil
	}
	var channels, elem uint64
	switch format {
	case 0x1903, 0x8d94, 0x1902, 0x1906, 0x1909: // RED, RED_INTEGER, DEPTH_COMPONENT, ALPHA, LUMINANCE
		channels = 1
	case 0x8227, 0x8228, 0x190a: // RG, RG_INTEGER, LUMINANCE_ALPHA
		channels = 2
	case 0x1907, 0x8d98:
		channels = 3
	case 0x1908, 0x8d99:
		channels = 4
	default:
		return 0, 0, fmt.Errorf("unsupported texture format %#x", format)
	}
	switch kind {
	case 0x1400, 0x1401:
		elem = 1
	case 0x1402, 0x1403, 0x140b:
		elem = 2
	case 0x1404, 0x1405, 0x1406:
		elem = 4
	default:
		return 0, 0, fmt.Errorf("unsupported texture type %#x", kind)
	}
	return channels * elem, elem, nil
}
func textureByteCount(w, h, d int32, format, kind uint32, alignment int32) (uint64, error) {
	if w < 0 || h < 0 || d < 0 || w > 4096 || h > 4096 || d > 2048 {
		return 0, fmt.Errorf("texture dimensions exceed bridge limits")
	}
	if alignment != 1 && alignment != 2 && alignment != 4 && alignment != 8 {
		return 0, fmt.Errorf("invalid unpack alignment %d", alignment)
	}
	bpp, _, e := textureElement(format, kind)
	if e != nil {
		return 0, e
	}
	if w == 0 || h == 0 || d == 0 {
		return 0, nil
	}
	row := uint64(w) * bpp
	a := uint64(alignment)
	stride := (row + a - 1) &^ (a - 1)
	n := stride*(uint64(h)*uint64(d)-1) + row
	if n > maxGuestMemoryOperation {
		return 0, fmt.Errorf("texture upload %d exceeds guest transfer limit", n)
	}
	return n, nil
}
func (d *RenderDevice) callTextureUpload(c *CPU, n string) error {
	b, ok := d.backend.(textureUploadBackend)
	if !ok {
		return fmt.Errorf("texture upload backend unavailable")
	}
	u := func(i int) uint32 { return uint32(c.X[i]) }
	x := func(i int) int32 { return int32(c.X[i]) }
	switch n {
	case "glActiveTexture":
		return b.ActiveTexture(u(0))
	case "glGenerateMipmap":
		return b.GenerateMipmap(u(0))
	case "glPixelStorei":
		switch u(0) {
		case 0x0cf5, 0x0d05:
			if x(1) != 1 && x(1) != 2 && x(1) != 4 && x(1) != 8 {
				return fmt.Errorf("invalid pixel alignment")
			}
		case 0x0cf2, 0x0cf3, 0x0cf4, 0x806d, 0x806e, 0x0d02, 0x0d03, 0x0d04:
			if x(1) != 0 {
				return fmt.Errorf("nondefault pixel store layout unsupported")
			}
		default:
			return fmt.Errorf("unsupported pixel store %#x", u(0))
		}
		return b.PixelStore(u(0), x(1))
	}
	t := textureUpload{target: u(0), level: x(1), depth: 1}
	var p uint64
	var e error
	stack := func(i uint64) (uint64, error) { return c.Memory.ReadUint(c.SP+i*8, 8) }
	switch n {
	case "glTexImage2D":
		t.internal = x(2)
		t.width = x(3)
		t.height = x(4)
		if x(5) != 0 {
			return fmt.Errorf("nonzero texture border")
		}
		t.format = u(6)
		t.kind = u(7)
		p, e = stack(0)
	case "glTexSubImage2D":
		t.sub = true
		t.x = x(2)
		t.y = x(3)
		t.width = x(4)
		t.height = x(5)
		t.format = u(6)
		t.kind = u(7)
		p, e = stack(0)
	case "glTexImage3D":
		t.layered = true
		t.internal = x(2)
		t.width = x(3)
		t.height = x(4)
		t.depth = x(5)
		if x(6) != 0 {
			return fmt.Errorf("nonzero texture border")
		}
		t.format = u(7)
		var v uint64
		v, e = stack(0)
		if e != nil {
			return e
		}
		t.kind = uint32(v)
		p, e = stack(1)
	case "glTexSubImage3D":
		t.layered = true
		t.sub = true
		t.x = x(2)
		t.y = x(3)
		t.z = x(4)
		t.width = x(5)
		t.height = x(6)
		t.depth = x(7)
		var v uint64
		v, e = stack(0)
		if e != nil {
			return e
		}
		t.format = uint32(v)
		v, e = stack(1)
		if e != nil {
			return e
		}
		t.kind = uint32(v)
		p, e = stack(2)
	default:
		return fmt.Errorf("unsupported texture transfer %s", n)
	}
	if e != nil {
		return e
	}
	if t.level < 0 || t.level > 15 || t.x < 0 || t.y < 0 || t.z < 0 {
		return fmt.Errorf("invalid texture level or offset")
	}
	bound, e := b.UnpackBufferBound()
	if e != nil {
		return e
	}
	if bound {
		return fmt.Errorf("pixel unpack buffer offsets unsupported")
	}
	align, e := d.backend.QueryInteger(0x0cf5)
	if e != nil {
		return e
	}
	size, e := textureByteCount(t.width, t.height, t.depth, t.format, t.kind, align)
	if e != nil {
		return e
	}
	if p == 0 {
		if t.sub && size != 0 {
			return fmt.Errorf("null texture subimage data")
		}
	} else {
		t.data = make([]byte, int(size))
		if e = c.Memory.Read(p, t.data); e != nil {
			return e
		}
	}
	return b.UploadTexture(t)
}

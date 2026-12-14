package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Client-memory RGBA8 readback only. No PBO offsets or unimplemented pixel
// pack layouts; the backend reads the currently bound READ_FRAMEBUFFER.
type renderReadbackBackend interface {
	ReadPixelsRGBA(x, y, w, h int) ([]byte, error)
	QueryFloat(p uint32) ([]float32, error)
}

func renderReadbackImport(n string) bool { return n == "glReadPixels" || n == "glGetFloatv" }

// Explicit result arities prevent a native GL query from overrunning its
// output storage, and ensure the WebGL getter returns the same GLES shape.
func renderFloatArity(p uint32) int {
	switch p {
	case 0x0b21, 0x0b73, 0x8038, 0x2a00, 0x80aa:
		return 1 // line width, depth clear, polygon offset, sample coverage
	case 0x0b70, 0x846d, 0x846e:
		return 2 // depth, aliased point and line size ranges
	case 0x0c22, 0x8005:
		return 4 // clear and blend colors
	}
	return 0
}

func (d *RenderDevice) callReadback(c *CPU, n string) error {
	b, ok := d.backend.(renderReadbackBackend)
	if !ok {
		return fmt.Errorf("graphics readback backend unavailable")
	}
	if n == "glGetFloatv" {
		p := uint32(c.X[0])
		count := renderFloatArity(p)
		if count == 0 {
			return fmt.Errorf("unsupported glGetFloatv enum %#x", p)
		}
		v, e := b.QueryFloat(p)
		if e != nil {
			return e
		}
		if len(v) != count {
			return fmt.Errorf("invalid floating GL query length")
		}
		data := make([]byte, count*4)
		for i, f := range v {
			binary.LittleEndian.PutUint32(data[i*4:], math.Float32bits(f))
		}
		return c.Memory.Write(c.X[1], data)
	}
	if uint32(c.X[4]) != 0x1908 || uint32(c.X[5]) != 0x1401 {
		return fmt.Errorf("glReadPixels currently requires RGBA/UNSIGNED_BYTE")
	}
	x, y, w, h := int32(c.X[0]), int32(c.X[1]), int32(c.X[2]), int32(c.X[3])
	alignment, e := d.backend.QueryInteger(0x0d05)
	if e != nil {
		return e
	}
	nbytes, e := textureByteCount(w, h, 1, 0x1908, 0x1401, alignment)
	if e != nil {
		return e
	}
	if nbytes == 0 {
		return nil
	}
	if int64(x)+int64(w) > math.MaxInt32 || int64(y)+int64(h) > math.MaxInt32 {
		return fmt.Errorf("readback rectangle exceeds signed coordinate range")
	}
	// Validate the entire destination before reading the GPU. Write rows
	// individually so the guest's padding bytes are not modified.
	addr := c.X[6]
	r, off, e := c.Memory.region(addr, int(nbytes))
	if e != nil {
		return e
	}
	if e = r.checkProtection(off, nbytes, guestWrite); e != nil {
		return e
	}
	pixels, e := b.ReadPixelsRGBA(int(x), int(y), int(w), int(h))
	if e != nil {
		return e
	}
	row := int(w)*4
	stride := (row+int(alignment)-1)&^(int(alignment)-1)
	if len(pixels) != row*int(h) {
		return fmt.Errorf("invalid readback pixel length")
	}
	for i := 0; i < int(h); i++ {
		if e := c.Memory.Write(addr+uint64(i*stride), pixels[i*row:(i+1)*row]); e != nil {
			return e
		}
	}
	return nil
}

package nativearm64

import (
	"encoding/binary"
	"fmt"
)

// Renderbuffer names, attachment state and sample storage belong to the
// actual backend context. Guest arrays are copied and bounded before use.
type renderbufferBackend interface {
	CreateRenderbuffer() (uint32, error)
	DeleteRenderbuffer(uint32) error
	BindRenderbuffer(target, id uint32) error
	RenderbufferStorage(target, format uint32, w, h, samples int32, multisample bool) error
	FramebufferRenderbuffer(target, attachment, rbTarget, id uint32) error
	FramebufferTextureLayer(target, attachment, id uint32, level, layer int32) error
	DrawBuffers([]uint32) error
}

func renderbufferImport(n string) bool {
	switch n {
	case "glGenRenderbuffers", "glDeleteRenderbuffers", "glBindRenderbuffer", "glRenderbufferStorage", "glRenderbufferStorageMultisample", "glFramebufferRenderbuffer", "glFramebufferTextureLayer", "glDrawBuffers":
		return true
	}
	return false
}
func (d *RenderDevice) callRenderbuffer(c *CPU, n string) error {
	b, ok := d.backend.(renderbufferBackend)
	if !ok {
		return fmt.Errorf("renderbuffer backend unavailable")
	}
	u := func(i int) uint32 { return uint32(c.X[i]) }
	x := func(i int) int32 { return int32(c.X[i]) }
	switch n {
	case "glGenRenderbuffers", "glDeleteRenderbuffers":
		count := x(0)
		if count < 0 || count > maxGeometryObjects {
			return fmt.Errorf("invalid renderbuffer count")
		}
		if count == 0 {
			return nil
		}
		data := make([]byte, int(count)*4)
		if n == "glDeleteRenderbuffers" {
			if e := c.Memory.Read(c.X[1], data); e != nil {
				return e
			}
			for i := int32(0); i < count; i++ {
				if e := b.DeleteRenderbuffer(binary.LittleEndian.Uint32(data[4*i:])); e != nil {
					return e
				}
			}
			return nil
		}
		ids := make([]uint32, 0, count)
		done := false
		defer func() {
			if !done {
				for _, id := range ids {
					_ = b.DeleteRenderbuffer(id)
				}
			}
		}()
		for i := int32(0); i < count; i++ {
			id, e := b.CreateRenderbuffer()
			if e != nil {
				return e
			}
			if id == 0 {
				return fmt.Errorf("zero renderbuffer name")
			}
			ids = append(ids, id)
			binary.LittleEndian.PutUint32(data[4*i:], id)
		}
		if e := c.Memory.Write(c.X[1], data); e != nil {
			return e
		}
		done = true
		return nil
	case "glBindRenderbuffer":
		return b.BindRenderbuffer(u(0), u(1))
	case "glRenderbufferStorage", "glRenderbufferStorageMultisample":
		ms := n == "glRenderbufferStorageMultisample"
		format, w, h, samples := u(1), x(2), x(3), int32(0)
		if ms {
			samples, format, w, h = x(1), u(2), x(3), x(4)
		}
		if w < 0 || h < 0 || w > 4096 || h > 4096 || samples < 0 || samples > 16 || int64(w)*int64(h)*int64(max(samples, 1)) > 1<<24 {
			return fmt.Errorf("renderbuffer storage exceeds bridge limits")
		}
		return b.RenderbufferStorage(u(0), format, w, h, samples, ms)
	case "glFramebufferRenderbuffer":
		return b.FramebufferRenderbuffer(u(0), u(1), u(2), u(3))
	case "glFramebufferTextureLayer":
		if x(3) < 0 || x(3) > 15 || x(4) < 0 || x(4) >= 2048 {
			return fmt.Errorf("invalid framebuffer texture level/layer")
		}
		return b.FramebufferTextureLayer(u(0), u(1), u(2), x(3), x(4))
	case "glDrawBuffers":
		count := x(0)
		if count < 0 || count > 16 {
			return fmt.Errorf("invalid draw buffer count")
		}
		raw := make([]byte, int(count)*4)
		if count > 0 {
			if e := c.Memory.Read(c.X[1], raw); e != nil {
				return e
			}
		}
		ids := make([]uint32, count)
		for i := range ids {
			ids[i] = binary.LittleEndian.Uint32(raw[4*i:])
		}
		return b.DrawBuffers(ids)
	}
	return fmt.Errorf("unsupported renderbuffer import %s", n)
}

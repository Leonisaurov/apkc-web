//go:build js && wasm

package nativearm64

import (
	"fmt"
	"syscall/js"
)

func (b *webGL2Backend) CreateTexture() (uint32, error) { return b.newObject("Texture") }
func (b *webGL2Backend) DeleteTexture(id uint32) error {
	if _, ok := b.objects[id]; !ok {
		return nil
	}
	return b.deleteObject("Texture", id)
}
func (b *webGL2Backend) BindTexture(t, id uint32) error {
	v, e := b.object("Texture", id, true)
	if e != nil {
		return e
	}
	return b.invoke("bindTexture", t, v)
}
func (b *webGL2Backend) TexParameteri(t, p uint32, v int32) error {
	if p >= 0x8e42 && p <= 0x8e45 {
		// WebGL2 sampling always has the GLES default channel mapping.
		if v != int32(0x1903+p-0x8e42) {
			return fmt.Errorf("nonidentity texture swizzle %#x=%#x unsupported in WebGL2", p, v)
		}
		var binding uint32
		switch t {
		case 0x0de1:
			binding = 0x8069
		case 0x8513:
			binding = 0x8514
		case 0x806f:
			binding = 0x806a
		case 0x8c1a:
			binding = 0x8c1d
		default:
			return fmt.Errorf("invalid texture swizzle target %#x", t)
		}
		object, e := b.result("getParameter", binding)
		if e != nil {
			return e
		}
		if object.IsNull() || object.IsUndefined() {
			return fmt.Errorf("texture swizzle requires bound texture")
		}
		return nil
	}
	return b.invoke("texParameteri", t, p, v)
}
func (b *webGL2Backend) ActiveTexture(t uint32) error       { return b.invoke("activeTexture", t) }
func (b *webGL2Backend) PixelStore(p uint32, v int32) error { return b.invoke("pixelStorei", p, v) }
func (b *webGL2Backend) GenerateMipmap(t uint32) error      { return b.invoke("generateMipmap", t) }
func (b *webGL2Backend) UnpackBufferBound() (bool, error) {
	v, e := b.result("getParameter", 0x88ef)
	if e != nil {
		return false, e
	}
	return !v.IsNull() && !v.IsUndefined(), nil
}
func (b *webGL2Backend) UploadTexture(t textureUpload) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 texture upload: %v", p)
		}
	}()
	a := js.Null()
	if t.data != nil {
		buf := js.Global().Get("Uint8Array").New(len(t.data))
		if js.CopyBytesToJS(buf, t.data) != len(t.data) {
			return fmt.Errorf("short texture upload")
		}
		var kind string
		switch t.kind {
		case 0x1400:
			kind = "Int8Array"
		case 0x1401:
			kind = "Uint8Array"
		case 0x1402:
			kind = "Int16Array"
		case 0x1403, 0x140b, 0x8363, 0x8033, 0x8034:
			kind = "Uint16Array"
		case 0x1404:
			kind = "Int32Array"
		case 0x1405, 0x8368, 0x8c3b, 0x8c3e, 0x84fa:
			kind = "Uint32Array"
		case 0x1406:
			kind = "Float32Array"
		default:
			return fmt.Errorf("unsupported WebGL2 pixel type")
		}
		a = js.Global().Get(kind).New(buf.Get("buffer"))
	}
	if t.layered {
		if t.sub {
			return b.invoke("texSubImage3D", t.target, t.level, t.x, t.y, t.z, t.width, t.height, t.depth, t.format, t.kind, a)
		}
		return b.invoke("texImage3D", t.target, t.level, t.internal, t.width, t.height, t.depth, 0, t.format, t.kind, a)
	}
	if t.sub {
		return b.invoke("texSubImage2D", t.target, t.level, t.x, t.y, t.width, t.height, t.format, t.kind, a)
	}
	return b.invoke("texImage2D", t.target, t.level, t.internal, t.width, t.height, 0, t.format, t.kind, a)
}
func (b *webGL2Backend) TexStorage2D(t uint32, l, internal, w, h int32) error {
	return b.invoke("texStorage2D", t, l, internal, w, h)
}
func (b *webGL2Backend) CreateFramebuffer() (uint32, error) { return b.newObject("Framebuffer") }
func (b *webGL2Backend) DeleteFramebuffer(id uint32) error {
	if _, ok := b.objects[id]; !ok {
		return nil
	}
	return b.deleteObject("Framebuffer", id)
}
func (b *webGL2Backend) BindFramebuffer(t, id uint32) error {
	v, e := b.object("Framebuffer", id, true)
	if e != nil {
		return e
	}
	return b.invoke("bindFramebuffer", t, v)
}
func (b *webGL2Backend) FramebufferTexture2D(t, a, tt, id uint32, l int32) error {
	v, e := b.object("Texture", id, true)
	if e != nil {
		return e
	}
	return b.invoke("framebufferTexture2D", t, a, tt, v, l)
}
func (b *webGL2Backend) CheckFramebufferStatus(t uint32) (uint32, error) {
	v, e := b.result("checkFramebufferStatus", t)
	if e != nil {
		return 0, e
	}
	return uint32(v.Int()), nil
}
func (b *webGL2Backend) ReadBuffer(v uint32) error { return b.invoke("readBuffer", v) }
func (b *webGL2Backend) BlitFramebuffer(r [8]int32, m, f uint32) error {
	return b.invoke("blitFramebuffer", r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7], m, f)
}

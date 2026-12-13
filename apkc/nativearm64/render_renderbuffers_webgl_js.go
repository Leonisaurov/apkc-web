//go:build js && wasm

package nativearm64

func (b *webGL2Backend) CreateRenderbuffer() (uint32, error) { return b.newObject("Renderbuffer") }
func (b *webGL2Backend) DeleteRenderbuffer(id uint32) error {
	if o, ok := b.objects[id]; !ok || o.kind != "Renderbuffer" {
		return nil
	}
	return b.deleteObject("Renderbuffer", id)
}
func (b *webGL2Backend) BindRenderbuffer(t, id uint32) error {
	v, e := b.object("Renderbuffer", id, true)
	if e != nil {
		return e
	}
	return b.invoke("bindRenderbuffer", t, v)
}
func (b *webGL2Backend) RenderbufferStorage(t, f uint32, w, h, s int32, ms bool) error {
	if ms {
		return b.invoke("renderbufferStorageMultisample", t, s, f, w, h)
	}
	return b.invoke("renderbufferStorage", t, f, w, h)
}
func (b *webGL2Backend) FramebufferRenderbuffer(t, a, rt, id uint32) error {
	v, e := b.object("Renderbuffer", id, true)
	if e != nil {
		return e
	}
	return b.invoke("framebufferRenderbuffer", t, a, rt, v)
}
func (b *webGL2Backend) FramebufferTextureLayer(t, a, id uint32, l, layer int32) error {
	v, e := b.object("Texture", id, true)
	if e != nil {
		return e
	}
	return b.invoke("framebufferTextureLayer", t, a, v, l, layer)
}
func (b *webGL2Backend) DrawBuffers(ids []uint32) error {
	a := make([]any, len(ids))
	for i, id := range ids {
		a[i] = id
	}
	return b.invoke("drawBuffers", a)
}

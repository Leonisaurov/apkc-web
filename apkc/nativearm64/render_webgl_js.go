//go:build js && wasm

package nativearm64

import (
	"fmt"
	"syscall/js"
)

// NewWebGL2Backend uses the browser's actual WebGL2 implementation in an
// offscreen canvas, including when running in a dedicated worker. No fallback
// framebuffer is manufactured when WebGL2 is unavailable.
func NewWebGL2Backend(w, h int) (backend RenderBackend, err error) {
	defer func() {
		if p := recover(); p != nil {
			backend = nil
			err = fmt.Errorf("create WebGL2: %v", p)
		}
	}()
	if !validRenderSize(w, h) {
		return nil, fmt.Errorf("invalid WebGL2 dimensions")
	}
	ctor := js.Global().Get("OffscreenCanvas")
	if ctor.Type() != js.TypeFunction {
		return nil, fmt.Errorf("OffscreenCanvas unavailable")
	}
	canvas := ctor.New(w, h)
	gl := canvas.Call("getContext", "webgl2", map[string]any{"alpha": true, "antialias": false, "preserveDrawingBuffer": true})
	if gl.IsNull() || gl.IsUndefined() {
		return nil, fmt.Errorf("WebGL2 context unavailable")
	}
	return &webGL2Backend{gl: gl, w: w, h: h}, nil
}

type webGL2Backend struct {
	gl     js.Value
	w, h   int
	closed bool
}

func (b *webGL2Backend) invoke(name string, args ...any) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 %s: %v", name, p)
		}
	}()
	if b.closed || b.gl.Call("isContextLost").Bool() {
		return fmt.Errorf("WebGL2 context lost or closed")
	}
	b.gl.Call(name, args...)
	if e := b.gl.Call("getError").Int(); e != 0 {
		return fmt.Errorf("WebGL2 %s error %#x", name, e)
	}
	return nil
}
func (b *webGL2Backend) ClearColor(r, g, bl, a float32) error {
	return b.invoke("clearColor", r, g, bl, a)
}
func (b *webGL2Backend) Clear(m uint32) error            { return b.invoke("clear", m) }
func (b *webGL2Backend) Scissor(x, y, w, h int32) error  { return b.invoke("scissor", x, y, w, h) }
func (b *webGL2Backend) Viewport(x, y, w, h int32) error { return b.invoke("viewport", x, y, w, h) }
func (b *webGL2Backend) Enable(c uint32, e bool) error {
	if e {
		return b.invoke("enable", c)
	}
	return b.invoke("disable", c)
}
func (b *webGL2Backend) ReadRGBA(w, h int) (pixels []byte, err error) {
	defer func() {
		if p := recover(); p != nil {
			pixels = nil
			err = fmt.Errorf("WebGL2 readback: %v", p)
		}
	}()
	if w != b.w || h != b.h || !validRenderSize(w, h) {
		return nil, fmt.Errorf("WebGL2 readback dimensions mismatch")
	}
	a := js.Global().Get("Uint8Array").New(w * h * 4)
	if err = b.invoke("readPixels", 0, 0, w, h, 0x1908, 0x1401, a); err != nil {
		return nil, err
	}
	pixels = make([]byte, w*h*4)
	if js.CopyBytesToGo(pixels, a) != len(pixels) {
		return nil, fmt.Errorf("short WebGL2 readback")
	}
	return pixels, nil
}
func (b *webGL2Backend) Close() (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 close: %v", p)
		}
	}()
	if b.closed {
		return nil
	}
	b.closed = true
	ext := b.gl.Call("getExtension", "WEBGL_lose_context")
	if !ext.IsNull() && !ext.IsUndefined() {
		ext.Call("loseContext")
	}
	return nil
}

func (b *webGL2Backend) QueryString(p uint32) (value string, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("WebGL2 query: %v", x)
		}
	}()
	if b.closed || b.gl.Call("isContextLost").Bool() {
		return "", fmt.Errorf("WebGL2 context lost")
	}
	v := b.gl.Call("getParameter", p)
	if v.Type() != js.TypeString {
		return "", fmt.Errorf("WebGL2 parameter %#x is not a string", p)
	}
	return v.String(), nil
}
func (b *webGL2Backend) QueryInteger(p uint32) (value int32, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("WebGL2 query: %v", x)
		}
	}()
	if b.closed || b.gl.Call("isContextLost").Bool() {
		return 0, fmt.Errorf("WebGL2 context lost")
	}
	v := b.gl.Call("getParameter", p)
	if v.Type() != js.TypeNumber {
		return 0, fmt.Errorf("WebGL2 parameter %#x is not scalar", p)
	}
	return int32(v.Int()), nil
}

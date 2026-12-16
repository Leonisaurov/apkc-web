//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestN15ActualRenderbuffers(t *testing.T) {
	if _, e := n12TestELF(t); e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	s := new(RenderSurface)
	if e = s.Attach(3, 2); e != nil {
		t.Fatal(e)
	}
	if e = g.OpenRenderSurface(s, newN12TestBackend); e != nil {
		t.Fatal(e)
	}
	defer g.CloseRenderSurface(s)
	p, e := g.allocate(128)
	if e != nil {
		t.Fatal(e)
	}
	call := func(n string, a ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(n), a, nil)
		if e != nil {
			t.Fatal(n, e)
		}
		return v
	}
	reject := func(n string, a ...uint64) {
		t.Helper()
		if _, e := g.Call(g.stub(n), a, nil); e == nil {
			t.Fatal("unexpected success", n, a)
		}
	}
	get := func(a uint64) uint64 {
		t.Helper()
		v, e := g.memory.ReadUint(a, 4)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	put := func(a uint64, vs ...uint32) {
		t.Helper()
		buf := make([]byte, len(vs)*4)
		for i, v := range vs {
			binary.LittleEndian.PutUint32(buf[i*4:], v)
		}
		if e := g.memory.Write(a, buf); e != nil {
			t.Fatal(e)
		}
	}
	color := func(idx uint64, vs ...float32) {
		t.Helper()
		v := make([]uint32, len(vs))
		for i, f := range vs {
			v[i] = math.Float32bits(f)
		}
		put(p+32, v...)
		call("glClearBufferfv", 0x1800, idx, p+32)
	}
	expect := func(seq uint64, rgba [4]byte) {
		t.Helper()
		call("glBindFramebuffer", 0x8ca9, 0)
		call("glBlitFramebuffer", 0, 0, 3, 2, 0, 0, 3, 2, 0x4000, 0x2600)
		call("eglSwapBuffers", renderDisplay, renderWindow)
		st, b := s.Snapshot()
		if st.Sequence != seq || len(b) != 24 {
			t.Fatal(st, len(b))
		}
		for i := 0; i < len(b); i += 4 {
			if [4]byte(b[i:i+4]) != rgba {
				t.Fatal("pixel mismatch", i, b[i:i+4], rgba)
			}
		}
	}
	put(p+12, 0xa5a5a5a5)
	call("glGenRenderbuffers", 3, p)
	a, b, depth := get(p), get(p+4), get(p+8)
	if a == 0 || b == 0 || depth == 0 || a == b || depth == a || depth == b || get(p+12) != 0xa5a5a5a5 {
		t.Fatal("invalid renderbuffer names or overwritten guard")
	}
	call("glGenFramebuffers", 1, p+16)
	fbo := get(p + 16)
	call("glBindFramebuffer", 0x8d40, fbo)
	for i, id := range []uint64{a, b, depth} {
		call("glBindRenderbuffer", 0x8d41, id)
		format, attachment := uint64(0x8058), uint64(0x8ce0+i)
		if i == 2 {
			format, attachment = 0x88f0, 0x821a
		}
		call("glRenderbufferStorage", 0x8d41, format, 3, 2)
		call("glFramebufferRenderbuffer", 0x8d40, attachment, 0x8d41, id)
	}
	put(p+48, 0x8ce0, 0x8ce1)
	call("glDrawBuffers", 2, p+48)
	if st := call("glCheckFramebufferStatus", 0x8d40); st != 0x8cd5 {
		t.Fatal("incomplete MRT", st)
	}
	color(0, 1, 0, 0, 1)
	color(1, 0, 1, 0, 1)
	if e := g.PresentRenderSurface(s); e == nil {
		t.Fatal("offscreen draw presented")
	}
	call("glReadBuffer", 0x8ce0)
	expect(1, [4]byte{255, 0, 0, 255})
	call("glReadBuffer", 0x8ce1)
	expect(2, [4]byte{0, 255, 0, 255})
	// Replace both color attachments with different layers of one texture.
	call("glBindFramebuffer", 0x8d40, fbo)
	call("glFramebufferRenderbuffer", 0x8d40, 0x821a, 0x8d41, 0)
	call("glGenTextures", 1, p+20)
	tex := get(p + 20)
	call("glBindTexture", 0x8c1a, tex)
	call("glTexImage3D", 0x8c1a, 0, 0x8058, 3, 2, 2, 0, 0x1908, 0x1401, 0)
	call("glFramebufferTextureLayer", 0x8d40, 0x8ce0, tex, 0, 0)
	call("glFramebufferTextureLayer", 0x8d40, 0x8ce1, tex, 0, 1)
	if st := call("glCheckFramebufferStatus", 0x8d40); st != 0x8cd5 {
		t.Fatal("incomplete layered FBO", st)
	}
	color(0, 0, 0, 1, 1)
	color(1, 1, 1, 0, 1)
	call("glReadBuffer", 0x8ce0)
	expect(3, [4]byte{0, 0, 255, 255})
	call("glReadBuffer", 0x8ce1)
	expect(4, [4]byte{255, 255, 0, 255})
	// Resolve a real multisample renderbuffer into the default framebuffer.
	call("glBindFramebuffer", 0x8d40, fbo)
	call("glFramebufferTextureLayer", 0x8d40, 0x8ce1, 0, 0, 0)
	put(p+48, 0x8ce0)
	call("glDrawBuffers", 1, p+48)
	samples, e := g.renderDevice.backend.QueryInteger(0x8d57)
	if e != nil || samples < 4 {
		t.Fatal("minimum multisample support", samples, e)
	}
	call("glBindRenderbuffer", 0x8d41, a)
	call("glRenderbufferStorageMultisample", 0x8d41, 4, 0x8058, 3, 2)
	call("glFramebufferRenderbuffer", 0x8d40, 0x8ce0, 0x8d41, a)
	if st := call("glCheckFramebufferStatus", 0x8d40); st != 0x8cd5 {
		t.Fatal("incomplete MSAA FBO", st)
	}
	color(0, 1, 0, 1, 1)
	call("glReadBuffer", 0x8ce0)
	expect(5, [4]byte{255, 0, 255, 255})
	reject("glGenRenderbuffers", 1, ^uint64(0))
	reject("glDrawBuffers", 2, ^uint64(0))
	reject("glRenderbufferStorage", 0x8d41, 0x8058, 4097, 1)
	reject("glFramebufferTextureLayer", 0x8d40, 0x8ce0, tex, 0, 2048)
	call("glBindFramebuffer", 0x8d40, 0)
	call("glDeleteRenderbuffers", 3, p)
	call("glDeleteRenderbuffers", 3, p)
	call("glDeleteFramebuffers", 1, p+16)
	call("glDeleteTextures", 1, p+20)
	t.Log("N156 renderbuffers: 12 MRT, 12 layered, 6 multisample resolve pixels; real completeness and invalid pointers checked")
}

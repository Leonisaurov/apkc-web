//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestN15ActualPackedTextureTransfers(t *testing.T) {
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
	p, e := g.allocate(256)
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
	get := func(a uint64) uint64 {
		t.Helper()
		v, e := g.memory.ReadUint(a, 4)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	write := func(a uint64, b []byte) {
		t.Helper()
		if e := g.memory.Write(a, b); e != nil {
			t.Fatal(e)
		}
	}
	call("glGenTextures", 1, p)
	tex := get(p)
	call("glBindTexture", 0x0de1, tex)
	call("glTexParameteri", 0x0de1, 0x2801, 0x2600)
	call("glTexParameteri", 0x0de1, 0x2800, 0x2600)
	// Exact dimensions and packed type observed in Godot. NULL allocates only.
	call("glTexImage2D", 0x0de1, 0, 0x8059, 360, 640, 0, 0x1908, 0x8368, 0)
	call("glPixelStorei", 0x0cf5, 8)
	// 12 bytes per row, 16-byte stride; padding must not be read as a pixel.
	var data [28]byte
	for i, v := range []uint32{0xc00003ff, 0xc00ffc00, 0xfff00000, 0xdeadbeef, 0xffffffff, 0xc0000000, 0xc00003ff} {
		binary.LittleEndian.PutUint32(data[i*4:], v)
	}
	write(p+32, data[:])
	call("glTexImage2D", 0x0de1, 0, 0x8059, 3, 2, 0, 0x1908, 0x8368, p+32)
	call("glPixelStorei", 0x0cf5, 4)
	binary.LittleEndian.PutUint32(data[:4], 0xc00ffc00)
	write(p+64, data[:4])
	call("glTexSubImage2D", 0x0de1, 0, 1, 1, 1, 1, 0x1908, 0x8368, p+64)
	call("glGenFramebuffers", 1, p)
	fbo := get(p)
	call("glBindFramebuffer", 0x8d40, fbo)
	call("glFramebufferTexture2D", 0x8d40, 0x8ce0, 0x0de1, tex, 0)
	if v := call("glCheckFramebufferStatus", 0x8d40); v != 0x8cd5 {
		t.Fatal("packed FBO incomplete", v)
	}
	call("glBindFramebuffer", 0x8ca9, 0)
	call("glReadBuffer", 0x8ce0)
	call("glBlitFramebuffer", 0, 0, 3, 2, 0, 0, 3, 2, 0x4000, 0x2600)
	call("eglSwapBuffers", renderDisplay, renderWindow)
	st, rgba := s.Snapshot()
	want := []byte{255, 255, 255, 255, 0, 255, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255}
	if st.Sequence != 1 || string(rgba) != string(want) {
		t.Fatal("packed RGB10_A2 pixels", st, rgba, want)
	}
	if _, e := g.Call(g.stub("glTexImage2D"), []uint64{0x0de1, 0, 0x8059, 1, 1, 0, 0x1907, 0x8368, p + 32}, nil); e == nil {
		t.Fatal("incompatible packed format accepted")
	}
	t.Log("N156 packed RGB10_A2: original 360x640 null allocation, six exact framebuffer pixels and subimage")
}

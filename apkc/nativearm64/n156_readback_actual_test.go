//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestN15ActualReadback(t *testing.T) {
	if _, e := n12TestELF(t); e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	s := new(RenderSurface)
	if e = s.Attach(4, 3); e != nil {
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
	fp := func(n string, values ...float32) {
		t.Helper()
		var a []ScalarFloatArgument
		for _, v := range values {
			a = append(a, Float32Argument(v))
		}
		if _, _, e := g.CallWithFP(g.stub(n), nil, a); e != nil {
			t.Fatal(n, e)
		}
	}
	reset := func() {
		t.Helper()
		if e := g.memory.Write(p, bytes.Repeat([]byte{0xa5}, 256)); e != nil {
			t.Fatal(e)
		}
	}
	read := func(off uint64, size int) []byte {
		t.Helper()
		b := make([]byte, size)
		if e := g.memory.Read(p+off, b); e != nil {
			t.Fatal(e)
		}
		return b
	}
	bad := func(n string, a ...uint64) {
		t.Helper()
		if _, e := g.Call(g.stub(n), a, nil); e == nil {
			t.Fatal("unexpected success", n, a)
		}
	}
	fp("glClearColor", 0, 0, 1, 1)
	call("glClear", 0x4000)
	call("glEnable", 0x0c11)
	call("glScissor", 1, 0, 1, 1)
	fp("glClearColor", 1, 0, 0, 1)
	call("glClear", 0x4000)
	call("glDisable", 0x0c11)
	call("glPixelStorei", 0x0d05, 8)
	reset()
	call("glReadPixels", 1, 0, 1, 2, 0x1908, 0x1401, p+16)
	want := []byte{255, 0, 0, 255, 0xa5, 0xa5, 0xa5, 0xa5, 0, 0, 255, 255, 0xa5, 0xa5, 0xa5, 0xa5}
	if !bytes.Equal(read(16, len(want)), want) || !bytes.Equal(read(0, 16), bytes.Repeat([]byte{0xa5}, 16)) {
		t.Fatal("readback pixels, origin or pack padding", read(0, 32))
	}
	call("glGetIntegerv", 0x0d05, p+64)
	if binary.LittleEndian.Uint32(read(64, 4)) != 8 {
		t.Fatal("pack alignment not restored")
	}
	fp("glClearColor", 0.25, 0.5, 0.75, 1)
	call("glGetFloatv", 0x0c22, p+80)
	for i, f := range []float32{0.25, 0.5, 0.75, 1} {
		if binary.LittleEndian.Uint32(read(uint64(80+i*4), 4)) != math.Float32bits(f) {
			t.Fatal("float query clear color", i)
		}
	}
	fp("glClearDepthf", 0.375)
	call("glGetFloatv", 0x0b73, p+100)
	if binary.LittleEndian.Uint32(read(100, 4)) != math.Float32bits(0.375) || binary.LittleEndian.Uint32(read(104, 4)) != 0xa5a5a5a5 {
		t.Fatal("scalar query length or value")
	}
	call("glGetFloatv", 0x0b70, p+112)
	if binary.LittleEndian.Uint32(read(112, 4)) != 0 || binary.LittleEndian.Uint32(read(116, 4)) != math.Float32bits(1) || binary.LittleEndian.Uint32(read(120, 4)) != 0xa5a5a5a5 {
		t.Fatal("depth range query")
	}
	// Bound read FBO is independent of the window. The transfer must not swap.
	call("glGenTextures", 1, p)
	tex := uint64(binary.LittleEndian.Uint32(read(0, 4)))
	call("glBindTexture", 0x0de1, tex)
	call("glTexImage2D", 0x0de1, 0, 0x8058, 2, 2, 0, 0x1908, 0x1401, 0)
	call("glGenFramebuffers", 1, p)
	fbo := uint64(binary.LittleEndian.Uint32(read(0, 4)))
	call("glBindFramebuffer", 0x8d40, fbo)
	call("glFramebufferTexture2D", 0x8d40, 0x8ce0, 0x0de1, tex, 0)
	if call("glCheckFramebufferStatus", 0x8d40) != 0x8cd5 {
		t.Fatal("FBO incomplete")
	}
	fp("glClearColor", 0, 1, 0, 1)
	call("glClear", 0x4000)
	call("glBindFramebuffer", 0x8ca9, 0)
	call("glReadBuffer", 0x8ce0)
	call("glReadPixels", 0, 0, 2, 2, 0x1908, 0x1401, p+128)
	if !bytes.Equal(read(128, 16), bytes.Repeat([]byte{0, 255, 0, 255}, 4)) || s.State().Sequence != 0 {
		t.Fatal("FBO readback or unintended swap")
	}
	bad("glReadPixels", 0, 0, 1, 1, 0x1908, 0x1406, p+192)
	bad("glReadPixels", 0, 0, 4097, 1, 0x1908, 0x1401, p+192)
	bad("glReadPixels", 0x7fffffff, 0, 1, 1, 0x1908, 0x1401, p+192)
	bad("glReadPixels", 0, 0, 1, 1, 0x1908, 0x1401, 0)
	bad("glGetFloatv", 0x86a3, p+192)
	bad("glPixelStorei", 0x0d02, 2)
	if !bytes.Equal(read(192, 64), bytes.Repeat([]byte{0xa5}, 64)) {
		t.Fatal("invalid call wrote memory")
	}
	call("glGenBuffers", 1, p)
	buf := uint64(binary.LittleEndian.Uint32(read(0, 4)))
	call("glBindBuffer", 0x88eb, buf)
	call("glBufferData", 0x88eb, 64, 0, 0x88e4)
	bad("glReadPixels", 0, 0, 1, 1, 0x1908, 0x1401, p+192)
	call("glBindBuffer", 0x88eb, 0)
	if !bytes.Equal(read(192, 64), bytes.Repeat([]byte{0xa5}, 64)) {
		t.Fatal("PBO readback wrote client memory")
	}
	t.Log("N156 real readback: exact window/FBO pixels, pack padding, float state and rejected PBO")
}

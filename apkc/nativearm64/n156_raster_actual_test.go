//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestN15ActualRasterState(t *testing.T) {
	if _, e := n12TestELF(t); e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	s := new(RenderSurface)
	if e = s.Attach(4, 2); e != nil {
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
	call := func(n string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(n), args, nil)
		if e != nil {
			t.Fatal(n, e)
		}
		return v
	}
	fp := func(n string, x []uint64, vs ...float32) {
		t.Helper()
		a := make([]ScalarFloatArgument, len(vs))
		for i, v := range vs {
			a[i] = Float32Argument(v)
		}
		if _, _, e := g.CallWithFP(g.stub(n), x, a); e != nil {
			t.Fatal(n, e)
		}
	}
	read := func(a uint64) uint64 {
		t.Helper()
		v, e := g.memory.ReadUint(a, 4)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	shader := func(kind uint64, src string) uint64 {
		t.Helper()
		id := call("glCreateShader", kind)
		a, e := g.allocate(uint64(len(src) + 1))
		if e != nil {
			t.Fatal(e)
		}
		if e = g.memory.Write(a, append([]byte(src), 0)); e != nil {
			t.Fatal(e)
		}
		if e = g.memory.WriteUint(p, 8, a); e != nil {
			t.Fatal(e)
		}
		call("glShaderSource", id, 1, p, 0)
		call("glCompileShader", id)
		call("glGetShaderiv", id, 0x8b81, p+8)
		if read(p+8) != 1 {
			log, _ := g.renderDevice.backend.(ProgramRenderBackend).ShaderLog(uint32(id))
			t.Fatal(log)
		}
		return id
	}
	vs := shader(0x8b31, "#version 300 es\nvoid main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.-1.,0.,1.);}")
	fs := shader(0x8b30, "#version 300 es\nprecision highp float;out vec4 color;void main(){color=vec4(1.,0.,0.,1.);}")
	pr := call("glCreateProgram")
	call("glAttachShader", pr, vs)
	call("glAttachShader", pr, fs)
	call("glLinkProgram", pr)
	call("glGetProgramiv", pr, 0x8b82, p)
	if read(p) != 1 {
		t.Fatal("link")
	}
	call("glUseProgram", pr)
	call("glGenVertexArrays", 1, p)
	call("glBindVertexArray", read(p))
	call("glViewport", 0, 0, 4, 2)
	// Clear real color/depth/stencil attachments, including AAPCS64 float arguments.
	fp("glClearColor", nil, 0, 0, 1, 1)
	fp("glClearDepthf", nil, 1)
	call("glClearStencil", 3)
	call("glStencilMask", 255)
	call("glDepthMask", 1)
	call("glClear", 0x4000|0x0100|0x0400)
	call("glEnable", 0x0b71)
	call("glDepthFunc", 0x0201)
	call("glDepthMask", 0)
	call("glEnable", 0x0b90)
	call("glStencilFunc", 0x0202, 3, 255)
	call("glStencilOp", 0x1e00, 0x1e00, 0x1e00)
	call("glEnable", 0x0b44)
	call("glCullFace", 0x0405)
	call("glFrontFace", 0x0901)
	call("glEnable", 0x0be2)
	call("glBlendEquation", 0x8006)
	fp("glBlendColor", nil, 0.25, 0.25, 0.25, 0.25)
	call("glBlendFunc", 0x8001, 0x8002)
	call("glBlendFuncSeparate", 0x8001, 0x8002, 1, 0)
	// The left half receives the real blended draw. The right half is blocked by stencil.
	call("glEnable", 0x0c11)
	call("glScissor", 0, 0, 2, 2)
	call("glDrawArrays", 4, 0, 3)
	call("glScissor", 2, 0, 2, 2)
	call("glStencilFunc", 0x0202, 4, 255)
	call("glDrawArrays", 4, 0, 3)
	call("glDisable", 0x0c11)
	call("eglSwapBuffers", renderDisplay, renderWindow)
	st, rgba := s.Snapshot()
	if st.Sequence != 1 || len(rgba) != 32 {
		t.Fatal(st, len(rgba))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			want := [4]byte{0, 0, 255, 255}
			if x < 2 {
				want = [4]byte{64, 0, 191, 255}
			}
			got := [4]byte(rgba[(y*4+x)*4 : (y*4+x+1)*4])
			if got != want {
				t.Fatal(x, y, got, want)
			}
		}
	}
	// glClearBufferfv consumes a guest pointer, not FP register parameters.
	raw := make([]byte, 16)
	for i, v := range []float32{0, 1, 0, 1} {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v))
	}
	if e = g.memory.Write(p+32, raw); e != nil {
		t.Fatal(e)
	}
	call("glColorMask", 0, 1, 0, 0)
	call("glClearBufferfv", 0x1800, 0, p+32)
	call("eglSwapBuffers", renderDisplay, renderWindow)
	st, rgba = s.Snapshot()
	if st.Sequence != 2 {
		t.Fatal(st)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			want := [4]byte{0, 255, 255, 255}
			if x < 2 {
				want = [4]byte{64, 255, 191, 255}
			}
			got := [4]byte(rgba[(y*4+x)*4 : (y*4+x+1)*4])
			if got != want {
				t.Fatal("mask", x, y, got, want)
			}
		}
	}
	call("glDepthMask", 1)
	call("glClearBufferfv", 0x1801, 0, p+32)
	call("glGenTextures", 1, p)
	call("glBindTexture", 0x0de1, read(p))
	fp("glTexParameterf", []uint64{0x0de1, 0x2801}, 0x2601)
	for _, a := range [][]uint64{{0x1800, 0, 0}, {0x1800, 0, ^uint64(0)}, {0x1802, 0, p + 32}} {
		if _, e := g.Call(g.stub("glClearBufferfv"), a, nil); e == nil {
			t.Fatal("invalid clear accepted", a)
		}
	}
	t.Log("N156 raster: exact blended/stencil/masked clear pixels, real depth/stencil/face state and guest pointer rejection")
}

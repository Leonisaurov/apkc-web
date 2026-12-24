//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"testing"
)

func TestN15ActualVertexValues(t *testing.T) {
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
	p, e := g.allocate(512)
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
	callFP := func(n string, loc uint64, vs ...float32) {
		t.Helper()
		args := make([]ScalarFloatArgument, len(vs))
		for i, v := range vs {
			args[i] = Float32Argument(v)
		}
		if _, _, e := g.CallWithFP(g.stub(n), []uint64{loc}, args); e != nil {
			t.Fatal(n, e)
		}
	}
	write := func(a uint64, data []byte) {
		t.Helper()
		if e := g.memory.Write(a, data); e != nil {
			t.Fatal(e)
		}
	}
	store := func(a, v uint64, width int) {
		t.Helper()
		if e := g.memory.WriteUint(a, width, v); e != nil {
			t.Fatal(e)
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
		write(a, append([]byte(src), 0))
		store(p, a, 8)
		call("glShaderSource", id, 1, p, 0)
		call("glCompileShader", id)
		call("glGetShaderiv", id, 0x8b81, p+8)
		if read(p+8) != 1 {
			log, _ := g.renderDevice.backend.(ProgramRenderBackend).ShaderLog(uint32(id))
			t.Fatal("shader compile", log)
		}
		return id
	}
	vs := shader(0x8b31, `#version 300 es
layout(location=3) in vec4 f;layout(location=4) in uvec4 u;layout(location=5) in uvec4 a;out vec4 color;
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.-1.,0.,1.);color=vec4((f.rgb+vec3(u.rgb)+vec3(a.rgb))/255.,1.);}`)
	fs := shader(0x8b30, "#version 300 es\nprecision highp float;in vec4 color;out vec4 frag;void main(){frag=color;}")
	pr := call("glCreateProgram")
	call("glAttachShader", pr, vs)
	call("glAttachShader", pr, fs)
	call("glLinkProgram", pr)
	call("glGetProgramiv", pr, 0x8b82, p)
	if read(p) != 1 {
		log, _ := g.renderDevice.backend.(ProgramRenderBackend).ProgramLog(uint32(pr))
		t.Fatal(log)
	}
	call("glUseProgram", pr)
	call("glGenVertexArrays", 1, p)
	call("glBindVertexArray", read(p))
	callFP("glVertexAttrib4f", 3, 10, 20, 30, 0)
	call("glVertexAttribI4ui", 4, 1, 2, 3, 4)
	for _, v := range []struct {
		name string
		args []uint64
	}{{"glVertexAttribIPointer", []uint64{5, 4, 0x1401, 4, 4}}, {"glVertexAttribPointer", []uint64{5, 4, 0x1406, 0, 16, 0}}} {
		if _, e := g.Call(g.stub(v.name), v.args, nil); e == nil {
			t.Fatal("client pointer accepted", v)
		}
	}
	call("glGenBuffers", 1, p)
	buffer := read(p)
	call("glBindBuffer", 0x8892, buffer)
	write(p+128, []byte{91, 92, 93, 94, 2, 3, 4, 5, 2, 3, 4, 5, 2, 3, 4, 5})
	call("glBufferData", 0x8892, 16, p+128, 0x88e4)
	call("glVertexAttribIPointer", 5, 4, 0x1401, 4, 4)
	call("glEnableVertexAttribArray", 5)
	call("glViewport", 0, 0, 3, 2)
	call("glDrawArrays", 4, 0, 3)
	call("eglSwapBuffers", renderDisplay, renderWindow)
	st, rgba := s.Snapshot()
	if st.Sequence != 1 || len(rgba) != 24 {
		t.Fatal(st, len(rgba))
	}
	for i := 0; i < len(rgba); i += 4 {
		if [4]byte(rgba[i:i+4]) != [4]byte{13, 25, 37, 255} {
			t.Fatal("vertex value pixel", i, rgba)
		}
	}
	for _, args := range [][]uint64{{5, 5, 0x1401, 4, 0}, {5, 4, 0x1406, 4, 0}, {5, 4, 0x1401, 0xffffffff, 0}, {5, 4, 0x1401, 4, ^uint64(0)}} {
		if _, e := g.Call(g.stub("glVertexAttribIPointer"), args, nil); e == nil {
			t.Fatal("invalid pointer accepted", args)
		}
	}
	t.Log("N156 vertex values: 6 exact pixels from float generic, unsigned generic and integer VBO attributes; client pointers rejected")
}

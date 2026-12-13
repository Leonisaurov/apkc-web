//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"math"
	"testing"
)

func TestN15ActualUniforms(t *testing.T) {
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
	vs := shader(0x8b31, "#version 300 es\nvoid main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.-1.,0.,1.);}")
	fs := shader(0x8b30, `#version 300 es
precision highp float;precision highp int;
uniform vec4 color;uniform vec2 pair;uniform vec2 uv;uniform float f;uniform vec3 v;uniform vec4 vv;uniform mat3 m3;uniform mat4 m4;uniform int n[2];uniform ivec2 iv;uniform uint u[2];out vec4 frag;
void main(){frag=vec4((color.rgb+vec3(pair.x,uv.y,f)+v+vv.rgb+vec3(m3[0][0],m4[0][0],m4[1][1])+vec3(n[0]+iv.x,n[1]+iv.y,0)+vec3(float(u[0]),float(u[1]),0.))/255.,1.);}`)
	makeProgram := func(fs uint64) uint64 {
		t.Helper()
		pr := call("glCreateProgram")
		call("glAttachShader", pr, vs)
		call("glAttachShader", pr, fs)
		call("glLinkProgram", pr)
		call("glGetProgramiv", pr, 0x8b82, p)
		if read(p) != 1 {
			log, _ := g.renderDevice.backend.(ProgramRenderBackend).ProgramLog(uint32(pr))
			t.Fatal("program link", log)
		}
		return pr
	}
	program := makeProgram(fs)
	call("glUseProgram", program)
	lookup := func(n string, pr uint64, name string) uint64 {
		t.Helper()
		write(p+64, append([]byte(name), 0))
		return call(n, pr, p+64)
	}
	loc := func(name string) uint64 {
		t.Helper()
		v := lookup("glGetUniformLocation", program, name)
		if uint32(v) == 0xffffffff || v != lookup("glGetUniformLocation", program, name) {
			t.Fatal("invalid or unstable location", name, v)
		}
		return v
	}
	setFloats := func(n, name string, vs ...float32) {
		t.Helper()
		for i, v := range vs {
			store(p+128+uint64(i*4), uint64(math.Float32bits(v)), 4)
		}
		if n == "glUniformMatrix3fv" || n == "glUniformMatrix4fv" {
			call(n, loc(name), 1, 0, p+128)
		} else {
			call(n, loc(name), 1, p+128)
		}
	}
	setInts := func(n, name string, count uint64, vs ...uint32) {
		t.Helper()
		for i, v := range vs {
			store(p+128+uint64(i*4), uint64(v), 4)
		}
		call(n, loc(name), count, p+128)
	}
	callFP("glUniform4f", loc("color"), 1, 2, 3, 0)
	callFP("glUniform2f", loc("pair"), 2, 0)
	callFP("glUniform1f", loc("f"), 5)
	setFloats("glUniform2fv", "uv", 0, 4)
	setFloats("glUniform3fv", "v", 3, 6, 7)
	setFloats("glUniform4fv", "vv", 4, 8, 9, 0)
	setFloats("glUniformMatrix3fv", "m3", 1, 0, 0, 0, 0, 0, 0, 0, 0)
	setFloats("glUniformMatrix4fv", "m4", 10, 0, 0, 0, 0, 11, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	setInts("glUniform1iv", "n[0]", 2, 2, 0)
	call("glUniform1i", loc("n[1]"), 3)
	setInts("glUniform2iv", "iv", 1, 1, 2)
	setInts("glUniform1uiv", "u[0]", 2, 3, 0)
	call("glUniform1ui", loc("u[1]"), 4)
	if v := lookup("glGetUniformLocation", program, "missing_uniform"); uint32(v) != 0xffffffff {
		t.Fatal("absent uniform", v)
	}
	call("glUniform1iv", 0xffffffff, 1, 0xfffffffffffffff0) // API-defined inactive location: do not read value pointer.
	if _, e := g.Call(g.stub("glUniform2fv"), []uint64{loc("uv"), 1, 0xfffffffffffffff0}, nil); e == nil {
		t.Fatal("bad uniform memory accepted")
	}
	if _, e := g.Call(g.stub("glUniformMatrix3fv"), []uint64{loc("m3"), 1, 1, p + 128}, nil); e == nil {
		t.Fatal("invalid GLES transpose accepted")
	}
	if _, e := g.Call(g.stub("glUniform1iv"), []uint64{loc("n[0]"), 0xffffffff, p + 128}, nil); e == nil {
		t.Fatal("negative count accepted")
	}
	call("glGenVertexArrays", 1, p)
	call("glBindVertexArray", read(p))
	call("glViewport", 0, 0, 3, 2)
	call("glDrawArrays", 4, 0, 3)
	call("eglSwapBuffers", renderDisplay, renderWindow)
	st, rgba := s.Snapshot()
	if st.Sequence != 1 || len(rgba) != 24 {
		t.Fatal(st, len(rgba))
	}
	for i := 0; i < len(rgba); i += 4 {
		if [4]byte(rgba[i:i+4]) != [4]byte{17, 39, 35, 255} {
			t.Fatal("wrong uniform pixel", i, rgba)
		}
	}
	blockFS := shader(0x8b30, "#version 300 es\nprecision highp float;layout(std140) uniform Params { vec4 color; };out vec4 frag;void main(){frag=color;}")
	blockProgram := makeProgram(blockFS)
	index := lookup("glGetUniformBlockIndex", blockProgram, "Params")
	if uint32(index) == 0xffffffff {
		t.Fatal("real uniform block absent")
	}
	call("glUniformBlockBinding", blockProgram, index, 1)
	if idx := lookup("glGetUniformBlockIndex", blockProgram, "MissingBlock"); uint32(idx) != 0xffffffff {
		t.Fatal("missing block index", idx)
	}
	// Bind the real block to actual storage. Two records use the backend's
	// UBO alignment, not a guessed fixed offset. Verify both presented frames.
	call("glUseProgram", blockProgram)
	call("glGetIntegerv", 0x8a34, p)
	align := read(p)
	if align == 0 || align > 65536 {
		t.Fatal("unexpected UBO alignment", align)
	}
	off := (16 + align - 1) / align * align
	bufData, e := g.allocate(off + 16)
	if e != nil {
		t.Fatal(e)
	}
	for i, v := range []float32{1, 0, 0, 1} {
		store(bufData+uint64(i*4), uint64(math.Float32bits(v)), 4)
	}
	for i, v := range []float32{0, 1, 0, 1} {
		store(bufData+off+uint64(i*4), uint64(math.Float32bits(v)), 4)
	}
	call("glGenBuffers", 1, p)
	buffer := read(p)
	call("glBindBuffer", 0x8a11, buffer)
	call("glBufferData", 0x8a11, off+16, bufData, 0x88e4)
	assertColor := func(seq uint64, want [4]byte) {
		t.Helper()
		call("glDrawArrays", 4, 0, 3)
		call("eglSwapBuffers", renderDisplay, renderWindow)
		st, rgba := s.Snapshot()
		if st.Sequence != seq || len(rgba) != 24 {
			t.Fatal(st, len(rgba))
		}
		for i := 0; i < len(rgba); i += 4 {
			if [4]byte(rgba[i:i+4]) != want {
				t.Fatal("uniform block pixel", i, rgba, want)
			}
		}
	}
	call("glBindBufferBase", 0x8a11, 1, buffer)
	assertColor(2, [4]byte{255, 0, 0, 255})
	call("glBindBufferRange", 0x8a11, 1, buffer, off, 16)
	assertColor(3, [4]byte{0, 255, 0, 255})
	for _, args := range [][]uint64{{0x8a11, 1, buffer, ^uint64(0), 16}, {0x8a11, 1, buffer, 0, 0}, {0x8a11, 1, buffer, off + 16, 16}, {0x8892, 1, buffer, 0, 16}} {
		if _, e := g.Call(g.stub("glBindBufferRange"), args, nil); e == nil {
			t.Fatal("invalid range accepted", args)
		}
	}
	// Prove the range-capacity query restores the generic UBO binding when it fails.
	call("glGenBuffers", 1, p+4)
	other := read(p + 4)
	call("glBindBuffer", 0x8a11, other)
	for i, v := range []float32{0, 0, 1, 1} {
		store(p+128+uint64(i*4), uint64(math.Float32bits(v)), 4)
	}
	call("glBufferData", 0x8a11, 16, p+128, 0x88e4)
	if _, e := g.Call(g.stub("glBindBufferRange"), []uint64{0x8a11, 1, buffer, off + 16, 16}, nil); e == nil {
		t.Fatal("out of bounds storage accepted")
	}
	for i, v := range []float32{1, 1, 0, 1} {
		store(p+128+uint64(i*4), uint64(math.Float32bits(v)), 4)
	}
	call("glBufferSubData", 0x8a11, 0, 16, p+128)
	call("glBindBufferBase", 0x8a11, 1, other)
	assertColor(4, [4]byte{255, 255, 0, 255})
	call("glBindBufferRange", 0x8a11, 1, 0, ^uint64(0), 0)
	call("glDeleteBuffers", 2, p)
	t.Log("N156 UBO: 6 red base-bound, 6 green range-bound, 6 yellow restored-binding pixels, actual alignment and invalid ranges verified")
	t.Log("N156 uniforms: 6 exact shader pixels, scalar/vector/matrix values, signed and unsigned arrays, block lookup and binding, guard checks passed")
}

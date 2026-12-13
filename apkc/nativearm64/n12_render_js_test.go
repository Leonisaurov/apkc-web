//go:build js && wasm

package nativearm64

import (
	"fmt"
	"syscall/js"
	"testing"
)

func newN12TestBackend(w, h int) (RenderBackend, error) { return NewWebGL2Backend(w, h) }
func n12TestELF(t *testing.T) ([]byte, error) {
	a := js.Global().Get("apkcN12Fixture")
	if a.IsUndefined() {
		t.Skip("requires Chromium harness with AArch64 fixture")
	}
	n := a.Get("byteLength").Int()
	if n <= 0 || n > 1024*1024 {
		return nil, fmt.Errorf("invalid fixture length")
	}
	p := make([]byte, n)
	if js.CopyBytesToGo(p, a) != n {
		return nil, fmt.Errorf("short fixture")
	}
	return p, nil
}

func TestN15ActualWebGLIdentitySwizzle(t *testing.T) {
	if _, e := n12TestELF(t); e != nil {
		t.Fatal(e)
	}
	b0, e := NewWebGL2Backend(2, 2)
	if e != nil {
		t.Fatal(e)
	}
	defer b0.Close()
	b := b0.(*webGL2Backend)
	if e = b.TexParameteri(0x0de1, 0x8e42, 0x1903); e == nil {
		t.Fatal("unbound texture accepted")
	}
	id, e := b.CreateTexture()
	if e != nil {
		t.Fatal(e)
	}
	if e = b.BindTexture(0x0de1, id); e != nil {
		t.Fatal(e)
	}
	for i := uint32(0); i < 4; i++ {
		if e = b.TexParameteri(0x0de1, 0x8e42+i, int32(0x1903+i)); e != nil {
			t.Fatal(e)
		}
	}
	if e = b.TexParameteri(0x0de1, 0x8e43, 0x1903); e == nil {
		t.Fatal("nonidentity swizzle silently accepted")
	}
	if e = b.TexParameteri(0x8513, 0x8e42, 0x1903); e == nil {
		t.Fatal("wrong target accepted")
	}
	if e = b.TexParameteri(0x0de1, 0x2801, 0x2600); e != nil {
		t.Fatal(e)
	}
	t.Log("N156 WebGL2 identity swizzle and rejection of unsupported remapping")
}

func TestN15ActualWebGLUniformLifetime(t *testing.T) {
	if _, e := n12TestELF(t); e != nil {
		t.Fatal(e)
	}
	b0, e := NewWebGL2Backend(2, 2)
	if e != nil {
		t.Fatal(e)
	}
	defer b0.Close()
	b := b0.(*webGL2Backend)
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	shader := func(kind uint32, s string) uint32 {
		t.Helper()
		id, e := b.CreateShader(kind)
		check(e)
		check(b.ShaderSource(id, s))
		check(b.CompileShader(id))
		v, e := b.ShaderParameter(id, 0x8b81)
		check(e)
		if v != 1 {
			log, _ := b.ShaderLog(id)
			t.Fatal(log)
		}
		return id
	}
	vs := shader(0x8b31, "#version 300 es\nvoid main(){gl_Position=vec4(0.,0.,0.,1.);}")
	fs := shader(0x8b30, "#version 300 es\nprecision highp float;uniform vec4 colors[2];out vec4 frag;void main(){frag=colors[0]+colors[1];}")
	program := func() uint32 {
		t.Helper()
		p, e := b.CreateProgram()
		check(e)
		check(b.AttachShader(p, vs))
		check(b.AttachShader(p, fs))
		check(b.LinkProgram(p))
		return p
	}
	p, q := program(), program()
	check(b.UseProgram(p))
	get := func(p uint32, n string) int32 {
		t.Helper()
		v, e := b.UniformLocation(p, n)
		check(e)
		if v < 0 {
			t.Fatal("missing uniform", n)
		}
		return v
	}
	loc := get(p, "colors[0]")
	if get(p, "colors") != loc {
		t.Fatal("array alias changed location")
	}
	spec, _ := uniformOperation("glUniform4f")
	check(b.SetUniform(loc, spec, 1, []uint32{0, 0, 0, 0}))
	check(b.UseProgram(q))
	if e = b.SetUniform(loc, spec, 1, []uint32{0, 0, 0, 0}); e == nil {
		t.Fatal("foreign program location accepted")
	}
	check(b.UseProgram(p))
	check(b.LinkProgram(p))
	if e = b.SetUniform(loc, spec, 1, []uint32{0, 0, 0, 0}); e == nil {
		t.Fatal("stale location accepted after relink")
	}
	loc = get(p, "colors")
	check(b.SetUniform(loc, spec, 1, []uint32{0, 0, 0, 0}))
	check(b.UseProgram(q))
	check(b.DeleteProgram(p))
	if _, ok := b.uniformLocations[loc]; ok {
		t.Fatal("deleted program location retained")
	}
	t.Log("N156 WebGL2 uniform lifetime: array alias, foreign program, relink and deletion verified")
}

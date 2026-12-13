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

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

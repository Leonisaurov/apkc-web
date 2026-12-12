//go:build linux && cgo && apkc_egl_lab

package nativearm64

import (
	"os"
	"testing"
)

func newN12TestBackend(w, h int) (RenderBackend, error) { return NewLabEGLBackend(w, h) }
func n12TestELF(t *testing.T) ([]byte, error) {
	p := os.Getenv("APKC_N12_RENDER_ELF")
	if p == "" {
		t.Skip("set APKC_N12_RENDER_ELF to compiled AArch64 fixture")
	}
	return os.ReadFile(p)
}

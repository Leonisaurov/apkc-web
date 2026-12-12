//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

func TestN12ActualGuestRender(t *testing.T) {
	elf, err := n12TestELF(t)
	if err != nil {
		t.Fatal(err)
	}
	const w, h = 8, 6
	s := new(RenderSurface)
	if err = s.Attach(w, h); err != nil {
		t.Fatal(err)
	}
	b, err := newN12TestBackend(w, h)
	if err != nil {
		t.Fatal(err)
	}
	d, err := NewRenderDevice(s, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer d.Close()
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.SetRenderDevice(d); err != nil {
		t.Fatal(err)
	}
	if err = d.Present(); err == nil {
		t.Fatal("undrawn frame accepted")
	}
	img, err := g.LoadELF(elf)
	if err != nil {
		t.Fatal(err)
	}
	entry := img.ExportedSymbols["render_probe"]
	if entry == 0 {
		t.Fatal("fixture symbol absent")
	}
	args := []uint64{g.stub("glClearColor"), g.stub("glClear"), g.stub("glEnable"), g.stub("glScissor"), g.stub("glDisable"), g.stub("eglSwapBuffers"), renderDisplay, renderWindow}
	result, err := g.Call(entry, args, nil)
	if err != nil || result != 1 {
		t.Fatalf("guest draw: return=%d err=%v", result, err)
	}
	state, p := s.Snapshot()
	if state.Sequence != 1 || len(p) != w*h*4 {
		t.Fatal(state, len(p))
	}
	red, blue := 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			want := []byte{0, 0, 255, 255}
			if x < 4 && y >= 3 {
				want = []byte{255, 0, 0, 255}
				red++
			} else {
				blue++
			}
			off := (y*w + x) * 4
			if !bytes.Equal(p[off:off+4], want) {
				t.Fatalf("pixel (%d,%d) %v want %v", x, y, p[off:off+4], want)
			}
		}
	}
	t.Logf("N12 real guest frame %dx%d sequence=%d red=%d blue=%d", w, h, state.Sequence, red, blue)
	if out := os.Getenv("APKC_N12_RENDER_PNG"); out != "" {
		f, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(f, &image.NRGBA{Pix: p, Stride: w * 4, Rect: image.Rect(0, 0, w, h)})
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	if err = d.Present(); err == nil {
		t.Fatal("repeated presentation without draw accepted")
	}
	if err = s.Attach(9, 6); err != nil {
		t.Fatal(err)
	}
	if err = d.Present(); err == nil {
		t.Fatal("stale context accepted")
	}
	if _, p = s.Snapshot(); len(p) != 0 {
		t.Fatal("stale frame")
	}
}

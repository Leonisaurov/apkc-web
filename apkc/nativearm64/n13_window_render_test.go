//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import "testing"

// Run a real ARM64 fixture through the measured Java Surface identity and
// native window handle, then reopen the same surface after generation change.
func TestN13ActualNativeWindowRender(t *testing.T) {
	elf, e := n12TestELF(t)
	if e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	g.PrepareRenderBridge()
	s := new(RenderSurface)
	other := new(RenderSurface)
	if e = s.Attach(8, 6); e != nil {
		t.Fatal(e)
	}
	if e = other.Attach(8, 6); e != nil {
		t.Fatal(e)
	}
	ref, e := g.NewObjectRef(&testN13JavaSurface{s}, "android/view/Surface")
	if e != nil {
		t.Fatal(e)
	}
	h, e := g.Call(g.stub("ANativeWindow_fromSurface"), []uint64{g.JNIEnvHandle(), ref}, nil)
	if e != nil || h == 0 {
		t.Fatal(h, e)
	}
	if e = g.OpenRenderSurface(s, newN12TestBackend); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if g.renderDevice != nil {
			_ = g.CloseRenderSurface(s)
		}
	}()
	if e = g.OpenRenderSurface(other, newN12TestBackend); e == nil {
		t.Fatal("overlapping context accepted")
	}
	if e = g.PresentRenderSurface(other); e == nil {
		t.Fatal("wrong surface presented")
	}
	if e = g.PresentRenderSurface(s); e == nil {
		t.Fatal("undrawn surface presented")
	}
	img, e := g.LoadELF(elf)
	if e != nil {
		t.Fatal(e)
	}
	args := []uint64{g.stub("glClearColor"), g.stub("glClear"), g.stub("glEnable"), g.stub("glScissor"), g.stub("glDisable"), g.stub("eglSwapBuffers"), renderDisplay, renderWindow}
	if v, e := g.Call(img.ExportedSymbols["render_probe"], args, nil); e != nil || v != 1 {
		t.Fatal(v, e)
	}
	state, p := s.Snapshot()
	if state.Sequence != 1 || len(p) != 192 {
		t.Fatal(state, len(p))
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			off := (y*8 + x) * 4
			want := [4]byte{0, 0, 255, 255}
			if x < 4 && y >= 3 {
				want = [4]byte{255, 0, 0, 255}
			}
			if [4]byte(p[off:off+4]) != want {
				t.Fatalf("wrong pixel %d,%d", x, y)
			}
		}
	}
	if e = s.Attach(9, 6); e != nil {
		t.Fatal(e)
	}
	if e = g.PresentRenderSurface(s); e == nil {
		t.Fatal("stale generation presented")
	}
	if e = g.OpenRenderSurface(s, newN12TestBackend); e == nil {
		t.Fatal("reopened without closing old context")
	}
	if e = g.CloseRenderSurface(s); e != nil {
		t.Fatal(e)
	}
	if v, e := g.Call(g.stub("eglGetCurrentContext"), nil, nil); e != nil || v != 0 {
		t.Fatal(v, e)
	}
	if e = g.OpenRenderSurface(s, newN12TestBackend); e != nil {
		t.Fatal(e)
	}
	if _, p = s.Snapshot(); len(p) != 0 {
		t.Fatal("stale pixels after resize")
	}
	// Java EGL swap is allowed only after a guest draw.
	if _, e = g.Call(g.stub("glClearColor"), nil, []float32{0, 1, 0, 1}); e != nil {
		t.Fatal(e)
	}
	if _, e = g.Call(g.stub("glClear"), []uint64{0x4000}, nil); e != nil {
		t.Fatal(e)
	}
	if e = g.PresentRenderSurface(s); e != nil {
		t.Fatal(e)
	}
	state, p = s.Snapshot()
	if state.Sequence != 2 || len(p) != 216 {
		t.Fatal(state, len(p))
	}
	for i := 0; i < len(p); i += 4 {
		if [4]byte(p[i:i+4]) != [4]byte{0, 255, 0, 255} {
			t.Fatalf("wrong resized pixel %d: %v", i, p[i:i+4])
		}
	}
	if _, e = g.Call(g.stub("ANativeWindow_release"), []uint64{h}, nil); e != nil {
		t.Fatal(e)
	}
	t.Log("N13 actual native window lifecycle: 48+54 exact pixels; resize, close and reopen passed")
}

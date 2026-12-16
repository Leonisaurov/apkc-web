package nativearm64

import "testing"

func TestN12RenderBindingBeforeContext(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	r := ImportRequirement{Name: "glClear", Library: "libGLESv3.so"}
	if g.renderImportAddress(r, nil) {
		t.Fatal("implicit bridge")
	}
	g.PrepareRenderBridge()
	if !g.renderImportAddress(r, nil) {
		t.Fatal("late bridge not bound")
	}
	r.Library = "libEGL.so"
	if g.renderImportAddress(r, nil) {
		t.Fatal("wrong provider")
	}
	r.Library = "libuntrusted.so"
	if g.renderImportAddress(r, []string{"libGLESv3.so"}) {
		t.Fatal("substituted versioned provider")
	}
	r.Library = ""
	if g.renderImportAddress(r, []string{"libuntrusted.so"}) {
		t.Fatal("unrelated dependency")
	}
	if !g.renderImportAddress(r, []string{"libGLESv3.so"}) {
		t.Fatal("missing explicit graphics dependency")
	}
	if v, e := g.Call(g.stub("eglGetCurrentContext"), nil, nil); e != nil || v != 0 {
		t.Fatal(v, e)
	}
	if _, e = g.Call(g.stub("glClear"), []uint64{0x4000}, nil); e == nil {
		t.Fatal("draw without context succeeded")
	}
}

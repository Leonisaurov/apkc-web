package nativearm64

import "testing"

type testN13JavaSurface struct{ s *RenderSurface }

func (j *testN13JavaSurface) JNIRenderSurface() *RenderSurface { return j.s }

func TestN13NativeWindow(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	g.PrepareRenderBridge()
	if !g.renderImportAddress(ImportRequirement{Name: "ANativeWindow_fromSurface", Library: "libandroid.so"}, nil) || g.renderImportAddress(ImportRequirement{Name: "ANativeWindow_fromSurface", Library: "libEGL.so"}, nil) {
		t.Fatal("wrong provider")
	}
	s := new(RenderSurface)
	ref, e := g.NewObjectRef(&testN13JavaSurface{s}, "android/view/Surface")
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
	get := func(ref uint64) uint64 { return call("ANativeWindow_fromSurface", g.JNIEnvHandle(), ref) }
	if get(0) != 0 || get(ref) != 0 {
		t.Fatal("detached window fabricated")
	}
	if e = s.Attach(8, 6); e != nil {
		t.Fatal(e)
	}
	a := get(ref)
	if a == 0 || get(ref) != a {
		t.Fatal("window identity")
	}
	if call("ANativeWindow_getWidth", a) != 8 || call("ANativeWindow_getHeight", a) != 6 {
		t.Fatal("dimensions")
	}
	call("ANativeWindow_acquire", a)
	call("ANativeWindow_release", a)
	if e = s.Attach(10, 5); e != nil {
		t.Fatal(e)
	}
	if _, e = g.Call(g.stub("ANativeWindow_getWidth"), []uint64{a}, nil); e == nil {
		t.Fatal("stale window accepted")
	}
	b := get(ref)
	if b == 0 || b == a || call("ANativeWindow_getWidth", b) != 10 {
		t.Fatal("new generation not distinct")
	}
	call("ANativeWindow_release", a)
	call("ANativeWindow_release", a)
	if _, e = g.Call(g.stub("ANativeWindow_release"), []uint64{a}, nil); e == nil {
		t.Fatal("released handle reused")
	}
	// Releasing the Java local reference does not destroy a native reference.
	g.DeleteLocalRef(ref)
	if call("ANativeWindow_getHeight", b) != 5 {
		t.Fatal("native lifetime tied to JNI local ref")
	}
	if _, e = g.Call(g.stub("ANativeWindow_fromSurface"), []uint64{g.JNIEnvHandle(), ref}, nil); e == nil {
		t.Fatal("deleted JNI ref accepted")
	}
	s.Detach()
	call("ANativeWindow_release", b)
	if len(g.nativeWindows) != 0 {
		t.Fatal("leaked native windows")
	}
	bad, e := g.NewObjectRef(&testN13JavaSurface{s}, "fixture/Other")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = g.Call(g.stub("ANativeWindow_fromSurface"), []uint64{g.JNIEnvHandle(), bad}, nil); e == nil {
		t.Fatal("wrong type accepted")
	}
}

func TestN13RenderFactoryRejectsUnattached(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	s := new(RenderSurface)
	calls := 0
	factory := func(w, h int) (RenderBackend, error) { calls++; return nil, nil }
	if e = g.OpenRenderSurface(s, factory); e == nil || calls != 0 {
		t.Fatal("created context for unmeasured view")
	}
	if e = s.Attach(8, 6); e != nil {
		t.Fatal(e)
	}
	if e = g.OpenRenderSurface(s, factory); e == nil || calls != 1 {
		t.Fatal("nil backend accepted")
	}
	if v, e := g.Call(g.stub("eglGetCurrentContext"), nil, nil); e == nil && v != 0 {
		t.Fatal("fabricated context")
	}
}

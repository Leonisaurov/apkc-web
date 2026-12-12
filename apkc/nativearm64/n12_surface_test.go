package nativearm64

import (
	"bytes"
	"testing"
)

func TestN12RenderSurfaceLifecycle(t *testing.T) {
	s := new(RenderSurface)
	if state, p := s.Snapshot(); state.Attached || len(p) != 0 {
		t.Fatal(state, p)
	}
	for _, sz := range [][2]int{{0, 5}, {-1, 5}, {MaxRenderPixels, 2}, {MaxRenderPixels + 1, 1}} {
		if s.Attach(sz[0], sz[1]) == nil {
			t.Fatal("invalid dimensions", sz)
		}
	}
	if e := s.Attach(2, 3); e != nil {
		t.Fatal(e)
	}
	a, p := s.Snapshot()
	if !a.Attached || a.Generation != 1 || a.Sequence != 0 || len(p) != 0 {
		t.Fatal(a, p)
	}
	if e := s.Attach(2, 3); e != nil || s.State() != a {
		t.Fatal("same size changed generation", e, s.State())
	}
	if s.PresentRGBA(0, make([]byte, 24)) == nil || s.PresentRGBA(a.Generation, make([]byte, 23)) == nil {
		t.Fatal("invalid present")
	}
	data := bytes.Repeat([]byte{17, 48, 93, 255}, 6)
	if e := s.PresentRGBA(a.Generation, data); e != nil {
		t.Fatal(e)
	}
	data[0] = 99
	b, p := s.Snapshot()
	if b.Sequence != 1 || p[0] != 17 {
		t.Fatal(b, p)
	}
	p[0] = 200
	_, p = s.Snapshot()
	if p[0] != 17 {
		t.Fatal("snapshot aliases internal storage")
	}
	if e := s.Attach(3, 2); e != nil {
		t.Fatal(e)
	}
	c, p := s.Snapshot()
	if c.Generation != 2 || c.Sequence != 1 || len(p) != 0 {
		t.Fatal(c, p)
	}
	if s.PresentRGBA(a.Generation, data) == nil {
		t.Fatal("stale generation accepted")
	}
	s.Detach()
	s.Detach()
	d, p := s.Snapshot()
	if d.Attached || d.Generation != 3 || d.Width != 0 || len(p) != 0 {
		t.Fatal(d, p)
	}
	if s.PresentRGBA(d.Generation, nil) == nil {
		t.Fatal("detached present")
	}
	if e := s.Attach(3, 2); e != nil {
		t.Fatal(e)
	}
	if e := s.PresentRGBA(s.State().Generation, data); e != nil || s.State().Sequence != 2 {
		t.Fatal(e, s.State())
	}
}

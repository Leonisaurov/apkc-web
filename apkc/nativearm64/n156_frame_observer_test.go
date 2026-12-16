package nativearm64

import "testing"

func TestN156PresentationObserver(t *testing.T) {
	s := new(RenderSurface)
	calls := 0
	s.SetPresentationObserver(func(st SurfaceState, p []byte) {
		calls++
		if st.Sequence != uint64(calls) || !st.Attached || len(p) != 8 || p[0] != 17 {
			t.Fatal(st, p)
		}
		p[0] = 99
	})
	if e := s.Attach(2, 1); e != nil {
		t.Fatal(e)
	}
	st := s.State()
	rgba := []byte{17, 0, 0, 255, 0, 12, 0, 255}
	if e := s.PresentRGBA(st.Generation-1, rgba); e == nil {
		t.Fatal("stale present accepted")
	}
	if e := s.PresentRGBA(st.Generation, rgba[:4]); e == nil {
		t.Fatal("short present accepted")
	}
	if calls != 0 {
		t.Fatal("observer called without present")
	}
	if e := s.PresentRGBA(st.Generation, rgba); e != nil {
		t.Fatal(e)
	}
	_, p := s.Snapshot()
	if calls != 1 || p[0] != 17 || rgba[0] != 17 {
		t.Fatal("observer aliases or missing", calls, p)
	}
	s.Detach()
	if calls != 1 {
		t.Fatal("detach observed as frame")
	}
	if e := s.Attach(1, 2); e != nil {
		t.Fatal(e)
	}
	if e := s.PresentRGBA(s.State().Generation, rgba); e != nil {
		t.Fatal(e)
	}
	if calls != 2 {
		t.Fatal(calls)
	}
	s.SetPresentationObserver(nil)
	if e := s.PresentRGBA(s.State().Generation, rgba); e != nil {
		t.Fatal(e)
	}
	if calls != 2 || s.State().Sequence != 3 {
		t.Fatal(calls, s.State())
	}
}

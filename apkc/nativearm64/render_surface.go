package nativearm64

import "fmt"

// MaxRenderPixels bounds a single surface's RGBA backing storage (16 MiB).
const MaxRenderPixels = 4 * 1024 * 1024

// RenderSurface models a window supplied by the Android framework. It is not a
// GL context, and creating or attaching it does not produce a frame. Only the
// renderer may publish pixels, tagged with the current surface generation.
// Callers serialize access on the guest's logical execution thread.
type RenderSurface struct {
	width, height int
	generation    uint64
	sequence      uint64
	attached      bool
	pixels        []byte
	observer      func(SurfaceState, []byte)
}

type SurfaceState struct {
	Width, Height        int
	Generation, Sequence uint64
	Attached             bool
}

func (s *RenderSurface) State() SurfaceState {
	return SurfaceState{s.width, s.height, s.generation, s.sequence, s.attached}
}

func validRenderSize(w, h int) bool {
	return w > 0 && h > 0 && w <= MaxRenderPixels && h <= MaxRenderPixels/w
}

// Attach creates or resizes a measured surface. Resizing invalidates buffers
// from the old generation, but does not reset the lifetime frame counter.
func (s *RenderSurface) Attach(w, h int) error {
	if !validRenderSize(w, h) {
		return fmt.Errorf("invalid render surface dimensions %dx%d", w, h)
	}
	if s.attached && s.width == w && s.height == h {
		return nil
	}
	s.attached = true
	s.width, s.height = w, h
	s.generation++
	s.pixels = nil
	return nil
}

func (s *RenderSurface) Detach() {
	if !s.attached {
		return
	}
	s.attached = false
	s.width, s.height = 0, 0
	s.generation++
	s.pixels = nil
}

// PresentRGBA accepts top-left-origin RGBA8 readback from an actual rendering
// backend. It rejects stale work rather than showing pixels after a resize or
// surface destruction. The renderer's buffer is never retained by reference.
func (s *RenderSurface) PresentRGBA(generation uint64, pixels []byte) error {
	if !s.attached || generation != s.generation {
		return fmt.Errorf("stale or detached render surface generation %d", generation)
	}
	if len(pixels) != s.width*s.height*4 {
		return fmt.Errorf("render surface pixel length %d, want %d", len(pixels), s.width*s.height*4)
	}
	s.pixels = append(s.pixels[:0], pixels...)
	s.sequence++
	if s.observer != nil {
		state, copy := s.Snapshot()
		s.observer(state, copy)
	}
	return nil
}

// SetPresentationObserver installs an optional per-surface diagnostic callback.
// It observes only accepted presentations and receives an independent pixel copy.
// Callers must not reenter the surface from this synchronous callback.
func (s *RenderSurface) SetPresentationObserver(observer func(SurfaceState, []byte)) {
	s.observer = observer
}

// Snapshot returns only pixels from a successful presentation. An attached
// but undrawn surface has no snapshot, not a manufactured black frame.
func (s *RenderSurface) Snapshot() (SurfaceState, []byte) {
	return s.State(), append([]byte(nil), s.pixels...)
}

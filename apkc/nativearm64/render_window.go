package nativearm64

import "fmt"

// JNIRenderSurface is implemented by the framework's Surface object adapter.
// It exposes the actual logical surface, never a native host pointer.
type JNIRenderSurface interface {
	JNIRenderSurface() *RenderSurface
}

type guestNativeWindow struct {
	surface    *RenderSurface
	generation uint64
	refs       uint32
}

const maxGuestNativeWindows = 256

func nativeWindowImport(name string) bool {
	switch name {
	case "ANativeWindow_fromSurface", "ANativeWindow_acquire", "ANativeWindow_release", "ANativeWindow_getWidth", "ANativeWindow_getHeight":
		return true
	}
	return false
}

func (r *Guest) acquireNativeWindow(s *RenderSurface) (uint64, error) {
	if s == nil || !s.State().Attached {
		return 0, nil
	}
	state := s.State()
	for h, w := range r.nativeWindows {
		if w.surface == s && w.generation == state.Generation {
			if w.refs == ^uint32(0) {
				return 0, fmt.Errorf("native window reference overflow")
			}
			w.refs++
			return h, nil
		}
	}
	if len(r.nativeWindows) >= maxGuestNativeWindows {
		return 0, fmt.Errorf("native window limit")
	}
	// Allocate a guest-only opaque pointer; never reuse a released address.
	h, e := r.allocate(8)
	if e != nil {
		return 0, e
	}
	if r.nativeWindows == nil {
		r.nativeWindows = map[uint64]*guestNativeWindow{}
	}
	r.nativeWindows[h] = &guestNativeWindow{s, state.Generation, 1}
	return h, nil
}

func (r *Guest) callNativeWindow(c *CPU, name string) error {
	if name == "ANativeWindow_fromSurface" {
		if c.X[0] != r.JNIEnvHandle() {
			return fmt.Errorf("ANativeWindow_fromSurface invalid JNIEnv")
		}
		ref := c.X[1]
		if ref == 0 {
			c.X[0] = 0
			return nil
		}
		v, ok := r.ObjectRef(ref)
		if !ok || jniClassNameForField(r.objectRefs[ref].class) != "android/view/Surface" {
			return fmt.Errorf("ANativeWindow_fromSurface requires live android/view/Surface")
		}
		provider, ok := v.(JNIRenderSurface)
		if !ok {
			return fmt.Errorf("android/view/Surface has no native surface adapter")
		}
		h, e := r.acquireNativeWindow(provider.JNIRenderSurface())
		c.X[0] = h
		return e
	}
	w := r.nativeWindows[c.X[0]]
	if w == nil {
		return fmt.Errorf("%s invalid native window %#x", name, c.X[0])
	}
	// Destruction does not discard outstanding native references; callers can
	// release stale windows, but cannot query them as current drawable windows.
	if name == "ANativeWindow_release" {
		w.refs--
		if w.refs == 0 {
			delete(r.nativeWindows, c.X[0])
		}
		return nil
	}
	if name == "ANativeWindow_acquire" {
		if w.refs == ^uint32(0) {
			return fmt.Errorf("native window reference overflow")
		}
		w.refs++
		return nil
	}
	s := w.surface.State()
	if !s.Attached || s.Generation != w.generation {
		return fmt.Errorf("%s stale native window generation", name)
	}
	switch name {
	case "ANativeWindow_getWidth":
		c.X[0] = uint64(s.Width)
	case "ANativeWindow_getHeight":
		c.X[0] = uint64(s.Height)
	default:
		return fmt.Errorf("unsupported native window import %s", name)
	}
	return nil
}

// RenderBackendFactory must create a real current context of the requested
// dimensions on the owning execution thread. No factory is selected implicitly.
type RenderBackendFactory func(width, height int) (RenderBackend, error)

// OpenRenderSurface binds a measured Java surface to the actual backend. It
// never attaches or sizes the Java surface itself. Existing live contexts
// must be explicitly closed before another surface/generation is opened.
func (r *Guest) OpenRenderSurface(s *RenderSurface, factory RenderBackendFactory) error {
	if s == nil || !s.State().Attached || factory == nil {
		return fmt.Errorf("render surface not attached or backend factory absent")
	}
	if d := r.renderDevice; d != nil && !d.closed {
		if d.surface == s && d.valid() {
			return nil
		}
		return fmt.Errorf("close previous render context before opening a new surface")
	}
	state := s.State()
	b, e := factory(state.Width, state.Height)
	if e != nil {
		return e
	}
	if b == nil {
		return fmt.Errorf("render backend factory returned nil")
	}
	if s.State() != state {
		b.Close()
		return fmt.Errorf("surface changed while creating context")
	}
	d, e := NewRenderDevice(s, b)
	if e != nil {
		b.Close()
		return e
	}
	if e = r.SetRenderDevice(d); e != nil {
		d.Close()
		return e
	}
	return nil
}

// SwapRenderSurface is the EGL swap boundary. A successful empty swap
// is distinct from an authentic new readback.
func (r *Guest) SwapRenderSurface(s *RenderSurface) (bool,error) {
	if r.renderDevice == nil || r.renderDevice.surface != s || r.renderBindingSuspended {
		return false, fmt.Errorf("surface does not own current context")
	}
	return r.renderDevice.Swap()
}

// PresentRenderSurface is the strict explicit readback boundary. The exact
// attached surface must own the context and have new window drawing.
func (r *Guest) PresentRenderSurface(s *RenderSurface) error {
	if r.renderDevice == nil || r.renderDevice.surface != s || r.renderBindingSuspended {
		return fmt.Errorf("surface does not own current context")
	}
	return r.renderDevice.Present()
}

// CloseRenderSurface is the matching EGL destruction boundary. Detachment
// remains the framework's responsibility; this closes the actual backend.
func (r *Guest) CloseRenderSurface(s *RenderSurface) error {
	d := r.renderDevice
	if d == nil || d.surface != s {
		return fmt.Errorf("surface does not own current context")
	}
	e := d.Close()
	if x := r.SetRenderDevice(nil); x != nil && e == nil {
		e = x
	}
	return e
}

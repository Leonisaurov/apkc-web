package nativearm64

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

// RenderBackend is the narrow host graphics contract. Calls are serialized by
// the guest. Implementations must use a real graphics context, not synthesize
// pixel buffers. The backend dimensions match its attached surface generation.
type RenderBackend interface {
	ClearColor(r, g, b, a float32) error
	Clear(mask uint32) error
	Flush() error // submit real graphics commands and detect a lost context
	Scissor(x, y, w, h int32) error
	Viewport(x, y, w, h int32) error
	Enable(cap uint32, enabled bool) error
	ReadRGBA(width, height int) ([]byte, error) // GL bottom-left origin
	QueryString(pname uint32) (string, error)
	QueryInteger(pname uint32) (int32, error)
	Close() error
}

// RenderDevice is an explicitly attached graphics context. No implicit context
// creation occurs on eglGetCurrentContext. A valid empty swap does not publish a frame.
// This is the initial raster subset, not a complete EGL/GLES implementation.
type RenderDevice struct {
	surface       *RenderSurface
	backend       RenderBackend
	generation    uint64
	dirty, closed bool
	readFramebuffer, drawFramebuffer uint32
	bufferMaps map[uint32]guestBufferMap
}

func NewRenderDevice(surface *RenderSurface, backend RenderBackend) (*RenderDevice, error) {
	if surface == nil || backend == nil || !surface.State().Attached {
		return nil, fmt.Errorf("graphics requires attached surface and backend")
	}
	return &RenderDevice{surface: surface, backend: backend, generation: surface.State().Generation}, nil
}
func (d *RenderDevice) valid() bool {
	return d != nil && !d.closed && d.surface.State().Attached && d.generation == d.surface.State().Generation
}
// Swap accepts a valid EGL swap even when the guest has not drawn to the
// window. It must not invent pixels or increment the presentation sequence.
// Present remains the stricter explicit evidence/readback boundary.
func (d *RenderDevice) Swap() (bool, error) {
	if !d.valid() {
		return false, fmt.Errorf("graphics context is stale or closed")
	}
	// EGL swap has an implicit client API flush even if nothing changed.
	// This also detects context loss before acknowledging an empty swap.
	if err := d.backend.Flush(); err != nil {
		return false, err
	}
	if !d.dirty {
		return false, nil
	}
	if err := d.Present(); err != nil {
		return false, err
	}
	return true, nil
}
func (d *RenderDevice) Present() error {
	if !d.valid() {
		return fmt.Errorf("graphics context is stale or closed")
	}
	if !d.dirty {
		return fmt.Errorf("no guest draw since previous presentation")
	}
	s := d.surface.State()
    var restore func() error
    if d.readFramebuffer!=0 {
        b,ok:=d.backend.(TargetRenderBackend);if !ok{return fmt.Errorf("read framebuffer backend missing")}
        if e:=b.BindFramebuffer(0x8ca8,0);e!=nil{return e}
        restore=func()error{return b.BindFramebuffer(0x8ca8,d.readFramebuffer)}
    }
    pixels,err:=d.backend.ReadRGBA(s.Width,s.Height)
    if restore!=nil{if e:=restore();err==nil{err=e}}
	if err != nil {
		return err
	}
	if len(pixels) != s.Width*s.Height*4 {
		return fmt.Errorf("backend returned incorrect pixel length")
	}
	// GL readback begins at the bottom row; Android/Canvas presentation at top.
	stride := s.Width * 4
	tmp := make([]byte, stride)
	for i, j := 0, s.Height-1; i < j; i, j = i+1, j-1 {
		a, b := pixels[i*stride:(i+1)*stride], pixels[j*stride:(j+1)*stride]
		copy(tmp, a)
		copy(a, b)
		copy(b, tmp)
	}
	if err = d.surface.PresentRGBA(d.generation, pixels); err != nil {
		return err
	}
	d.dirty = false
	return nil
}
func (d *RenderDevice) Close() error {
	if d == nil || d.closed {
		return nil
	}
	d.closed = true
	return d.backend.Close()
}

// PrepareRenderBridge opts into provider-scoped graphics imports before ELF
// relocation. A Java window/context can arrive later. Calls before make-current
// cannot fabricate an EGL context or report successful GL commands.
func (r *Guest) PrepareRenderBridge() { r.renderBridge = true }

// SetRenderDevice attaches a context which the host has actually made current.
// Context replacement uses the same guest ABI stubs, never host pointers.
func (r *Guest) SetRenderDevice(d *RenderDevice) error {
	if d != nil && !d.valid() {
		return fmt.Errorf("invalid render device")
	}
	if r.renderDevice != nil && r.renderDevice != d && !r.renderDevice.closed {
		return fmt.Errorf("close previous render device first")
	}
	if r.renderDevice != d {
		r.renderStrings = nil
		if old := r.renderDevice; old != nil {
			for id, m := range old.bufferMaps {
				r.release(m.ptr)
				delete(old.bufferMaps, id)
			}
		}
	}
	r.renderDevice = d
	r.PrepareRenderBridge()
	return nil
}
func renderLibrary(symbol, name string) bool {
	if nativeWindowImport(symbol) {
		return name == "libandroid.so"
	}
	if strings.HasPrefix(symbol, "egl") {
		return name == "libEGL.so"
	}
	return strings.HasPrefix(symbol, "gl") && (name == "libGLESv2.so" || name == "libGLESv3.so")
}
func renderImport(name string) bool {
	if renderBufferMapImport(name) || renderReadbackImport(name) || renderGeometryImport(name) || renderIndexedImport(name) || renderTargetImport(name) || textureUploadImport(name) || renderQueryImport(name) || renderUniformImport(name) || renderBufferBindingImport(name) || renderVertexValueImport(name) || renderSyncImport(name) || renderRasterImport(name) || renderbufferImport(name) || nativeWindowImport(name) {
		return true
	}
	switch name {
	case "glGetString", "glGetStringi", "glGetIntegerv", "glGetInteger64v", "glClearColor", "glClear", "glScissor", "glViewport", "glEnable", "glDisable", "eglGetCurrentDisplay", "eglGetCurrentContext", "eglGetProcAddress", "eglSwapBuffers":
		return true
	}
	return false
}

// A real platform graphics export without a bridge implementation cannot use
// the unrelated guest EGL dispatch table. Keep ELF binding valid but fail on
// execution, not on discovery of an optional import. Preserve data symbols.
func (r *Guest) unavailableRenderExport(symbol, provider string, kind elf.SymType) bool {
	return r.renderBridge && kind == elf.STT_FUNC && renderLibrary(symbol, provider) && !renderImport(symbol)
}
func (r *Guest) renderUnavailableStub(symbol, provider string) uint64 {
	return r.stub("render-unavailable:" + provider + ":" + symbol)
}

const renderDisplay uint64 = 0x45474c01
const renderContext uint64 = 0x45474c02
const renderWindow uint64 = 0x45474c03

func (r *Guest) renderImportAddress(req ImportRequirement, needed []string) bool {
	if !r.renderBridge || !renderImport(req.Name) {
		return false
	}
	if req.Library != "" {
		return renderLibrary(req.Name, req.Library)
	}
	for _, n := range needed {
		if renderLibrary(req.Name, n) {
			return true
		}
	}
	return false
}
func (r *Guest) callRenderImport(c *CPU, name string) error {
	d := r.renderDevice
	if c != r.cpu {
		return fmt.Errorf("graphics calls require owning guest thread")
	}
	if nativeWindowImport(name) {
		return r.callNativeWindow(c, name)
	}
	switch name {
	case "eglGetCurrentDisplay", "eglGetCurrentContext":
		c.X[0] = 0
		if d.valid() && !r.renderBindingSuspended {
			if name == "eglGetCurrentDisplay" {
				c.X[0] = renderDisplay
			} else {
				c.X[0] = renderContext
			}
		}
		return nil
	case "eglGetProcAddress":
		n, err := readCStringLimit(c.Memory, c.X[0], 256)
		if err != nil {
			return err
		}
		c.X[0] = 0
		if renderImport(n) && !nativeWindowImport(n) {
			c.X[0] = r.stub(n)
		}
		return nil
	}
	if !d.valid() || r.renderBindingSuspended {
		return fmt.Errorf("%s requires current attached graphics context", name)
	}
	if renderBufferMapImport(name) {
		return r.callBufferMap(c, name)
	}
	if err := r.guardMappedBuffers(c, name); err != nil {
		return err
	}
	if renderReadbackImport(name) {
		return d.callReadback(c, name)
	}
	if renderGeometryImport(name) {
		if name == "glDeleteBuffers" && len(d.bufferMaps) != 0 {
			n := int32(c.X[0])
			if n > 0 && n <= maxGeometryObjects {
				return r.deleteMappedBuffers(c, n)
			}
		}
		return d.callGeometry(c, name)
	}
	if renderIndexedImport(name) {return d.callIndexed(c,name)}
	if renderTargetImport(name){return d.callTarget(c,name)}
	if textureUploadImport(name){return d.callTextureUpload(c,name)}
	if renderQueryImport(name){return d.callQuery(c,name)}
	if renderUniformImport(name){return d.callUniform(c,name)}
	if renderBufferBindingImport(name){return d.callBufferBinding(c,name)}
	if renderVertexValueImport(name){return d.callVertexValue(c,name)}
	if renderSyncImport(name){return d.callSync(c,name)}
 if renderRasterImport(name){return d.callRaster(c,name)}
 if renderbufferImport(name){return d.callRenderbuffer(c,name)}
	f := func(i int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(c.V[i][:4])) }
	x := func(i int) int32 { return int32(c.X[i]) }
	switch name {
	case "glGetStringi":
		// The implemented bridge advertises no optional GLES extensions.
		// Do not offer Mesa extensions that cannot be called through WebGL.
		return fmt.Errorf("GL extension index %#x not available in bridge", c.X[1])
	case "glGetString":
		pname := uint32(c.X[0])
		if p := r.renderStrings[pname]; p != 0 {
			c.X[0] = p
			return nil
		}
		switch pname {
		case 0x1f00, 0x1f01, 0x1f02, 0x8b8c, 0x1f03:
		default:
			return fmt.Errorf("unsupported glGetString enum %#x", pname)
		}
		var v string
		var err error
		if pname != 0x1f03 {v,err=d.backend.QueryString(pname)}
		if err != nil {
			return err
		}
		if (len(v) == 0 && pname != 0x1f03) || len(v) > 4096 || strings.ContainsRune(v, 0) {
			return fmt.Errorf("invalid GL string")
		}
		p, err := r.allocate(uint64(len(v) + 1))
		if err != nil {
			return err
		}
		if err = c.Memory.Write(p, append([]byte(v), 0)); err != nil {
			return err
		}
		if r.renderStrings == nil {
			r.renderStrings = map[uint32]uint64{}
		}
		r.renderStrings[pname] = p
		c.X[0] = p
		return nil
	case "glGetIntegerv", "glGetInteger64v":
		return d.queryLimits(c,name=="glGetInteger64v")
	case "glClearColor":
		return d.backend.ClearColor(f(0), f(1), f(2), f(3))
	case "glClear":
		if err := d.backend.Clear(uint32(c.X[0])); err != nil {
			return err
		}
		if c.X[0]&0x4000 != 0 {
			d.markWindowDraw()
		}
		return nil
	case "glScissor":
		return d.backend.Scissor(x(0), x(1), x(2), x(3))
	case "glViewport":
		return d.backend.Viewport(x(0), x(1), x(2), x(3))
	case "glEnable", "glDisable":
		return d.backend.Enable(uint32(c.X[0]), name == "glEnable")
	case "eglSwapBuffers":
		if c.X[0] != renderDisplay || c.X[1] != renderWindow {
			return fmt.Errorf("eglSwapBuffers invalid display/surface")
		}
		if _, err := d.Swap(); err != nil {
			return err
		}
		c.X[0] = 1
		return nil
	}
	return fmt.Errorf("unsupported graphics import %s", name)
}

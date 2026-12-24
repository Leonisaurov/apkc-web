package nativearm64

import "fmt"

// EGLSession is the framework-facing single-window, ES3 EGL subset. Java
// objects refer to opaque tokens; they are not host EGL pointers. Config
// capabilities are obtained from a real backend, never from an assumed device.
// Actual context creation is deferred until a measured window is made current
// because WebGL creates the canvas and context together.
type EGLSession struct {
	guest *Guest
	factory RenderBackendFactory
	config map[int32]int32
	initialized bool
	next, context, window uint64
	surface *RenderSurface
	generation uint64
	current bool
}
const (
	EGLSuccess int32 = 0x3000
	EGLNotInitialized int32 = 0x3001
	EGLBadAccess int32 = 0x3002
	EGLBadAlloc int32 = 0x3003
	EGLBadAttribute int32 = 0x3004
	EGLBadConfig int32 = 0x3005
	EGLBadContext int32 = 0x3006
	EGLBadMatch int32 = 0x3009
	EGLBadNativeWindow int32 = 0x300b
	EGLBadParameter int32 = 0x300c
	EGLBadSurface int32 = 0x300d
	EGLContextLost int32 = 0x300e
)
func NewEGLSession(g *Guest, factory RenderBackendFactory) *EGLSession {
	return &EGLSession{guest:g,factory:factory}
}
func queryEGLConfig(b RenderBackend) (map[int32]int32,error) {
	// EGL channel/depth/stencil sizes correspond to GL default framebuffer bits.
	pairs:=map[int32]uint32{0x3024:0x0d52,0x3023:0x0d53,0x3022:0x0d54,0x3021:0x0d55,0x3025:0x0d56,0x3026:0x0d57,0x3031:0x80a9,0x3032:0x80a8}
	m:=make(map[int32]int32)
	for egl,gl:=range pairs {
		v,e:=b.QueryInteger(gl);if e!=nil{return nil,fmt.Errorf("query EGL config %#x: %w",egl,e)}
		m[egl]=v
	}
	// Logical window and ES3 compatibility; no multisample/config variants
	// beyond the backend just measured.
	m[0x3033]=4 // EGL_WINDOW_BIT: composited logical window
	m[0x3040]=0x44 // GLES2-compatible config, ES3 context
	m[0x3028]=1 // config ID
	m[0x3020]=m[0x3024]+m[0x3023]+m[0x3022]+m[0x3021]
	return m,nil
}
func (e *EGLSession) Initialize() (int32,error) {
	if e.initialized{return EGLSuccess,nil}
	if e.guest==nil||e.factory==nil{return EGLNotInitialized,fmt.Errorf("real render backend absent")}
	if e.guest.renderDevice!=nil{return EGLBadAccess,fmt.Errorf("guest already owns graphics context")}
	b,err:=e.factory(1,1);if err!=nil||b==nil{return EGLNotInitialized,fmt.Errorf("probe render backend: %v",err)}
	config,err:=queryEGLConfig(b)
	closeErr:=b.Close()
	if err!=nil{return EGLNotInitialized,err};if closeErr!=nil{return EGLNotInitialized,closeErr}
	e.config=config;e.initialized=true
	return EGLSuccess,nil
}
func (e *EGLSession) ConfigAttribute(attr int32)(int32,bool) {
	if !e.initialized{return 0,false};v,ok:=e.config[attr];return v,ok
}
// Attributes are pairs followed by EGL_NONE. Unknown attributes fail closed;
// a well-formed but unsatisfied request returns zero configurations.
func (e *EGLSession) ChooseConfig(attrs []int32)(bool,int32) {
	if !e.initialized{return false,EGLNotInitialized}
	if len(attrs)==0{return true,EGLSuccess}
	if len(attrs)>129{return false,EGLBadAttribute}
	match:=true
	for i:=0;i<len(attrs);i+=2 {
		k:=attrs[i]
		if k==0x3038 {if i!=len(attrs)-1{return false,EGLBadAttribute};return match,EGLSuccess}
		if i+1>=len(attrs){return false,EGLBadAttribute}
		want:=attrs[i+1];v,ok:=e.config[k];if !ok{return false,EGLBadAttribute}
		if want == -1 {continue}
		if want < 0 {return false,EGLBadAttribute}
		switch k {
		case 0x3033,0x3040: match=match&&v&want==want
		case 0x3028:match=match&&v==want
		default:match=match&&v>=want
		}
	}
	return false,EGLBadAttribute
}
func (e *EGLSession) token() uint64 {e.next++;return e.next}
func (e *EGLSession) CreateContext(version int32,share uint64)(uint64,int32) {
	if !e.initialized{return 0,EGLNotInitialized}
	if version!=3||share!=0{return 0,EGLBadMatch}
	if e.context!=0{return 0,EGLBadAccess}
	e.context=e.token();return e.context,EGLSuccess
}
func (e *EGLSession) CreateWindow(s *RenderSurface)(uint64,int32) {
	if !e.initialized{return 0,EGLNotInitialized}
	if s==nil||!s.State().Attached{return 0,EGLBadNativeWindow}
	if e.window!=0{return 0,EGLBadAccess}
	e.surface=s;e.generation=s.State().Generation;e.window=e.token();return e.window,EGLSuccess
}
func (e *EGLSession) validWindow(w uint64)bool {
	return w!=0&&w==e.window&&e.surface!=nil&&e.surface.State().Attached&&e.surface.State().Generation==e.generation
}
func (e *EGLSession) MakeCurrent(draw,read,context uint64)(int32,error) {
	if !e.initialized{return EGLNotInitialized,nil}
	if draw==0&&read==0&&context==0 {
		e.current=false;e.guest.renderBindingSuspended=true;return EGLSuccess,nil
	}
	if context==0||context!=e.context{return EGLBadContext,nil}
	if draw!=read||!e.validWindow(draw){return EGLBadSurface,nil}
	if err:=e.guest.OpenRenderSurface(e.surface,e.factory);err!=nil{return EGLBadAlloc,err}
	actual,err:=queryEGLConfig(e.guest.renderDevice.backend)
	if err==nil {
		for k,v:=range e.config {if actual[k]!=v{err=fmt.Errorf("EGL config changed %#x: %d -> %d",k,v,actual[k]);break}}
	}
	if err!=nil{_ = e.guest.CloseRenderSurface(e.surface);e.current=false;return EGLBadMatch,err}
	e.current=true;e.guest.renderBindingSuspended=false
	e.guest.recordGuestDiagnostic(fmt.Sprintf("EGL make-current actual backend %dx%d generation=%d",e.surface.State().Width,e.surface.State().Height,e.generation))
	return EGLSuccess,nil
}
func (e *EGLSession) Swap(window uint64)(int32,error) {
	if !e.current||!e.validWindow(window){return EGLBadSurface,nil}
	presented,err:=e.guest.SwapRenderSurface(e.surface);if err!=nil{return EGLBadAccess,err}
	if presented {
		e.guest.recordGuestDiagnostic(fmt.Sprintf("EGL actual guest swap sequence=%d",e.surface.State().Sequence))
	} else {
		e.guest.recordGuestDiagnostic(fmt.Sprintf("EGL empty swap (no new window frame) sequence=%d",e.surface.State().Sequence))
	}
	return EGLSuccess,nil
}
func (e *EGLSession) closeBound() error {
	e.current=false;e.guest.renderBindingSuspended=true
	if e.guest.renderDevice!=nil&&e.surface!=nil{return e.guest.CloseRenderSurface(e.surface)}
	return nil
}
func (e *EGLSession) DestroyWindow(window uint64)(int32,error) {
	if window==0||window!=e.window{return EGLBadSurface,nil}
	if e.current{return EGLBadAccess,nil}
	// WebGL context belongs to its canvas; destroying that canvas loses
	// context resources. Mark the token invalid rather than pretend preservation.
	hadBackend:=e.guest.renderDevice!=nil
	if err:=e.closeBound();err!=nil{return EGLBadAccess,err}
	e.window=0;e.surface=nil;e.generation=0
	if hadBackend {e.context=0;return EGLContextLost,nil}
	return EGLSuccess,nil
}
func (e *EGLSession) DestroyContext(context uint64)(int32,error) {
	if context==0||context!=e.context{return EGLBadContext,nil}
	if e.current{return EGLBadAccess,nil}
	if err:=e.closeBound();err!=nil{return EGLBadAccess,err}
	e.context=0;return EGLSuccess,nil
}
func (e *EGLSession) Terminate()error {
	if !e.initialized{return nil}
	if err:=e.closeBound();err!=nil{return err}
	e.initialized=false;e.config=nil;e.context=0;e.window=0;e.surface=nil;e.generation=0
	return nil
}

// IsCurrent reports a live, measured surface, not merely a context token.
func (e *EGLSession) IsCurrent() bool {return e.current && e.validWindow(e.window) && e.guest.renderDevice != nil && e.guest.renderDevice.valid()}

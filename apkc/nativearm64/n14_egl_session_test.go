//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
    "testing"
    "fmt"
)

// Inject a flush failure without changing the actual backend or guest state.
type n156FlushFailure struct { RenderBackend }
func (n156FlushFailure) Flush() error {return fmt.Errorf("injected flush failure")}


func TestN14ActualEGLSession(t *testing.T) {
	elf,err:=n12TestELF(t);if err!=nil{t.Fatal(err)}
	g,err:=NewGuest(26);if err!=nil{t.Fatal(err)}
	g.PrepareRenderBridge()
	e:=NewEGLSession(g,newN12TestBackend)
	defer e.Terminate()
	if code,err:=e.Initialize();code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	if ok,code:=e.ChooseConfig([]int32{0x3024,8,0x3023,8,0x3022,8,0x3021,8,0x3025,16,0x3040,0x40,0x3038});!ok||code!=EGLSuccess{t.Fatal(ok,code,e.config)}
	if ok,code:=e.ChooseConfig([]int32{0x3024,128,0x3038});ok||code!=EGLSuccess{t.Fatal(ok,code)}
	if ok,code:=e.ChooseConfig([]int32{0xdead,1,0x3038});ok||code!=EGLBadAttribute{t.Fatal(ok,code)}
	ctx,code:=e.CreateContext(3,0);if ctx==0||code!=EGLSuccess{t.Fatal(ctx,code)}
	s:=new(RenderSurface)
	if w,code:=e.CreateWindow(s);w!=0||code!=EGLBadNativeWindow{t.Fatal(w,code)}
	if err=s.Attach(8,6);err!=nil{t.Fatal(err)}
	win,code:=e.CreateWindow(s);if win==0||code!=EGLSuccess{t.Fatal(win,code)}
	if code,err=e.MakeCurrent(win,win,ctx);code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	if v,err:=g.Call(g.stub("eglGetCurrentContext"),nil,nil);err!=nil||v==0{t.Fatal(v,err)}
	if code,err=e.Swap(win);code!=EGLSuccess||err!=nil{t.Fatal("valid empty Java swap rejected",code,err)}
	if v,err:=g.Call(g.stub("eglSwapBuffers"),[]uint64{renderDisplay,renderWindow},nil);v!=1||err!=nil{t.Fatal("valid empty native swap rejected",v,err)}
	if st,p:=s.Snapshot();st.Sequence!=0||len(p)!=0{t.Fatal("empty swap fabricated a frame",st,len(p))}
	if code,err=e.Swap(win+99);code!=EGLBadSurface||err!=nil{t.Fatal("invalid window accepted",code,err)}
    realBackend:=g.renderDevice.backend
    g.renderDevice.backend=n156FlushFailure{realBackend}
    code,err=e.Swap(win)
    g.renderDevice.backend=realBackend
    if code!=EGLBadAccess||err==nil{t.Fatal("empty swap hid backend error",code,err)}
    if st,p:=s.Snapshot();st.Sequence!=0||len(p)!=0{t.Fatal("failed flush fabricated evidence",st,len(p))}
	img,err:=g.LoadELF(elf);if err!=nil{t.Fatal(err)}
	// Render real ARM64 fixture through the same device; its native swap
	// publishes the first actual frame. Then exercise a Java-side swap.
	args:=[]uint64{g.stub("glClearColor"),g.stub("glClear"),g.stub("glEnable"),g.stub("glScissor"),g.stub("glDisable"),g.stub("eglSwapBuffers"),renderDisplay,renderWindow}
	if v,err:=g.Call(img.ExportedSymbols["render_probe"],args,nil);v!=1||err!=nil{t.Fatal(v,err)}
	st,p:=s.Snapshot();if st.Sequence!=1||len(p)!=192{t.Fatal(st,len(p))}
	if code,err=e.Swap(win);code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	if v,err:=g.Call(g.stub("eglSwapBuffers"),[]uint64{renderDisplay,renderWindow},nil);v!=1||err!=nil{t.Fatal(v,err)}
	if st2,p2:=s.Snapshot();st2.Sequence!=1||string(p2)!=string(p){t.Fatal("empty swap changed previous evidence",st2,len(p2))}
	if code,err=e.MakeCurrent(0,0,0);code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	if v,err:=g.Call(g.stub("eglGetCurrentContext"),nil,nil);v!=0||err!=nil{t.Fatal(v,err)}
    if code,err=e.Swap(win);code!=EGLBadSurface||err!=nil{t.Fatal("suspended context swap",code,err)}
    if _,err:=g.SwapRenderSurface(s);err==nil{t.Fatal("suspended direct swap")}
    if err:=g.PresentRenderSurface(s);err==nil{t.Fatal("suspended direct presentation")}
	if code,err=e.MakeCurrent(win,win,ctx);code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	if _,err=g.Call(g.stub("glClearColor"),nil,[]float32{0,1,0,1});err!=nil{t.Fatal(err)}
	if _,err=g.Call(g.stub("glClear"),[]uint64{0x4000},nil);err!=nil{t.Fatal(err)}
	if code,err=e.Swap(win);code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	st,p=s.Snapshot();if st.Sequence!=2||len(p)!=192{t.Fatal(st,len(p))}
	for i:=0;i<len(p);i+=4{if [4]byte(p[i:i+4])!=[4]byte{0,255,0,255}{t.Fatal("incorrect readback",i)}}
	if code,err=e.MakeCurrent(0,0,0);code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	if code,err=e.DestroyContext(ctx);code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	if code,err=e.DestroyWindow(win);code!=EGLSuccess||err!=nil{t.Fatal(code,err)}
	t.Log("N14 real EGL lifecycle: 48 pixels; actual config, make-current, unbind/rebind, native draw, Java swap, destruction; empty swaps preserve sequence and evidence")
}

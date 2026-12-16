//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64
import "testing"
func TestN154ActualRenderTarget(t *testing.T){
    if _,e:=n12TestELF(t);e!=nil{t.Fatal(e)}
    g,e:=NewGuest(26);if e!=nil{t.Fatal(e)}
    s:=new(RenderSurface);if e=s.Attach(8,6);e!=nil{t.Fatal(e)}
    if e=g.OpenRenderSurface(s,newN12TestBackend);e!=nil{t.Fatal(e)};defer g.CloseRenderSurface(s)
    p,e:=g.allocate(16);if e!=nil{t.Fatal(e)}
    call:=func(n string,a ...uint64)uint64{t.Helper();v,e:=g.Call(g.stub(n),a,nil);if e!=nil{t.Fatal(n,e)};return v}
    get:=func(a uint64)uint64{t.Helper();v,e:=g.memory.ReadUint(a,4);if e!=nil{t.Fatal(e)};return v}
    call("glGenTextures",1,p);tex:=get(p);call("glBindTexture",0x0de1,tex)
    call("glTexParameteri",0x0de1,0x2801,0x2600);call("glTexParameteri",0x0de1,0x2800,0x2600)
    call("glTexStorage2D",0x0de1,1,0x8058,8,6)
    call("glGenFramebuffers",1,p);fbo:=get(p);call("glBindFramebuffer",0x8d40,fbo)
    call("glFramebufferTexture2D",0x8d40,0x8ce0,0x0de1,tex,0)
    if v:=call("glCheckFramebufferStatus",0x8d40);v!=0x8cd5{t.Fatal("incomplete FBO",v)}
    if e=g.PresentRenderSurface(s);e==nil{t.Fatal("offscreen allocation became window frame")}
    if _,e=g.Call(g.stub("glClearColor"),nil,[]float32{0,1,0,1});e!=nil{t.Fatal(e)}
    call("glClear",0x4000)
    if e=g.PresentRenderSurface(s);e==nil{t.Fatal("offscreen clear became window frame")}
    if v,e:=g.SwapRenderSurface(s);e!=nil||v{t.Fatal("offscreen swap",v,e)}
    if st,p:=s.Snapshot();st.Sequence!=0||len(p)!=0{t.Fatal("offscreen swap produced evidence",st,len(p))}
    call("glBindFramebuffer",0x8ca9,0);call("glReadBuffer",0x8ce0)
    call("glBlitFramebuffer",0,0,8,6,0,0,8,6,0x4000,0x2600)
    call("eglSwapBuffers",renderDisplay,renderWindow)
    st,rgba:=s.Snapshot();if st.Sequence!=1||len(rgba)!=192{t.Fatal(st,len(rgba))}
    for i:=0;i<len(rgba);i+=4{if [4]byte(rgba[i:i+4])!=[4]byte{0,255,0,255}{t.Fatal("incorrect window pixel",i,rgba[i:i+4])}}
    if g.renderDevice.readFramebuffer!=uint32(fbo){t.Fatal("lost read framebuffer state")}
    t.Log("N154 actual FBO: offscreen isolation, GLES blit, 48 exact window pixels")
}

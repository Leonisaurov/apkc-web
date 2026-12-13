//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64
import "testing"

func TestN15ActualGLLimits(t *testing.T){
    if _,e:=n12TestELF(t);e!=nil{t.Fatal(e)}
    g,e:=NewGuest(26);if e!=nil{t.Fatal(e)}
    s:=new(RenderSurface);if e=s.Attach(8,6);e!=nil{t.Fatal(e)}
    if e=g.OpenRenderSurface(s,newN12TestBackend);e!=nil{t.Fatal(e)}
    defer g.CloseRenderSurface(s)
    p:=uint64(probeHeap+0x100)
    call:=func(n string,a ...uint64)uint64{t.Helper();v,e:=g.Call(g.stub(n),a,nil);if e!=nil{t.Fatal(n,e)};return v}
    get:=func(a uint64,n int)uint64{t.Helper();v,e:=g.memory.ReadUint(a,n);if e!=nil{t.Fatal(e)};return v}
    if e=g.memory.WriteUint(p+8,8,0x8877665544332211);e!=nil{t.Fatal(e)}
    call("glGetIntegerv",0x821d,p);if get(p,4)!=0{t.Fatal("unsupported extension advertised")}
    ptr:=call("glGetString",0x1f03)
    if ptr==0||get(ptr,1)!=0{t.Fatal("extension string not empty")}
    call("glGetIntegerv",0x0d3a,p)
    x,y:=get(p,4),get(p+4,4)
    if x<8||y<6||get(p+8,8)!=0x8877665544332211{t.Fatal(x,y,"corrupt viewport output")}
    call("glGetInteger64v",0x8a30,p);v:=get(p,8)
    if v<16384||get(p+8,8)!=0x8877665544332211{t.Fatal(v)}
    for _,enum:=range []uint64{0x8b4c,0x8872,0x0d33,0x8d57}{call("glGetIntegerv",enum,p);t.Logf("GL limit %#x = %d",enum,get(p,4))}
    // Shader interface limits are core GLES3/WebGL2 values. The guest must
    // receive the real backend's scalar GLint, without overwriting neighbors.
    for _,enum:=range []uint64{0x9122,0x9125}{
        direct,e:=g.renderDevice.backend.QueryInteger(uint32(enum));if e!=nil||direct<=0{t.Fatal(enum,direct,e)}
        if e=g.memory.WriteUint(p+4,4,0x44332211);e!=nil{t.Fatal(e)}
        call("glGetIntegerv",enum,p);got:=get(p,4)
        if got!=uint64(uint32(direct))||get(p+4,4)!=0x44332211||get(p+8,8)!=0x8877665544332211{t.Fatal(enum,got,direct,"scalar width corruption")}
        t.Logf("N156 shader-interface limit %#x guest=%d backend=%d",enum,got,direct)
    }
    t.Logf("N15 actual GL limits: viewport %dx%d uniform block %d",x,y,v)
}

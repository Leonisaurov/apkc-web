//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64
import("testing";"encoding/binary";"math")

func TestN15ActualIndexedRender(t *testing.T){
    if _,e:=n12TestELF(t);e!=nil{t.Fatal(e)}
    g,e:=NewGuest(26);if e!=nil{t.Fatal(e)}
    s:=new(RenderSurface);if e=s.Attach(8,6);e!=nil{t.Fatal(e)}
    if e=g.OpenRenderSurface(s,newN12TestBackend);e!=nil{t.Fatal(e)};defer g.CloseRenderSurface(s)
    p:=uint64(probeHeap+0x100)
    call:=func(n string,a ...uint64)uint64{t.Helper();v,e:=g.Call(g.stub(n),a,nil);if e!=nil{t.Fatal(n,e)};return v}
    get:=func(a uint64)uint64{t.Helper();v,e:=g.memory.ReadUint(a,4);if e!=nil{t.Fatal(e)};return v}
    write:=func(a uint64,data []byte){t.Helper();if e:=g.memory.Write(a,data);e!=nil{t.Fatal(e)}}
    shader:=func(k uint64,src string)uint64{
        id:=call("glCreateShader",k);a,e:=g.allocate(uint64(len(src)+1));if e!=nil{t.Fatal(e)};write(a,append([]byte(src),0))
        if e=g.memory.WriteUint(p,8,a);e!=nil{t.Fatal(e)}
        call("glShaderSource",id,1,p,0);call("glCompileShader",id);call("glGetShaderiv",id,0x8b81,p+8)
        if get(p+8)!=1{t.Fatal("shader compile failed")}
        return id
    }
    vs:=shader(0x8b31,"#version 300 es\nlayout(location=0) in vec2 position; void main(){gl_Position=vec4(position,0.0,1.0);}")
    fs:=shader(0x8b30,"#version 300 es\nprecision mediump float;out vec4 color;void main(){color=vec4(1.0,0.0,0.0,1.0);}")
    program:=call("glCreateProgram");call("glAttachShader",program,vs);call("glAttachShader",program,fs);call("glLinkProgram",program);call("glGetProgramiv",program,0x8b82,p)
    if get(p)!=1{t.Fatal("program link failed")};call("glUseProgram",program)
    call("glGenVertexArrays",1,p);vao:=get(p);call("glBindVertexArray",vao)
    call("glGenBuffers",2,p);vbo,ebo:=get(p),get(p+4)
    call("glBindBuffer",0x8892,vbo);call("glBufferData",0x8892,32,0,0x88e4)
    data:=make([]byte,32);for i,v:=range []float32{-1,-1,0,-1,0,1,-1,1}{binary.LittleEndian.PutUint32(data[i*4:],math.Float32bits(v))}
    write(p+32,data);call("glBufferSubData",0x8892,0,32,p+32);call("glVertexAttribPointer",0,2,0x1406,0,0,0);call("glEnableVertexAttribArray",0);call("glVertexAttribDivisor",0,0)
    call("glBindBuffer",0x8893,ebo);write(p+32,[]byte{0,0,1,0,2,0,0,0,2,0,3,0});call("glBufferData",0x8893,12,p+32,0x88e4)
    if _,e=g.Call(g.stub("glClearColor"),nil,[]float32{0,0,1,1});e!=nil{t.Fatal(e)};call("glClear",0x4000)
    call("glDrawElementsInstanced",4,6,0x1403,0,1);call("eglSwapBuffers",renderDisplay,renderWindow)
    st,pixels:=s.Snapshot();if st.Sequence!=1||len(pixels)!=192{t.Fatal(st,len(pixels))}
    for y:=0;y<6;y++{for x:=0;x<8;x++{want:=[4]byte{0,0,255,255};if x<4{want=[4]byte{255,0,0,255}};i:=(y*8+x)*4;if [4]byte(pixels[i:i+4])!=want{t.Fatal(x,y,pixels[i:i+4])}}}
    if _,e=g.Call(g.stub("glDrawElements"),[]uint64{4,6,0x1403,1},nil);e==nil{t.Fatal("misaligned index accepted")}
    call("glBindVertexArray",0);if e=g.memory.WriteUint(p,4,vao);e!=nil{t.Fatal(e)};call("glDeleteVertexArrays",1,p)
    t.Log("N15 actual indexed rendering: 48 exact pixels, VAO, subdata, EBO, instanced draw")
}

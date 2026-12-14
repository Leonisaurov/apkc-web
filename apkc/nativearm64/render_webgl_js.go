//go:build js && wasm

package nativearm64

import (
	"fmt"
	"syscall/js"
)

// NewWebGL2Backend uses the browser's actual WebGL2 implementation in an
// offscreen canvas, including when running in a dedicated worker. No fallback
// framebuffer is manufactured when WebGL2 is unavailable.
func NewWebGL2Backend(w, h int) (backend RenderBackend, err error) {
	defer func() {
		if p := recover(); p != nil {
			backend = nil
			err = fmt.Errorf("create WebGL2: %v", p)
		}
	}()
	if !validRenderSize(w, h) {
		return nil, fmt.Errorf("invalid WebGL2 dimensions")
	}
	ctor := js.Global().Get("OffscreenCanvas")
	if ctor.Type() != js.TypeFunction {
		return nil, fmt.Errorf("OffscreenCanvas unavailable")
	}
	canvas := ctor.New(w, h)
	gl := canvas.Call("getContext", "webgl2", map[string]any{"alpha": true, "depth": true, "stencil": true, "antialias": false, "preserveDrawingBuffer": true})
	if gl.IsNull() || gl.IsUndefined() {
		return nil, fmt.Errorf("WebGL2 context unavailable")
	}
	return &webGL2Backend{gl: gl, w: w, h: h}, nil
}

type webGL2Backend struct {
	gl         js.Value
	w, h       int
	closed     bool
	objects    map[uint32]webGLObject
	nextObject uint32
	uniformLocations map[int32]webUniformLocation
	nextUniformLocation int32
	currentUniformProgram uint32
}

func (b *webGL2Backend) invoke(name string, args ...any) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 %s: %v", name, p)
		}
	}()
	if b.closed || b.gl.Call("isContextLost").Bool() {
		return fmt.Errorf("WebGL2 context lost or closed")
	}
	b.gl.Call(name, args...)
	if e := b.gl.Call("getError").Int(); e != 0 {
		return fmt.Errorf("WebGL2 %s error %#x", name, e)
	}
	return nil
}
func (b *webGL2Backend) ClearColor(r, g, bl, a float32) error {
	return b.invoke("clearColor", r, g, bl, a)
}
func (b *webGL2Backend) Clear(m uint32) error            { return b.invoke("clear", m) }
func (b *webGL2Backend) Flush() error {return b.invoke("flush")}
func (b *webGL2Backend) Scissor(x, y, w, h int32) error  { return b.invoke("scissor", x, y, w, h) }
func (b *webGL2Backend) Viewport(x, y, w, h int32) error { return b.invoke("viewport", x, y, w, h) }
func (b *webGL2Backend) Enable(c uint32, e bool) error {
	if e {
		return b.invoke("enable", c)
	}
	return b.invoke("disable", c)
}
func (b *webGL2Backend) ReadRGBA(w, h int) ([]byte, error) {
	if w != b.w || h != b.h { return nil, fmt.Errorf("WebGL2 readback dimensions mismatch") }
	return b.ReadPixelsRGBA(0, 0, w, h)
}
func (b *webGL2Backend) ReadPixelsRGBA(x, y, w, h int) (pixels []byte, err error) {
	defer func() {
		if p := recover(); p != nil {
			pixels = nil
			err = fmt.Errorf("WebGL2 readback: %v", p)
		}
	}()
	if !validRenderSize(w,h) { return nil, fmt.Errorf("WebGL2 readback size") }
	for _, pname := range []uint32{0x0d02, 0x0d03, 0x0d04} {
		v,e := b.QueryInteger(pname); if e != nil { return nil,e }; if v!=0 { return nil,fmt.Errorf("nondefault pack layout unsupported") }
	}
	pack, e := b.result("getParameter", 0x88ed)
	if e != nil {
		return nil, e
	}
	if !pack.IsNull() && !pack.IsUndefined() {
		return nil, fmt.Errorf("readback with pixel pack buffer unsupported")
	}
	alignment, e := b.QueryInteger(0x0d05)
	if e != nil {
		return nil, e
	}
	if e = b.PixelStore(0x0d05, 1); e != nil {
		return nil, e
	}
	defer func() {
		if e := b.PixelStore(0x0d05, alignment); e != nil && err == nil {
			pixels = nil
			err = e
		}
	}()
	a := js.Global().Get("Uint8Array").New(w * h * 4)
	if err = b.invoke("readPixels", x, y, w, h, 0x1908, 0x1401, a); err != nil {
		return nil, err
	}
	pixels = make([]byte, w*h*4)
	if js.CopyBytesToGo(pixels, a) != len(pixels) {
		return nil, fmt.Errorf("short WebGL2 readback")
	}
	return pixels, nil
}
func (b *webGL2Backend) QueryFloat(p uint32) (out []float32, err error) {
	defer func(){ if v:=recover();v!=nil {out=nil;err=fmt.Errorf("WebGL2 float query: %v",v)} }()
	n:=renderFloatArity(p)
	if n==0 {return nil,fmt.Errorf("unsupported float query %#x",p)}
	v,e:=b.result("getParameter",p);if e!=nil{return nil,e}
	out=make([]float32,n)
	if n==1 {if v.Type()!=js.TypeNumber{return nil,fmt.Errorf("invalid scalar float query")};out[0]=float32(v.Float());return out,nil}
	if v.Type()!=js.TypeObject || v.IsNull() || v.Length()!=n{return nil,fmt.Errorf("invalid vector float query")}
	for i:=range out{if v.Index(i).Type()!=js.TypeNumber{return nil,fmt.Errorf("invalid float query element")};out[i]=float32(v.Index(i).Float())}
	return out,nil
}
func (b *webGL2Backend) Close() (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 close: %v", p)
		}
	}()
	if b.closed {
		return nil
	}
	b.closed = true
	ext := b.gl.Call("getExtension", "WEBGL_lose_context")
	if !ext.IsNull() && !ext.IsUndefined() {
		ext.Call("loseContext")
	}
	return nil
}

func (b *webGL2Backend) QueryString(p uint32) (value string, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("WebGL2 query: %v", x)
		}
	}()
	if b.closed || b.gl.Call("isContextLost").Bool() {
		return "", fmt.Errorf("WebGL2 context lost")
	}
	v := b.gl.Call("getParameter", p)
	if v.Type() != js.TypeString {
		return "", fmt.Errorf("WebGL2 parameter %#x is not a string", p)
	}
	return v.String(), nil
}
func (b *webGL2Backend) QueryInteger(p uint32) (value int32, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("WebGL2 query: %v", x)
		}
	}()
	if b.closed || b.gl.Call("isContextLost").Bool() {
		return 0, fmt.Errorf("WebGL2 context lost")
	}
	v := b.gl.Call("getParameter", p)
	if v.Type() != js.TypeNumber {
		return 0, fmt.Errorf("WebGL2 parameter %#x is not scalar", p)
	}
	return int32(v.Int()), nil
}

type webGLObject struct {
	kind  string
	value js.Value
}

func (b *webGL2Backend) result(name string, args ...any) (v js.Value, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 %s: %v", name, p)
		}
	}()
	if b.closed || b.gl.Call("isContextLost").Bool() {
		return js.Undefined(), fmt.Errorf("WebGL2 context lost or closed")
	}
	v = b.gl.Call(name, args...)
	if e := b.gl.Call("getError").Int(); e != 0 {
		return js.Undefined(), fmt.Errorf("WebGL2 %s error %#x", name, e)
	}
	return v, nil
}
func (b *webGL2Backend) newObject(kind string, args ...any) (uint32, error) {
	if len(b.objects) >= maxGeometryObjects || b.nextObject == ^uint32(0) {
		return 0, fmt.Errorf("WebGL2 object limit")
	}
	v, e := b.result("create"+kind, args...)
	if e != nil {
		return 0, e
	}
	if v.IsNull() || v.IsUndefined() {
		return 0, fmt.Errorf("WebGL2 create%s failed", kind)
	}
	if b.objects == nil {
		b.objects = map[uint32]webGLObject{}
	}
	b.nextObject++
	b.objects[b.nextObject] = webGLObject{kind, v}
	return b.nextObject, nil
}
func (b *webGL2Backend) object(kind string, id uint32, nullable bool) (js.Value, error) {
	if id == 0 && nullable {
		return js.Null(), nil
	}
	o, ok := b.objects[id]
	if !ok || o.kind != kind {
		return js.Undefined(), fmt.Errorf("invalid WebGL2 %s name %d", kind, id)
	}
	return o.value, nil
}
func (b *webGL2Backend) deleteObject(kind string, id uint32) error {
	if id == 0 {
		return nil
	}
	v, e := b.object(kind, id, false)
	if e != nil {
		return e
	}
	if e = b.invoke("delete"+kind, v); e != nil {
		return e
	}
	delete(b.objects, id)
	return nil
}
func (b *webGL2Backend) objectCall(kind, name string, id uint32, nullable bool, args ...any) error {
	v, e := b.object(kind, id, nullable)
	if e != nil {
		return e
	}
	return b.invoke(name, append([]any{v}, args...)...)
}
func (b *webGL2Backend) objectLog(kind string, id uint32) (string, error) {
	v, e := b.object(kind, id, false)
	if e != nil {
		return "", e
	}
	v, e = b.result("get"+kind+"InfoLog", v)
	if e != nil {
		return "", e
	}
	if v.IsNull() {
		return "", nil
	}
	if v.Type() != js.TypeString {
		return "", fmt.Errorf("invalid GL log")
	}
	return v.String(), nil
}
func (b *webGL2Backend) objectParam(kind string, id, p uint32) (int32, error) {
	if p == 0x8b84 {
		s, e := b.objectLog(kind, id)
		if len(s) > 0 {
			return int32(len(s) + 1), e
		}
		return 0, e
	}
	v, e := b.object(kind, id, false)
	if e != nil {
		return 0, e
	}
	v, e = b.result("get"+kind+"Parameter", v, p)
	if e != nil {
		return 0, e
	}
	switch v.Type() {
	case js.TypeBoolean:
		if v.Bool() {
			return 1, nil
		}
		return 0, nil
	case js.TypeNumber:
		return int32(v.Int()), nil
	}
	return 0, fmt.Errorf("non-scalar GL object parameter %#x", p)
}
func (b *webGL2Backend) CreateShader(k uint32) (uint32, error) { return b.newObject("Shader", k) }
func (b *webGL2Backend) ShaderSource(id uint32, s string) error {
	return b.objectCall("Shader", "shaderSource", id, false, s)
}
func (b *webGL2Backend) CompileShader(id uint32) error {
	return b.objectCall("Shader", "compileShader", id, false)
}
func (b *webGL2Backend) ShaderParameter(id, p uint32) (int32, error) {
	return b.objectParam("Shader", id, p)
}
func (b *webGL2Backend) ShaderLog(id uint32) (string, error) { return b.objectLog("Shader", id) }
func (b *webGL2Backend) DeleteShader(id uint32) error        { return b.deleteObject("Shader", id) }
func (b *webGL2Backend) CreateProgram() (uint32, error)      { return b.newObject("Program") }
func (b *webGL2Backend) AttachShader(p, s uint32) error {
	v, e := b.object("Shader", s, false)
	if e != nil {
		return e
	}
	return b.objectCall("Program", "attachShader", p, false, v)
}
func (b *webGL2Backend) LinkProgram(id uint32) error {
	if e:=b.objectCall("Program", "linkProgram", id, false);e!=nil{return e};status,e:=b.ProgramParameter(id,0x8b82);if e==nil&&status==1{b.clearUniformLocations(id)};return e
}
func (b *webGL2Backend) ProgramParameter(id, p uint32) (int32, error) {
	return b.objectParam("Program", id, p)
}
func (b *webGL2Backend) ProgramLog(id uint32) (string, error) { return b.objectLog("Program", id) }
func (b *webGL2Backend) UseProgram(id uint32) error {
	if e:=b.objectCall("Program", "useProgram", id, true);e!=nil{return e};old:=b.currentUniformProgram;b.currentUniformProgram=id;if _,ok:=b.objects[old];!ok&&old!=id{b.clearUniformLocations(old)};return nil
}
func (b *webGL2Backend) DeleteProgram(id uint32) error { if e:=b.deleteObject("Program",id);e!=nil{return e};if b.currentUniformProgram!=id{b.clearUniformLocations(id)};return nil }
func (b *webGL2Backend) CreateBuffer() (uint32, error) { return b.newObject("Buffer") }
func (b *webGL2Backend) BindBuffer(t, id uint32) error {
	v, e := b.object("Buffer", id, true)
	if e != nil {
		return e
	}
	return b.invoke("bindBuffer", t, v)
}
func (b *webGL2Backend) BufferData(t uint32, n int, data []byte, usage uint32) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 bufferData: %v", p)
		}
	}()
	if data == nil {
		return b.invoke("bufferData", t, n, usage)
	}
	a := js.Global().Get("Uint8Array").New(n)
	if js.CopyBytesToJS(a, data) != n {
		return fmt.Errorf("short buffer transfer")
	}
	return b.invoke("bufferData", t, a, usage)
}
func (b *webGL2Backend) DeleteBuffer(id uint32) error {
	if _, ok := b.objects[id]; !ok {
		return nil
	}
	return b.deleteObject("Buffer", id)
}
func (b *webGL2Backend) EnableVertexAttrib(i uint32, e bool) error {
	if e {
		return b.invoke("enableVertexAttribArray", i)
	}
	return b.invoke("disableVertexAttribArray", i)
}
func (b *webGL2Backend) VertexAttribPointer(i uint32, n int32, k uint32, normalized bool, stride int32, offset uint32) error {
	if e:=b.requireArrayBuffer();e!=nil{return e};return b.invoke("vertexAttribPointer", i, n, k, normalized, stride, offset)
}
func (b *webGL2Backend) DrawArrays(m uint32, f, n int32) error {
	return b.invoke("drawArrays", m, f, n)
}

func (b *webGL2Backend) QueryIntegerPair(p uint32)(value [2]int32,err error) {
    defer func(){if x:=recover();x!=nil{err=fmt.Errorf("WebGL2 integer pair: %v",x)}}()
    if b.closed||b.gl.Call("isContextLost").Bool(){return value,fmt.Errorf("WebGL2 context lost")}
    v:=b.gl.Call("getParameter",p)
    if v.IsNull()||v.IsUndefined()||v.Get("length").Int()!=2{return value,fmt.Errorf("GL pair %#x unavailable",p)}
    return [2]int32{int32(v.Index(0).Int()),int32(v.Index(1).Int())},nil
}
func (b *webGL2Backend) QueryInteger64(p uint32)(value int64,err error) {
    defer func(){if x:=recover();x!=nil{err=fmt.Errorf("WebGL2 integer64: %v",x)}}()
    if b.closed||b.gl.Call("isContextLost").Bool(){return 0,fmt.Errorf("WebGL2 context lost")}
    v:=b.gl.Call("getParameter",p)
    if v.Type()!=js.TypeNumber{return 0,fmt.Errorf("GL integer64 %#x unavailable",p)}
    n:=v.Float()
    if n<0||n>9007199254740991||float64(int64(n))!=n{return 0,fmt.Errorf("GL integer64 outside exact JS range")}
    return int64(n),nil
}

func(b *webGL2Backend) CreateVertexArray()(uint32,error){return b.newObject("VertexArray")}
func(b *webGL2Backend) BindVertexArray(id uint32)error{return b.objectCall("VertexArray","bindVertexArray",id,true)}
func(b *webGL2Backend) DeleteVertexArray(id uint32)error{if _,ok:=b.objects[id];!ok{return nil};return b.deleteObject("VertexArray",id)}
func(b *webGL2Backend) BufferSubData(target uint32,off int,data []byte)(err error){
    defer func(){if p:=recover();p!=nil{err=fmt.Errorf("WebGL2 bufferSubData: %v",p)}}()
    a:=js.Global().Get("Uint8Array").New(len(data));if js.CopyBytesToJS(a,data)!=len(data){return fmt.Errorf("short subdata transfer")}
    return b.invoke("bufferSubData",target,off,a)
}
func(b *webGL2Backend) VertexAttribDivisor(i,d uint32)error{return b.invoke("vertexAttribDivisor",i,d)}
func(b *webGL2Backend) DrawElements(m uint32,n int32,k,o uint32)error{return b.invoke("drawElements",m,n,k,o)}
func(b *webGL2Backend) DrawArraysInstanced(m uint32,f,n,i int32)error{return b.invoke("drawArraysInstanced",m,f,n,i)}
func(b *webGL2Backend) DrawElementsInstanced(m uint32,n int32,k,o uint32,i int32)error{return b.invoke("drawElementsInstanced",m,n,k,o,i)}

func (b *webGL2Backend) CreateQuery() (uint32,error) { return b.newObject("Query") }
func (b *webGL2Backend) DeleteQuery(id uint32) error {
 if o,ok:=b.objects[id];!ok||o.kind!="Query" { return nil }
 return b.deleteObject("Query",id)
}

func(b *webGL2Backend)BindBufferBase(target,index,buffer uint32)error{v,e:=b.object("Buffer",buffer,true);if e!=nil{return e};return b.invoke("bindBufferBase",target,index,v)}
func(b *webGL2Backend)BindBufferRange(target,index,buffer uint32,offset,size uint64)error{v,e:=b.object("Buffer",buffer,true);if e!=nil{return e};return b.invoke("bindBufferRange",target,index,v,int(offset),int(size))}

func(b *webGL2Backend)IndexedBufferSize(target,buffer uint32)(size uint64,err error){
 v,e:=b.object("Buffer",buffer,false);if e!=nil{return 0,e}
 pname:=uint32(0x8c8f);if target==0x8a11{pname=0x8a28}
 old,e:=b.result("getParameter",pname);if e!=nil{return 0,e}
 if e=b.invoke("bindBuffer",target,v);e!=nil{return 0,e}
 defer func(){if e:=b.invoke("bindBuffer",target,old);e!=nil&&err==nil{size=0;err=e}}()
 n,e:=b.result("getBufferParameter",target,0x8764);if e!=nil{return 0,e};if n.Type()!=js.TypeNumber||n.Float()<0||n.Float()>float64(maxGuestMemoryOperation){return 0,fmt.Errorf("invalid buffer size")};return uint64(n.Float()),nil
}

func(b *webGL2Backend)requireArrayBuffer()error{v,e:=b.result("getParameter",0x8894);if e!=nil{return e};if v.IsNull()||v.IsUndefined(){return fmt.Errorf("vertex pointer requires bound array buffer")};return nil}
func(b *webGL2Backend)VertexAttrib4f(index uint32,v [4]float32)error{return b.invoke("vertexAttrib4f",index,v[0],v[1],v[2],v[3])}
func(b *webGL2Backend)VertexAttribI4ui(index uint32,v [4]uint32)error{return b.invoke("vertexAttribI4ui",index,v[0],v[1],v[2],v[3])}
func(b *webGL2Backend)VertexAttribIPointer(index uint32,size int32,kind uint32,stride int32,offset uint32)error{if e:=b.requireArrayBuffer();e!=nil{return e};return b.invoke("vertexAttribIPointer",index,size,kind,stride,offset)}

func(b *webGL2Backend) BoundBuffer(target,binding uint32)(uint32,error){v,e:=b.result("getParameter",binding);if e!=nil{return 0,e};if v.IsNull()||v.IsUndefined(){return 0,nil};for id,o:=range b.objects{if o.kind=="Buffer"&&o.value.Equal(v){return id,nil}};return 0,fmt.Errorf("untracked bound buffer")}
func(b *webGL2Backend) BoundBufferSize(target uint32)(uint64,error){v,e:=b.result("getBufferParameter",target,0x8764);if e!=nil{return 0,e};if v.Type()!=js.TypeNumber||v.Float()<0||v.Float()>float64(maxGuestMemoryOperation){return 0,fmt.Errorf("invalid bound buffer size")};return uint64(v.Float()),nil}
func(b *webGL2Backend) ReadBoundBuffer(target uint32,off int,data []byte)(err error){defer func(){if x:=recover();x!=nil{err=fmt.Errorf("WebGL2 mapped read: %v",x)}}();if len(data)==0{return nil};a:=js.Global().Get("Uint8Array").New(len(data));if e:=b.invoke("getBufferSubData",target,off,a);e!=nil{return e};if js.CopyBytesToGo(data,a)!=len(data){return fmt.Errorf("short mapped buffer read")};return nil}

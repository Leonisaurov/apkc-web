//go:build js && wasm

package nativearm64
func(b *webGL2Backend) CreateTexture()(uint32,error){return b.newObject("Texture")}
func(b *webGL2Backend) DeleteTexture(id uint32)error{if _,ok:=b.objects[id];!ok{return nil};return b.deleteObject("Texture",id)}
func(b *webGL2Backend) BindTexture(t,id uint32)error{v,e:=b.object("Texture",id,true);if e!=nil{return e};return b.invoke("bindTexture",t,v)}
func(b *webGL2Backend) TexParameteri(t,p uint32,v int32)error{return b.invoke("texParameteri",t,p,v)}
func(b *webGL2Backend) TexStorage2D(t uint32,l,internal,w,h int32)error{return b.invoke("texStorage2D",t,l,internal,w,h)}
func(b *webGL2Backend) CreateFramebuffer()(uint32,error){return b.newObject("Framebuffer")}
func(b *webGL2Backend) DeleteFramebuffer(id uint32)error{if _,ok:=b.objects[id];!ok{return nil};return b.deleteObject("Framebuffer",id)}
func(b *webGL2Backend) BindFramebuffer(t,id uint32)error{v,e:=b.object("Framebuffer",id,true);if e!=nil{return e};return b.invoke("bindFramebuffer",t,v)}
func(b *webGL2Backend) FramebufferTexture2D(t,a,tt,id uint32,l int32)error{v,e:=b.object("Texture",id,true);if e!=nil{return e};return b.invoke("framebufferTexture2D",t,a,tt,v,l)}
func(b *webGL2Backend) CheckFramebufferStatus(t uint32)(uint32,error){v,e:=b.result("checkFramebufferStatus",t);if e!=nil{return 0,e};return uint32(v.Int()),nil}
func(b *webGL2Backend) ReadBuffer(v uint32)error{return b.invoke("readBuffer",v)}
func(b *webGL2Backend) BlitFramebuffer(r [8]int32,m,f uint32)error{return b.invoke("blitFramebuffer",r[0],r[1],r[2],r[3],r[4],r[5],r[6],r[7],m,f)}

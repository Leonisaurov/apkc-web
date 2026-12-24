package nativearm64

import (
    "encoding/binary"
    "fmt"
)

type TargetRenderBackend interface{
    CreateTexture()(uint32,error)
    DeleteTexture(uint32)error
    BindTexture(target,id uint32)error
    TexParameteri(target,p uint32,v int32)error
    TexStorage2D(target uint32,levels,internal,w,h int32)error
    CreateFramebuffer()(uint32,error)
    DeleteFramebuffer(uint32)error
    BindFramebuffer(target,id uint32)error
    FramebufferTexture2D(target,attachment,textarget,texture uint32,level int32)error
    CheckFramebufferStatus(uint32)(uint32,error)
    ReadBuffer(uint32)error
    BlitFramebuffer(rect [8]int32,mask,filter uint32)error
}
func(d *RenderDevice)markWindowDraw(){if d.drawFramebuffer==0{d.dirty=true}}
func renderTargetImport(n string)bool{
    switch n{
    case "glGenTextures","glDeleteTextures","glBindTexture","glTexParameteri","glTexStorage2D",
    "glGenFramebuffers","glDeleteFramebuffers","glBindFramebuffer","glFramebufferTexture2D","glCheckFramebufferStatus","glReadBuffer","glBlitFramebuffer":return true
    }
    return false
}
func(d *RenderDevice)callTarget(c *CPU,n string)error{
    b,ok:=d.backend.(TargetRenderBackend);if !ok{return fmt.Errorf("render target backend unavailable")}
    u:=func(i int)uint32{return uint32(c.X[i])};x:=func(i int)int32{return int32(c.X[i])}
    switch n{
    case "glGenTextures","glGenFramebuffers","glDeleteTextures","glDeleteFramebuffers":
        count:=x(0);if count<0||count>maxGeometryObjects{return fmt.Errorf("invalid GL object count")}
        if count==0{return nil}
        data:=make([]byte,int(count)*4)
        create,del:=b.CreateTexture,b.DeleteTexture
        fbo:=n=="glGenFramebuffers"||n=="glDeleteFramebuffers"
        if fbo{create,del=b.CreateFramebuffer,b.DeleteFramebuffer}
        if n=="glDeleteTextures"||n=="glDeleteFramebuffers"{
            if e:=c.Memory.Read(c.X[1],data);e!=nil{return e}
            for i:=int32(0);i<count;i++{id:=binary.LittleEndian.Uint32(data[int(i)*4:]);if e:=del(id);e!=nil{return e};if fbo&&id!=0{if d.readFramebuffer==id{d.readFramebuffer=0};if d.drawFramebuffer==id{d.drawFramebuffer=0}}}
            return nil
        }
        ids:=[]uint32{};complete:=false;defer func(){if !complete{for _,id:=range ids{_ = del(id)}}}()
        for i:=int32(0);i<count;i++{id,e:=create();if e!=nil{return e};if id==0{return fmt.Errorf("zero GL object name")};ids=append(ids,id);binary.LittleEndian.PutUint32(data[int(i)*4:],id)}
        if e:=c.Memory.Write(c.X[1],data);e!=nil{return e};complete=true;return nil
    case "glBindTexture":return b.BindTexture(u(0),u(1))
    case "glTexParameteri":return b.TexParameteri(u(0),u(1),x(2))
    case "glTexStorage2D":
        if x(1)<1||x(1)>15||x(3)<1||x(4)<1||x(3)>4096||x(4)>4096||int64(x(3))*int64(x(4))>1<<23{return fmt.Errorf("texture storage exceeds bridge limits")}
        return b.TexStorage2D(u(0),x(1),x(2),x(3),x(4))
    case "glBindFramebuffer":
        switch u(0){case 0x8d40,0x8ca8,0x8ca9:default:return fmt.Errorf("invalid framebuffer target")}
        if e:=b.BindFramebuffer(u(0),u(1));e!=nil{return e}
        if u(0)!=0x8ca9{d.readFramebuffer=u(1)};if u(0)!=0x8ca8{d.drawFramebuffer=u(1)}
        return nil
    case "glFramebufferTexture2D":return b.FramebufferTexture2D(u(0),u(1),u(2),u(3),x(4))
    case "glCheckFramebufferStatus":v,e:=b.CheckFramebufferStatus(u(0));c.X[0]=uint64(v);return e
    case "glReadBuffer":return b.ReadBuffer(u(0))
    case "glBlitFramebuffer":
        mask,e:=c.Memory.ReadUint(c.SP,8);if e!=nil{return e};filter,e:=c.Memory.ReadUint(c.SP+8,8);if e!=nil{return e}
        var rect [8]int32;for i:=range rect{rect[i]=x(i)}
        e=b.BlitFramebuffer(rect,uint32(mask),uint32(filter))
        if e==nil&&mask&0x4000!=0{d.markWindowDraw()};return e
    }
    return fmt.Errorf("unsupported render target import %s",n)
}

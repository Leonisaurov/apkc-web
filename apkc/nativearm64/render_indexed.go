package nativearm64

import (
    "encoding/binary"
    "fmt"
)

type IndexedRenderBackend interface {
    CreateVertexArray()(uint32,error)
    BindVertexArray(uint32)error
    DeleteVertexArray(uint32)error
    BufferSubData(target uint32,offset int,data []byte)error
    VertexAttribDivisor(index,divisor uint32)error
    DrawElements(mode uint32,count int32,kind,offset uint32)error
    DrawArraysInstanced(mode uint32,first,count,instances int32)error
    DrawElementsInstanced(mode uint32,count int32,kind,offset uint32,instances int32)error
}
func renderIndexedImport(n string)bool{
    switch n{
    case "glGenVertexArrays","glBindVertexArray","glDeleteVertexArrays","glBufferSubData","glVertexAttribDivisor","glDrawElements","glDrawArraysInstanced","glDrawElementsInstanced":return true
    }
    return false
}
func(d *RenderDevice)callIndexed(c *CPU,n string)error{
    b,ok:=d.backend.(IndexedRenderBackend);if !ok{return fmt.Errorf("indexed graphics backend absent")}
    u:=func(i int)uint32{return uint32(c.X[i])};x:=func(i int)int32{return int32(c.X[i])}
    switch n{
    case "glGenVertexArrays","glDeleteVertexArrays":
        count:=x(0)
        if count<0||count>maxGeometryObjects{return fmt.Errorf("invalid vertex array count")}
        if count==0{return nil}
        data:=make([]byte,int(count)*4)
        if n=="glDeleteVertexArrays"{
            if e:=c.Memory.Read(c.X[1],data);e!=nil{return e}
            for i:=int32(0);i<count;i++{if e:=b.DeleteVertexArray(binary.LittleEndian.Uint32(data[int(i)*4:]));e!=nil{return e}}
            return nil
        }
        ids:=[]uint32{};complete:=false
        defer func(){if !complete{for _,id:=range ids{_ = b.DeleteVertexArray(id)}}}()
        for i:=int32(0);i<count;i++{id,e:=b.CreateVertexArray();if e!=nil{return e};if id==0{return fmt.Errorf("zero VAO name")};ids=append(ids,id);binary.LittleEndian.PutUint32(data[int(i)*4:],id)}
        if e:=c.Memory.Write(c.X[1],data);e!=nil{return e};complete=true;return nil
    case "glBindVertexArray":return b.BindVertexArray(u(0))
    case "glBufferSubData":
        off,size:=c.X[1],c.X[2]
        if off>maxGuestMemoryOperation||size>maxGuestMemoryOperation||off+size>maxGuestMemoryOperation{return fmt.Errorf("buffer subdata exceeds guest transfer limit")}
        data:=make([]byte,int(size));if size!=0{if e:=c.Memory.Read(c.X[3],data);e!=nil{return e}}
        return b.BufferSubData(u(0),int(off),data)
    case "glVertexAttribDivisor":return b.VertexAttribDivisor(u(0),u(1))
    case "glDrawElements","glDrawElementsInstanced":
        count,instances:=x(1),int32(1)
        if n=="glDrawElementsInstanced"{instances=x(4)}
        if count<0||instances<0||uint64(count)*uint64(instances)>1<<20||c.X[3]>maxGuestMemoryOperation{return fmt.Errorf("invalid indexed draw range")}
        var width uint32
        switch u(2){case 0x1401:width=1;case 0x1403:width=2;case 0x1405:width=4;default:return fmt.Errorf("invalid index type")}
        if u(3)%width!=0{return fmt.Errorf("misaligned index offset")}
        // GLES permits client pointers; WebGL only permits offsets into a bound EBO.
        // Require the backend to check that binding before interpreting any offset.
        var e error
        if n=="glDrawElements"{e=b.DrawElements(u(0),count,u(2),u(3))}else{e=b.DrawElementsInstanced(u(0),count,u(2),u(3),instances)}
        if e==nil&&count>0&&instances>0{d.markWindowDraw()};return e
    case "glDrawArraysInstanced":
        first,count,instances:=x(1),x(2),x(3)
        if first<0||count<0||instances<0||uint64(count)*uint64(instances)>1<<20{return fmt.Errorf("invalid instanced draw range")}
        e:=b.DrawArraysInstanced(u(0),first,count,instances)
        if e==nil&&count>0&&instances>0{d.markWindowDraw()};return e
    }
    return fmt.Errorf("unknown indexed draw %s",n)
}

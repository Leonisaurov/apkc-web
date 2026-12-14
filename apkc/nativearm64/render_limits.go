package nativearm64

import (
    "encoding/binary"
    "fmt"
)

// A capability is exposed only through a supported query of the real backend.
// Extension enumeration describes the common BRIDGE, not every capability
// of the desktop driver's GL implementation. Optional extension entry points
// are not yet implemented, so the supported set is empty on both backends.
type renderVectorQuery interface {
    QueryIntegerPair(p uint32)([2]int32,error)
    QueryInteger64(p uint32)(int64,error)
}

func(d *RenderDevice) queryLimits(c *CPU,wide bool)error {
    p:=uint32(c.X[0]);addr:=c.X[1]
    if addr==0{return fmt.Errorf("GL query null output")}
    if wide {
        if p!=0x8a30{return fmt.Errorf("unsupported 64-bit GL query %#x",p)}
        b,ok:=d.backend.(renderVectorQuery);if !ok{return fmt.Errorf("64-bit GL query backend unavailable")}
        v,e:=b.QueryInteger64(p);if e!=nil{return e}
        return c.Memory.WriteUint(addr,8,uint64(v))
    }
    if p==0x821d{return c.Memory.WriteUint(addr,4,0)} // GL_NUM_EXTENSIONS: no optional bridge extensions.
    if p==0x0d3a { // GL_MAX_VIEWPORT_DIMS: two GLint values, not a scalar.
        b,ok:=d.backend.(renderVectorQuery);if !ok{return fmt.Errorf("GL vector query backend unavailable")}
        v,e:=b.QueryIntegerPair(p);if e!=nil{return e}
        var data [8]byte
        binary.LittleEndian.PutUint32(data[:4],uint32(v[0]));binary.LittleEndian.PutUint32(data[4:],uint32(v[1]))
        return c.Memory.Write(addr,data[:])
    }
    switch p {
    case 0x0d05,0x0cf5,0x0d33,0x8872,0x8b4d,0x8869,0x8dfb,0x8dfd,0x8cdf,0x8824,
         0x8b4c,0x8d57,0x8a30,0x8a2f,0x8a34,0x8073,0x88ff,0x851c,0x84e8,
         0x8a2b,0x8a2d,0x8a2e,0x8a33,0x8b49,0x8b4b,0x8b4a,0x8c8a,
         0x9122,0x9125: // MAX_VERTEX_OUTPUT_COMPONENTS / MAX_FRAGMENT_INPUT_COMPONENTS
    default:return fmt.Errorf("unsupported scalar GL query %#x",p)
    }
    v,e:=d.backend.QueryInteger(p);if e!=nil{return e}
    return c.Memory.WriteUint(addr,4,uint64(uint32(v)))
}

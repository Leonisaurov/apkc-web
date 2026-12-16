package nativearm64

import (
    "fmt"
    "math/bits"
)

// NEG/ABS (integer SIMD), including the scalar D arrangement. Arithmetic
// wraps at lane width; minimum signed value remains unchanged. Not SQNEG.
func (c *CPU) execSIMDIntegerUnary(w uint32, rd, rn int) (bool, error) {
    // RBIT reverses bits within each byte, not across the whole vector.
    // Q=0 clears the upper half; source/destination may alias.
    if w & 0xbffffc00 == 0x2e605800 {
        n := 8
        if w & (1<<30) != 0 { n = 16 }
        src := c.V[rn]
        var out Vector
        for i := 0; i < n; i++ { out[i] = bits.Reverse8(src[i]) }
        c.V[rd] = out
        return true,nil
    }
    // NOT (MVN alias) uses byte arrangements only. Copy the source before
    // writing so in-place inversion works; Q=0 clears the high 64 bits.
    if w & 0xbffffc00 == 0x2e205800 {
        n := 8
        if w & (1<<30) != 0 { n = 16 }
        src := c.V[rn]
        var out Vector
        for i := 0; i < n; i++ { out[i] = ^src[i] }
        c.V[rd] = out
        return true,nil
    }
    // XTN/XTN2 truncate integer lanes from a full 128-bit source.
    // XTN clears the high half; XTN2 preserves the low destination half.
    if w & 0xbf3ffc00 == 0x0e212800 {
        sz := int((w>>22)&3)
        if sz==3{return true,fmt.Errorf("reserved SIMD XTN size")}
        narrow:=1<<sz
        src:=c.V[rn]
        var out Vector
        start:=0
        if w&(1<<30)!=0 {out=c.V[rd];start=8}
        for i:=0;i<8/narrow;i++{copy(out[start+i*narrow:start+(i+1)*narrow],src[i*2*narrow:i*2*narrow+narrow])}
        c.V[rd]=out
        return true,nil
    }
    form := w & 0xbf3ffc00
    scalar := w & 0xdf3ffc00 == 0x5e20b800
    if form != 0x2e20b800 && form != 0x0e20b800 && !scalar {
        return false,nil
    }
    width := 1 << ((w>>22)&3)
    size := 8
    if w&(1<<30)!=0 { size=16 }
    if scalar {
        if width!=8 { return true,fmt.Errorf("reserved scalar SIMD NEG/ABS") }
        size=8
    } else if width==8 && size==8 {
        return true,fmt.Errorf("reserved SIMD NEG/ABS arrangement")
    }
    negate := w&(1<<29)!=0
    var out Vector
    src:=c.V[rn]
    for off:=0;off<size;off+=width {
        v:=readVectorLane(src,off,width)
        if negate || v&(uint64(1)<<uint(width*8-1))!=0 { v=0-v }
        writeVectorLane(&out,off,width,v)
    }
    c.V[rd]=out
    return true,nil
}

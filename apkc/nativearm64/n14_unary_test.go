package nativearm64
import ("testing";"encoding/binary")
func TestN14SIMDIntegerUnary(t *testing.T) {
    cases:=[]struct{word uint32;rd,rn,width,size int;neg bool}{
        {0x6ea0bb06,6,24,4,16,true},
        {0x2e20b820,0,1,1,8,true},{0x6e20b862,2,3,1,16,true},
        {0x2e60b8a4,4,5,2,8,true},{0x6e60b8e6,6,7,2,16,true},
        {0x2ea0b928,8,9,4,8,true},{0x6ee0b96a,10,11,8,16,true},
        {0x7ee0b9ac,12,13,8,8,true},{0x0e20b820,0,1,1,8,false},
        {0x5ee0b9ac,12,13,8,8,false},
        {0x6ea0b800,0,0,4,16,true},
    }
    for _,tc:=range cases {
        m:=NewMemory();var code [4]byte;binary.LittleEndian.PutUint32(code[:],tc.word)
        if e:=m.Map(0x1000,code[:]);e!=nil{t.Fatal(e)}
        c:=NewCPU(m);c.PC=0x1000;c.N=true;c.C=true
        var want Vector
        min:=uint64(1)<<uint(tc.width*8-1)
        for off:=0;off<tc.size;off+=tc.width {
            v:=[]uint64{1,min,min+1,0}[off/tc.width%4]
            writeVectorLane(&c.V[tc.rn],off,tc.width,v)
            if tc.neg||v>=min {v=0-v}
            writeVectorLane(&want,off,tc.width,v)
        }
        if e:=c.step();e!=nil {t.Fatalf("%08x: %v",tc.word,e)}
        if c.V[tc.rd]!=want||!c.N||!c.C||c.Z||c.VFlag {t.Fatalf("%08x got %x want %x",tc.word,c.V[tc.rd],want)}
    }
}

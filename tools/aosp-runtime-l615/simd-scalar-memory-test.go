package nativearm64

import ("encoding/binary";"math";"testing";"bytes")

// Machine encodings independently assembled with clang --target=aarch64-linux-gnu.
// Regression for real window probe LDUR B0 / LDR B3 followed by UCVTF S0,S0.
func TestL622SIMDScalarMemory(t *testing.T){
    cases:=[]struct{ word uint32; size,offset int; store bool }{
        {0x3c5fe020,1,-2,false},{0x7c5fe020,2,-2,false},
        {0x3d400c20,1,3,false},{0x7d400c20,2,6,false},
        {0x3c626820,1,3,false},{0x7c627820,2,6,false},
        {0x3c1fe020,1,-2,true},{0x7c1fe020,2,-2,true},
        {0x3d000c20,1,3,true},{0x7d000c20,2,6,true},
        {0x3c226820,1,3,true},{0x7c227820,2,6,true},
        {0xbd400420,4,4,false},{0xfd400420,8,8,false},{0x3dc00420,16,16,false},
    }
    for _,tc:=range cases{
        m:=NewMemory();code:=make([]byte,4);binary.LittleEndian.PutUint32(code,tc.word)
        if e:=m.Map(0x1000,code);e!=nil{t.Fatal(e)}
        data:=make([]byte,64);for i:=range data{data[i]=byte(31+i*3)}
        original:=append([]byte(nil),data...)
        if e:=m.Map(0x2000,data);e!=nil{t.Fatal(e)}
        c:=NewCPU(m);c.PC=0x1000;c.X[1]=0x2010;c.X[2]=3
        c.V[0]=Vector{0xab,0xcd,0xef,0xff,1,2,3,4,5,6,7,8,9,10,11,12};before:=c.V[0]
        if e:=c.step();e!=nil{t.Fatalf("%08x: %v",tc.word,e)}
        pos:=16+tc.offset
        if tc.store{
            want:=append([]byte(nil),original...);copy(want[pos:pos+tc.size],before[:tc.size])
            got:=make([]byte,64);if e:=m.Read(0x2000,got);e!=nil||!bytes.Equal(got,want)||c.V[0]!=before{t.Fatalf("%08x store changed neighboring bytes",tc.word)}
        }else{
            var want Vector;copy(want[:tc.size],original[pos:pos+tc.size])
            if c.V[0]!=want{t.Fatalf("%08x load got %x want %x",tc.word,c.V[0],want)}
        }
    }
    m:=NewMemory();code:=make([]byte,8);binary.LittleEndian.PutUint32(code,0x3c5fe020);binary.LittleEndian.PutUint32(code[4:],0x7e21d800)
    if e:=m.Map(0x1000,code);e!=nil{t.Fatal(e)}
    if e:=m.Map(0x2000,[]byte{31,97,211,255});e!=nil{t.Fatal(e)}
    c:=NewCPU(m);c.PC=0x1000;c.X[1]=0x2002
    if e:=c.step();e!=nil{t.Fatal(e)}
    if e:=c.step();e!=nil{t.Fatal(e)}
    if x:=math.Float32frombits(binary.LittleEndian.Uint32(c.V[0][:4]));x!=31{t.Fatal("real byte to float chain",x)}
}

package nativearm64
import ("testing"; "encoding/binary")
func TestN14SIMDShiftInsert(t *testing.T) {
cases:=[]struct{word uint32;rd,rn,width,n,shift int;left bool}{
{0x6f215485,5,4,4,16,1,true},{0x2f085420,0,1,1,8,0,true},
{0x6f0f5462,2,3,1,16,7,true},{0x2f1f54a4,4,5,2,8,15,true},
{0x6f1154e6,6,7,2,16,1,true},{0x2f3f5528,8,9,4,8,31,true},
{0x6f7f556a,10,11,8,16,63,true},{0x7f7f55ac,12,13,8,8,63,true},
{0x2f084420,0,1,1,8,8,false},{0x6f0f4462,2,3,1,16,1,false},
{0x2f1044a4,4,5,2,8,16,false},{0x6f1d44e6,6,7,2,16,3,false},
{0x2f204528,8,9,4,8,32,false},{0x6f40456a,10,11,8,16,64,false},
{0x7f7f45ac,12,13,8,8,1,false},{0x6f2154a5,5,5,4,16,1,true},
}
for _,tc:=range cases{
m:=NewMemory();var code [4]byte;binary.LittleEndian.PutUint32(code[:],tc.word);if e:=m.Map(0x1000,code[:]);e!=nil{t.Fatal(e)}
c:=NewCPU(m);c.PC=0x1000;c.N=true;c.C=true
for i:=0;i<16;i++{c.V[tc.rd][i]=byte(0xaa+i);c.V[tc.rn][i]=byte(0x3d+i*13)}
old,src:=c.V[tc.rd],c.V[tc.rn]
var want Vector
// Independent bit-by-bit reference, including full-width shifts.
for off:=0;off<tc.n;off+=tc.width{for b:=0;b<tc.width*8;b++{
sb:=b+tc.shift;if tc.left{sb=b-tc.shift}
value:=(old[off+b/8]>>uint(b%8))&1
if sb>=0&&sb<tc.width*8{value=(src[off+sb/8]>>uint(sb%8))&1}
want[off+b/8]|=value<<uint(b%8)
}}
if e:=c.step();e!=nil{t.Fatalf("%08x: %v",tc.word,e)}
if c.V[tc.rd]!=want||!c.N||!c.C||c.Z||c.VFlag{t.Fatalf("%08x got %x want %x",tc.word,c.V[tc.rd],want)}
}
}

package nativearm64
import("testing";"os";"encoding/binary";"bytes")
func TestN14IndependentSIMDOracle(t *testing.T) {
    path:=os.Getenv("APKC_N14_QEMU_ORACLE")
    if path==""{t.Skip("set APKC_N14_QEMU_ORACLE to independent ARM64 QEMU output")}
    want,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
    var got []byte
    cases:=[]struct{word uint32;rd,rn int}{
{0x6ea0bb06,6,24},
{0x2e20b820,0,1},
{0xe20b820,0,1},
{0x7ee0b9ac,12,13},
{0x6f215485,5,4},
{0x2f085420,0,1},
{0x6f7f556a,10,11},
{0x2f084420,0,1},
{0x6f40456a,10,11},
{0x7f7f45ac,12,13},
{0x6f2154a5,5,5},
    }
    src:=Vector{1,128,129,255,0,0,0,128,255,127,128,1,35,69,103,137};dst:=Vector{170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185}
    for _,tc:=range cases {
        m:=NewMemory();var code [4]byte;binary.LittleEndian.PutUint32(code[:],tc.word)
        if e:=m.Map(0x1000,code[:]);e!=nil{t.Fatal(e)}
        c:=NewCPU(m);c.PC=0x1000;c.V[tc.rd]=dst;c.V[tc.rn]=src
        if e:=c.step();e!=nil{t.Fatal(e)}
        got=append(got,c.V[tc.rd][:]...)
    }
    if !bytes.Equal(want,got){t.Fatalf("independent QEMU mismatch: got %x expected %x",got,want)}
    t.Logf("N14 independent QEMU match: %d instructions, %d bytes",len(cases),len(got))
}

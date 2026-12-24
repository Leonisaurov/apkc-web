package nativearm64

import (
    "fmt"
    "os"
    "testing"
)
func TestL631FMQ(t *testing.T) {
    raw,err:=os.ReadFile(os.Getenv("L631_FMQ_PROFILE"));if err!=nil{t.Fatal(err)}
    p,err:=NewAndroidGuestSystemProfileFromArchive(raw);if err!=nil{t.Fatal(err)}
    if !p.strict()||len(p.libraries)!=62||!p.isPrivate("libapkcfmqprobe.so")||!p.isPrivate("libfmq.so"){t.Fatal("unexpected namespace")}
    g,err:=NewGuest(26);if err!=nil{t.Fatal(err)}
    if err=g.SetAndroidSystemProfile(p);err!=nil{t.Fatal(err)}
    defer func(){for _,d:=range g.guestDiagnostics{t.Logf("GUEST %s",d)}}()
    blob:=p.libraries["libapkcfmqprobe.so"]
    resolver:=func(name string)([]byte,error){return nil,fmt.Errorf("unexpected APK provider %s",name)}
    if _,_,err=g.LoadLibraryWithResolver("libapkcfmqprobe.so",blob,resolver);err==nil{t.Fatal("private probe exposed")}
    g.libraryResolver=resolver
    g.cpu.MaxSteps=8_000_000
    im,_,err:=g.loadLibraryResolved("libapkcfmqprobe.so",blob,g.resolveLibraryData,false,false)
    if err!=nil{t.Fatal("trusted load",err)}
    if f,ok:=g.LoadedImage("libfmq.so");!ok||f==nil{t.Fatal("missing source FMQ provider")}else{t.Logf("FMQ_SOURCE base=%#x",f.Base)}
    for _,entryName:=range []string{"fmq_local","fmq_futex","fmq_timeout"} {
        entry:=im.ExportedSymbols[entryName];if entry==0{t.Fatal("missing entry",entryName)}
        result,err:=g.Call(entry,nil,nil)
        t.Logf("FMQ %s status=%#x steps=%d pc=%#x error=%v",entryName,result,g.cpu.Steps,g.cpu.PC,err)
        if result!=0||err!=nil{t.Errorf("%s failed: status=%#x err=%v",entryName,result,err);break}
        t.Logf("%s PASS",entryName)
    }
}

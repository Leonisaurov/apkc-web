package nativearm64
import ("fmt";"os";"testing")
func TestL623LocalSurface(t *testing.T) {
    raw,err:=os.ReadFile(os.Getenv("L623_PROFILE"));if err!=nil{t.Fatal(err)}
    p,err:=NewAndroidGuestSystemProfileFromArchive(raw);if err!=nil{t.Fatal(err)}
    if !p.strict()||len(p.libraries)!=61||!p.isPrivate("libapkcqueueprobe.so"){t.Fatal("unexpected namespace")}
    g,err:=NewGuest(26);if err!=nil{t.Fatal(err)}
    if err=g.SetAndroidSystemProfile(p);err!=nil{t.Fatal(err)}
    defer func(){for _,d:=range g.guestDiagnostics{t.Logf("GUEST %s",d)}}()
    blob:=p.libraries["libapkcqueueprobe.so"]
    resolver:=func(name string)([]byte,error){return nil,fmt.Errorf("unexpected APK provider %s",name)}
    if _,_,err=g.LoadLibraryWithResolver("libapkcqueueprobe.so",blob,resolver);err==nil{t.Fatal("private probe exposed")}
    g.libraryResolver=resolver
    // The ordinary Bionic open wrapper uses the existing /dev/binder
    // virtual descriptor, not an invented transaction or Surface service.
    addr:=g.stub("open");g.cpu.Imports[addr]=func(c *CPU)error{return g.cpu.Imports[g.stub("__open_2")](c)}
    g.cpu.MaxSteps=8_000_000
    im,_,err:=g.loadLibraryResolved("libapkcqueueprobe.so",blob,g.resolveLibraryData,false,false)
    if err!=nil{t.Fatal("trusted load",err)}
    for _,name:=range []string{"libgui.so","libui.so","libbinder.so","libutils.so"}{
        if i,ok:=g.LoadedImage(name);!ok||i==nil{t.Fatal("missing source provider",name)}else{t.Logf("QUEUE_SOURCE %s base=%#x",name,i.Base)}
    }
    entry:=im.ExportedSymbols["queue_live"];if entry==0{t.Fatal("missing probe entry")}
    result,err:=g.Call(entry,nil,nil)
    t.Logf("LOCAL_SURFACE status=%#x steps=%d pc=%#x error=%v",result,g.cpu.Steps,g.cpu.PC,err)
    if result!=0||err!=nil{t.Fatalf("local Surface/BufferQueue failed status=%#x err=%v",result,err)}
    if g.renderBridge{t.Fatal("unexpected direct rendering")}
    t.Log("LOCAL_SOURCE_SURFACE_QUEUE_PASS (no allocation, no compositor or remote Binder transaction)")
}

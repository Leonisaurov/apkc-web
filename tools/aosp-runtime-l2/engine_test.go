package nativearm64

import (
 "os"
 "fmt"
 "path/filepath"
 "testing"
)

func TestL2AOSPZlib(t *testing.T) {
 dir := os.Getenv("APKC_L2_PROFILES")
 if dir == "" { t.Fatal("APKC_L2_PROFILES required") }
 consumer, err := os.ReadFile(filepath.Join(dir,"libl2probe.so"))
 if err != nil { t.Fatal(err) }
 for _, name := range []string{"original","candidate"} {
  t.Run(name,func(t *testing.T){
   raw,e:=os.ReadFile(filepath.Join(dir,name+".zip")); if e!=nil { t.Fatal(e) }
   p,e:=NewAndroidGuestSystemProfileFromArchive(raw); if e!=nil { t.Fatal(e) }
   g,e:=NewGuest(26); if e!=nil { t.Fatal(e) }
   if e=g.SetAndroidSystemProfile(p); e!=nil { t.Fatal(e) }
   calls:=0
   img,_,e:=g.LoadLibraryWithResolver("libl2probe.so",consumer,func(n string)([]byte,error){calls++;return nil,fmt.Errorf("unexpected APK dependency %s",n)})
   if e!=nil { t.Fatalf("profile/constructors: %v",e) }
   z,ok:=g.LoadedImage("libz.so"); if !ok || z.ExportedSymbols["crc32"]==0 || calls!=0 { t.Fatal("real profile provider not mapped") }
   for _, q:=range []struct{symbol string;want uint64}{{"l2_checksum",0xcbf43926},{"l2_probe",0}} {
    addr:=img.ExportedSymbols[q.symbol]; if addr==0 {t.Fatal("missing "+q.symbol)}
    got,e:=g.Call(addr,nil,nil)
    if e!=nil||got!=q.want { t.Errorf("%s got=%#x want=%#x err=%v",q.symbol,got,q.want,e) } else {t.Logf("%s=%#x",q.symbol,got)}
   }
   t.Logf("profile=%s graph=%v mapped=%d resolver=%d",p.Identity(),g.libraryOrder,g.imageBytes,calls)
  })
 }
}

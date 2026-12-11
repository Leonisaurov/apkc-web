package nativearm64
import("os";"fmt";"path/filepath";"testing")
func TestL2AOSPZlib(t *testing.T){
 dir:=os.Getenv("APKC_L2_PROFILES")
 if dir==""{t.Fatal("APKC_L2_PROFILES required")}
 consumer,e:=os.ReadFile(filepath.Join(dir,"libl2probe.so"));if e!=nil{t.Fatal(e)}
 type tc struct{name,sym string;args []uint64;want uint64}
 cases:=[]tc{{"crc","l2_checksum",nil,0xcbf43926}}
 for l:=uint64(0);l<10;l++{cases=append(cases,tc{fmt.Sprintf("level-%d",l),"l42_roundtrip",[]uint64{l,4096},0})}
 for i:=uint64(0);i<32;i++{cases=append(cases,tc{fmt.Sprintf("size-%d",i),"l42_roundtrip",[]uint64{i%10,(i*137)%4096},0})}
 cases=append(cases,tc{"dictionary","l42_dictionary",nil,0},tc{"gzip","l42_gzip",nil,0},tc{"invalid","l42_bad",nil,0})
 for _,name:=range []string{"original","candidate"}{t.Run(name,func(t *testing.T){
  raw,e:=os.ReadFile(filepath.Join(dir,name+".zip"));if e!=nil{t.Fatal(e)}
  p,e:=NewAndroidGuestSystemProfileFromArchive(raw);if e!=nil{t.Fatal(e)}
  passed:=0
  for _,q:=range cases{if t.Run(q.name,func(t *testing.T){
    g,e:=NewGuest(26);if e!=nil{t.Fatal(e)}
    if e=g.SetAndroidSystemProfile(p);e!=nil{t.Fatal(e)}
    calls:=0
    img,_,e:=g.LoadLibraryWithResolver("libl2probe.so",consumer,func(n string)([]byte,error){calls++;return nil,fmt.Errorf("unexpected APK dependency %s",n)})
    if e!=nil{t.Fatal(e)}
    z,ok:=g.LoadedImage("libz.so");if !ok||z.ExportedSymbols["crc32"]==0||calls!=0{t.Fatal("profile provider missing")}
    addr:=img.ExportedSymbols[q.sym];if addr==0{t.Fatal("missing "+q.sym)}
    got,e:=g.Call(addr,q.args,nil);if e!=nil||got!=q.want{t.Fatalf("got=%#x want=%#x err=%v",got,q.want,e)}
    t.Logf("result=%#x",got)
  }){passed++}}
  t.Logf("SPLIT_RESULT %s %d/%d",name,passed,len(cases))
 })}
}
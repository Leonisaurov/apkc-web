package nativearm64

import (
    "crypto/sha256"
    "fmt"
    "os"
    "testing"
    "strings"
)

func TestL632SurfaceFlingerProcess(t *testing.T) {
    raw,e:=os.ReadFile(os.Getenv("L632_PROFILE"));if e!=nil{t.Fatal(e)}
    p,e:=NewAndroidGuestSystemProfileFromArchive(raw);if e!=nil{t.Fatal(e)}
    exe,e:=os.ReadFile(os.Getenv("L632_DAEMON"));if e!=nil{t.Fatal(e)}
    if fmt.Sprintf("%x",sha256.Sum256(exe))!="5958f24e356eb87439e1a0a058eb5fa70c612f0706a4bd1d1a24a8de1b7e1298"{t.Fatal("unverified executable")}
    info,e:=InspectExecutable(exe);if e!=nil{t.Fatal(e)}
    if info.Interpreter!="/system/bin/linker64"||!p.strict()||!p.isPrivate("libsurfaceflinger.so"){t.Fatal("invalid daemon profile")}
    const name="/system/bin/surfaceflinger"
    fs:=testVirtualFiles{name:exe}
    argv:=[]string{name}
    env:=[]string{"ANDROID_ROOT=/system","ANDROID_DATA=/data","PATH=/system/bin"}
    opts:=NewGuestProcessLinkOptionsWithSystemProfile(fs,"/",name,p)
    if _,e=LinkDynamicProcess(exe,argv,env,opts);e==nil||!strings.Contains(e.Error(),"private system library"){t.Fatalf("APK default namespace did not reject: %v",e)}
    t.Log("DEFAULT_NAMESPACE_REJECT PASS")
    // Test-only trusted root namespace: copy the profile access map, never mutate
    // the stable or application namespace. Expose only direct verified daemon imports
    // to this one invocation. All transitive dependencies remain in private scope.
    trusted:=*p;trusted.private=make(map[string]bool,len(p.private))
    for k,v:=range p.private{trusted.private[k]=v}
    for _,n:=range info.Needed{delete(trusted.private,n)}
    if !p.isPrivate("libsurfaceflinger.so"){t.Fatal("stable namespace mutated")}
    opts=NewGuestProcessLinkOptionsWithSystemProfile(fs,"/",name,&trusted)
    opts.GuestUID=1000;opts.GuestGID=1003;opts.MaxSteps=2_000_000
    linked,e:=LinkDynamicProcess(exe,argv,env,opts)
    if e!=nil{t.Fatalf("DAEMON_LINK_RUNTIME_FAIL %v",e)}
    found:=false
    for _,im:=range linked.Libraries{if im.SONAME=="libsurfaceflinger.so"{found=true;t.Logf("SOURCE_SURFACEFLINGER base=%#x",im.Base)}}
    if !found{t.Fatal("missing source compositor")}
    t.Logf("DAEMON_LINK_RUNTIME_PASS libraries=%d entry=%#x",len(linked.Libraries),linked.Entry)
    result,e:=RunLinkedProcess(linked)
    if result!=nil{t.Logf("DAEMON_RESULT steps=%d exit=%d stdout=%q stderr=%q missing=%v failed=%+v",result.Steps,result.ExitCode,result.Stdout,result.Stderr,result.MissingPaths,result.FailedSyscall)}
    if e!=nil{t.Fatalf("DAEMON_STARTUP_BLOCKER %v",e)}
    // Process return or generic blocked state does not prove published service or rendering.
    t.Fatalf("DAEMON_STARTUP_UNCERTIFIED: no verified service registration/composition yet")
}

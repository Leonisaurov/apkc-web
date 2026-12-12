#!/usr/bin/env python3
"""Build authentic Oreo HIDL transport and base from the verified generator artifact."""
import os,pathlib,subprocess,json,re,hashlib,shlex,time,concurrent.futures,shutil
T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"])/"hidl-target";E.mkdir(exist_ok=True)
B=pathlib.Path(os.environ["B"]);N=pathlib.Path(os.environ["N"]);S=T/"system-core";H=T/"libhidl"
G=pathlib.Path(os.environ["HIDL_GENERATED"]);F=T/"free-root/system/lib64";O=T/"root/system/lib64";A=T/"api26/extracted/lib64"
assert subprocess.check_output(["git","-C",str(H),"rev-parse","HEAD"],text=True).strip()=="9e74e9d823a701c87f2f7376e85463c2fee3a0b6"
assert (G.parent/"status").read_text().strip()=="PASS"
for line in (G.parent/"generated.sha256").read_text().splitlines():
    sha,p=line.split(maxsplit=1);p=p.lstrip("*").removeprefix("./")
    assert hashlib.sha256((G/p).read_bytes()).hexdigest()==sha
CC=str(N/"aarch64-linux-android26-clang");CXX=CC+"++"
C=pathlib.Path(os.environ["E"])/"crt-l64"
crt_begin=[C/"crtbegin_so.c.o",C/"crtbrand.S.o"];crt_end=[C/"crtend_so.S.o"]
assert json.loads((C/"results.json").read_text())[-1]["status"]=="PASS"
assert all(x.is_file() for x in crt_begin+crt_end)

# Same pinned Clang runtime archive already used by L4.3; this is a toolchain
# dependency, not an independently source-rebuilt compiler-rt component.
builtins=N.parent/"lib/clang/18/lib/linux/libclang_rt.builtins-aarch64-android.a"
assert builtins.is_file()
(E/"compiler-rt.sha256").write_text(hashlib.sha256(builtins.read_bytes()).hexdigest()+"  "+builtins.name+"\n")

inc=[G,H/"base/include",H/"transport/include",T/"libhwbinder/include",S/"base/include",S/"libutils/include",S/"libcutils/include",S/"liblog/include",S/"include",S/"libsystem/include",B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi"]
flags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections","-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS","-DLIBHIDL_TARGET_DEBUGGABLE","-ffile-prefix-map="+str(T)+"=/apkc/aosp","-ffile-prefix-map="+str(G)+"=/apkc/generated","-Wno-error","-std=gnu++14","-nostdinc++","-fno-rtti","-fno-exceptions","-U__ANDROID_API__","-D__ANDROID_API__=10000","-I"+str(T/"libcxx/include")]+["-I"+str(p) for p in inc]
def run(cmd,log):
    p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def literal(bp,pat,expected):
    s=bp.read_text();assert all(x in s for x in expected),(bp,expected)
    assert pat in s,(bp,pat)
base=[G/"android/hidl/base/1.0/types.cpp",G/"android/hidl/base/1.0/BaseAll.cpp"]
manager=[G/"android/hidl/manager/1.0/ServiceManagerAll.cpp",G/"android/hidl/manager/1.0/ServiceNotificationAll.cpp"]
hand=[H/"transport"/x for x in ("HidlBinderSupport.cpp","HidlTransportSupport.cpp","ServiceManagement.cpp","Static.cpp")]
literal(H/"transport/Android.bp",'name: "libhidltransport"',[p.name for p in hand]+["android.hidl.manager@1.0_genc++","android.hidl.base@1.0_genc++"])
literal(H/"transport/base/1.0/Android.bp",'name: "android.hidl.base@1.0_genc++"',[str(p.relative_to(G)) for p in base])
literal(H/"transport/manager/1.0/Android.bp",'name: "android.hidl.manager@1.0_genc++"',[str(p.relative_to(G)) for p in manager])
assert all(p.is_file() and p.stat().st_size>0 for p in hand+base+manager)
deps=["libbase","libc++","libc","libcutils","libdl","libhidlbase","libhwbinder","liblog","libm","libutils"]
spec=[("libhidltransport",hand+base+manager,deps),("android.hidl.base@1.0",base,[x for x in deps if x!="libbase"]+["libhidltransport"])]
results=[]
for name,sources,libs in spec:
    d=E/name;d.mkdir(exist_ok=True);start=time.monotonic()
    r={"name":name,"expected":len(sources),"compiled":0,"link":"SKIP","functional":"SKIP","ipc":"NOT_TESTED"}
    def one(item):
        i,p=item;out=d/(str(i)+".o");rc=run([CXX,*flags,*(["-include","atomic","-include","memory"] if p.is_relative_to(G) else []),"-c",p,"-o",out],d/(str(i)+".log"));return {"source":str(p),"object":str(out),"status":rc}
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rr=list(pool.map(one,enumerate(sources)))
    r["objects"]=rr;r["compiled"]=sum(x["status"]==0 for x in rr)
    if r["compiled"]==len(sources) and all((F/(x+".so")).is_file() for x in libs):
        out=d/(name+".so");r["link"]=run([CXX,"-shared","-nostdlib","-Wl,-soname,"+out.name+",--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0",*crt_begin,*[x["object"] for x in rr],builtins,"-Wl,--exclude-libs,"+builtins.name,"-Wl,--no-as-needed",*[F/(x+".so") for x in libs],"-Wl,-rpath-link,"+str(F),*crt_end,"-o",out],d/"link.log")
        if r["link"]==0:
            shutil.copyfile(out,F/out.name);shutil.copyfile(A/out.name,O/out.name)
            for p,label in [(out,"candidate"),(O/out.name,"original")]:
                (d/(label+".elf.txt")).write_text(subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",str(p)],text=True))
            r["bytes"]=out.stat().st_size;r["sha256"]=hashlib.sha256(out.read_bytes()).hexdigest()
            needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',(d/"candidate.elf.txt").read_text())
            r["missing_dependencies"]=[n for n in needed if not (F/n).is_file()]
    r["seconds"]=time.monotonic()-start;results.append(r);(E/"results.json").write_text(json.dumps(results,indent=2));print(name,r["compiled"],len(sources),r["link"],flush=True)
# Real generated value operations, no service registry or hardware mocks.
for r in results:
    if r["link"]!=0:continue
    name=r["name"];d=E/name;p=d/"probe.cpp"
    p.write_text(r'''#include <android/hidl/base/1.0/types.h>
#include <dlfcn.h>
#include <cstdio>
#include <cstring>
using namespace android::hidl::base::V1_0;
int main(int argc,char**argv){
 if(argc!=2)return 1;
 DebugInfo a{},b{};a.pid=b.pid=26;a.ptr=b.ptr=0x123456789ULL;a.arch=b.arch=DebugInfo::Architecture::IS_64BIT;
 if(!(a==b)||a!=b)return 2;b.pid=27;if(a==b||!(a!=b))return 3;
 if(toString(a.arch)!="IS_64BIT")return 4;
 std::string s=toString(a);if(s.find("26")==std::string::npos||s.find("IS_64BIT")==std::string::npos)return 5;
 Dl_info i{};auto fn=static_cast<std::string(*)(const DebugInfo&)>(&toString);
 if(!dladdr(reinterpret_cast<void*>(fn),&i)||!i.dli_fname||!strstr(i.dli_fname,argv[1]))return 6;
 fprintf(stderr,"provider=%s\n",i.dli_fname);puts(s.c_str());return 0;
}''')
    libs=["-l:"+name+".so","-l:libc++.so","-l:libhidlbase.so","-l:libutils.so","-ldl"]
    if name!="libhidltransport":libs.insert(1,"-l:libhidltransport.so")
    r["probe_link"]=run([CXX,*flags,p,"-nostdlib++","-L"+str(O),"-Wl,-rpath-link,"+str(O),*libs,"-o",d/"probe"],d/"probe.link.log")
    if r["probe_link"]==0:
        for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
            with (d/(label+".stdout")).open("w") as stdout,(d/(label+".stderr")).open("w") as stderr:
                r[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(d/"probe"),str(lib)],stdout=stdout,stderr=stderr).returncode
        same=(d/"original.stdout").read_bytes()==(d/"candidate.stdout").read_bytes()
        trace=(d/"candidate.stderr").read_text()
        r["functional"]="PASS" if r["original"]==r["candidate"]==0 and same and "provider="+str(F) in trace and str(O)+"/" not in trace and not r["missing_dependencies"] else "FAIL"
    (E/"results.json").write_text(json.dumps(results,indent=2))
if any(r["link"]!=0 or r["functional"]!="PASS" for r in results):raise SystemExit(1)

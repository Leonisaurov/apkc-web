#!/usr/bin/env python3
"""Build authentic Oreo HIDL transport and base from the verified generator artifact."""
import os,pathlib,subprocess,json,re,hashlib,shlex,time,concurrent.futures,shutil
T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"])/"hidl-extra";E.mkdir(exist_ok=True)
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
I=T/"hardware-interfaces"
assert subprocess.check_output(["git","-C",str(I),"rev-parse","HEAD"],text=True).strip()=="92fc53371e9160bcc09eb1af4fe71c4309f5ed91"
deps=["libc++","libc","libcutils","libdl","libhidlbase","libhwbinder","liblog","libm","libutils","libhidltransport"]
mods=[
 ("android.hardware.graphics.common@1.0",I/"graphics/common/1.0/Android.bp",["android/hardware/graphics/common/1.0/types.cpp"],False),
 ("android.hardware.configstore@1.0",I/"configstore/1.0/Android.bp",["android/hardware/configstore/1.0/types.cpp","android/hardware/configstore/1.0/SurfaceFlingerConfigsAll.cpp"],True),
 ("android.hidl.token@1.0",H/"transport/token/1.0/Android.bp",["android/hidl/token/1.0/TokenManagerAll.cpp"],True),
 ("android.hidl.memory@1.0",H/"transport/memory/1.0/Android.bp",["android/hidl/memory/1.0/MapperAll.cpp","android/hidl/memory/1.0/MemoryAll.cpp"],True)]
mods += [
 ("android.hardware.graphics.mapper@2.0",I/"graphics/mapper/2.0/Android.bp",["android/hardware/graphics/mapper/2.0/types.cpp","android/hardware/graphics/mapper/2.0/MapperAll.cpp"],True),
 ("android.hardware.graphics.allocator@2.0",I/"graphics/allocator/2.0/Android.bp",["android/hardware/graphics/allocator/2.0/AllocatorAll.cpp"],True)]
spec=[]
for name,bp,files,base_dep in mods:
    literal(bp,'name: "'+name+'_genc++"',files)
    extra=[]
    if "graphics.mapper@" in name or "graphics.allocator@" in name:extra.append("android.hardware.graphics.common@1.0")
    if "graphics.allocator@" in name:extra.append("android.hardware.graphics.mapper@2.0")
    spec.append((name,[G/f for f in files],deps+(["android.hidl.base@1.0"] if base_dep else [])+extra))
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
# Distinct tests: value operations for graphics/configstore; descriptor identity for token/memory.
probes={
"android.hardware.graphics.common@1.0":("""#include <android/hardware/graphics/common/1.0/types.h>
using namespace android::hardware::graphics::common::V1_0;
""","""auto v=PixelFormat::RGBA_8888;if(int(v)!=1||toString(v)!="RGBA_8888")return 2;
auto x=static_cast<PixelFormat>(0x1234);std::string s=toString(x);
if(s.find("1234")==std::string::npos)return 3;
auto f=static_cast<std::string(*)(PixelFormat)>(&toString);
if(!provider(reinterpret_cast<void*>(f),argv[1]))return 4;
printf("%s %s\\n",toString(v).c_str(),s.c_str());"""),
"android.hardware.configstore@1.0":("""#include <android/hardware/configstore/1.0/types.h>
using namespace android::hardware::configstore::V1_0;
""","""OptionalInt32 a{true,26},b{true,26};
if(!(a==b)||a!=b)return 2;b.value=27;if(a==b||!(a!=b))return 3;
auto f=static_cast<std::string(*)(const OptionalInt32&)>(&toString);
if(!provider(reinterpret_cast<void*>(f),argv[1]))return 4;
puts(toString(a).c_str());"""),
"android.hidl.token@1.0":("""#include <android/hidl/token/1.0/ITokenManager.h>
using namespace android::hidl::token::V1_0;
""","""if(strcmp(ITokenManager::descriptor,"android.hidl.token@1.0::ITokenManager"))return 2;
if(!provider((void*)&ITokenManager::descriptor,argv[1]))return 3;
puts(ITokenManager::descriptor);"""),
"android.hidl.memory@1.0":("""#include <android/hidl/memory/1.0/IMemory.h>
#include <android/hidl/memory/1.0/IMapper.h>
using namespace android::hidl::memory::V1_0;
""","""if(strcmp(IMemory::descriptor,"android.hidl.memory@1.0::IMemory")||strcmp(IMapper::descriptor,"android.hidl.memory@1.0::IMapper"))return 2;
if(!provider((void*)&IMemory::descriptor,argv[1])||!provider((void*)&IMapper::descriptor,argv[1]))return 3;
puts(IMemory::descriptor);puts(IMapper::descriptor);""")}
probes.update({
"android.hardware.graphics.mapper@2.0":("""#include <android/hardware/graphics/mapper/2.0/IMapper.h>
using namespace android::hardware::graphics::mapper::V2_0;
""","""IMapper::Rect a{1,2,32,64},b{1,2,32,64};
if(!(a==b)||a!=b)return 2;b.width=33;if(a==b||!(a!=b))return 3;
if(toString(Error::BAD_BUFFER)!="BAD_BUFFER")return 4;
if(strcmp(IMapper::descriptor,"android.hardware.graphics.mapper@2.0::IMapper"))return 5;
auto f=static_cast<std::string(*)(const IMapper::Rect&)>(&toString);
if(!provider(reinterpret_cast<void*>(f),argv[1])||!provider((void*)&IMapper::descriptor,argv[1]))return 6;
puts(toString(a).c_str());puts(IMapper::descriptor);"""),
"android.hardware.graphics.allocator@2.0":("""#include <android/hardware/graphics/allocator/2.0/IAllocator.h>
using namespace android::hardware::graphics::allocator::V2_0;
""","""if(strcmp(IAllocator::descriptor,"android.hardware.graphics.allocator@2.0::IAllocator"))return 2;
if(!provider((void*)&IAllocator::descriptor,argv[1]))return 3;
puts(IAllocator::descriptor);""")})
for r in results:
    if r["link"]!=0:continue
    name=r["name"];d=E/name;p=d/"probe.cpp";header,body=probes[name]
    p.write_text(header+r'''#include <dlfcn.h>
#include <cstdio>
#include <cstring>
bool provider(void*f,const char*root){Dl_info i{};if(!dladdr(f,&i)||!i.dli_fname||!strstr(i.dli_fname,root))return false;fprintf(stderr,"provider=%s\n",i.dli_fname);return true;}
int main(int argc,char**argv){if(argc!=2)return 1;
'''+body+"\nreturn 0;}\n")
    # Ensure the oracle has its real transitive dependencies for reference execution.
    libs=["-l:"+name+".so","-l:libc++.so","-l:libhidlbase.so","-l:libutils.so","-l:libhidltransport.so","-ldl"]
    if name!="android.hardware.graphics.common@1.0":libs.append("-l:android.hidl.base@1.0.so")
    if "graphics.mapper@" in name or "graphics.allocator@" in name:libs.append("-l:android.hardware.graphics.common@1.0.so")
    if "graphics.allocator@" in name:libs.append("-l:android.hardware.graphics.mapper@2.0.so")
    r["probe_link"]=run([CXX,*flags,p,"-nostdlib++","-L"+str(O),"-Wl,-rpath-link,"+str(O),*libs,"-o",d/"probe"],d/"probe.link.log")
    if r["probe_link"]==0:
        for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
            with (d/(label+".stdout")).open("w") as stdout,(d/(label+".stderr")).open("w") as stderr:
                r[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(d/"probe"),str(lib)],stdout=stdout,stderr=stderr).returncode
        same=(d/"original.stdout").read_bytes()==(d/"candidate.stdout").read_bytes()
        trace=(d/"candidate.stderr").read_text()
        r["functional"]="PASS" if r["original"]==r["candidate"]==0 and same and "provider="+str(F)+"/"+name+".so" in trace and str(O)+"/" not in trace and not r["missing_dependencies"] else "FAIL"
    (E/"results.json").write_text(json.dumps(results,indent=2))
if any(r["link"]!=0 or r["functional"]!="PASS" for r in results):raise SystemExit(1)

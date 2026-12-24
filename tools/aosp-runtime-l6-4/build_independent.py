#!/usr/bin/env python3
"""Isolated real source modules. No device/service mocks or SDK fallback."""
import os,pathlib,subprocess,json,re,hashlib,shlex,time,concurrent.futures,shutil
T=pathlib.Path(os.environ["T"]); E=pathlib.Path(os.environ["E"])/"l64-build"; E.mkdir(exist_ok=True)
B=pathlib.Path(os.environ["B"]); N=pathlib.Path(os.environ["N"]); S=T/"system-core"; H=T/"libnativehelper"
F=T/"free-root/system/lib64"; O=T/"root/system/lib64"; A=T/"api26/extracted/lib64"
def rev(p):return subprocess.check_output(["git","-C",str(p),"rev-parse","HEAD"],text=True).strip()
assert rev(S)=="f6a78079a81a177a3edebc9980829cbf39bf6655"
assert rev(H)=="5e5df0f349441e6357f50327c939ef3e0650caf1"
pins={"system/core":rev(S),"libnativehelper":rev(H)}
(E/"source-lock-discovery.json").write_text(json.dumps(pins,indent=2))
CC=str(N/"aarch64-linux-android26-clang");CXX=CC+"++"
inc=[B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi",S/"include",S/"base/include",S/"libutils/include",S/"libcutils/include",S/"liblog/include",S/"libbacktrace/include",S/"libsystem/include",S/"libvndksupport/include",S/"debuggerd/include",H/"include",H/"include/nativehelper",H/"include_jni",H/"include_jni/jni",H/"platform_include",H]
flags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections","-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS","-ffile-prefix-map="+str(T)+"=/apkc/aosp","-Wno-error"]+["-I"+str(p) for p in inc]
# Opt-in verified CRT experimental root; default remains historical differential.
crt_enabled=os.environ.get("APKC_CRT")=="1"
crt_dir=pathlib.Path(os.environ["E"])/"crt-l64"
crt_begin=[crt_dir/"crtbegin_so.c.o",crt_dir/"crtbrand.S.o"] if crt_enabled else []
crt_end=[crt_dir/"crtend_so.S.o"] if crt_enabled else []
if crt_enabled:
    assert json.loads((crt_dir/"results.json").read_text())[-1]["status"]=="PASS"
    assert hashlib.sha256((F/"libc++.so").read_bytes()).hexdigest()==hashlib.sha256((crt_dir/"fixed-libc++.so").read_bytes()).hexdigest()
    assert all(p.is_file() for p in crt_begin+crt_end)
def run(cmd,log):
    p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def bp_literal(root,name,expected=None):
    s=(root/"Android.bp").read_text()
    m=re.search(r'\bname:\s*"'+re.escape(name)+r'"\s*,',s)
    if not m:raise ValueError("module not found "+name)
    block=s[m.end():].split("\n}",1)[0]
    if "generated_sources:" in block or "exclude_srcs:" in block:raise ValueError("unsupported selection "+name)
    match=re.search(r'\bsrcs:\s*\[(.*?)\]',block,re.S)
    if not match:raise ValueError("no literal sources "+name)
    names=re.findall(r'"([^"]+)"',match.group(1))
    if expected is not None and names!=expected:raise ValueError((name,names,expected))
    if not names or len(set(names))!=len(names) or any(not (root/n).is_file() for n in names):raise ValueError((name,names))
    return names
def mk_literal(root,name,expected):
    s=(root/"Android.mk").read_text()
    for block in s.split("include $(CLEAR_VARS)"):
        if re.search(r'LOCAL_MODULE\s*:?=\s*'+re.escape(name)+r'\s*$',block,re.M) and "include $(BUILD_SHARED_LIBRARY)" in block:
            m=re.search(r'LOCAL_SRC_FILES\s*:?=\s*([^\n]+)',block)
            if m and m.group(1).split()==expected and all((root/n).is_file() for n in expected):return expected
    raise ValueError("unsupported shared make module "+name)
def nativehelper_sources():
    names=bp_literal(H,"libnativehelper",["JNIHelp.cpp","JniConstants.cpp","toStringArray.cpp","JniInvocation.cpp"])
    bp=(H/"Android.bp").read_text()
    assert re.search(r'android:\s*\{\s*srcs:\s*\["AsynchronousCloseMonitor.cpp"\]',bp)
    assert (H/"AsynchronousCloseMonitor.cpp").is_file()
    return names+["AsynchronousCloseMonitor.cpp"]
# Historical sources and dependency selections from exact system/core build definitions.
core=["libc","libdl","libm"]
cxx=["libc++",*core]
specs=[
 ("libpackagelistparser",S/"libpackagelistparser",lambda:bp_literal(S/"libpackagelistparser","libpackagelistparser",["packagelistparser.c"]),cxx+["liblog"],["-I"+str(S/"libpackagelistparser/include")]),
 ("libprocessgroup",S/"libprocessgroup",lambda:mk_literal(S/"libprocessgroup","libprocessgroup",["processgroup.cpp"]),cxx+["libbase"],["-I"+str(S/"libprocessgroup/include")]),
 ("libappfuse",S/"libappfuse",lambda:bp_literal(S/"libappfuse","libappfuse",["FuseAppLoop.cc","FuseBuffer.cc","FuseBridgeLoop.cc","EpollController.cc"]),cxx+["libbase"],["-I"+str(S/"libappfuse/include")]),
 ("libusbhost",S/"libusbhost",lambda:mk_literal(S/"libusbhost","libusbhost",["usbhost.c"]),cxx+["libcutils","liblog"],["-DUSE_LIBLOG","-I"+str(S/"libusbhost/include")]),
 ("libdebuggerd_client",S/"debuggerd",lambda:bp_literal(S/"debuggerd","libdebuggerd_client",["client/debuggerd_client.cpp","util.cpp"]),cxx+["libbase","libcutils"],["-I"+str(S/"debuggerd"),"-I"+str(S/"debuggerd/include")]),
 ("libnativehelper",H,lambda:nativehelper_sources(),cxx+["liblog"],["-fvisibility=protected","-I"+str(H/"include"),"-I"+str(H/"include/nativehelper"),"-I"+str(H/"platform_include")]),
 ("libnativebridge",S/"libnativebridge",lambda:bp_literal(S/"libnativebridge","libnativebridge",["native_bridge.cc"]),cxx+["liblog"],["-fvisibility=protected","-I"+str(S/"libnativebridge/include")]),
 ("libnativeloader",S/"libnativeloader",lambda:bp_literal(S/"libnativeloader","libnativeloader",["native_loader.cpp"]),cxx+["libnativehelper","libnativebridge","liblog","libcutils","libbase"],["-fvisibility=hidden","-I"+str(S/"libnativeloader/include"),"-I"+str(S/"libnativebridge/include")]),
]
results=[]
for name,root,select,deps,extra in specs:
    d=E/name;d.mkdir(exist_ok=True); start=time.monotonic()
    r={"name":name,"compiled":0,"expected":None,"link":"SKIP","load":"SKIP","functional":"SKIP","source_commit":rev(root if name=="libnativehelper" else S)}
    try:
        srcs=select();r["expected"]=len(srcs);(d/"sources.json").write_text(json.dumps(srcs,indent=2))
        for f in ["Android.bp","Android.mk","NOTICE","LICENSE"]:
            if (root/f).is_file():shutil.copyfile(root/f,d/f)
        def one(item):
            i,src=item;out=d/(str(i)+".o");cpp=src.endswith((".cpp",".cc",".cxx"))
            opts=["-std=gnu++14","-nostdinc++","-fno-exceptions","-fno-rtti","-U__ANDROID_API__","-D__ANDROID_API__=10000"] if cpp else ["-std=gnu99"]
            cmd=[CXX if cpp else CC,* (["-I"+str(T/"libcxx/include")] if cpp else []),*flags,*opts,*extra,"-c",root/src,"-o",out]
            rc=run(cmd,d/(str(i)+".log"));return {"source":src,"status":rc,"object":str(out)}
        with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rr=list(pool.map(one,enumerate(srcs)))
        r["objects"]=rr;r["compiled"]=sum(x["status"]==0 for x in rr)
        if r["compiled"]==r["expected"]:
            out=d/(name+".so")
            r["link"]=run([CXX,"-shared","-nostdlib","-Wl,-soname,"+out.name+",--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0",*crt_begin,*[x["object"] for x in rr],"-Wl,--no-as-needed",*[F/(x+".so") for x in deps],"-Wl,-rpath-link,"+str(F),*crt_end,"-o",out],d/"link.log")
            if r["link"]==0:
                shutil.copyfile(out,F/out.name);shutil.copyfile(A/out.name,O/out.name)
                for p,label in [(out,"candidate"),(O/out.name,"original")]:
                    q=subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",str(p)],text=True);(d/(label+".elf.txt")).write_text(q)
                r["bytes"]=out.stat().st_size;r["sha256"]=hashlib.sha256(out.read_bytes()).hexdigest()
                needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',(d/"candidate.elf.txt").read_text())
                r["missing_dependencies"]=[n for n in needed if not (F/n).is_file()]
    except Exception as ex:r["error"]=repr(ex)
    r["seconds"]=time.monotonic()-start;results.append(r);(E/"results.json").write_text(json.dumps(results,indent=2));print(name,r["compiled"],r["expected"],r["link"],flush=True)
# Load a real DSO with RTLD_NOW and verify dlsym+dladdr for a public function,
# chosen from the intersection of SDK/candidate function exports. This is a load test only.
probe=E/"load.c";probe.write_text(r'''#define _GNU_SOURCE
#include <dlfcn.h>
#include <stdio.h>
#include <string.h>
int main(int argc,char **argv){
 if(argc!=5)return 1;
 void*h=dlopen(argv[1],RTLD_NOW|RTLD_LOCAL);if(!h){fprintf(stderr,"%s\n",dlerror());return 2;}
 void*f=dlsym(h,argv[2]);if(!f)return 3;
 Dl_info i;if(!dladdr(f,&i)||!i.dli_fname||!strstr(i.dli_fname,argv[3]))return 4;
 fprintf(stderr,"provider=%s\n",i.dli_fname);
 puts("RTLD_NOW and dlsym provider PASS");fflush(stdout);
 if(!strcmp(argv[4],"close")){int rc=dlclose(h);if(rc)return 5;puts("dlclose PASS");}
 else if(strcmp(argv[4],"retain"))return 6;
 return 0;
}''')
assert run([CC,probe,"-ldl","-o",E/"load"],E/"load.link.log")==0
def funcs(p):
    out=set()
    for line in p.read_text().splitlines():
        m=re.match(r'\s*\d+:\s+[0-9a-fA-F]+\s+\d+\s+FUNC\s+(GLOBAL|WEAK)\s+(DEFAULT|PROTECTED)\s+(\d+)\s+(\S+)',line)
        if m:out.add(m.group(4).split("@")[0])
    return out
for r in results:
    if r["link"]!=0:continue
    n=r["name"];d=E/n
    common=sorted(funcs(d/"candidate.elf.txt")&funcs(d/"original.elf.txt"))
    if not common:r["load"]="FAIL_NO_COMMON_EXPORT";continue
    preferred=[x for x in common if not x.startswith("_Z")]
    symbol=(preferred or common)[0];r["load_symbol"]=symbol
    for mode in ["retain","close"]:
        trial={}
        for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
            with (d/(label+"."+mode+".stdout")).open("w") as stdout,(d/(label+"."+mode+".stderr")).open("w") as stderr:
                trial[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(E/"load"),n+".so",symbol,str(lib),mode],stdout=stdout,stderr=stderr).returncode
        trace=(d/("candidate."+mode+".stderr")).read_text()
        output=(d/("candidate."+mode+".stdout")).read_text()
        same=(d/("original."+mode+".stdout")).read_bytes()==(d/("candidate."+mode+".stdout")).read_bytes()
        trial["provider_checked"]="provider="+str(F) in trace and str(O)+"/" not in trace
        trial["load_observed"]="RTLD_NOW and dlsym provider PASS" in output and trial["provider_checked"]
        trial["status"]="PASS" if trial["original"]==trial["candidate"]==0 and same and trial["provider_checked"] and not r["missing_dependencies"] else "FAIL"
        r[mode]=trial
    r["load"]=r["retain"]["status"];r["unload"]=r["close"]["status"]
    # No pass assigned to a crashing unload. Retained-handle and unload paths are independent.
    (E/"results.json").write_text(json.dumps(results,indent=2))
# Diagnostic only: compare the very same candidate libraries with the SDK linker.
# This isolated hybrid root is never published or counted as source-only evidence.
HR=T/"hybrid-linker-root"; HF=HR/"system/lib64"; HB=HR/"system/bin"
HF.mkdir(parents=True,exist_ok=True);HB.mkdir(parents=True,exist_ok=True)
for p in F.glob("*.so"):shutil.copyfile(p,HF/p.name)
shutil.copyfile(T/"root/system/bin/linker64",HB/"linker64")
(HB/"linker64").chmod(0o755)
for r in results:
    if r["link"]!=0 or not r.get("load_symbol"):continue
    n=r["name"];d=E/n
    with (d/"hybrid.close.stdout").open("w") as stdout,(d/"hybrid.close.stderr").open("w") as stderr:
        h=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(HR),"-E","LD_LIBRARY_PATH="+str(HF),str(E/"load"),n+".so",r["load_symbol"],str(HF),"close"],stdout=stdout,stderr=stderr).returncode
    trace=(d/"hybrid.close.stderr").read_text()
    r["hybrid_diagnostic"]={"exit":h,"candidate_provider":("provider="+str(HF) in trace),"sdk_library_fallback":str(O)+"/" in trace}
    (E/"results.json").write_text(json.dumps(results,indent=2))
# Independent reproduction on one newly loaded DSO; preserve a bounded trace tail for PC attribution.
d=E/"libpackagelistparser"
if (d/"libpackagelistparser.so").is_file():
    log=T/"dlclose-qemu.trace"
    with (E/"dlclose.trace.stdout").open("w") as stdout,(E/"dlclose.trace.stderr").open("w") as stderr:
        rc=subprocess.run(["timeout","10","qemu-aarch64","-d","in_asm,cpu","-D",str(log),"-L",str(T/"free-root"),"-E","LD_LIBRARY_PATH="+str(F),str(E/"load"),"libpackagelistparser.so","packagelist_free",str(F),"close"],stdout=stdout,stderr=stderr).returncode
    (E/"dlclose.trace.status").write_text(str(rc)+"\n")
    if log.is_file():
        with log.open("rb") as f:
            f.seek(max(0,log.stat().st_size-300000));(E/"dlclose.trace.tail").write_bytes(f.read())
        log.unlink()
if any(r["link"]!=0 or r["load"]!="PASS" or r.get("unload")!="PASS" for r in results):raise SystemExit(1)

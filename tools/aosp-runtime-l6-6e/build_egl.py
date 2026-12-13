#!/usr/bin/env python3
"""Build pinned native graphics support modules; no simulated allocator or window server."""
import os,pathlib,subprocess,json,re,hashlib,shlex,time,concurrent.futures,shutil
T=pathlib.Path(os.environ["T"]); E=pathlib.Path(os.environ["E"])/"egl-native"; E.mkdir(exist_ok=True)
B=pathlib.Path(os.environ["B"]); N=pathlib.Path(os.environ["N"]); S=T/"system-core"; H=T/"libhidl"; I=T/"hardware-interfaces"; V=T/"frameworks-native"; G=pathlib.Path(os.environ["HIDL_GENERATED"])
F=T/"free-root/system/lib64";O=T/"root/system/lib64";A=T/"api26/extracted/lib64";C=pathlib.Path(os.environ["E"])/"crt-l64"
for p,sha in [(V,"7d951867416234a6f3228eb9d888009184b1d0b7"),(I,"92fc53371e9160bcc09eb1af4fe71c4309f5ed91"),(S,"f6a78079a81a177a3edebc9980829cbf39bf6655")]:
    assert subprocess.check_output(["git","-C",str(p),"rev-parse","HEAD"],text=True).strip()==sha
assert json.loads((C/"results.json").read_text())[-1]["status"]=="PASS"
begin=[C/"crtbegin_so.c.o",C/"crtbrand.S.o"];end=[C/"crtend_so.S.o"]
CC=str(N/"aarch64-linux-android26-clang");CXX=CC+"++"
builtins=pathlib.Path(subprocess.check_output([CC,"-print-libgcc-file-name"],text=True).strip());assert builtins.is_file()
inc=[G,V/"include",V/"libs/nativewindow/include",V/"libs/arect/include",V/"libs/math/include",V/"libs/ui/include",S/"libgrallocusage/include",I/"configstore/utils/include",H/"base/include",H/"transport/include",T/"libhwbinder/include",T/"libhardware/include",S/"libnativebridge/include",S/"libnativeloader/include",T/"frameworks-native/libs/binder/include",H/"transport/token/1.0/utils/include",H/"libhidlmemory/include",T/"libnativehelper/include",T/"libnativehelper/include_jni",S/"libsync/include",S/"base/include",S/"libutils/include",S/"libcutils/include",S/"liblog/include",S/"include",S/"libsystem/include",S/"libbacktrace/include",B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi"]
flags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections","-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS","-DLIBHIDL_TARGET_DEBUGGABLE","-ffile-prefix-map="+str(T)+"=/apkc/aosp","-ffile-prefix-map="+str(G)+"=/apkc/generated","-Wno-error","-nostdinc++","-fno-rtti","-fno-exceptions","-U__ANDROID_API__","-D__ANDROID_API__=10000","-I"+str(T/"libcxx/include"),"-include","atomic","-include","memory"]+["-I"+str(p) for p in inc]
def run(cmd,log):
    p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def select(root,name,kind):
    s=(root/"Android.bp").read_text()
    m=re.search(r'\b'+kind+r'\s*\{\s*name:\s*"'+re.escape(name)+r'"\s*,',s)
    assert m,(root,name,kind)
    block=s[m.end():].split("\n}",1)[0]
    def field(key):
        match=re.search(r'\b'+key+r':\s*\[(.*?)\]',block,re.S)
        return re.findall(r'"([^"]+)"',match.group(1)) if match else []
    files=field("srcs");assert len(files)==len(set(files))
    assert all((root/x).is_file() for x in files)
    return [root/x for x in files],field("shared_libs"),field("static_libs")
P=V/"opengl/libs"
# L6.9x: API26 SDK emulation drivers live in /vendor, not /system.
# Preserve the pinned Oreo implementation and the legacy search as fallback.
# This only changes real driver discovery, not exported ABI or EGL operations.
loader=P/"EGL/Loader.cpp"
original=loader.read_text()
modified=original
for arch in ("lib64","lib"):
    old='result = std::string("/system/'+arch+'/egl/lib") + kind + "_emulation.so";'
    assert modified.count(old)==1, (arch,"unexpected upstream Loader.cpp")
    new=('result = std::string("/vendor/'+arch+'/egl/lib") + kind + "_emulation.so";\n'
         '        if (access(result.c_str(), R_OK) != 0) {\n'
         '            '+old+'\n'
         '        }')
    modified=modified.replace(old,new)
loader.write_text(modified)
(E/"loader-vendor-search.patch").write_text(subprocess.check_output(
    ["git","-C",str(V),"diff","--","opengl/libs/EGL/Loader.cpp"],text=True))
assert modified!=original
(E/"loader-source.sha256").write_text(
    hashlib.sha256(original.encode()).hexdigest()+"  original Loader.cpp\n"+
    hashlib.sha256(modified.encode()).hexdigest()+"  patched Loader.cpp\n")
specs=[("libhidlmemory",H/"libhidlmemory","cc_library_shared",1,"gnu++14"),("libETC1",P,"cc_library",1,"gnu++14"),("libEGL",P,"cc_library_shared",8,"gnu++14"),("libGLESv1_CM",P,"cc_library_shared",1,"gnu++14"),("libGLESv2",P,"cc_library_shared",1,"gnu++14"),("libGLESv3",P,"cc_library_shared",1,"gnu++14")]
# These defaults are literal in the original pinned Android.bp. No added driver implementation.
bp=(P/"Android.bp").read_text()
for token in ['name: "gl_libs_defaults"','name: "egl_libs_defaults"','name: "gles_libs_defaults"','name: "libEGL_getProcAddress"','"-DGL_GLEXT_PROTOTYPES"','"-DEGL_EGLEXT_PROTOTYPES"','"-fvisibility=hidden"']:
    assert token in bp,token
getproc,_,_=select(P,"libEGL_getProcAddress","cc_library_static");assert [p.name for p in getproc]==["getProcAddress.cpp"]
glflags=["-DGL_GLEXT_PROTOTYPES","-DEGL_EGLEXT_PROTOTYPES","-fvisibility=hidden"]+["-I"+str(p) for p in [V/"opengl/include",P,P/"EGL/include",V/"vulkan/include",B/"libc/private",S/"libvndksupport/include"]]
# Capture the pinned declaration/definition evidence before applying the build-flag
# compatibility override. No function bodies or generated exports are fabricated.
vis=E/"visibility-source.txt"
with vis.open("w") as f:
    for base in [P/"EGL",V/"opengl/include"]:
        for p in sorted(base.rglob("*")):
            if p.suffix not in (".h",".cpp"):continue
            for i,line in enumerate(p.read_text(errors="replace").splitlines(),1):
                if any(x in line for x in ("egl_get_string_for_current_context","egl_get_num_extensions_for_current_context","eglGetCurrentContext","KHRONOS_APICALL","EGLAPI","visibility")):
                    f.write(f"{p.relative_to(V)}:{i}:{line}\n")
def dyn_exports(path):
    out=subprocess.check_output(["readelf","--dyn-syms","--wide",str(path)],text=True)
    names=set()
    for line in out.splitlines():
        m=re.match(r'\s*\d+:\s+[0-9a-fA-F]+\s+\d+\s+\S+\s+(GLOBAL|WEAK)\s+(DEFAULT|PROTECTED)\s+(\S+)\s+(\S+)',line)
        if m and m.group(3)!="UND":
            name=m.group(4).split("@",1)[0]
            if name:names.add(name)
    return names
def export_allowlist(name):
    sdk=A/(name+".so")
    all_names=dyn_exports(sdk);metadata={"__bss_start","_edata","_end"};names=all_names-metadata
    assert names,(name,"SDK dynamic export table empty")
    p=E/"exports"/(name+".map");p.parent.mkdir(parents=True,exist_ok=True)
    p.write_text("{\n  global:\n"+"".join("    "+x+";\n" for x in sorted(names))+"  local: *;\n};\n")
    return p,names,sorted(all_names&metadata)
results=[]
for name,root,kind,count,std in specs:
    d=E/name;d.mkdir(exist_ok=True);start=time.monotonic()
    sources,deps,static=select(root,name,kind);assert len(sources)==count
    extra=[]
    if name=="libEGL":
        assert static==["libEGL_getProcAddress"];sources+=getproc;deps+=["libcutils","liblog","libdl","libui","libnativewindow","libbacktrace"];extra=glflags+["-fvisibility=default",'-DLOG_TAG="libEGL"']
    elif name.startswith("libGLES"):
        assert not static;deps+=["libcutils","liblog","libdl","libEGL"];extra=glflags+["-fvisibility=default",'-DLOG_TAG="'+("libGLESv1" if name=="libGLESv1_CM" else name)+'"']
    elif name=="libETC1":extra=["-I"+str(V/"opengl/include")]
    else:assert not static
    deps=list(dict.fromkeys(deps+["libc++","libc","libm","libdl"]))
    def one(item):
        i,p=item;out=d/(str(i)+".o");rc=run([CXX,*flags,*extra,"-std="+std,"-c",p,"-o",out],d/(str(i)+".log"));return {"source":str(p),"object":str(out),"status":rc}
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rr=list(pool.map(one,enumerate(sources)))
    r={"name":name,"compiled":sum(x["status"]==0 for x in rr),"expected":len(sources),"objects":rr,"link":"SKIP","functional":"SKIP","missing_dependencies":[n for n in deps if not (F/(n+".so")).is_file()]}
    if r["compiled"]==len(sources) and not r["missing_dependencies"]:
        out=d/(name+".so")
        version_args=[];sdk_exports=None
        if name in ("libEGL","libGLESv1_CM","libGLESv2","libGLESv3"):
            export_map,sdk_exports,metadata_symbols=export_allowlist(name)
            version_args=["-Wl,--version-script="+str(export_map)]
        r["link"]=run([CXX,"-shared","-nostdlib","-Wl,-soname,"+out.name+",--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0",*version_args,*begin,*[x["object"] for x in rr],builtins,"-Wl,--exclude-libs,"+builtins.name,"-Wl,--no-as-needed",*[F/(x+".so") for x in deps],"-Wl,-rpath-link,"+str(F),*end,"-o",out],d/"link.log")
        if r["link"]==0:
            shutil.copyfile(out,F/out.name);shutil.copyfile(A/out.name,O/out.name)
            for p,label in [(out,"candidate"),(O/out.name,"original")]:
                (d/(label+".elf.txt")).write_text(subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",p],text=True))
            r["bytes"]=out.stat().st_size;r["sha256"]=hashlib.sha256(out.read_bytes()).hexdigest()
            if sdk_exports is not None:
                candidate_exports=dyn_exports(out)
                missing=sorted(sdk_exports-candidate_exports);extra=sorted(candidate_exports-sdk_exports)
                r["abi"]={"sdk_exports":len(sdk_exports),"candidate_exports":len(candidate_exports),"missing_functional":missing,"extra_functional":extra,"metadata_excluded_from_map":metadata_symbols}
                r["abi_pass"]=not missing and not extra
                assert r["abi_pass"],(name,r["abi"])
    r["seconds"]=time.monotonic()-start;results.append(r);(E/"results.json").write_text(json.dumps(results,indent=2))
# Use SDK-exported symbols also present in the candidate to test strict dynamic loading,
# not allocation, HAL lookup or hardware services. For libui separately test real geometry.
p=E/"load.c";p.write_text(r'''#define _GNU_SOURCE
#include <dlfcn.h>
#include <stdio.h>
#include <string.h>
int main(int argc,char**argv){if(argc!=4)return 1;void*h=dlopen(argv[1],RTLD_NOW|RTLD_LOCAL);
if(!h){fprintf(stderr,"%s\n",dlerror());return 2;}void*f=dlsym(h,argv[2]);Dl_info i;
if(!f||!dladdr(f,&i)||!i.dli_fname||!strstr(i.dli_fname,argv[3]))return 3;
fprintf(stderr,"provider=%s\n",i.dli_fname);puts("load PASS");fflush(stdout);
if(dlclose(h))return 4;puts("unload PASS");return 0;}''')
assert run([CC,p,"-ldl","-o",E/"load"],E/"load.link.log")==0
def symbols(p):
    out=set()
    for line in p.read_text().splitlines():
        m=re.match(r'\s*\d+:\s+[0-9a-fA-F]+\s+\d+\s+FUNC\s+(GLOBAL|WEAK)\s+(DEFAULT|PROTECTED)\s+(\d+)\s+(\S+)',line)
        if m:out.add(m.group(4).split("@")[0])
    return out
for r in results:
    if r["link"]!=0:continue
    n=r["name"];d=E/n;common=sorted(symbols(d/"candidate.elf.txt")&symbols(d/"original.elf.txt"))
    if not common:r["functional"]="FAIL_NO_COMMON_EXPORT";continue
    preferred={"libEGL":"eglGetCurrentContext","libGLESv1_CM":"glGetError","libGLESv2":"glGetError","libGLESv3":"glGetError","libETC1":"etc1_get_encoded_data_size"}
    r["symbol"]=preferred.get(n,common[0])
    if r["symbol"] not in common:
        r["functional"]="FAIL_MISSING_REQUIRED_EXPORT";(E/"results.json").write_text(json.dumps(results,indent=2));continue
    for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
        with (d/(label+".stdout")).open("w") as stdout,(d/(label+".stderr")).open("w") as stderr:
            r[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(E/"load"),n+".so",r["symbol"],str(lib)],stdout=stdout,stderr=stderr).returncode
    trace=(d/"candidate.stderr").read_text()
    r["functional"]="PASS" if r["original"]==r["candidate"]==0 and (d/"original.stdout").read_bytes()==(d/"candidate.stdout").read_bytes() and "provider="+str(F)+"/"+n+".so" in trace and str(O)+"/" not in trace else "FAIL"
    (E/"results.json").write_text(json.dumps(results,indent=2))
(E/"abi-summary.json").write_text(json.dumps({r["name"]:r.get("abi") for r in results if "abi" in r},indent=2))
if any(r["link"]!=0 or r["functional"]!="PASS" or (r["name"] in ("libEGL","libGLESv1_CM","libGLESv2","libGLESv3") and not r.get("abi_pass")) for r in results):raise SystemExit(1)

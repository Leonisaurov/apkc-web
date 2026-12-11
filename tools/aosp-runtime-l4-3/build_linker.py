#!/usr/bin/env python3
"""Compile real Oreo linker dependencies, archive successful subsets, strict link only on full selection."""
import pathlib,os,subprocess,json,sys,hashlib,re,shlex,time,concurrent.futures
T=pathlib.Path(os.environ["T"]); E=pathlib.Path(os.environ["E"]); B=pathlib.Path(os.environ["B"]); N=pathlib.Path(os.environ["N"]); S=T/"system-core"; O=T/"out"; O.mkdir(exist_ok=True)
D=E/"linker-modules"; D.mkdir(exist_ok=True); CXX=str(N/"aarch64-linux-android26-clang++"); CC=str(N/"aarch64-linux-android26-clang"); AR=str(N/"llvm-ar")
# Reuse restricted Blueprint parser from L4.2; it does not execute its build.
src=pathlib.Path("tools/aosp-runtime-l4-2/build_libc.py").read_text()
scope={"re":re,"json":json}
parser_src=src[src.index("def parse("):src.index("def flags_for(")].replace('assert get()==":";','assert get() in (":","=");')
exec(parser_src,scope)
parse=scope["parse"]; select=scope["select"]; expand=scope["expand"]
def run(cmd,log):
    p=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(map(str,cmd))+"\n"+p.stdout);return p.returncode
def bp(root,name,add=()):
    env,mods=parse(root/"Android.bp"); m=mods[name]; cfg=[]
    for default in m.get("defaults",[]):
        if default in mods:cfg.append(select(mods[default]))
    cfg.append(select(m))
    files=[];ex=[];flags=[]
    for c in cfg:
        files+=c.get("srcs",[]);ex+=c.get("exclude_srcs",[])
        flags+=c.get("cflags",[])+c.get("cppflags",[])
        for p in c.get("local_include_dirs",[]):flags+=["-I"+str(root/p)]
    flags=[f for f in flags if not f.startswith(("-W","-std=")) and f not in ("-nostdinc++","-fexceptions","-fno-exceptions")]
    fs=expand(root,list(dict.fromkeys(files+list(add))));excluded=set(expand(root,ex))
    return [f for f in fs if f not in excluded],flags
INCS=[B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi",S/"include",S/"base/include",S/"libutils/include",S/"libcutils/include",S/"liblog/include",S/"libbacktrace/include",S/"libziparchive/include",S/"debuggerd/include",S/"debuggerd/libdebuggerd/include",S/"libsystem/include",S/"libnativebridge/include",S/"libvndksupport/include",T/"zlib/src",T/"lzma/C",T/"safe-iop/include",T/"libunwind/include",T/"libunwind/include/tdep",T/"libcxxabi/include"]
BASE=["-ffile-prefix-map="+str(T)+"=/apkc/aosp","-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections","-Wno-error","-D__ANDROID_API__=26","-DPLATFORM_SDK_VERSION=26","-D_GNU_SOURCE","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS"]+["-I"+str(p) for p in INCS]
results=[]
def build(name,root,files,flags=(),exception=False,oldcpp=True):
    d=D/name;d.mkdir(exist_ok=True);o=T/"linker-obj"/name;o.mkdir(parents=True,exist_ok=True)
    assert files and len(files)==len(set(files)),name
    def one(t):
        i,f=t;p=root/f;out=o/(str(i)+".o")
        cpp=p.suffix in (".cpp",".cc",".cxx")
        ff=[*BASE,*flags]
        if cpp:
            ff+=["-std=gnu++14","-fexceptions" if exception else "-fno-exceptions","-frtti" if exception else "-fno-rtti"]
            if oldcpp:ff+=["-nostdinc++"]
            # Oreo libcxx wraps the C headers; put those wrappers ahead of Bionic public headers.
            if oldcpp:ff+=["-U__ANDROID_API__","-D__ANDROID_API__=10000"]
        elif p.suffix==".S":ff+=["-D__ASSEMBLY__"]
        else:ff+=["-std=gnu99","-Wno-implicit-function-declaration","-Wno-incompatible-pointer-types"]
        rc=run([CXX if cpp else CC,*(["-I"+str(T/"libcxx/include")] if cpp and oldcpp else []),*ff,"-c",str(p),"-o",str(out)],d/(str(i)+".log"))
        return {"source":f,"object":str(out),"status":rc}
    start=time.monotonic()
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:r=list(pool.map(one,enumerate(files)))
    good=[x["object"] for x in r if x["status"]==0]; a=O/(name+("-partial" if len(good)!=len(r) else "")+".a")
    if good:
        assert run([AR,"rcD",str(a),*good],d/"archive.log")==0
        import shutil
        shutil.copyfile(a,d/a.name)
        (d/"sha256.txt").write_text(hashlib.sha256(a.read_bytes()).hexdigest()+"  "+a.name+"\n")
    result={"name":name,"total":len(r),"compiled":len(good),"seconds":time.monotonic()-start,"archive":str(a) if good else None,"objects":r}
    (d/"objects.json").write_text(json.dumps(result,indent=2)); results.append(result);save()
    print(name,len(good),len(r),flush=True)
    return result
def save():(E/"linker-module-results.json").write_text(json.dumps(results,indent=2))
def attempt(name,root,selector,exception=False,oldcpp=True,extra=()):
    try:
        files,flags=selector();return build(name,root,files,[*flags,*extra],exception,oldcpp)
    except Exception as ex:
        r={"name":name,"error":repr(ex),"compiled":0,"total":None};results.append(r);save();print(name,repr(ex),flush=True)
def direct(root,name,add=()):return lambda:bp(root,name,add)
# Modules declared by linker/Android.bp, not generic replacements.
for name,sub in [("libbase","base"),("libutils","libutils"),("libziparchive","libziparchive"),("liblog","liblog"),("libcutils","libcutils"),("libbacktrace","libbacktrace"),("libvndksupport","libvndksupport")]:
    root=S/sub
    extra=[]
    if name=="libcutils":extra=["arch-arm64/android_memset.S"]
    attempt(name,root,direct(root,name,extra))
root=S/"debuggerd"
for name,extra in [("libdebuggerd_handler_core",[]),("libdebuggerd_handler_fallback",[]),("libdebuggerd",["libdebuggerd/arm64/machine.cpp"]),("libdebuggerd_client",[]),("libtombstoned_client",[])]:
    attempt(name,root,direct(root,name,extra))
root=T/"zlib/src"
attempt("libz",root,lambda:([x+".c" for x in "adler32 compress crc32 deflate gzclose gzlib gzread gzwrite infback inffast inflate inftrees trees uncompr zutil".split()],["-DUSE_MMAP","-DZLIB_CONST","-D_LARGEFILE64_SOURCE","-DHAVE_UNISTD_H"]))
root=T/"lzma/C"
def lzma():
    p=root/"Android.bp"
    if p.exists():
        _,mods=parse(p);n=next(n for n in mods if n=="liblzma");return bp(root,n)
    s=(root/"Android.mk").read_text();return list(dict.fromkeys(n for n in re.findall(r'\b([A-Za-z0-9_]+\.c)\b',s) if (root/n).is_file())),["-D_7ZIP_ST"]
attempt("liblzma",root,lzma,extra=["-D_7ZIP_ST"])
root=T/"libcxx"
attempt("libcxx",root,direct(root,"libc++_static"),True,extra=["-DLIBCXX_BUILDING_LIBCXXABI","-D_LIBCPP_BUILDING_LIBRARY"])
root=T/"libcxxabi"
def abi():
    if (root/"Android.bp").exists():
        _,m=parse(root/"Android.bp");return bp(root,next(n for n in m if n in ("libc++abi","libc++abi_static")))
    # Archive candidates from the actual source directory; if no declared manifest, mark as diagnostic only.
    raise ValueError("libcxxabi Android.bp absent; review Android.mk from source evidence")
attempt("libcxxabi",root,abi,True,extra=["-DLIBCXXABI_BUILDING_LIBRARY","-D_LIBCXXABI_BUILDING_LIBRARY"])
root=T/"libunwind"
def unwind():
    if (root/"Android.bp").exists():return bp(root,"libunwind")
    raise ValueError("libunwind Android.bp absent; architecture-specific Android.mk needs review")
attempt("libunwind",root,unwind)
attempt("libunwindbacktrace",root,direct(root,"libunwindbacktrace"))
root=B/"linker"
attempt("liblinker_malloc",root,direct(root,"liblinker_malloc"),extra=["-fno-stack-protector","-fvisibility=hidden","-DTARGET_IS_64_BIT"])
attempt("linker",root,direct(root,"linker"),extra=["-fno-stack-protector","-fvisibility=hidden","-DTARGET_IS_64_BIT"])
# Diagnostic linker: exact static modules plus source-built GCC-compatible unwind wrappers
# (the historical platform uses libgcc's unwinder on arm64).
# Avoid embedding any SDK or NDK libc, libc++ or ld-android placeholder.
names={r["name"]:r for r in results}
required=["libbase","libutils","libziparchive","liblog","libcutils","libbacktrace","libvndksupport","libdebuggerd_handler_core","libdebuggerd_handler_fallback","libdebuggerd","libdebuggerd_client","libtombstoned_client","libz","liblzma","libcxx","libcxxabi","libunwind","libunwindbacktrace","liblinker_malloc","linker"]
missing=[n for n in required if n not in names or names[n]["compiled"]!=names[n]["total"] or not names[n].get("archive")]
status={"link":"not-run","missing_modules":missing}
if not missing:
    cr=json.loads((E/"module-results.json").read_text())
    # libc_nomalloc = libc_common (whole module graph) + libc_init_static, no shared libc/allocator.
    core=[r["archive"] for r in cr if r["name"] not in ("libc","libjemalloc","libstdc++")]
    stdcpp=next(r["archive"] for r in cr if r["name"]=="libstdc++")
    assert all(pathlib.Path(a).is_file() for a in core)
    libs=[str(O/"libm.a")]+[names[n]["archive"] for n in required if n!="linker"]
    builtins=subprocess.check_output([CC,"-print-libgcc-file-name"],text=True).strip()
    dest=O/"linker64-unprefixed"
    args=[CXX,"-nostdlib","-shared","-Wl,-Bsymbolic,--exclude-libs,ALL,--no-undefined,--error-limit=0,--gc-sections,-e,_start,-z,relro,-z,now,-z,noexecstack","-Wl,--hash-style=gnu,--apply-dynamic-relocs",*[x["object"] for x in names["linker"]["objects"]],"-Wl,--start-group",*libs,*core,stdcpp,builtins,"-Wl,--end-group","-o",str(dest)]
    rc=run(args,E/"linker-link.log");status["link"]=rc
    if rc==0:
        candidate=O/"linker64"
        rc=run([str(N/"llvm-objcopy"),"--prefix-symbols=__dl_",str(dest),str(candidate)],E/"linker-objcopy.log");status["objcopy"]=rc
        if rc==0:
            import shutil
            shutil.copyfile(candidate,E/"linker64")
            elf=subprocess.check_output(["readelf","-h","-lW","-dW","-rW","--dyn-syms","--version-info",candidate],text=True)
            (E/"linker-candidate.elf.txt").write_text(elf)
            assert "(NEEDED)" not in elf and "AArch64" in elf
            (E/"linker.sha256").write_text(hashlib.sha256(candidate.read_bytes()).hexdigest()+"  linker64\n")
(E/"linker-link-status.json").write_text(json.dumps(status,indent=2))

# Shared source-built platform libc++: independently tested from the same complete static modules.
# Use Oreo source GCC-compatible unwinder wrappers rather than an opaque runtime library.
cpprequired=["libcxx","libcxxabi","libunwindbacktrace","libunwind","liblzma"]
cppstatus={"link":"not-run"}
if all(n in names and names[n]["compiled"]==names[n]["total"] and names[n].get("archive") for n in cpprequired):
    builtins=subprocess.check_output([CC,"-print-libgcc-file-name"],text=True).strip()
    dest=O/"libc++.so"
    args=[CXX,"-shared","-nostdlib","-Wl,-soname,libc++.so,--no-undefined,--error-limit=0,-z,relro,-z,now,-z,noexecstack","-Wl,--whole-archive",names["libcxx"]["archive"],names["libcxxabi"]["archive"],"-Wl,--no-whole-archive","-Wl,--start-group",*[names[n]["archive"] for n in cpprequired[2:]],builtins,"-Wl,--end-group","-Wl,--exclude-libs,libunwindbacktrace.a:libunwind.a:liblzma.a:libclang_rt.builtins-aarch64-android.a","-L"+str(O),"-Wl,--no-as-needed","-l:libc.so","-l:libm.so","-l:libdl.so","-Wl,-rpath-link,"+str(O),"-o",str(dest)]
    rc=run(args,E/"libcxx-link.log");cppstatus["link"]=rc
    if rc==0:
        import shutil
        shutil.copyfile(dest,E/"libc++.so")
        (E/"libcxx-candidate.elf.txt").write_text(subprocess.check_output(["readelf","-h","-lW","-dW","-rW","--dyn-syms","--version-info",dest],text=True))
        (E/"libcxx.sha256").write_text(hashlib.sha256(dest.read_bytes()).hexdigest()+"  libc++.so\n")
(E/"libcxx-link-status.json").write_text(json.dumps(cppstatus,indent=2))

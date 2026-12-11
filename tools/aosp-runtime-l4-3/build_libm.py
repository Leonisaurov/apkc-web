import os,pathlib,re,subprocess,concurrent.futures,json,shlex,hashlib,time
B=pathlib.Path(os.environ["B"]);T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"]);N=pathlib.Path(os.environ["N"])
cc=str(N/"aarch64-linux-android26-clang"); cxx=cc+"++"; ar=str(N/"llvm-ar")
common=["-ffile-prefix-map="+str(T)+"=/apkc/aosp","-march=armv8-a","-mno-outline-atomics","-O2","-fPIC","-fno-vectorize","-fno-slp-vectorize","-fstack-protector-strong","-D_FORTIFY_SOURCE=2","-Wno-error","-I"+str(B/"libc")]
# Old AOSP headers are used for private definitions; the NDK supplies API26 public sysroot/link ABI.
def run(args,log):
    p=subprocess.run(args,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(args)+"\n"+p.stdout);return p.returncode
def compile_set(label,root,files,flags):
    d=E/label;d.mkdir(exist_ok=True);o=T/label;o.mkdir(exist_ok=True)
    def one(item):
        i,f=item;out=o/(str(i)+".o");src=root/f
        localflags=list(flags)
        if f.endswith(".S") and "-include" in localflags:
            idx=localflags.index("-include");del localflags[idx:idx+2]
        cmd=[cxx if f.endswith(".cpp") else cc,*common,*localflags]
        if f.endswith(".cpp"):cmd+=["-std=gnu++14","-fno-exceptions","-fno-rtti"]
        elif f.endswith(".c"):cmd+=["-std=gnu99","-Wno-implicit-function-declaration","-Wno-incompatible-pointer-types"]
        cmd+=["-c",str(src),"-o",str(out)]
        rc=run(cmd,d/(str(i)+".log"));return {"source":f,"object":str(out),"status":rc}
    start=time.monotonic()
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool: results=list(pool.map(one,enumerate(files)))
    (d/"objects.json").write_text(json.dumps(results,indent=2));(d/"compile-seconds.txt").write_text(str(time.monotonic()-start))
    print(label,len(results),sum(x["status"]==0 for x in results),flush=True)
    return d,results
def describe(d,f):
    (d/"candidate.sha256").write_text(hashlib.sha256(f.read_bytes()).hexdigest()+"  "+f.name+"\n")
    (d/"candidate.elf.txt").write_text(subprocess.check_output(["readelf","-h","-lW","-dW","-rW","--dyn-syms","--version-info",f],text=True))
bp=(B/"libm/Android.bp").read_text()
def sources(t,key="srcs"):return re.findall(r'"([^"]+\.(?:c|cpp|S))"',re.search(r'\b'+key+r'\s*:\s*\[(.*?)\]',t,re.S).group(1))
base=sources(bp);lp64=sources(bp.split("lib64: {",1)[1]);arm64=bp.split("arm64: {",1)[1].split("mips: {",1)[0]
files=[x for x in base+lp64+sources(arm64) if x not in sources(arm64,"exclude_srcs")]
assert len(files)>180 and len(files)==len(set(files))
inc=["-I"+str(B/p) for p in ["libm","libc/upstream-freebsd/android/include","libm/upstream-freebsd/android/include","libm/upstream-freebsd/lib/msun/src","libm/upstream-freebsd/lib/msun/ld128","libc/arch-arm64/include","libc/include","libc/kernel/uapi","libc/kernel/uapi/asm-arm64"]]
d,objs=compile_set("libm-build",B/"libm",files,inc+["-D__BIONIC_NO_MATH_INLINES","-D_BSD_SOURCE","-DFLT_EVAL_METHOD=0","-include","freebsd-compat.h","-fno-builtin"])
if all(x["status"]==0 for x in objs):
    run([ar,"rcD",str(T/"out/libm.a"),*[x["object"] for x in objs]],d/"archive.log")
    f=T/"out/libm.so"
    # Compiler runtime comes from pinned NDK; no SDK implementation linked into output.
    args=[cc,"-shared","-Wl,--no-undefined,-soname,libm.so,-z,relro,-z,now,-z,noexecstack","-Wl,--version-script="+str(B/"libm/libm.arm64.map"),"-nodefaultlibs",*[x["object"] for x in objs],"-lc",str(N.parent/"lib/clang/18/lib/linux/libclang_rt.builtins-aarch64-android.a"),"-o",str(f)]
    builtins=subprocess.check_output([cc,"-print-libgcc-file-name"],text=True).strip();args[-3]=builtins
    rc=run(args,d/"link.log");(d/"link.status").write_text(str(rc))
    if rc==0:describe(d,f)
else:(d/"link.status").write_text("not-run")

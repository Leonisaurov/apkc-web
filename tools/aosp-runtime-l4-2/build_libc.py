#!/usr/bin/env python3
"""Selective Oreo libc module experiment. Never emit libc.so if objects or link fail."""
import os,pathlib,re,json,subprocess,shlex,concurrent.futures,time,hashlib,collections,shutil
B=pathlib.Path(os.environ["B"]); T=pathlib.Path(os.environ["T"]); E=pathlib.Path(os.environ["E"]); N=pathlib.Path(os.environ["N"]); J=T/"jemalloc"; S=T/"system-core"
L=B/"libc"; OUT=T/"out"; OUT.mkdir(exist_ok=True)
CC=str(N/"aarch64-linux-android26-clang"); CXX=CC+"++"; AR=str(N/"llvm-ar"); NM=str(N/"llvm-nm")
def run(cmd,log,cwd=None):
    p=subprocess.run(cmd,cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(map(str,cmd))+"\n"+p.stdout);return p.returncode
# Restricted Blueprint evaluator: strings, booleans, lists, dictionaries and list concatenation.
# Unknown identifiers are errors; selection explicitly targets generic arm64, LP64 and android.
def parse(path):
    tokens=re.findall(r'"(?:\\.|[^"\\])*"|//[^\n]*|/\*[\s\S]*?\*/|[A-Za-z_][A-Za-z_0-9]*|[0-9]+|[{}\[\]:,+=]',path.read_text())
    tokens=[t for t in tokens if not t.startswith(("//","/*"))];i=0;env={};mods={}
    def get():
        nonlocal i
        t=tokens[i];i+=1;return t
    def val():
        t=get()
        if t=="[":
            v=[]
            while tokens[i]!="]":
                v.append(expr())
                if tokens[i]==",":get()
            get();return v
        if t=="{":
            v={}
            while tokens[i]!="}":
                k=get();assert get()==":";v[k]=expr()
                if tokens[i]==",":get()
            get();return v
        if t.startswith('"'):return json.loads(t)
        if t in ("true","false"):return t=="true"
        if t.isdigit():return int(t)
        return env.get(t,{"unknown":t})
    def expr():
        v=val()
        while i<len(tokens) and tokens[i]=="+" and i+1<len(tokens) and tokens[i+1]!="=":
            get();v=v+val()
        return v
    while i<len(tokens):
        k=get();op=tokens[i]
        if op=="{":
            v=val()
            if "name" in v and (k.startswith("cc_") or k=="genrule"):
                assert v["name"] not in mods,(k,v["name"])
                mods[v["name"]]=v
        elif op=="=":get();env[k]=expr()
        elif op=="+":get();assert get()=="=";env[k]+=expr()
        else:raise ValueError((k,op))
    return env,mods
def select(m,shared=False):
    blocks=[m,m.get("multilib",{}).get("lib64",{}),m.get("arch",{}).get("arm64",{}),m.get("target",{}).get("android",{}),m.get("target",{}).get("android64",{})]
    if shared:blocks += [m.get("shared",{}),m.get("arch",{}).get("arm64",{}).get("shared",{})]
    result={}
    for b in blocks:
        for key in ("srcs","exclude_srcs","cflags","asflags","cppflags","conlyflags","local_include_dirs","include_dirs","generated_headers"):
            if key in b:
                assert isinstance(b[key],list),(key,b[key])
                result.setdefault(key,[]).extend(b[key])
    return result
def expand(root,patterns):
    out=[]
    for p in patterns:
        if "*" in p:
            found=sorted(root.glob(p));assert found,p
            out.extend(str(f.relative_to(root)) for f in found if f.is_file())
        else:
            assert (root/p).is_file(),p
            out.append(p)
    return list(dict.fromkeys(out))
def flags_for(cfg,root):
    flags=[]
    for f in cfg.get("cflags",[]):
        # Retain behavioral flags, remove obsolete warning-as-error switches and split -include.
        if f.startswith("-W"):continue
        if f.startswith("-include "):flags+=f.split(" ",1)
        else:flags.append(f)
    for p in cfg.get("local_include_dirs",[]):flags+=["-I"+str(root/p)]
    for p in cfg.get("include_dirs",[]):
        if p.startswith("bionic/"):q=B/p[len("bionic/"):]
        elif p.startswith("external/jemalloc/"):q=J/p[len("external/jemalloc/"):]
        else:continue
        flags+=["-I"+str(q)]
    return flags
BASE=["-ffile-prefix-map="+str(T)+"=/apkc/aosp","-O2","-g0","-march=armv8-a","-mno-outline-atomics","-fPIC","-ffunction-sections","-fdata-sections","-fno-vectorize","-fno-slp-vectorize","-Wno-error","-I"+str(L),"-I"+str(L/"include"),"-I"+str(L/"arch-arm64/include"),"-I"+str(L/"kernel/uapi"),"-I"+str(L/"kernel/uapi/asm-arm64"),"-I"+str(L/"kernel/android/uapi"),"-I"+str(B/"libstdc++/include"),"-I"+str(J/"include"),"-I"+str(T/"generated"),"-I"+str(S/"include"),"-I"+str(S/"libcutils/include"),"-D_LIBC=1","-D__ANDROID_API__=26","-DPLATFORM_SDK_VERSION=26"]
def compile_module(name,root,files,flags,config=None):
    d=E/"modules"/name;d.mkdir(parents=True,exist_ok=True);o=T/"obj"/name;o.mkdir(parents=True,exist_ok=True)
    def one(item):
        i,f=item;out=o/(str(i)+".o");ff=list(flags)
        if f.endswith(".S"):
            while "-include" in ff:
                j=ff.index("-include");del ff[j:j+2]
            ff=[x for x in ff if not x.startswith("-std=")]+["-D__ASSEMBLY__"]
        elif f.endswith(".cpp"):
            ff=[x for x in ff if not x.startswith("-std=")]+["-std=gnu++14","-fno-exceptions","-fno-rtti"]
        else:ff=[x for x in ff if not x.startswith("-std=")]+["-std=gnu99","-fcommon","-Wno-implicit-function-declaration","-Wno-incompatible-pointer-types"]
        # Oreo public headers gate three newly introduced locale declarations on FUTURE.
        # Platform source must see the declarations with C linkage; target triple stays API26.
        if f=="bionic/locale.cpp": ff+=["-U__ANDROID_API__","-D__ANDROID_API__=10000"]
        cmd=[CXX if f.endswith(".cpp") else CC,*BASE,*ff,"-c",str(root/f),"-o",str(out)]
        rc=run(cmd,d/(str(i)+".log"));return {"source":f,"object":str(out),"status":rc}
    start=time.monotonic()
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:r=list(pool.map(one,enumerate(files)))
    (d/"objects.json").write_text(json.dumps(r,indent=2));(d/"seconds.txt").write_text(str(time.monotonic()-start))
    if config is not None:(d/"selected-config.json").write_text(json.dumps(config,indent=2))
    good=[x["object"] for x in r if x["status"]==0]
    archive=OUT/(name+("-partial" if len(good)!=len(r) else "")+".a")
    if good:
        assert run([AR,"rcD",str(archive),*good],d/"archive.log")==0
        (d/"symbols.txt").write_text(subprocess.check_output([NM,str(archive)],text=True))
        (d/"archive.sha256").write_text(hashlib.sha256(archive.read_bytes()).hexdigest()+"  "+archive.name+"\n")
        shutil.copyfile(archive,E/archive.name)
    print(name,len(good),len(r),flush=True)
    return {"name":name,"compiled":len(good),"total":len(r),"archive":str(archive) if good else None,"objects":r}
env,mods=parse(L/"Android.bp")
names=["libc_stack_protector","libc_init_static","libc_tzcode","libc_dns","libc_freebsd","libc_freebsd_large_stack","libc_netbsd","libc_openbsd_ndk","libc_openbsd_large_stack","libc_openbsd","libc_gdtoa","libc_bionic","libc_bionic_ndk","libc_pthread","libc_syscalls","libc_malloc","libstdc++","libc_common","libc"]
results=[]
for n in names:
    m=mods[n];cfg=select(m,n=="libc");files=expand(L,cfg.get("srcs",[]));exclude=set(expand(L,cfg.get("exclude_srcs",[])));files=[x for x in files if x not in exclude]
    assert files,n
    flags=["-fstack-protector-strong","-U_FORTIFY_SOURCE"]+flags_for(cfg,L)
    results.append(compile_module(n,L,files,flags,cfg))
    (E/"module-results.json").write_text(json.dumps(results,indent=2))
# Jemalloc platform module uses actual Android.bp lists and Android defaults, not libc from NDK.
je,jmods=parse(J/"Android.bp")
cfg=select(jmods["jemalloc_defaults"]);m=select(jmods["libjemalloc"])
pv=jmods["jemalloc_defaults"]["product_variables"]["malloc_not_svelte"]
flags=flags_for(cfg,J)+flags_for(m,J)+flags_for(pv,J)
flags=[str(B/"libc/private/libc_logging.h") if x=="bionic/libc/private/libc_logging.h" else x for x in flags]
flags+=["-I"+str(J/"src"),"-I"+str(J/"include"),"-U_LIBC","-U_FORTIFY_SOURCE"]
results.append(compile_module("libjemalloc",J,expand(J,m["srcs"]),flags,{"defaults":cfg,"module":m,"malloc_not_svelte":pv}))
(E/"module-results.json").write_text(json.dumps(results,indent=2))
# Real libdl forwarding module from the same Bionic tree; needed for private LIBC_PLATFORM imports.
d=E/"libdl-link-input";d.mkdir(exist_ok=True)
ld=OUT/"ld-android.so"
rc=run([CC,"-shared","-nostdlib","-Wl,-soname,ld-android.so",str(B/"libdl/ld_android.c"),"-o",str(ld)],d/"ld-android.log")
ldmod=compile_module("libdl-link-objects",B/"libdl",["libdl.c","libdl_cfi.cpp"],["-fno-stack-protector","-U_FORTIFY_SOURCE"])
dl=OUT/"libdl.so";dlrc=1
if rc==0 and ldmod["compiled"]==ldmod["total"]:
    dlrc=run([CC,"-shared","-nostdlib","-Wl,-soname,libdl.so,-z,relro,-z,now","-Wl,--version-script="+str(B/"libdl/libdl.arm64.map"),*[x["object"] for x in ldmod["objects"]],"-L"+str(OUT),"-Wl,--no-as-needed","-l:ld-android.so","-o",str(dl)],d/"link.log")
    if dlrc==0:
        shutil.copyfile(dl,E/"libdl-link-input.so")
        (d/"sha256.txt").write_text(hashlib.sha256(dl.read_bytes()).hexdigest()+"  libdl-link-input.so\n")
        (d/"elf.txt").write_text(subprocess.check_output(["readelf","-h","-dW","--dyn-syms","--version-info",dl],text=True))
(d/"link.status").write_text(str(dlrc))
# Only a complete set is eligible for final link. Build shared libc without SDK CRT or libc.
needed=[r for r in results if r["name"]!="libc_init_static"]
status={"complete_objects":all(r["compiled"]==r["total"] for r in needed),"link":"not-run","libdl_source_link":dlrc}
if status["complete_objects"] and dlrc==0:
    builtins=subprocess.check_output([CC,"-print-libgcc-file-name"],text=True).strip()
    # Link against the real source-built libdl, including its private versioned interface.
    args=[CC,"-shared","-nostdlib","-Wl,-soname,libc.so,--no-undefined,--error-limit=0,-z,relro,-z,now","-Wl,--version-script="+str(L/"libc.arm64.map"),"-Wl,--whole-archive",*[r["archive"] for r in needed],"-Wl,--no-whole-archive",builtins,str(dl),"-Wl,-rpath-link,"+str(OUT),"-o",str(OUT/"libc.so")]
    rc=run(args,E/"libc-link.log");status["link"]=rc
    if rc==0:
        (E/"libc.elf.txt").write_text(subprocess.check_output(["readelf","-h","-lW","-dW","-rW","--dyn-syms","--version-info",OUT/"libc.so"],text=True))
(E/"link-status.json").write_text(json.dumps(status,indent=2))

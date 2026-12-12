#!/usr/bin/env python3
"""Isolate destructor lifetime and reconstruct source CRT in an experimental root.
Never ship the oracle, or treat a hybrid as an autonomous runtime pass."""
import os,pathlib,subprocess,shutil,json,shlex,hashlib,re
T=pathlib.Path(os.environ["T"]); E=pathlib.Path(os.environ["E"])/"crt-l64"; E.mkdir(exist_ok=True)
B=pathlib.Path(os.environ["B"]); N=pathlib.Path(os.environ["N"]); F=T/"free-root/system/lib64"; O=T/"root/system/lib64"
CC=str(N/"aarch64-linux-android26-clang"); CXX=CC+"++"
expected="f711b078b9656f7dbb52a046a7f992a450e8fa13"
record=pathlib.Path(os.environ["E"])
actual=subprocess.check_output(["git","-C",str(B),"rev-parse","HEAD"],text=True).strip()
(E/"source-head.txt").write_text("actual="+actual+"\nexpected="+expected+"\n")
assert (record/"bionic-commit.txt").read_text().strip()==expected
# The earlier build can modify the source checkout. Verify the exact original
# tracked blob for every CRT source and its build definition, not merely the directory.
index={}
for line in (record/"bionic-git-index.txt").read_text().splitlines():
    meta,p=line.split("\t",1);index[p]=meta.split()[1]
for p in ["libc/Android.bp",*["libc/arch-common/bionic/"+s for s in ("crtbegin_so.c","crtbrand.S","crtend_so.S")]]:
    actual_blob=subprocess.check_output(["git","-C",str(B),"hash-object",str(B/p)],text=True).strip()
    assert actual_blob==index[p],(p,actual_blob,index[p])

def run(cmd,log):
    p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def elf(p):return subprocess.check_output(["readelf","-h","-dW","-sW",str(p)],text=True)
# Source selection verified against Android.bp, not NDK precompiled CRT.
bp=(B/"libc/Android.bp").read_text()
for n,s in [("crtbegin_so1","crtbegin_so.c"),("crtbrand","crtbrand.S"),("crtend_so","crtend_so.S")]:
    assert 'name: "'+n+'"' in bp and '"arch-common/bionic/'+s+'"' in bp
flags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fno-stack-protector","-DPLATFORM_SDK_VERSION=26","-ffile-prefix-map="+str(T)+"=/apkc/aosp"]+["-I"+str(B/"libc"/x) for x in ("include","arch-arm64/include","kernel/uapi","kernel/uapi/asm-arm64","kernel/android/uapi")]
objects=[]
for src in ("crtbegin_so.c","crtbrand.S","crtend_so.S"):
    p=B/"libc/arch-common/bionic"/src; out=E/(src+".o");shutil.copyfile(p,E/src)
    assert run([CC,*flags,"-c",p,"-o",out],E/(src+".log"))==0,src
    objects.append(out)
begin,brand,end=objects
(E/"crt-hashes.json").write_text(json.dumps({p.name:sha(p) for p in objects},indent=2))
old=E/"before";old.mkdir(exist_ok=True)
shutil.copyfile(F/"libc++.so",old/"libc++.so")
(E/"libcxx.before.elf.txt").write_text(elf(old/"libc++.so"))
# Replay the exact prior link command, adding only the original source CRT.
line=(pathlib.Path(os.environ["E"])/"libcxx-llvm-link.log").read_text().splitlines()[0]
args=shlex.split(line); assert args[0]==CXX and args.count("-o")==1
assert "-nostdlib" in args and "-Wl,--whole-archive" in args
args[args.index("-Wl,--whole-archive"):args.index("-Wl,--whole-archive")]=[str(begin),str(brand)]
idx=args.index("-o");args.insert(idx,str(end));dest=E/"fixed-libc++.so";args[args.index("-o")+1]=str(dest)
assert run(args,E/"libcxx.relink.log")==0
ef=elf(dest);(E/"libcxx.after.elf.txt").write_text(ef)
assert "(FINI_ARRAY)" in ef and "__cxa_finalize" in ef
# Minimal DSO: an explicit destructor registered by C++, not a stub.
src=E/"probe-dso.cpp";src.write_text(r'''#include <cstdio>
struct Life { Life(){puts("ctor");} ~Life(){puts("dtor");} };
static Life life;
extern "C" int value(){return 42;}
''')
probeobj=E/"probe-dso.o";assert run([CXX,*flags,"-std=gnu++14","-nostdinc++","-I"+str(T/"libcxx/include"),"-c",src,"-o",probeobj],E/"probe-dso.compile.log")==0
def link_probe(out,crt):
    args=[CXX,"-shared","-nostdlib","-Wl,-soname,liblife.so,--no-undefined,-z,relro,-z,now,-z,noexecstack"]
    if crt:args += [begin,brand]
    args += [probeobj,"-Wl,--no-as-needed",F/"libc++.so",F/"libc.so",F/"libm.so",F/"libdl.so"]
    if crt:args += [end]
    return run([*args,"-Wl,-rpath-link,"+str(F),"-o",out],E/(out.parent.name+".link.log"))
# Link an independent executable against API26 headers/NDK link stubs (not guest libraries).
consumer=E/"consumer.c";consumer.write_text(r'''#include <stdio.h>
#include <dlfcn.h>
int main(int argc,char**argv){
 if(argc!=2)return 1;
 for(int i=0;i<3;i++){
  void*h=dlopen(argv[1],RTLD_NOW|RTLD_LOCAL);if(!h){fprintf(stderr,"%s\n",dlerror());return 2;}
  int(*f)(void)=(int(*)(void))dlsym(h,"value");if(!f||f()!=42)return 3;
  puts("before-close");fflush(stdout);
  if(dlclose(h))return 4;
  puts("after-close");fflush(stdout);
 }
 puts("done");return 0;
}''')
assert run([CC,consumer,"-ldl","-o",E/"consumer"],E/"consumer.link.log")==0
results=[]
# Four source-only combinations, changing one component at a time.
for libcrt in (False,True):
    for probecrt in (False,True):
        label=f"cxx-{int(libcrt)}-probe-{int(probecrt)}";d=E/label;d.mkdir(exist_ok=True)
        root=T/("crt-"+label);L=root/"system/lib64";bin=root/"system/bin";L.mkdir(parents=True,exist_ok=True);bin.mkdir(parents=True,exist_ok=True)
        for p in F.glob("*.so"):shutil.copyfile(p,L/p.name)
        shutil.copy2(T/"free-root/system/bin/linker64",bin/"linker64")
        if libcrt:shutil.copyfile(dest,L/"libc++.so")
        assert link_probe(d/"liblife.so",probecrt)==0
        shutil.copyfile(d/"liblife.so",L/"liblife.so")
        with (d/"stdout").open("w") as stdout,(d/"stderr").open("w") as stderr:
            rc=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(L),str(E/"consumer"),"liblife.so"],stdout=stdout,stderr=stderr).returncode
        out=(d/"stdout").read_text().splitlines();trace=(d/"stderr").read_text()
        expected=["ctor","before-close","dtor","after-close"]*3+["done"]
        r={"variant":label,"exit":rc,"lines":out,"expected":expected,"no_sdk_fallback":str(O)+"/" not in trace and str(L/"liblife.so") in trace,"sha256_cxx":sha(L/"libc++.so"),"sha256_probe":sha(L/"liblife.so")}
        r["status"]="PASS" if rc==0 and out==expected and r["no_sdk_fallback"] else "FAIL";results.append(r)
        (E/"results.json").write_text(json.dumps(results,indent=2))
# Retain fixed artifact only as an isolated candidate and test the original six loads
# in a later independent step, rather than silently switching the accepted root.
print(json.dumps(results,indent=2))
if results[-1]["status"]!="PASS":raise SystemExit(1)

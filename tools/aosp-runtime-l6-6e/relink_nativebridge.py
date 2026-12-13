#!/usr/bin/env python3
"""Rebuild libnativebridge with the exact SDK DT_NEEDED order; no code from SDK."""
import os,pathlib,subprocess,re,hashlib,json,shlex,shutil
T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"])/"nativebridge-order";E.mkdir(exist_ok=True)
S=T/"system-core";B=pathlib.Path(os.environ["B"]);N=pathlib.Path(os.environ["N"])
F=T/"free-root/system/lib64";O=T/"root/system/lib64";A=T/"api26/extracted/lib64";C=pathlib.Path(os.environ["E"])/"crt-l64"
assert subprocess.check_output(["git","-C",str(S),"rev-parse","HEAD"],text=True).strip()=="f6a78079a81a177a3edebc9980829cbf39bf6655"
assert json.loads((C/"results.json").read_text())[-1]["status"]=="PASS"
src=S/"libnativebridge/native_bridge.cc";bp=S/"libnativebridge/Android.bp"
assert src.is_file() and bp.is_file()
textbp=bp.read_text();m=re.search(r'\bname:\s*"libnativebridge"\s*,',textbp);assert m
block=textbp[m.end():].split("\n}",1)[0];q=re.search(r'\bsrcs:\s*\[(.*?)\]',block,re.S);assert q
sources=re.findall(r'"([^"]+)"',q.group(1));assert sources==["native_bridge.cc"],sources
source_sha=hashlib.sha256(src.read_bytes()).hexdigest()
CC=str(N/"aarch64-linux-android26-clang");CXX=CC+"++"
inc=[B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi",S/"include",S/"base/include",S/"libutils/include",S/"libcutils/include",S/"liblog/include",S/"libbacktrace/include",S/"libsystem/include",S/"libvndksupport/include",S/"debuggerd/include",S/"libnativebridge/include"]
flags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections","-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS","-ffile-prefix-map="+str(T)+"=/apkc/aosp","-Wno-error"]+["-I"+str(x) for x in inc]
opts=["-std=gnu++14","-nostdinc++","-fno-exceptions","-fno-rtti","-U__ANDROID_API__","-D__ANDROID_API__=10000","-I"+str(T/"libcxx/include"),"-fvisibility=protected"]
obj=E/"native_bridge.o"
cmd=[CXX,*flags,*opts,"-c",src,"-o",obj]
def run(cmd,log):
 p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True);log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
assert run(cmd,E/"compile.log")==0
obj_sha=hashlib.sha256(obj.read_bytes()).hexdigest()
expected_obj="2e599ce1041b8b72b85e22421497b24a8606fdc4ac0a3d40acefb4b60275b231"
assert obj_sha==expected_obj,("source object changed",obj_sha,expected_obj)
begin=[C/"crtbegin_so.c.o",C/"crtbrand.S.o"];end=[C/"crtend_so.S.o"]
builtins=pathlib.Path(subprocess.check_output([CC,"-print-libgcc-file-name"],text=True).strip());assert builtins.is_file()
# The order is copied from the original API26 ELF DT_NEEDED table, not guessed.
deps=["liblog","libc++","libdl","libc","libm"]
orig_needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',subprocess.check_output(["readelf","-dW",A/"libnativebridge.so"],text=True))
assert orig_needed==[x+".so" for x in deps],orig_needed
out=E/"libnativebridge.so"
# Keep the exact object and hide only the weak JNI inline helper absent in Oreo.
# The strict post-link comparison below still rejects every missing/extra export.
private_jni="_ZN7_JNIEnv20CallStaticVoidMethodEP7_jclassP10_jmethodIDz"
visibility=E/"nativebridge.map"
visibility.write_text("{ local: "+private_jni+"; };\n")
link=[CXX,"-shared","-nostdlib","-Wl,-soname,libnativebridge.so,--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0","-Wl,--version-script="+str(visibility),*begin,obj,builtins,"-Wl,--exclude-libs,"+builtins.name,"-Wl,--no-as-needed",*[F/(x+".so") for x in deps],"-Wl,-rpath-link,"+str(F),*end,"-o",out]
assert run(link,E/"link.log")==0
candidate_needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',subprocess.check_output(["readelf","-dW",out],text=True))
assert candidate_needed==orig_needed,{"original":orig_needed,"candidate":candidate_needed}
def dyn(path):
 raw=subprocess.check_output(["readelf","--dyn-syms","--wide",str(path)],text=True);defs=set()
 for line in raw.splitlines():
  m=re.match(r'\s*\d+:\s+[0-9a-fA-F]+\s+\d+\s+\S+\s+(GLOBAL|WEAK)\s+(DEFAULT|PROTECTED)\s+(\S+)\s+(\S+)',line)
  if m and m.group(3)!="UND":defs.add(m.group(4).split("@",1)[0])
 return defs
sdk=dyn(A/"libnativebridge.so");candidate=dyn(out);metadata={"__bss_start","_edata","_end"}
missing=sorted(sdk-candidate-metadata);extra=sorted(candidate-sdk)
(E/"sdk.elf.txt").write_text(subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",A/"libnativebridge.so"],text=True))
(E/"candidate.elf.txt").write_text(subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",out],text=True))
full_symbols=subprocess.check_output(["readelf","-sW",out],text=True)
(E/"candidate.symbols.txt").write_text(full_symbols)
assert private_jni not in sdk and private_jni not in candidate
assert any(private_jni in line and re.search(r'\bLOCAL\b',line) for line in full_symbols.splitlines()), "JNI helper was not retained privately"
assert not missing and not extra,{"missing":missing,"extra":extra}
# Preserve a private candidate dependency root; do not overwrite F or the SDK root.
libdir=E/"candidate-lib64";libdir.mkdir(exist_ok=True)
for p in F.glob("*.so"):shutil.copyfile(p,libdir/p.name)
shutil.copyfile(out,libdir/"libnativebridge.so")
probe=E/"nativebridge_probe.c"
probe.write_text(r'''#define _GNU_SOURCE
#include <dlfcn.h>
#include <stdbool.h>
#include <stdio.h>
#include <string.h>
typedef bool (*bool0)(void);typedef int (*int0)(void);typedef bool (*namefn)(const char*);
int main(void){
 void*h=dlopen("libnativebridge.so",RTLD_NOW|RTLD_LOCAL);if(!h){fprintf(stderr,"dlopen: %s\n",dlerror());return 2;}
 bool0 init=(bool0)dlsym(h,"_ZN7android23NativeBridgeInitializedEv");
 bool0 avail=(bool0)dlsym(h,"_ZN7android21NativeBridgeAvailableEv");
 int0 ver=(int0)dlsym(h,"_ZN7android22NativeBridgeGetVersionEv");
 namefn name=(namefn)dlsym(h,"_ZN7android26NativeBridgeNameAcceptableEPKc");
 if(!init||!avail||!ver||!name)return 3;
 Dl_info info;if(!dladdr((void*)init,&info)||!info.dli_fname)return 4;
 printf("provider=%s\ninitialized=%d available=%d version=%d name_ok=%d name_bad=%d\n",info.dli_fname,init(),avail(),ver(),name("libnativebridge-test.so"),name("../bad.so"));
 fflush(stdout);return dlclose(h)?5:0;
}''')
assert run([CC,probe,"-ldl","-o",E/"probe"],E/"probe.link.log")==0
runs={}
for label,root,lib,provider in [("sdk",T/"root",O,O),("candidate",T/"free-root",libdir,libdir)]:
 with (E/(label+".stdout")).open("w") as so,(E/(label+".strace")).open("w") as se:
  runs[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(E/"probe")],stdout=so,stderr=se).returncode
 outtxt=(E/(label+".stdout")).read_text()
 assert "provider="+str(provider)+"/libnativebridge.so" in outtxt,outtxt
sdkout=(E/"sdk.stdout").read_bytes();candout=(E/"candidate.stdout").read_bytes()
assert runs=={"sdk":0,"candidate":0},runs
assert sdkout.replace(str(O).encode(),b"<LIB>")==candout.replace(str(libdir).encode(),b"<LIB>"),(sdkout,candout)
trace=(E/"candidate.strace").read_text()
assert str(O)+"/" not in trace
result={"source_commit":subprocess.check_output(["git","-C",str(S),"rev-parse","HEAD"],text=True).strip(),"source_sha256":source_sha,"object_sha256":obj_sha,"object_matches_previous_build":True,"sdk_needed":orig_needed,"candidate_needed":candidate_needed,"needed_order_exact":True,"localized_jni_helper":private_jni,"sdk_function_exports":len(sdk-metadata),"candidate_function_exports":len(candidate-metadata),"missing_function_exports":missing,"extra_function_exports":extra,"sdk_metadata_symbols":sorted(sdk&metadata),"candidate_metadata_symbols":sorted(candidate&metadata),"sdk_load_exit":runs["sdk"],"candidate_load_exit":runs["candidate"],"oracle_outputs_equal":True,"candidate_used_sdk_library_fallback":False,"bytes":out.stat().st_size,"sha256":hashlib.sha256(out.read_bytes()).hexdigest(),"functional_test":"NativeBridgeInitialized/Available/GetVersion/NameAcceptable + RTLD_NOW/dlclose","binder_ipc":"NOT_TESTED"}
(E/"results.json").write_text(json.dumps(result,indent=2));print(json.dumps(result,indent=2))

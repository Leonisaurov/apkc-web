#!/usr/bin/env python3
"""Compile Oreo media/GUI modules from Android.bp; exercise real in-process BufferQueue."""
import os,pathlib,subprocess,re,json,hashlib,shlex,time,concurrent.futures,shutil,glob
T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"])/"bufferqueue-native";E.mkdir(exist_ok=True)
G=pathlib.Path(os.environ["HIDL_GENERATED"])
assert (G.parent/"status").read_text().strip()=="PASS"
for line in (G.parent/"generated.sha256").read_text().splitlines():
 sha,p=line.split(maxsplit=1);assert hashlib.sha256((G/p.lstrip("*").removeprefix("./")).read_bytes()).hexdigest()==sha
B=pathlib.Path(os.environ["B"]);N=pathlib.Path(os.environ["N"]);F=T/"free-root/system/lib64";O=T/"root/system/lib64";A=T/"api26/extracted/lib64"
roots={
 "frameworks-native":T/"frameworks-native",
 "frameworks-av":T/"frameworks-av",
 "system-media":T/"system-media",
 "speex":T/"speex",
 "system-core":T/"system-core",
 "libhidl":T/"libhidl",
 "libhwbinder":T/"libhwbinder",
 "libhardware":T/"libhardware",
 "hardware-interfaces":T/"hardware-interfaces",
}
CC=str(N/"aarch64-linux-android26-clang");CXX=CC+"++";C=pathlib.Path(os.environ["E"])/"crt-l64"
assert json.loads((C/"results.json").read_text())[-1]["status"]=="PASS"
begin=[C/"crtbegin_so.c.o",C/"crtbrand.S.o"];end=[C/"crtend_so.S.o"]
builtins=pathlib.Path(subprocess.check_output([CC,"-print-libgcc-file-name"],text=True).strip());assert builtins.is_file()
inc=[
 G,T/"frameworks-native/include",T/"frameworks-native/libs/gui/include",T/"frameworks-native/libs/gui",
 T/"frameworks-native/libs/ui/include",T/"frameworks-native/libs/nativewindow/include",T/"frameworks-native/libs/arect/include",
 T/"frameworks-native/libs/math/include",T/"frameworks-native/libs/input/include",T/"frameworks-native/libs/sensor/include",
 T/"frameworks-native/opengl/include",T/"frameworks-native/libs/binder/include",T/"frameworks-native/libs/gralloc/types/include",
 T/"frameworks-av/include",T/"frameworks-av/media/libstagefright/include",T/"frameworks-av/media/libstagefright/foundation/include",
 T/"frameworks-av/media/libmedia/include",T/"frameworks-av/media/libaudioclient/include",T/"system-media/camera/include",
 T/"system-media/audio/include",T/"speex/include",T/"libhidl/base/include",T/"libhidl/transport/include",
 T/"libhidl/transport/token/1.0/utils/include",
 T/"hardware-interfaces/configstore/utils/include",
 T/"libhwbinder/include",T/"libhardware/include",T/"system-core/include",T/"system-core/base/include",
 T/"system-core/libutils/include",T/"system-core/libcutils/include",T/"system-core/liblog/include",
 T/"system-core/libsystem/include",T/"system-core/libvndksupport/include",T/"system-core/libsync/include",
 B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",
 B/"libc/kernel/android/uapi",T/"libcxx/include"]
baseflags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections",
 "-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS",
 "-ffile-prefix-map="+str(T)+"=/apkc/aosp","-Wno-error","-nostdinc++","-fno-rtti","-fno-exceptions",
 "-U__ANDROID_API__","-D__ANDROID_API__=10000","-I"+str(T/"libcxx/include"),"-include","atomic","-include","memory","-include","cmath"]+["-I"+str(x) for x in inc if x!=T/"libcxx/include"]
def run(cmd,log):
 p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
 log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def parse_array(block,key):
 # Match direct properties only. In Oreo libgui, product_variables.brillo
 # otherwise injects HAVE_NO_SURFACE_FLINGER into the ordinary Android build.
 m=re.search(r'(?m)^    '+key+r':\s*\[(.*?)\]',block,re.S)
 return re.findall(r'"([^"]+)"',m.group(1)) if m else []
def get_module(bp,name):
 s=bp.read_text(errors="replace")
 pat=r'\b(?:cc_library_shared|cc_library_static|cc_library|cc_binary)\s*\{\s*name:\s*"'+re.escape(name)+r'"\s*,'
 m=re.search(pat,s)
 assert m,(bp,name)
 block=s[m.end():].split("\n}",1)[0]
 src_patterns=parse_array(block,"srcs");excludes=set(parse_array(block,"exclude_srcs"))
 sources=[];unresolved=[]
 for pattern in src_patterns:
  if pattern.startswith(":") or "$(" in pattern:
   unresolved.append(pattern);continue
  matches=sorted(bp.parent.glob(pattern))
  if not matches:unresolved.append(pattern)
  sources.extend(p for p in matches if p.is_file() and str(p.relative_to(bp.parent)) not in excludes)
 sources=list(dict.fromkeys(sources))
 return {"sources":sources,"unresolved":unresolved,"shared":parse_array(block,"shared_libs"),"static":parse_array(block,"static_libs"),
         "local_include":parse_array(block,"local_include_dirs"),"export_include":parse_array(block,"export_include_dirs"),
         "cflags":parse_array(block,"cflags")+parse_array(block,"cppflags"),"cpp_std":re.search(r'cpp_std:\s*"([^"]+)"',block).group(1) if re.search(r'cpp_std:\s*"([^"]+)"',block) else "gnu++14","block":block}
specs=[
 ("libinput","frameworks-native","libs/input/Android.bp"),
 ("libsensor","frameworks-native","libs/sensor/Android.bp"),
 ("libcamera_metadata","system-media","camera/Android.bp"),
 ("libstagefright_foundation","frameworks-av","media/libstagefright/foundation/Android.bp"),
 ("libspeexresampler","speex","Android.bp"),
 ("libaudiomanager","frameworks-av","media/libaudiomanager/Android.bp"),
 ("libgui","frameworks-native","libs/gui/Android.bp"),
 ("libmedia","frameworks-av","media/libmedia/Android.bp"),
]
if os.environ.get("APKC_LIBGUI_ONLY")=="1":
 specs=[x for x in specs if x[0]=="libgui"]
assert subprocess.check_output(["git","-C",str(roots["frameworks-native"]),"rev-parse","HEAD"],text=True).strip()=="7d951867416234a6f3228eb9d888009184b1d0b7"
built=[];reports=[];modules={}
for name,rootkey,bprel in specs:
 root=roots[rootkey];bp=root/bprel;d=E/name;d.mkdir(exist_ok=True);start=time.monotonic()
 r={"name":name,"blueprint":str(bp),"blueprint_sha256":hashlib.sha256(bp.read_bytes()).hexdigest() if bp.exists() else None,
    "status":"BLUEPRINT_MISSING","source_count":0,"compiled":0,"link":"SKIP","functional":"NOT_TESTED"}
 if not bp.exists():reports.append(r);continue
 try:m=get_module(bp,name)
 except Exception as ex:r["parse_error"]=str(ex);reports.append(r);continue
 modules[name]=m;r["status"]="PARSED";r["source_count"]=len(m["sources"]);r["unresolved_source_patterns"]=m["unresolved"]
 r["sources"]=[{"path":str(p.relative_to(root)),"sha256":hashlib.sha256(p.read_bytes()).hexdigest()} for p in m["sources"]]
 r["shared_libs"]=m["shared"];r["static_libs"]=m["static"]
 r["local_include_dirs"]=m["local_include"];r["export_include_dirs"]=m["export_include"];r["cpp_std"]=m["cpp_std"];r["module_cflags"]=m["cflags"]
 if name=="libgui":assert len(m["sources"])==31 and "-DHAVE_NO_SURFACE_FLINGER" not in m["cflags"] and "-DDEBUG_ONLY_CODE=0" in m["cflags"],m
 module_inc=["-I"+str(bp.parent/x) for x in m["local_include"]+m["export_include"]]
 module_flags=[x for x in m["cflags"] if not x.startswith("-Werror")]+["-Wno-error","-std="+m["cpp_std"]]
 def one(item):
  i,p=item;out=d/(str(i)+".o");compiler=CC if p.suffix.lower() in (".c",".s",".asm") else CXX
  flags=baseflags if compiler==CXX else ["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-U__ANDROID_API__","-D__ANDROID_API__=10000"]+["-I"+str(x) for x in inc]
  extra=module_flags if compiler==CXX else [x for x in m["cflags"] if not x.startswith("-Werror")]+["-Wno-error"]
  # Historical toolchain experiment only. Same source list, candidate providers,
  # strict link and full ABI gate as modern NDK. Never synthesize exports.
  old=os.environ.get("APKC_GUI_CLANG")
  if old and name=="libgui":
   compiler=old+("++" if compiler==CXX else "")
   flags=[x for x in flags if not x.startswith(("-mno-outline-atomics","-ffile-prefix-map="))]
   flags=["--target=aarch64-linux-android","--sysroot="+str(N.parent/"sysroot"),*flags]
   if os.environ.get("APKC_GUI_NO_INLINE")=="1":extra=[*extra,"-fno-inline-functions"]
  rc=run([compiler,*flags,*module_inc,*extra,"-c",p,"-o",out],d/(str(i)+".log"))
  return {"source":str(p),"object":str(out),"status":rc,"compiler":compiler}
 with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:objs=list(pool.map(one,enumerate(m["sources"])))
 r["objects"]=objs;r["compiled"]=sum(x["status"]==0 for x in objs)
 deps=list(dict.fromkeys(m["shared"]+["libc++","libdl","libc","libm"]))
 missing=[x for x in deps if not (F/(x+".so")).is_file()]
 missing_static=[x for x in m["static"] if not (F/(x+".a")).is_file()]
 r["dependencies"]=deps;r["missing_dependencies"]=missing;r["missing_static_dependencies"]=missing_static
 if r["compiled"]==len(objs) and not m["unresolved"] and not missing and not missing_static:
  out=d/(name+".so");link=[CXX,"-shared","-nostdlib","-Wl,-soname,"+out.name+",--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0",
    *begin,*[x["object"] for x in objs],builtins,"-Wl,--exclude-libs,"+builtins.name,"-Wl,--no-as-needed",
    *[F/(x+".a") for x in m["static"]],*[F/(x+".so") for x in deps],"-Wl,-rpath-link,"+str(F),*end,"-o",out]
  if name=="libgui" and os.environ.get("APKC_GUI_EXACT_EXPORTS")=="1":
   # The old compiler without inline suppression losses emits the real SDK
   # definitions plus private weak templates. Restrict dynamic visibility to
   # the exact SDK export surface, without adding any synthetic definitions.
   rx=r'\s*\d+:\s+[0-9a-fA-F]+\s+\d+\s+\S+\s+(GLOBAL|WEAK)\s+(DEFAULT|PROTECTED)\s+(\S+)\s+(\S+)'
   lines=subprocess.check_output(["readelf","--wide","--dyn-syms",str(A/"libgui.so")],text=True).splitlines()
   names=sorted({match.group(4).split("@",1)[0] for line in lines if (match:=re.match(rx,line)) and match.group(3)!="UND"}-{"__bss_start","_edata","_end"})
   assert len(names)==1410 and all(re.fullmatch(r'[A-Za-z0-9_.$]+',n) for n in names),names
   script=d/"sdk-exports.map";script.write_text("{ global:\n"+"".join('  "'+n+'";\n' for n in names)+" local: *;\n};\n")
   link.insert(1,"-Wl,--version-script="+str(script)+",--no-undefined-version")
   r["exact_export_map_count"]=len(names)
  r["link"]=run(link,d/"link.log")
  if r["link"]==0:
   shutil.copyfile(out,F/out.name)
   r["bytes"]=out.stat().st_size;r["sha256"]=hashlib.sha256(out.read_bytes()).hexdigest();r["status"]="LINKED"
   r["candidate_elf"]=subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",out],text=True)
   (d/"candidate.elf.txt").write_text(r["candidate_elf"])
   if (A/out.name).is_file() and not (O/out.name).is_file():shutil.copyfile(A/out.name,O/out.name)
   if (O/out.name).is_file():
    r["original_elf"]=subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",O/out.name],text=True)
    (d/"original.elf.txt").write_text(r["original_elf"])
 else:r["status"]="COMPILED_WITH_BLOCKERS" if r["compiled"]==len(objs) else "COMPILE_FAILED"
 r["seconds"]=time.monotonic()-start;reports.append(r);built.append(r);(E/"modules.json").write_text(json.dumps(reports,indent=2))
 print(name,r["status"],r["compiled"],"/",r["source_count"],"missing",missing,"unresolved",m["unresolved"],flush=True)
# Build a reproducible source/license manifest for every module and every source repository.
manifest={}
for key,root in roots.items():
 if not root.exists():continue
 commit=subprocess.check_output(["git","-C",str(root),"rev-parse","HEAD"],text=True).strip()
 notices=[]
 for p in root.rglob("*"):
  if p.is_file() and (p.name in ("NOTICE","LICENSE","COPYING") or p.name.startswith("MODULE_LICENSE")) and ".git" not in p.parts:
   notices.append({"path":str(p.relative_to(root)),"sha256":hashlib.sha256(p.read_bytes()).hexdigest(),"bytes":p.stat().st_size})
 manifest[key]={"commit":commit,"notices":notices}
(E/"source-license-manifest.json").write_text(json.dumps(manifest,indent=2))
# The actual local queue probe is independent of IPC or graphics allocation.
# A separate RTLD_NOW run proves loading even when createBufferQueue needs Binder.
gui=next((x for x in reports if x["name"]=="libgui" and x.get("status")=="LINKED"),None)
def elf(path,flag):
 return subprocess.check_output(["readelf","--wide",flag,str(path)],text=True)
def needed(p):
 return re.findall(r'\(NEEDED\).*?\[(.*?)\]',elf(p,"-dW"))
def dyn(p):
 rx=r'\s*\d+:\s+[0-9a-fA-F]+\s+\d+\s+\S+\s+(GLOBAL|WEAK)\s+(DEFAULT|PROTECTED)\s+(\S+)\s+(\S+)'
 return {m.group(4).split("@",1)[0] for line in elf(p,"--dyn-syms").splitlines() if (m:=re.match(rx,line)) and m.group(3)!="UND"}
oracle_missing=[];seen=set()
def oracle_closure(n):
 if n in seen:return
 seen.add(n)
 p=O/n
 if not p.is_file():
  if not (A/n).is_file():oracle_missing.append(n);return
  shutil.copyfile(A/n,p)
 for dep in needed(p):oracle_closure(dep)
result={"compile_and_link":"NOT_COMPLETED","load":"NOT_TESTED","local_queue":"NOT_TESTED","binder_ipc":"NOT_TESTED","graphic_buffer_allocation":"NOT_TESTED","surfaceflinger":"NOT_TESTED","gpu_render":"NOT_TESTED"}
if gui:
 d=E/"libgui";result["compile_and_link"]="PASS"
 oracle_closure("libgui.so");result["oracle_missing_dependencies"]=oracle_missing
 result["oracle_closure"]=sorted(seen)
 if not oracle_missing:
  sdk=dyn(O/"libgui.so");cand=dyn(F/"libgui.so");metadata={"__bss_start","_edata","_end"}
  result["abi"]={"sdk_exports":len(sdk-metadata),"candidate_exports":len(cand-metadata),"missing_functional":sorted(sdk-cand-metadata),"extra_functional":sorted(cand-sdk-metadata),"sdk_needed":needed(O/"libgui.so"),"candidate_needed":needed(F/"libgui.so")}
  result["abi_pass"]=not result["abi"]["missing_functional"] and not result["abi"]["extra_functional"] and result["abi"]["sdk_needed"]==result["abi"]["candidate_needed"]
  probe=d/"bufferqueue_probe.cpp"
  probe.write_text(r'''#include <gui/BufferQueue.h>
#include <gui/IGraphicBufferProducer.h>
#include <gui/IGraphicBufferConsumer.h>
#include <utils/StrongPointer.h>
#include <system/window.h>
#include <cstdio>
#include <cstdint>
#include <cstring>
#include <dlfcn.h>
using namespace android;
int main(int argc,char**argv){
 if(argc!=3)return 1;
 void*h=dlopen("libgui.so",RTLD_NOW|RTLD_LOCAL);
 if(!h){fprintf(stderr,"dlopen: %s\n",dlerror());return 4;}
 Dl_info info{};
 if(!dladdr(reinterpret_cast<void*>(&BufferQueue::createBufferQueue),&info)||!info.dli_fname||strcmp(info.dli_fname,argv[1]))return 5;
 fprintf(stderr,"provider=%s\n",info.dli_fname);
 if(!strcmp(argv[2],"load")){puts("libgui RTLD_NOW and provider PASS");return dlclose(h)?6:0;}
 sp<IGraphicBufferProducer> producer;sp<IGraphicBufferConsumer> consumer;
 BufferQueue::createBufferQueue(&producer,&consumer);
 if(producer==nullptr||consumer==nullptr){puts("createBufferQueue returned null");return 2;}
 status_t size=consumer->setDefaultBufferSize(64,32);
 status_t format=consumer->setDefaultBufferFormat(HAL_PIXEL_FORMAT_RGBA_8888);
 status_t acquired=consumer->setMaxAcquiredBufferCount(1);
 status_t dequeued=producer->setMaxDequeuedBufferCount(2);
 status_t async=producer->setAsyncMode(false);
 uint64_t released=0;status_t releasedStatus=consumer->getReleasedBuffers(&released);
 printf("queue=created size=%d format=%d max_acquired=%d max_dequeued=%d async=%d released=%d mask=%llu\n",
 size,format,acquired,dequeued,async,releasedStatus,static_cast<unsigned long long>(released));
 return (size==NO_ERROR&&format==NO_ERROR&&acquired==NO_ERROR&&dequeued==NO_ERROR&&async==NO_ERROR&&releasedStatus==NO_ERROR)?0:3;
}''')
  # Only the direct probe dependencies, not unrelated media modules.
  cmd=[CXX,*baseflags,"-std=gnu++14",probe,"-nostdlib++","-L"+str(O),"-Wl,-rpath-link,"+str(O),"-l:libgui.so","-l:libutils.so","-l:libbinder.so","-l:libui.so","-l:libnativewindow.so","-l:libc++.so","-ldl","-o",d/"bufferqueue-probe"]
  rc=run(cmd,d/"bufferqueue-probe.link.log");result["probe_link"]=rc
  if rc==0:
   result["binder_device_exists"]=pathlib.Path("/dev/binder").exists()
   def blocked(t):return bool(re.search(r'openat\([^\n]*"/dev/binder"[^\n]*errno=2\b',t)) and "Binder driver could not be opened" in t
   for mode,key in [("load","load"),("queue","local_queue")]:
    rows={};outs={};traces={}
    for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
     so=d/(label+"."+mode+".stdout");se=d/(label+"."+mode+".stderr")
     with so.open("w") as stdout,se.open("w") as stderr:
      rows[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(d/"bufferqueue-probe"),str(lib/"libgui.so"),mode],stdout=stdout,stderr=stderr).returncode
     outs[label]=so.read_bytes();traces[label]=se.read_text()
    providers=("provider="+str(O/"libgui.so") in traces["original"] and "provider="+str(F/"libgui.so") in traces["candidate"] and str(O)+"/" not in traces["candidate"])
    state="PASS" if rows=={"original":0,"candidate":0} and outs["original"]==outs["candidate"] and providers else "FAIL"
    if mode=="queue" and not result["binder_device_exists"] and result["load"]=="PASS" and all(rows[x]!=0 and blocked(traces[x]) for x in rows) and str(O)+"/" not in traces["candidate"]:state="BLOCKED_KERNEL_DEVICE"
    result[key]=state;result[mode+"_evidence"]={"exits":rows,"outputs_equal":outs["original"]==outs["candidate"],"providers_verified":providers,"stdout":{k:v.decode(errors="replace") for k,v in outs.items()}}
  else:result["load"]="PROBE_LINK_FAILED"
 else:result["load"]="ORACLE_MISSING"
(E/"bufferqueue-functional.json").write_text(json.dumps(result,indent=2))
(E/"summary.json").write_text(json.dumps({"modules":reports,"bufferqueue_probe":result,"source_license_manifest":manifest},indent=2))
print(json.dumps(result,indent=2),flush=True)
# Do not mark missing services, missing symbols, an abort, or a mere ELF link as a functional pass.
if not gui or result["load"]!="PASS" or result["local_queue"]!="PASS" or not result.get("abi_pass",False):
 raise SystemExit(1)

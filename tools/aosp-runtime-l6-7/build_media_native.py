#!/usr/bin/env python3
"""Compile Oreo media/GUI modules from Android.bp; exercise real in-process BufferQueue."""
import os,pathlib,subprocess,re,json,hashlib,shlex,time,concurrent.futures,shutil,glob
T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"])/"bufferqueue-native";E.mkdir(exist_ok=True)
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
 T/"hidl-verified-l67/generated",T/"frameworks-native/include",T/"frameworks-native/libs/gui/include",T/"frameworks-native/libs/gui",
 T/"frameworks-native/libs/ui/include",T/"frameworks-native/libs/nativewindow/include",T/"frameworks-native/libs/arect/include",
 T/"frameworks-native/libs/math/include",T/"frameworks-native/libs/input/include",T/"frameworks-native/libs/sensor/include",
 T/"frameworks-native/opengl/include",T/"frameworks-native/libs/binder/include",T/"frameworks-native/libs/gralloc/types/include",
 T/"frameworks-av/include",T/"frameworks-av/media/libstagefright/include",T/"frameworks-av/media/libstagefright/foundation/include",
 T/"frameworks-av/media/libmedia/include",T/"frameworks-av/media/libaudioclient/include",T/"system-media/camera/include",
 T/"system-media/audio/include",T/"speex/include",T/"libhidl/base/include",T/"libhidl/transport/include",
 T/"libhwbinder/include",T/"libhardware/include",T/"system-core/include",T/"system-core/base/include",
 T/"system-core/libutils/include",T/"system-core/libcutils/include",T/"system-core/liblog/include",
 T/"system-core/libsystem/include",T/"system-core/libvndksupport/include",T/"system-core/libsync/include",
 B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",
 B/"libc/kernel/android/uapi",T/"libcxx/include"]
baseflags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections",
 "-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS",
 "-ffile-prefix-map="+str(T)+"=/apkc/aosp","-Wno-error","-nostdinc++","-fno-rtti","-fno-exceptions",
 "-U__ANDROID_API__","-D__ANDROID_API__=10000"]+["-I"+str(x) for x in inc]
def run(cmd,log):
 p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
 log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def parse_array(block,key):
 m=re.search(r'\b'+key+r':\s*\[(.*?)\]',block,re.S)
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
 r["local_include_dirs"]=m["local_include"];r["export_include_dirs"]=m["export_include"];r["cpp_std"]=m["cpp_std"]
 module_inc=["-I"+str(bp.parent/x) for x in m["local_include"]+m["export_include"]]
 module_flags=[x for x in m["cflags"] if not x.startswith("-Werror")]+["-Wno-error","-std="+m["cpp_std"]]
 def one(item):
  i,p=item;out=d/(str(i)+".o");compiler=CC if p.suffix.lower() in (".c",".s",".asm") else CXX
  flags=baseflags if compiler==CXX else ["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-U__ANDROID_API__","-D__ANDROID_API__=10000"]+["-I"+str(x) for x in inc]
  extra=module_flags if compiler==CXX else [x for x in m["cflags"] if not x.startswith("-Werror")]+["-Wno-error"]
  rc=run([compiler,*flags,*module_inc,*extra,"-c",p,"-o",out],d/(str(i)+".log"))
  return {"source":str(p),"object":str(out),"status":rc,"compiler":compiler}
 with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:objs=list(pool.map(one,enumerate(m["sources"])))
 r["objects"]=objs;r["compiled"]=sum(x["status"]==0 for x in objs)
 deps=list(dict.fromkeys(m["shared"]+["libc++","libc","libm","libdl"]))
 missing=[x for x in deps if not (F/(x+".so")).is_file()]
 missing_static=[x for x in m["static"] if not (F/(x+".a")).is_file() and not (F/(x+".so")).is_file()]
 r["dependencies"]=deps;r["missing_dependencies"]=missing;r["missing_static_dependencies"]=missing_static
 if r["compiled"]==len(objs) and not m["unresolved"] and not missing and not missing_static:
  out=d/(name+".so");link=[CXX,"-shared","-nostdlib","-Wl,-soname,"+out.name+",--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0",
    *begin,*[x["object"] for x in objs],builtins,"-Wl,--exclude-libs,"+builtins.name,"-Wl,--no-as-needed",
    *[F/(x+".so") for x in deps],"-Wl,-rpath-link,"+str(F),*end,"-o",out]
  r["link"]=run(link,d/"link.log")
  if r["link"]==0:
   shutil.copyfile(out,F/out.name)
   r["bytes"]=out.stat().st_size;r["sha256"]=hashlib.sha256(out.read_bytes()).hexdigest();r["status"]="LINKED"
   r["candidate_elf"]=subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",out],text=True)
   (d/"candidate.elf.txt").write_text(r["candidate_elf"])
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
# A true BufferQueue probe. It exercises only local queue metadata/state; it does not
# claim a gralloc allocation, Binder transaction, SurfaceFlinger connection or frame.
gui=next((x for x in reports if x["name"]=="libgui" and x.get("status")=="LINKED"),None)
if gui:
 d=E/"libgui";probe=d/"bufferqueue_probe.cpp"
 probe.write_text(r'''#include <gui/BufferQueue.h>
#include <gui/IGraphicBufferProducer.h>
#include <gui/IGraphicBufferConsumer.h>
#include <utils/StrongPointer.h>
#include <utils/String8.h>
#include <system/window.h>
#include <cstdio>
using namespace android;
int main(){
 sp<IGraphicBufferProducer> producer;sp<IGraphicBufferConsumer> consumer;
 BufferQueue::createBufferQueue(&producer,&consumer);
 if(producer==nullptr||consumer==nullptr){puts("createBufferQueue returned null");return 2;}
 status_t size=consumer->setDefaultBufferSize(64,32);
 status_t format=consumer->setDefaultBufferFormat(HAL_PIXEL_FORMAT_RGBA_8888);
 status_t acquired=consumer->setMaxAcquiredBufferCount(1);
 status_t dequeued=producer->setMaxDequeuedBufferCount(2);
 status_t async=producer->setAsyncMode(false);
 uint32_t released=0;status_t releasedStatus=consumer->getReleasedBuffers(&released);
 printf("queue=created size=%d format=%d max_acquired=%d max_dequeued=%d async=%d released=%d mask=%u\n",
  size,format,acquired,dequeued,async,releasedStatus,released);
 return (size==NO_ERROR&&format==NO_ERROR&&acquired==NO_ERROR&&dequeued==NO_ERROR&&async==NO_ERROR&&releasedStatus==NO_ERROR)?0:3;
}''')
 cmd=[CXX,*baseflags,"-std=gnu++14",probe,"-L"+str(O),"-Wl,-rpath-link,"+str(O),"-l:libgui.so","-l:libutils.so","-l:libui.so","-l:libnativewindow.so","-l:libbinder.so","-l:libhidlbase.so","-l:libhwbinder.so","-l:libhidltransport.so","-l:libcutils.so","-l:libbase.so","-l:liblog.so","-l:libsync.so","-l:libEGL.so","-l:libGLESv2.so","-l:libpowermanager.so","-l:libcamera_metadata.so","-l:libinput.so","-l:libsensor.so","-l:libc++.so","-ldl","-o",d/"bufferqueue-probe"]
 rc=run(cmd,d/"bufferqueue-probe.link.log")
 if rc==0:
  runs={}
  for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
   with (d/(label+".stdout")).open("w") as so,(d/(label+".stderr")).open("w") as se:
    runs[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(d/"bufferqueue-probe")],stdout=so,stderr=se).returncode
  o=(d/"original.stdout").read_bytes();c=(d/"candidate.stdout").read_bytes()
  (E/"bufferqueue-functional.json").write_text(json.dumps({"probe_link":rc,"original_exit":runs["original"],"candidate_exit":runs["candidate"],"outputs_equal":o==c,"original_output":o.decode(errors="replace"),"candidate_output":c.decode(errors="replace"),"binder_device_available":pathlib.Path("/dev/binder").exists(),"claims":{"local_queue_state":runs["original"]==runs["candidate"]==0 and o==c,"graphic_buffer_allocation":"NOT_TESTED","binder_ipc":"NOT_TESTED","surfaceflinger":"NOT_TESTED","gpu_render":"NOT_TESTED"}},indent=2))
 else:
  (E/"bufferqueue-functional.json").write_text(json.dumps({"probe_link":rc,"local_queue_state":"NOT_TESTED","graphic_buffer_allocation":"NOT_TESTED","binder_ipc":"NOT_TESTED","surfaceflinger":"NOT_TESTED","gpu_render":"NOT_TESTED"},indent=2))
if not gui:
 print("BufferQueue local probe blocked: libgui did not link; exact missing sources/dependencies are in modules.json",flush=True)
(E/"summary.json").write_text(json.dumps({"modules":reports,"bufferqueue_probe":json.loads((E/"bufferqueue-functional.json").read_text()) if (E/"bufferqueue-functional.json").exists() else None,"source_license_manifest":manifest},indent=2))
# Keep this exploratory stage red when libgui or its real state probe is not usable.
if not gui or not (E/"bufferqueue-functional.json").exists() or not json.loads((E/"bufferqueue-functional.json").read_text()).get("claims",{}).get("local_queue_state",False):
 raise SystemExit(1)

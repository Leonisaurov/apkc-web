#!/usr/bin/env python3
"""Compile Oreo media and BufferQueue HIDL from verified generated source."""
import os,pathlib,subprocess,json,re,hashlib,shlex,time,concurrent.futures,shutil
T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"])/"hidl-media";E.mkdir(exist_ok=True)
B=pathlib.Path(os.environ["B"]);N=pathlib.Path(os.environ["N"]);H=T/"libhidl";I=T/"hardware-interfaces"
G=pathlib.Path(os.environ["HIDL_GENERATED"]);F=T/"free-root/system/lib64";O=T/"root/system/lib64";A=T/"api26/extracted/lib64"
assert (G.parent/"status").read_text().strip()=="PASS"
manifest=set()
for line in (G.parent/"generated.sha256").read_text().splitlines():
 sha,p=line.split(maxsplit=1);p=p.lstrip("*").removeprefix("./")
 assert p not in manifest,(p,"duplicate");manifest.add(p)
 assert hashlib.sha256((G/p).read_bytes()).hexdigest()==sha,(p,sha)
CC=str(N/"aarch64-linux-android26-clang");CXX=CC+"++";C=pathlib.Path(os.environ["E"])/"crt-l64"
assert json.loads((C/"results.json").read_text())[-1]["status"]=="PASS"
begin=[C/"crtbegin_so.c.o",C/"crtbrand.S.o"];end=[C/"crtend_so.S.o"]
builtins=pathlib.Path(subprocess.check_output([CC,"-print-libgcc-file-name"],text=True).strip());assert builtins.is_file()
inc=[G,H/"base/include",H/"transport/include",T/"libhwbinder/include",T/"libhardware/include",T/"frameworks-native/include",T/"frameworks-native/libs/nativewindow/include",T/"frameworks-native/libs/ui/include",T/"frameworks-native/libs/arect/include",T/"frameworks-native/libs/math/include",T/"system-core/base/include",T/"system-core/libutils/include",T/"system-core/libcutils/include",T/"system-core/liblog/include",T/"system-core/include",T/"system-core/libsystem/include",B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi"]
flags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections","-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS","-DLIBHIDL_TARGET_DEBUGGABLE","-ffile-prefix-map="+str(T)+"=/apkc/aosp","-ffile-prefix-map="+str(G)+"=/apkc/generated","-Wno-error","-std=gnu++14","-nostdinc++","-fno-rtti","-fno-exceptions","-U__ANDROID_API__","-D__ANDROID_API__=10000","-I"+str(T/"libcxx/include")]+["-I"+str(x) for x in inc]
def run(cmd,log):
 p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True);log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def field(block,key):
 m=re.search(r'\b'+key+r':\s*\[(.*?)\]',block,re.S)
 return re.findall(r'"([^"]+)"',m.group(1)) if m else []
def module(bp,name):
 s=bp.read_text();m=re.search(r'\bcc_library_shared\s*\{\s*name:\s*"'+re.escape(name)+r'"\s*,',s)
 if not m:
  m=re.search(r'\bcc_library\s*\{\s*name:\s*"'+re.escape(name)+r'"\s*,',s)
 assert m,(bp,name)
 block=s[m.end():].split("\n}",1)[0]
 generators=field(block,"generated_sources")
 assert generators==[name+"_genc++"],(name,generators)
 gen=re.search(r'\bgenrule\s*\{\s*name:\s*"'+re.escape(generators[0])+r'"\s*,',s)
 assert gen,(bp,generators)
 outputs=field(s[gen.end():].split("\n}",1)[0],"out")
 assert outputs and len(outputs)==len(set(outputs)) and all(p.endswith(".cpp") for p in outputs),(name,outputs)
 assert set(outputs)<=manifest,(name,set(outputs)-manifest)
 return outputs,field(block,"shared_libs"),field(block,"static_libs")
deps_base=["libc++","libc","libcutils","libdl","libhidlbase","libhwbinder","liblog","libm","libutils","libhidltransport"]
specs=[
 ("android.hidl.manager@1.0",H/"transport/manager/1.0/Android.bp"),
 ("android.hardware.media@1.0",I/"media/1.0/Android.bp"),
 ("android.hardware.graphics.bufferqueue@1.0",I/"graphics/bufferqueue/1.0/Android.bp")]
results=[]
for name,bp in specs:
 d=E/name;d.mkdir(exist_ok=True);start=time.monotonic()
 src,shared,static=module(bp,name)
 files=[G/x for x in src]
 missing_src=[str(x) for x in files if not x.is_file()]
 deps=list(dict.fromkeys(deps_base+shared))
 if name=="android.hardware.graphics.bufferqueue@1.0":
  deps=list(dict.fromkeys(deps+["android.hardware.graphics.common@1.0","android.hidl.memory@1.0","android.hidl.token@1.0","android.hardware.media@1.0"]))
 if name=="android.hardware.media@1.0":
  deps=list(dict.fromkeys(deps+["android.hardware.graphics.common@1.0"]))
 missing=[x for x in deps if not (F/(x+".so")).is_file()]
 static_missing=[x for x in static if not (F/(x+".a")).is_file()]
 r={"name":name,"blueprint":str(bp),"source_files":src,"source_count":len(src),"shared_libs":shared,"static_libs":static,"dependencies":deps,"missing_generated_sources":missing_src,"missing_dependencies":missing,"missing_static_dependencies":static_missing,"compiled":0,"link":"SKIP","functional":"SKIP","ipc":"NOT_TESTED"}
 def one(item):
  i,p=item;out=d/(str(i)+".o");rc=run([CXX,*flags,"-include","atomic","-include","memory","-c",p,"-o",out],d/(str(i)+".log"));return {"source":str(p),"status":rc,"object":str(out)}
 if not missing_src:
  with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:objs=list(pool.map(one,enumerate(files)))
  r["objects"]=objs;r["compiled"]=sum(x["status"]==0 for x in objs)
 if r["compiled"]==len(files) and not missing and not static_missing:
  out=d/(name+".so")
  libs=[F/(x+".so") for x in deps]
  staticlibs=[F/(x+".a") for x in static if (F/(x+".a")).is_file()]
  r["link"]=run([CXX,"-shared","-nostdlib","-Wl,-soname,"+out.name+",--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0",*begin,*[x["object"] for x in r["objects"]],builtins,"-Wl,--exclude-libs,"+builtins.name,"-Wl,--no-as-needed",*staticlibs,*libs,"-Wl,-rpath-link,"+str(F),*end,"-o",out],d/"link.log")
  if r["link"]==0:
   shutil.copyfile(out,F/out.name);shutil.copyfile(out,d/"candidate-copy.so")
   (d/"candidate.elf.txt").write_text(subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",out],text=True))
   if (A/out.name).is_file() and not (O/out.name).is_file():
    shutil.copyfile(A/out.name,O/out.name)
   if (O/out.name).is_file():
    (d/"original.elf.txt").write_text(subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",O/out.name],text=True))
   else:
    r["oracle_missing"]=str(A/out.name)
   r["bytes"]=out.stat().st_size;r["sha256"]=hashlib.sha256(out.read_bytes()).hexdigest()
   r["functional"]="LINKED_NOT_YET_EXERCISED"
 r["seconds"]=time.monotonic()-start;results.append(r);(E/"results.json").write_text(json.dumps(results,indent=2));print(name,r["compiled"],r["source_count"],r["link"],"missing",missing,flush=True)
# Real descriptor probes: generated HIDL interface descriptors must be supplied by
# the candidate DSO, not by a stub or by the SDK fallback.
probes={
"android.hidl.manager@1.0":(r'''#include <android/hidl/manager/1.0/IServiceNotification.h>
using namespace android::hidl::manager::V1_0;
''',r'''if(strcmp(IServiceNotification::descriptor,"android.hidl.manager@1.0::IServiceNotification"))return 2;
if(!provider((void*)&IServiceNotification::descriptor,argv[1]))return 3;
puts(IServiceNotification::descriptor);
'''),
"android.hardware.media@1.0":(r'''#include <android/hardware/media/1.0/types.h>
using namespace android::hardware::media::V1_0;
''',r'''Rect a{1,2,31,42},b=a,c{1,2,31,43};
bool (*eq)(const Rect&,const Rect&)=&operator==;
if(!eq(a,b)||eq(a,c))return 2;
if(!provider((void*)eq,argv[1]))return 3;
printf("Rect size=%zu align=%zu equal=%d different=%d\n",sizeof(Rect),alignof(Rect),eq(a,b),!eq(a,c));
'''),
"android.hardware.graphics.bufferqueue@1.0":(r'''#include <android/hardware/graphics/bufferqueue/1.0/IGraphicBufferProducer.h>
#include <android/hardware/graphics/bufferqueue/1.0/IProducerListener.h>
using namespace android::hardware::graphics::bufferqueue::V1_0;
''',r'''if(strcmp(IGraphicBufferProducer::descriptor,"android.hardware.graphics.bufferqueue@1.0::IGraphicBufferProducer"))return 2;
if(strcmp(IProducerListener::descriptor,"android.hardware.graphics.bufferqueue@1.0::IProducerListener"))return 3;
if(!provider((void*)&IGraphicBufferProducer::descriptor,argv[1])||!provider((void*)&IProducerListener::descriptor,argv[1]))return 4;
puts(IGraphicBufferProducer::descriptor);puts(IProducerListener::descriptor);
''')}
probe_common=r'''#include <dlfcn.h>
#include <cstdio>
#include <cstring>
bool provider(void*f,const char*root){Dl_info i{};if(!dladdr(f,&i)||!i.dli_fname||!strstr(i.dli_fname,root))return false;fprintf(stderr,"provider=%s\n",i.dli_fname);return true;}
int main(int argc,char**argv){if(argc!=2)return 1;
'''
for r in results:
 if r["link"]!=0:continue
 if r.get("oracle_missing"):
  r["functional"]="ORACLE_MISSING";(E/"results.json").write_text(json.dumps(results,indent=2));continue
 name=r["name"];d=E/name;header,body=probes[name];p=d/"probe.cpp";p.write_text(header+probe_common+body+"\nreturn 0;}\n")
 libs=["-l:"+name+".so","-l:libc++.so","-l:libhidlbase.so","-l:libutils.so","-l:libhidltransport.so","-l:libhwbinder.so","-ldl"]
 for dep in r["dependencies"]:
  if dep+".so" in [pathlib.Path(x[2:]).name for x in libs]:continue
  libs.append("-l:"+dep+".so")
 cmd=[CXX,*flags,p,"-L"+str(O),"-Wl,-rpath-link,"+str(O),*libs,"-o",d/"probe"]
 rc=run(cmd,d/"probe.link.log");r["probe_link"]=rc
 if rc!=0:
  r["functional"]="PROBE_LINK_FAILED";(E/"results.json").write_text(json.dumps(results,indent=2));continue
 runs={}
 for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
  with (d/(label+".stdout")).open("w") as so,(d/(label+".stderr")).open("w") as se:
   runs[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(d/"probe"),str(lib)],stdout=so,stderr=se).returncode
 cand=(d/"candidate.stderr").read_text();origout=(d/"original.stdout").read_bytes();candout=(d/"candidate.stdout").read_bytes()
 r["original_exit"]=runs["original"];r["candidate_exit"]=runs["candidate"]
 r["provider_candidate"]="provider="+str(F)+"/"+name+".so" in cand
 r["provider_original"]="provider="+str(O)+"/"+name+".so" in (d/"original.stderr").read_text()
 r["no_sdk_fallback"]=str(O)+"/" not in cand
 r["functional"]="PASS" if runs=={"original":0,"candidate":0} and origout==candout and r["provider_original"] and r["provider_candidate"] and r["no_sdk_fallback"] else "FAIL"
 (E/"results.json").write_text(json.dumps(results,indent=2))
if any(r["link"]!=0 or r["functional"]!="PASS" for r in results):raise SystemExit(1)

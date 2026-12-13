#!/usr/bin/env python3
"""Build only pinned, actual Oreo modules. No generated HIDL substitutes."""
import os,pathlib,subprocess,json,re,hashlib,shlex,time,concurrent.futures
T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"])/"l6-build";E.mkdir(exist_ok=True)
B=pathlib.Path(os.environ["B"]);N=pathlib.Path(os.environ["N"]);S=T/"system-core"
F=T/"free-root/system/lib64";O=T/"root/system/lib64";A=T/"api26/extracted/lib64"
pins={"frameworks-native":"7d951867416234a6f3228eb9d888009184b1d0b7","libhwbinder":"7f83fa4a214e893ca9cfb2baf50ff73bd7d52e64","libhidl":"9e74e9d823a701c87f2f7376e85463c2fee3a0b6","libhardware":"233947c19821f78d3e1ea193b2cf893b7ebcdf2c","hardware-interfaces":"92fc53371e9160bcc09eb1af4fe71c4309f5ed91","hidl-tools":"bb165f573fa9e69ee9c517e9ccc7f93c816cc9ea"}
for name,sha in pins.items():
    actual=subprocess.check_output(["git","-C",str(T/name),"rev-parse","HEAD"],text=True).strip()
    if actual!=sha:raise SystemExit(f"source pin mismatch {name}: {actual}")
(E/"source-lock.json").write_text(json.dumps(pins,indent=2))
# IMemory uses std::atomic; the C header introduces macros and a different memory_order enum.
# Apply narrowly to the pinned translation unit, preserving each memory order.
p=T/"frameworks-native/libs/binder/IMemory.cpp"
original=p.read_text()
assert original.count("#include <stdatomic.h>")==1
assert "#include <atomic>" in original
patched=original.replace("#include <stdatomic.h>","// C++ atomics use <atomic>, not the C macro header.")
patched,n=re.subn(r"(?<![\w:])memory_order_(relaxed|consume|acquire|release|acq_rel|seq_cst)\b",r"std::memory_order_\1",patched)
assert n>0
p.write_text(patched)
(E/"IMemory.compat.patch").write_text(subprocess.check_output(["git","-C",str(T/"frameworks-native"),"diff","--","libs/binder/IMemory.cpp"],text=True))
CC=str(N/"aarch64-linux-android26-clang");CXX=CC+"++"
C=pathlib.Path(os.environ["E"])/"crt-l64"
crt_begin=[C/"crtbegin_so.c.o",C/"crtbrand.S.o"];crt_end=[C/"crtend_so.S.o"]
assert json.loads((C/"results.json").read_text())[-1]["status"]=="PASS"
assert all(x.is_file() for x in crt_begin+crt_end)

inc=[B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi",S/"include",S/"base/include",S/"libutils/include",S/"libcutils/include",S/"liblog/include",S/"libbacktrace/include",S/"libsystem/include",S/"libvndksupport/include",T/"frameworks-native/include",T/"frameworks-native/libs/binder/include",T/"libhwbinder/include",T/"libhidl/base/include",T/"libhardware/include"]
flags=["-O2","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fcommon","-ffunction-sections","-fdata-sections","-D_GNU_SOURCE","-DPLATFORM_SDK_VERSION=26","-D__STDC_CONSTANT_MACROS","-D__STDC_FORMAT_MACROS","-D__STDC_LIMIT_MACROS","-ffile-prefix-map="+str(T)+"=/apkc/aosp","-Wno-error"]+["-I"+str(p) for p in inc]
specs=[("libbinder",T/"frameworks-native/libs/binder",31,["libbase","libc++","libc","libcutils","libdl","liblog","libm","libutils"],[]),("libhwbinder",T/"libhwbinder",10,["libbase","libc++","libc","libcutils","libdl","liblog","libm","libutils"],[]),("libhidlbase",T/"libhidl/base",4,["libbase","libc++","libc","libcutils","libdl","liblog","libm","libutils"],["-DLIBHIDL_TARGET_DEBUGGABLE"] ),("libhardware",T/"libhardware",1,["libc++","libc","libcutils","libdl","liblog","libm","libvndksupport"],["-DQEMU_HARDWARE"])]
# Two independent, authentic system/core modules. Source selection audited from their own Blueprint definitions.
assert "ro.build.type=userdebug" in (pathlib.Path(os.environ["E"])/"build.prop").read_text().splitlines(), "debug variant requires userdebug oracle"
assert 'cflags: ["-DLIBHIDL_TARGET_DEBUGGABLE"]' in (T/"libhidl/base/Android.bp").read_text()
specs += [
 ("libsync",S/"libsync",1,["libc","libdl","libm"],["-I"+str(S/"libsync/include")]),
 ("libnativebridge",S/"libnativebridge",1,["libc++","libc","libdl","liblog","libm"],["-fvisibility=protected"]),
]
def run(cmd,log):
    p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def select(root,name,count):
    # Pinned modules have literal srcs; deliberately reject any unexpected shape.
    s=(root/"Android.bp").read_text()
    if name=="libsync":
        assert 'name: "libsync_defaults"' in s and 'defaults: ["libsync_defaults"]' in s
        assert 'srcs: ["sync.c"]' in s and (root/"sync.c").is_file()
        return ["sync.c"]
    m=re.search(r'\bname:\s*"'+re.escape(name)+r'"\s*,',s)
    if not m:raise ValueError(name)
    block=s[m.end():].split("\n}",1)[0]
    if "generated_sources:" in block or "exclude_srcs:" in block:raise ValueError("unsupported selection "+name)
    match=re.search(r'\bsrcs:\s*\[(.*?)\]',block,re.S)
    if not match:raise ValueError("no sources "+name)
    names=re.findall(r'"([^"]+)"',match.group(1))
    if len(names)!=count or len(set(names))!=count:raise ValueError((name,count,names))
    if any(not (root/n).is_file() for n in names):raise ValueError("missing source")
    return names
results=[]
for name,root,count,deps,extra in specs:
    d=E/name;d.mkdir(exist_ok=True);start=time.monotonic();r={"name":name,"compiled":0,"expected":count,"link":"SKIP","local":"SKIP","service":"NOT_TESTED"}
    try:
        srcs=select(root,name,count);(d/"sources.json").write_text(json.dumps(srcs,indent=2))
        def one(item):
            i,src=item;out=d/(str(i)+".o");cpp=src.endswith((".cpp",".cc",".cxx"))
            opts=["-std=gnu++14","-nostdinc++","-fno-exceptions","-fno-rtti","-U__ANDROID_API__","-D__ANDROID_API__=10000"] if cpp else ["-std=gnu99"]
            cmd=[CXX if cpp else CC,* (["-I"+str(T/"libcxx/include")] if cpp else []),*flags,*opts,*extra,"-c",root/src,"-o",out]
            rc=run(cmd,d/(str(i)+".log"))
            return {"source":src,"status":rc,"object":str(out)}
        with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rr=list(pool.map(one,enumerate(srcs)))
        r["objects"]=rr;r["compiled"]=sum(x["status"]==0 for x in rr)
        if r["compiled"]==count:
            out=d/(name+".so")
            cmd=[CXX,"-shared","-nostdlib","-Wl,-soname,"+name+".so,--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0",*crt_begin,*[x["object"] for x in rr],"-Wl,--no-as-needed",*[F/(x+".so") for x in deps],"-Wl,-rpath-link,"+str(F),*crt_end,"-o",out]
            rc=run(cmd,d/"link.log");r["link"]=rc
            if rc==0:
                import shutil
                shutil.copyfile(out,F/out.name);shutil.copyfile(A/out.name,O/out.name)
                for p,label in [(out,"candidate"),(O/out.name,"original")]:
                    q=subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",str(p)],text=True);(d/(label+".elf.txt")).write_text(q)
                r["bytes"]=out.stat().st_size;r["sha256"]=hashlib.sha256(out.read_bytes()).hexdigest()
    except Exception as ex:r["error"]=repr(ex)
    r["seconds"]=time.monotonic()-start;results.append(r);(E/"build-results.json").write_text(json.dumps(results,indent=2));print(name,r["compiled"],count,r["link"],flush=True)
# Strict local operations, not device IPC. A failed build cannot be called a runtime pass.
tests={
"libbinder":'''#include <binder/Parcel.h>
#include <binder/Binder.h>
#include <utils/StrongPointer.h>
#include <cstdio>
using namespace android;
class Local final: public BBinder {
protected:
 status_t onTransact(uint32_t code,const Parcel& data,Parcel* reply,uint32_t) override {
   if(code!=IBinder::FIRST_CALL_TRANSACTION)return UNKNOWN_TRANSACTION;
   int32_t value=0; if(data.readInt32(&value)!=NO_ERROR)return BAD_VALUE;
   return reply->writeInt32(value+1);
 }
};
int main(int argc,char**){
 Parcel p;if(p.writeInt32(26)||p.writeInt64(123456789))return 1;
 p.setDataPosition(0);if(p.readInt32()!=26||p.readInt64()!=123456789)return 2;
 int32_t v=0;if(p.readInt32(&v)==NO_ERROR)return 3;
 if(argc==1){puts("binder Parcel local roundtrip and bounds PASS");return 0;}
 Parcel in,out;if(in.writeInt32(41))return 4;sp<Local> local=new Local();
 if(local->transact(IBinder::FIRST_CALL_TRANSACTION,in,&out)!=NO_ERROR)return 5;
 out.setDataPosition(0);if(out.readInt32()!=42)return 6;
 puts("binder Parcel roundtrip, bounds, local BBinder transaction PASS");return 0;
}''',
"libhwbinder":'''#include <hwbinder/Parcel.h>
#include <cstdio>
int main(){android::hardware::Parcel p;if(p.writeInt32(26)||p.writeInt64(123456789))return 1;p.setDataPosition(0);if(p.readInt32()!=26||p.readInt64()!=123456789)return 2;puts("hwbinder Parcel local roundtrip PASS");return 0;}''',
"libhidlbase":'''#include <hidl/HidlSupport.h>
#include <cstdio>
#include <cstring>
int main(){android::hardware::hidl_string s("oreo");android::hardware::hidl_string t=s;if(t.size()!=4||strcmp(t.c_str(),"oreo"))return 1;puts("hidl_string local copy PASS");return 0;}''',
"libhardware":'''#include <hardware/hardware.h>
#include <cstdio>
int main(){const hw_module_t*m=nullptr;int rc=hw_get_module("apkc.nonexistent.module",&m);if(rc>=0||m)return 1;puts("missing HAL correctly rejected");return 0;}''',
"libsync":'''#include <android/sync.h>
#include <cerrno>
#include <cstdio>
int main(){errno=0;if(sync_wait(-1,0)!=-1||errno!=EINVAL)return 1;puts("libsync rejects invalid fence fd PASS");return 0;}''',
"libnativebridge":'''#include <nativebridge/native_bridge.h>
#include <cstdio>
int main(){if(android::NativeBridgeAvailable())return 1;if(android::NativeBridgeInitialized())return 2;puts("native bridge not loaded or initialized PASS");return 0;}'''
}
for r in results:
    if r["link"]!=0:continue
    name=r["name"];d=E/name;p=d/"probe.cpp";p.write_text(tests[name])
    cmd=[CXX,"-O0","-std=c++14","-fno-rtti","-fno-exceptions","-nostdinc++","-I"+str(T/"libcxx/include"),*flags,"-U__ANDROID_API__","-D__ANDROID_API__=10000","-I"+str(S/"libsync/include"),p,"-nostdlib++","-L"+str(O),"-Wl,-rpath-link,"+str(O),"-l:"+name+".so","-l:libutils.so","-l:libc++.so","-ldl","-o",d/"probe"]
    rc=run(cmd,d/"probe.link.log");r["probe_link"]=rc
    if rc==0:
        for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
            with (d/(label+".stdout")).open("w") as stdout,(d/(label+".stderr")).open("w") as stderr:
                r[label]=subprocess.run(["timeout","60","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(d/"probe")],stdout=stdout,stderr=stderr).returncode
        same=(d/"original.stdout").read_bytes()==(d/"candidate.stdout").read_bytes()
        trace=(d/"candidate.stderr").read_text()
        r["provider_path_seen"]=str(F/(name+".so")) in trace
        r["local"]="PASS" if r["original"]==r["candidate"]==0 and same and r["provider_path_seen"] and str(O)+"/" not in trace else "FAIL"
        if name=="libbinder":
            # A blocked oracle is not a passing transaction or a local success.
            ot=(d/"original.stderr").read_text()
            ct=(d/"candidate.stderr").read_text()
            def missing_binder(t):
                return bool(re.search(r'openat\([^\n]*"/dev/binder"[^\n]*errno=2\b',t)) and "Binder driver could not be opened" in t
            r["binder_device_exists"]=pathlib.Path("/dev/binder").exists()
            r["original_provider_path_seen"]=str(O/(name+".so")) in ot
            if (r["original"]!=0 and r["candidate"]!=0 and not r["binder_device_exists"]
                and r["original_provider_path_seen"] and r["provider_path_seen"]
                and str(O)+"/" not in ct and missing_binder(ot) and missing_binder(ct)):
                r["local"]="BLOCKED_KERNEL_DEVICE"
            # Keep the actual BBinder transaction as an independent diagnostic.
            # A missing kernel device blocks the operation; never treat abort as a functional pass.
            transaction={}
            for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
                with (d/(label+".transaction.stdout")).open("w") as stdout,(d/(label+".transaction.stderr")).open("w") as stderr:
                    transaction[label]=subprocess.run(["timeout","60","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(d/"probe"),"transaction"],stdout=stdout,stderr=stderr).returncode
            ot=(d/"original.transaction.stderr").read_text()
            ct=(d/"candidate.transaction.stderr").read_text()
            transaction["provider_path_seen"]=str(F/(name+".so")) in ct
            nofallback=transaction["provider_path_seen"] and str(O)+"/" not in ct
            same=(d/"original.transaction.stdout").read_bytes()==(d/"candidate.transaction.stdout").read_bytes()
            if transaction["original"]==transaction["candidate"]==0 and same and nofallback:
                transaction["status"]="PASS"
            elif transaction["original"]!=0 and transaction["candidate"]!=0 and nofallback and not r["binder_device_exists"] and str(O/(name+".so")) in ot and all(missing_binder(t) for t in (ot,ct)):
                transaction["status"]="BLOCKED_KERNEL_DEVICE"
            else:
                transaction["status"]="FAIL"
            r["bbinder_transaction"]=transaction
    (E/"build-results.json").write_text(json.dumps(results,indent=2))
    print(name,"compile",r["compiled"],"/",r["expected"],"link",r["link"],"local",r["local"],"transaction",r.get("bbinder_transaction",{}).get("status","NOT_TESTED"),flush=True)
if any(r["link"]!=0 or r["local"]!="PASS" or r.get("bbinder_transaction",{}).get("status")=="FAIL" for r in results):raise SystemExit(1)


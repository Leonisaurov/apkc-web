#!/usr/bin/env python3
"""Actual Rect math, window ABI fixture, CPU ETC1 and no-context EGL checks.
The window fixture supplies explicit query callbacks; this does not exercise a real window server."""
import os,pathlib,subprocess,shlex,json
T=pathlib.Path(os.environ["T"]);E=pathlib.Path(os.environ["E"])/"graphics-operations";E.mkdir(exist_ok=True)
N=pathlib.Path(os.environ["N"]);V=T/"frameworks-native";S=T/"system-core";B=pathlib.Path(os.environ["B"])
F=T/"free-root/system/lib64";O=T/"root/system/lib64"
CXX=str(N/"aarch64-linux-android26-clang++")
flags=["-O0","-std=gnu++14","-fno-rtti","-fno-exceptions","-nostdinc++","-I"+str(T/"libcxx/include"),"-U__ANDROID_API__","-D__ANDROID_API__=10000","-D_GNU_SOURCE"]+["-I"+str(p) for p in [V/"include",V/"libs/nativewindow/include",V/"libs/arect/include",V/"libs/math/include",V/"opengl/include",V/"libs/ui/include",S/"include",S/"libsystem/include",S/"libutils/include",S/"libcutils/include",S/"liblog/include",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi"]]
common=r'''#include <cstdio>
#include <cstring>
#include <dlfcn.h>
static bool provider(const char*symbol,const char*root,const char*name){
 void*f=dlsym(RTLD_DEFAULT,symbol);Dl_info i{};
 if(!f||!dladdr(f,&i)||!i.dli_fname||!strstr(i.dli_fname,root)||!strstr(i.dli_fname,name))return false;
 fprintf(stderr,"provider=%s\n",i.dli_fname);return true;
}
'''
probes={
"libui":(r'''#include <ui/Rect.h>
#include <ui/Region.h>
using namespace android;
''',r'''Rect a(1,2,33,66),b(10,20,40,50),out;
if(!a.intersect(b,&out)||out.left!=10||out.top!=20||out.right!=33||out.bottom!=50)return 2;
out.offsetBy(2,-3);if(out.left!=12||out.top!=17||out.right!=35||out.bottom!=47)return 3;
Region r(out);Rect q=r.getBounds();if(q.left!=12||q.top!=17||q.right!=35||q.bottom!=47)return 4;
Rect disjoint(100,100,110,110);if(a.intersect(disjoint,&out))return 5;
if(!provider("_ZNK7android4Rect9intersectERKS0_PS0_",argv[1],"libui.so"))return 6;
printf("intersection translated bounds=%d,%d,%d,%d; disjoint=false\n",q.left,q.top,q.right,q.bottom);
''',["libui","libutils","liblog"]),
"libnativewindow":(r'''#include <android/native_window.h>
#include <system/window.h>
#include <cerrno>
static int refs=0;static bool fail_query=false;
static void inc(android_native_base_t*){++refs;}
static void dec(android_native_base_t*){--refs;}
static int query(const ANativeWindow*,int what,int*value){
 if(fail_query)return -EINVAL;
 switch(what){case NATIVE_WINDOW_WIDTH:*value=320;return 0;case NATIVE_WINDOW_HEIGHT:*value=240;return 0;case NATIVE_WINDOW_FORMAT:*value=1;return 0;default:return -EINVAL;}
}
''',r'''ANativeWindow w;w.common.incRef=inc;w.common.decRef=dec;w.query=query;
ANativeWindow_acquire(&w);ANativeWindow_acquire(&w);if(refs!=2)return 2;
ANativeWindow_release(&w);ANativeWindow_release(&w);if(refs!=0)return 3;
int width=ANativeWindow_getWidth(&w),height=ANativeWindow_getHeight(&w),format=ANativeWindow_getFormat(&w);
if(width!=320||height!=240||format!=1)return 4;
fail_query=true;if(ANativeWindow_getWidth(&w)!=-EINVAL)return 5;
if(!provider("ANativeWindow_getWidth",argv[1],"libnativewindow.so"))return 6;
printf("query=%dx%d format=%d refs=%d invalid-query=%d\n",width,height,format,refs,-EINVAL);
''',["libnativewindow","libui","libutils"]),
"libETC1":(r'''#include <ETC1/etc1.h>
''',r'''etc1_byte input[48],encoded[8],decoded[48];
for(int i=0;i<16;i++){input[i*3]=192;input[i*3+1]=96;input[i*3+2]=32;}
etc1_encode_block(input,0xffff,encoded);etc1_decode_block(encoded,decoded);
for(int i=0;i<48;i++){int d=int(input[i])-int(decoded[i]);if(d<-24||d>24)return 2;}
if(!provider("etc1_encode_block",argv[1],"libETC1.so"))return 3;
printf("encoded=");for(auto x:encoded)printf("%02x",x);printf(" decoded=");for(auto x:decoded)printf("%02x",x);puts("");
''',["libETC1"]),
"libEGL":(r'''#include <EGL/egl.h>
''',r'''if(eglGetCurrentContext()!=EGL_NO_CONTEXT||eglGetCurrentDisplay()!=EGL_NO_DISPLAY||eglGetCurrentSurface(EGL_DRAW)!=EGL_NO_SURFACE)return 2;
EGLint e=eglGetError();if(e!=EGL_SUCCESS)return 3;
if(!provider("eglGetCurrentContext",argv[1],"libEGL.so"))return 4;
printf("no current context, display or surface; EGL error=0x%x\n",e);
''',["libEGL"])}
results=[]
for name,(header,body,libs) in probes.items():
 d=E/name;d.mkdir(exist_ok=True);r={"name":name,"status":"SKIP_NOT_BUILT"}
 if all((F/(x+".so")).is_file() for x in libs) and all((O/(x+".so")).is_file() for x in libs):
    p=d/"probe.cpp";p.write_text(header+common+"int main(int argc,char**argv){if(argc!=2)return 1;\n"+body+"\nreturn 0;}\n")
    cmd=[CXX,*flags,p,"-nostdlib++","-L"+str(O),"-Wl,-rpath-link,"+str(O),*["-l:"+x+".so" for x in libs],"-l:libc++.so","-ldl","-o",d/"probe"]
    q=subprocess.run(list(map(str,cmd)),text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(d/"link.log").write_text(shlex.join(map(str,cmd))+"\n"+q.stdout);r["link"]=q.returncode;r["status"]="FAIL"
    if q.returncode==0:
        for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
            with (d/(label+".stdout")).open("w") as stdout,(d/(label+".stderr")).open("w") as stderr:
                r[label]=subprocess.run(["timeout","30","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(d/"probe"),str(lib)],stdout=stdout,stderr=stderr).returncode
        trace=(d/"candidate.stderr").read_text()
        r["status"]="PASS" if r["original"]==r["candidate"]==0 and (d/"original.stdout").read_bytes()==(d/"candidate.stdout").read_bytes() and "provider="+str(F)+"/"+name+".so" in trace and str(O)+"/" not in trace else "FAIL"
 results.append(r);(E/"results.json").write_text(json.dumps(results,indent=2))
 print(r,flush=True)
if any(r["status"]!="PASS" for r in results):raise SystemExit(1)

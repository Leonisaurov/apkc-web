#!/usr/bin/env python3
"""ICU 58.2 Android source modules, not host configure binaries. Data from the pinned source tree
is used as a test input, not represented as regenerated or included in the release package."""
import os,pathlib,subprocess,json,re,hashlib,shlex,time,concurrent.futures,shutil
T=pathlib.Path(os.environ["T"]); E=pathlib.Path(os.environ["E"])/"icu-target"; E.mkdir(exist_ok=True)
B=pathlib.Path(os.environ["B"]);N=pathlib.Path(os.environ["N"]);S=T/"system-core"; I=T/"icu"/"icu4c/source";C=pathlib.Path(os.environ["E"])/"crt-l64"
F=T/"free-root/system/lib64";O=T/"root/system/lib64"; A=T/"api26/extracted/lib64"
assert subprocess.check_output(["git","-C",str(T/"icu"),"rev-parse","HEAD"],text=True).strip()=="5a7277ae7a36f0c1de69a3b9de55eec43f55265f"
assert json.loads((C/"results.json").read_text())[-1]["status"]=="PASS"
crt_begin=[C/"crtbegin_so.c.o",C/"crtbrand.S.o"];crt_end=[C/"crtend_so.S.o"]
CC=str(N/"aarch64-linux-android26-clang");CXX=CC+"++"
builtins=pathlib.Path(subprocess.check_output([CC,"-print-libgcc-file-name"],text=True).strip());assert builtins.is_file()
flags=["-O3","-g0","-fPIC","-march=armv8-a","-mno-outline-atomics","-fvisibility=hidden","-fcommon","-ffunction-sections","-fdata-sections","-D_REENTRANT","-DPIC","-D_GNU_SOURCE","-Wno-error","-ffile-prefix-map="+str(T)+"=/apkc/aosp"]+["-I"+str(p) for p in [I/"common",I/"i18n",B/"libc",B/"libc/include",B/"libc/arch-arm64/include",B/"libc/kernel/uapi",B/"libc/kernel/uapi/asm-arm64",B/"libc/kernel/android/uapi"]]
def run(cmd,log):
    p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def select(root,name):
    s=(root/"Android.bp").read_text();m=re.search(r'name:\s*"'+name+r'_defaults"\s*,',s);assert m
    block=s[m.end():].split("\n}",1)[0];m=re.search(r'\bsrcs:\s*\[(.*?)\]',block,re.S);assert m
    names=re.findall(r'"([^"]+)"',m.group(1));assert names and len(names)==len(set(names))
    fs=[root/n for n in names];assert all(f.is_file() for f in fs);return fs
common=select(I/"common","libicuuc")
assert 'static_libs: ["libicuuc_stubdata"]' in (I/"common/Android.bp").read_text()
assert 'srcs: ["stubdata/stubdata.c"]' in (I/"Android.bp").read_text()
common.append(I/"stubdata/stubdata.c")
i18n=select(I/"i18n","libicui18n")
data=I/"stubdata/icudt58l.dat";assert data.is_file()
(E/"data-provenance.json").write_text(json.dumps({"path":str(data.relative_to(T/"icu")),"sha256":sha(data),"bytes":data.stat().st_size,"regenerated":False,"source_commit":"5a7277ae7a36f0c1de69a3b9de55eec43f55265f"},indent=2))
results=[]
for name,fs,macro,deps in [("libicuuc",common,"U_COMMON_IMPLEMENTATION",["libc++","libc","libdl","libm"]),("libicui18n",i18n,"U_I18N_IMPLEMENTATION",["libicuuc","libc++","libc","libdl","libm"])]:
    d=E/name;d.mkdir(exist_ok=True);start=time.monotonic()
    def one(item):
        i,p=item;out=d/(str(i)+".o");cpp=p.suffix==".cpp"
        opts=["-std=gnu++14","-nostdinc++","-frtti","-fno-exceptions","-U__ANDROID_API__","-D__ANDROID_API__=10000","-I"+str(T/"libcxx/include")] if cpp else ["-std=gnu99"]
        rc=run([CXX if cpp else CC,*opts,*flags,"-D"+macro,"-c",p,"-o",out],d/(str(i)+".log"));return {"source":str(p.relative_to(I)),"object":str(out),"status":rc}
    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:rr=list(pool.map(one,enumerate(fs)))
    r={"name":name,"compiled":sum(x["status"]==0 for x in rr),"expected":len(fs),"objects":rr,"link":"SKIP","functional":"SKIP"}
    if r["compiled"]==len(fs) and all((F/(x+".so")).is_file() for x in deps):
        out=d/(name+".so")
        r["link"]=run([CXX,"-shared","-nostdlib","-Wl,-soname,"+out.name+",--no-undefined,-z,relro,-z,now,-z,noexecstack,--error-limit=0",*crt_begin,*[x["object"] for x in rr],builtins,"-Wl,--exclude-libs,"+builtins.name,"-Wl,--no-as-needed",*[F/(x+".so") for x in deps],"-Wl,-rpath-link,"+str(F),*crt_end,"-o",out],d/"link.log")
        if r["link"]==0:
            shutil.copyfile(out,F/out.name);shutil.copyfile(A/out.name,O/out.name)
            for p,label in [(out,"candidate"),(O/out.name,"original")]:
                (d/(label+".elf.txt")).write_text(subprocess.check_output(["readelf","-h","-dW","-rW","--dyn-syms","--version-info",str(p)],text=True))
            r["bytes"]=out.stat().st_size;r["sha256"]=sha(out)
    r["seconds"]=time.monotonic()-start;results.append(r);(E/"results.json").write_text(json.dumps(results,indent=2));print(name,r["compiled"],len(fs),r["link"],flush=True)
# Explicitly load the same tracked ICU data in oracle and candidate.
p=E/"probe.c";p.write_text(r'''#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <dlfcn.h>
#include <unicode/udata.h>
#include <unicode/uclean.h>
#include <unicode/ustring.h>
#include <unicode/unorm2.h>
#include <unicode/ucol.h>
#include <unicode/unum.h>
#include <unicode/uregex.h>
static int provider(void*f,const char*path){Dl_info i;if(!dladdr(f,&i)||!i.dli_fname||!strstr(i.dli_fname,path))return 0;fprintf(stderr,"provider=%s\n",i.dli_fname);return 1;}
int main(int argc,char**argv){
 if(argc!=3)return 1;FILE*f=fopen(argv[1],"rb");if(!f)return 2;
 if(fseek(f,0,SEEK_END))return 3;long size=ftell(f);if(size<=0||fseek(f,0,SEEK_SET))return 4;
 void*data=malloc(size);if(!data||fread(data,1,size,f)!=(size_t)size)return 5;fclose(f);
 UErrorCode e=U_ZERO_ERROR;udata_setCommonData(data,&e);u_init(&e);if(U_FAILURE(e))return 6;
 UChar raw[]={0x65,0x301};UChar norm[16];const UNormalizer2*n=unorm2_getNFCInstance(&e);int len=unorm2_normalize(n,raw,2,norm,16,&e);
 if(U_FAILURE(e)||len!=1||norm[0]!=0xe9)return 7;
 UChar input[]={0x00df};UChar upper[16];len=u_strToUpper(upper,16,input,1,"de",&e);
 if(U_FAILURE(e)||len!=2||upper[0]!=0x53||upper[1]!=0x53)return 8;
 printf("NFC=%04x upper=%04x,%04x\n",norm[0],upper[0],upper[1]);
 UCollator*c=ucol_open("es",&e);UChar a[]={0x61},b[]={0x62};if(U_FAILURE(e)||ucol_strcoll(c,a,1,b,1)!=UCOL_LESS)return 9;ucol_close(c);
 UNumberFormat*fmt=unum_open(UNUM_DECIMAL,0,0,"en_US",0,&e);UChar out[64];len=unum_formatInt64(fmt,12345,out,64,0,&e);if(U_FAILURE(e)||len!=6)return 10;unum_close(fmt);
 char buf[128];int bytes=0;u_strToUTF8(buf,128,&bytes,out,len,&e);if(U_FAILURE(e)||strcmp(buf,"12,345"))return 11;
 UChar pat[]={0x61,0x2b};UChar text[]={0x61,0x61,0x61};URegularExpression*r=uregex_open(pat,2,0,0,&e);uregex_setText(r,text,3,&e);if(U_FAILURE(e)||!uregex_matches(r,0,&e))return 12;uregex_close(r);
 printf("collation=less number=%s regex=match\n",buf);
 if(!provider((void*)unorm2_getNFCInstance,argv[2])||!provider((void*)ucol_open,argv[2]))return 13;
 u_cleanup();free(data);return 0;
}''')
if all(r["link"]==0 for r in results):
    rc=run([CC,"-D_GNU_SOURCE","-I"+str(I/"common"),"-I"+str(I/"i18n"),p,"-L"+str(O),"-Wl,-rpath-link,"+str(O),"-l:libicuuc.so","-l:libicui18n.so","-ldl","-o",E/"probe"],E/"probe.link.log")
    if rc==0:
        exits={}
        for root,lib,label in [(T/"root",O,"original"),(T/"free-root",F,"candidate")]:
            with (E/(label+".stdout")).open("w") as stdout,(E/(label+".stderr")).open("w") as stderr:
                exits[label]=subprocess.run(["timeout","60","qemu-aarch64","-strace","-L",str(root),"-E","LD_LIBRARY_PATH="+str(lib),str(E/"probe"),str(data),str(lib)],stdout=stdout,stderr=stderr).returncode
        trace=(E/"candidate.stderr").read_text();same=(E/"original.stdout").read_bytes()==(E/"candidate.stdout").read_bytes()
        ok=all(v==0 for v in exits.values()) and same and str(O)+"/" not in trace and all("provider="+str(F)+"/"+r["name"]+".so" in trace for r in results)
        for r in results:r["functional"]="PASS" if ok else "FAIL";r["exits"]=exits
(E/"results.json").write_text(json.dumps(results,indent=2))
if any(r["link"]!=0 or r["functional"]!="PASS" for r in results):raise SystemExit(1)

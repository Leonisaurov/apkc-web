#!/usr/bin/env python3
"""Build original Android Oreo surfaceflinger executable, no runtime substitutions."""
import os,pathlib as pl,subprocess as sp,shlex,re,json,hashlib,shutil
T=pl.Path(os.environ['T']);E=pl.Path('evidence').resolve();F=T/'profile/lib';P=pl.Path('linked').resolve()
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
report={};save=lambda:(E/'result.json').write_text(json.dumps(report,indent=2))
def run(cmd,name):
    cmd=list(map(str,cmd));r=sp.run(cmd,stdout=sp.PIPE,stderr=sp.STDOUT,text=True)
    (E/name).write_text(shlex.join(cmd)+'\n'+r.stdout)
    print(name,r.returncode,flush=True)
    if r.returncode: print(r.stdout[-12000:],flush=True)
    return r.returncode
p=json.loads((F.parent/'profile.json').read_text());assert len(p['libraries'])==60
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
r=json.loads((P/'result.json').read_text());assert r['surfaceflinger_link']==0 and r['coverage']['covered']==592
extras=T/'extra-providers';extras.mkdir()
sf=P/'libsurfaceflinger/libsurfaceflinger.so'
assert sha(sf)==r['surfaceflinger_sha256']=='7245c1371f7c5a63ee337b03447c3cacb9cf01edce8d0aafab0c2d5b17da9ae0'
shutil.copyfile(sf,extras/sf.name)
for key,n in [('fmq','libfmq'),('vulkan','libvulkan'),('displayservice','libdisplayservicehidl')]:
    src=P/n/(n+'.so');assert r[key]['strict_link']==0 and sha(src)==r[key]['sha256']
    shutil.copyfile(src,extras/src.name)
for folder in ['composer','framework']:
    q=pl.Path(folder)
    for row in json.loads((q/'result.json').read_text()):
        n=row['name'];src=q/n/(n+'.so');assert row['strict_link']==0 and sha(src)==row['sha256']
        shutil.copyfile(src,extras/src.name)
q=pl.Path('protobuf');pr=json.loads((q/'result.json').read_text())
for n,key in [('libprotobuf-cpp-lite.so','sha256'),('trace.pb.o','trace_object_sha256')]:
    src=q/n;assert sha(src)==pr[key];shutil.copyfile(src,extras/n)
N=T/'native';B=T/'bionic';R=N/'services/surfaceflinger';A=T/'art/sigchainlib'
mk=(R/'Android.mk').read_text();mod=mk.split('# build surfaceflinger\'s executable',1)[1].split('include $(BUILD_EXECUTABLE)',1)[0].replace(chr(92)+'\n',' ')
def decl(key):
    return re.search(r'^LOCAL_'+key+r'\s*:=\s*(.*)$',mod,re.M).group(1).split()
assert decl('SRC_FILES')==['main_surfaceflinger.cpp'] and decl('WHOLE_STATIC_LIBRARIES')==['libsigchain'] and decl('STATIC_LIBRARIES')==['libtrace_proto']
assert sha(R/'main_surfaceflinger.cpp')==sha(pl.Path('sf/sources/main_surfaceflinger.cpp'))
shutil.copyfile(R/'main_surfaceflinger.cpp',E/'main_surfaceflinger.cpp')
shutil.copyfile(R/'Android.mk',E/'Android.mk')
# Reproduce the exact successful SurfaceFlinger compile flags, rebasing only scratch directories.
cmd=shlex.split(pl.Path('sf/0.compile.log').read_text().splitlines()[0])
oldbase=cmd[0].split('/android-ndk-',1)[0]
oldwd=next(x[2:].split('/proto/generated')[0] for x in cmd if x.startswith('-I') and x.endswith('/proto/generated'))
args=[x.replace(oldbase,str(T)).replace(oldwd,str(pl.Path.cwd())) for x in cmd[1:cmd.index('-c')]]
cc=T/'android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang++'
main=E/'main.o';rc=run([cc,*args,'-I'+str(N/'services/displayservice/include'),'-c',R/'main_surfaceflinger.cpp','-o',main],'main.compile.log')
report['main_compile']=rc;save();assert rc==0
# ART sigchain is the declared whole-static library; use original source and original export map.
for f in A.iterdir():
    if f.is_file() and f.suffix in ['.cc','.h','.txt','.bp','.mk']:shutil.copyfile(f,E/('sigchain-'+f.name))
spec='\n'.join(x.read_text() for x in [A/'Android.mk',A/'Android.bp'] if x.is_file())
assert 'libsigchain' in spec and 'sigchain.cc' in spec
assert (A/'version-script64.txt').is_file()
sig=E/'sigchain.o'
rc=run([cc,*args,'-I'+str(A),'-I'+str(T/'art/runtime'),'-I'+str(T/'art'),'-DART_TARGET_ANDROID','-c',A/'sigchain.cc','-o',sig],'sigchain.compile.log')
report['sigchain_compile']=rc;save();assert rc==0
# Compile the three original Oreo ARM64 executable CRT units, not NDK binary CRTs.
crtflags=['-O2','-g0','-fPIC','-march=armv8-a','-mno-outline-atomics','-fno-stack-protector','-DPLATFORM_SDK_VERSION=26']+['-I'+str(B/x) for x in ['libc/include','libc/arch-arm64/include','libc/kernel/uapi','libc/kernel/uapi/asm-arm64','libc/kernel/android/uapi']]
crt=[]
for rel in ['arch-arm64/bionic/crtbegin.c','arch-common/bionic/crtbrand.S','arch-common/bionic/crtend.S']:
    src=B/'libc'/rel;obj=E/(src.name+'.o');shutil.copyfile(src,E/src.name)
    rc=run([cc.parent/'aarch64-linux-android26-clang',*crtflags,'-c',src,'-o',obj],src.name+'.log')
    crt.append({'source':rel,'sha256':sha(src),'exit':rc,'object':obj.name});report['crt']=crt;save();assert rc==0
deps=list(dict.fromkeys(decl('SHARED_LIBRARIES')+['libc++','libc','libm','libdl','libprotobuf-cpp-lite']))
libs=[(F if (F/(n+'.so')).is_file() else extras)/(n+'.so') for n in deps]
assert all(x.is_file() for x in libs)
builtins=sp.check_output([cc,'-print-libgcc-file-name'],text=True).strip()
trace_archive=E/'libtrace_proto.a'
assert run([cc.parent/'llvm-ar','rcs',trace_archive,extras/'trace.pb.o'],'trace.archive.log')==0
out=E/'surfaceflinger'
rc=run([cc,'-nostdlib','-pie','-Wl,--no-undefined,--export-dynamic,--hash-style=sysv,-z,relro,-z,now,-z,noexecstack,--dynamic-linker,/system/bin/linker64','-Wl,--version-script,'+str(A/'version-script64.txt'),E/'crtbegin.c.o',E/'crtbrand.S.o',main,sig,trace_archive,builtins,'-Wl,--exclude-libs,'+pl.Path(builtins).name,'-Wl,--no-as-needed',*libs,'-Wl,-rpath-link,'+str(F),'-Wl,-rpath-link,'+str(extras),E/'crtend.S.o','-o',out],'daemon.link.log')
report['strict_link']=rc;report['runtime']='NOT_TESTED';save();assert rc==0
elf=sp.check_output(['readelf','-h','-lW','-dW','--dyn-syms','-W',out],text=True);(E/'daemon.elf.txt').write_text(elf)
assert 'AArch64' in elf and '/system/bin/linker64' in elf
report['sha256']=sha(out);report['needed']=re.findall(r'\(NEEDED\).*?\[(.*?)\]',elf)
report['sf_sha256']=sha(sf);report['source_sha256']=sha(R/'main_surfaceflinger.cpp');report['art_commit']=(E/'art.commit').read_text().strip()
save();print(json.dumps(report,indent=2))
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]

#!/usr/bin/env python3
"""Strict source-built Composer and Power HIDL DSOs, against unchanged 60r."""
import pathlib,os,json,hashlib,re,subprocess,shlex,shutil,concurrent.futures
T=pathlib.Path(os.environ['T']);E=pathlib.Path('evidence').resolve()
F=T/'profile/lib';G=pathlib.Path('hidl/generated').resolve();C=pathlib.Path('crt/crt-l64').resolve()
B=T/'bionic';S=T/'core';H=T/'libhidl';I=T/'interfaces'
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
assert (G.parent/'status').read_text().strip()=='PASS'
for line in (G.parent/'generated.sha256').read_text().splitlines():
    h,p=line.split(maxsplit=1);assert sha(G/p.lstrip('*').removeprefix('./'))==h
p=json.loads((F.parent/'profile.json').read_text());assert len(p['libraries'])==60
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
assert json.loads((C/'results.json').read_text())[-1]['status']=='PASS'
cc=T/'android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang++'
builtins=pathlib.Path(subprocess.check_output([cc,'-print-libgcc-file-name'],text=True).strip())
inc=[G,H/'base/include',H/'transport/include',T/'libhwbinder/include',S/'base/include',S/'include',S/'libutils/include',S/'liblog/include',S/'libcutils/include',S/'libsystem/include',B/'libc',B/'libc/include',B/'libc/arch-arm64/include',B/'libc/kernel/uapi',B/'libc/kernel/uapi/asm-arm64',B/'libc/kernel/android/uapi']
flags=['-O2','-g0','-fPIC','-march=armv8-a','-mno-outline-atomics','-fcommon','-ffunction-sections','-fdata-sections','-D_GNU_SOURCE','-DPLATFORM_SDK_VERSION=26','-DLIBHIDL_TARGET_DEBUGGABLE','-Wno-error','-std=gnu++14','-nostdinc++','-fno-rtti','-fno-exceptions','-U__ANDROID_API__','-D__ANDROID_API__=10000','-I'+str(T/'libcxx/include'),'-include','atomic','-include','memory']+['-I'+str(x) for x in inc]
def run(cmd,log):
    cmd=list(map(str,cmd));r=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(cmd)+'\n'+r.stdout);return r.returncode
results=[]
for sub,version in [('graphics/composer','2.1'),('power','1.0')]:
    name='android.hardware.'+sub.replace('/','.')+'@'+version
    d=E/name;d.mkdir()
    bp=I/sub/version/'Android.bp';shutil.copyfile(bp,d/'Android.bp')
    spec=bp.read_text()
    sources=sorted((G/'android/hardware'/sub/version).glob('*.cpp'))
    assert len(sources)>0 and all(str(x.relative_to(G)) in spec for x in sources),sources
    deps=['libc++','libc','libcutils','libdl','libhidlbase','libhwbinder','liblog','libm','libutils','libhidltransport','android.hidl.base@1.0']
    if sub=='graphics/composer':deps+=['android.hardware.graphics.common@1.0']
    def one(item):
        i,src=item;obj=d/(str(i)+'.o')
        rc=run([cc,*flags,'-c',src,'-o',obj],d/(str(i)+'.compile.log'))
        return {'source':str(src.relative_to(G)),'source_sha256':sha(src),'object':obj.name,'exit':rc,'sha256':sha(obj) if rc==0 else None}
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rows=list(pool.map(one,enumerate(sources)))
    report={'name':name,'units':rows,'compiled':sum(r['exit']==0 for r in rows),'strict_link':'NOT_TESTED','runtime':'NOT_TESTED'}
    if report['compiled']==len(rows):
        out=d/(name+'.so')
        report['strict_link']=run([cc,'-shared','-nostdlib','-Wl,-soname,'+out.name+',--no-undefined,-z,relro,-z,now,-z,noexecstack,--hash-style=sysv',C/'crtbegin_so.c.o',C/'crtbrand.S.o',*[d/r['object'] for r in rows],builtins,'-Wl,--exclude-libs,'+builtins.name,'-Wl,--no-as-needed',*[F/(n+'.so') for n in deps],'-Wl,-rpath-link,'+str(F),C/'crtend_so.S.o','-o',out],d/'link.log')
        if report['strict_link']==0:
            elf=subprocess.check_output(['readelf','-h','-dW','--dyn-syms','-W',out],text=True);(d/'candidate.elf.txt').write_text(elf)
            assert 'AArch64' in elf
            needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',elf);assert set(needed)<=set(n+'.so' for n in deps)
            report.update(sha256=sha(out),needed=needed)
    results.append(report)
    (E/'result.json').write_text(json.dumps(results,indent=2))
    print(name,report['compiled'],len(rows),report['strict_link'],flush=True)
assert all(r['strict_link']==0 for r in results),results

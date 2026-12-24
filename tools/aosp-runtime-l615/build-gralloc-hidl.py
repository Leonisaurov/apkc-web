#!/usr/bin/env python3
"""Build the six original Oreo gralloc HIDL implementation units with reconstructed DSOs."""
import pathlib, os, re, json, hashlib, subprocess, shlex, shutil
T=pathlib.Path(os.environ['T']); E=pathlib.Path('evidence').resolve(); E.mkdir(exist_ok=True)
P=T/'profile'; F=P/'lib'; G=pathlib.Path('hidl/generated').resolve()
C=pathlib.Path('crt/crt-l64').resolve()
S=T/'core'; B=T/'bionic'; H=T/'libhidl'; I=T/'interfaces'
sha=lambda p: hashlib.sha256(p.read_bytes()).hexdigest()
assert (G.parent/'status').read_text().strip()=='PASS'
for line in (G.parent/'generated.sha256').read_text().splitlines():
    h,p=line.split(maxsplit=1); assert sha(G/p.lstrip('*').removeprefix('./'))==h
p=json.loads((P/'profile.json').read_text());assert len(p['libraries'])==60
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
assert json.loads((C/'results.json').read_text())[-1]['status']=='PASS'
cc=T/'android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang++'
builtins=pathlib.Path(subprocess.check_output([cc,'-print-libgcc-file-name'],text=True).strip())
inc=[G,H/'base/include',H/'transport/include',T/'libhwbinder/include',S/'base/include',S/'include',S/'libutils/include',S/'liblog/include',S/'libcutils/include',S/'libsystem/include',S/'libsync/include',T/'hardware/include',I/'graphics/mapper/2.0/default',B/'libc',B/'libc/include',B/'libc/arch-arm64/include',B/'libc/kernel/uapi',B/'libc/kernel/uapi/asm-arm64',B/'libc/kernel/android/uapi']
flags=['-O2','-g0','-fPIC','-march=armv8-a','-mno-outline-atomics','-fcommon','-ffunction-sections','-fdata-sections','-D_GNU_SOURCE','-DPLATFORM_SDK_VERSION=26','-D__STDC_CONSTANT_MACROS','-D__STDC_FORMAT_MACROS','-D__STDC_LIMIT_MACROS','-Wno-error','-std=gnu++14','-nostdinc++','-fno-rtti','-fno-exceptions','-U__ANDROID_API__','-D__ANDROID_API__=10000','-I'+str(T/'libcxx/include'),'-include','atomic','-include','memory']+['-I'+str(x) for x in inc]
def run(cmd,log):
    cmd=list(map(str,cmd));r=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(cmd)+'\n'+r.stdout);return r.returncode
rows=[]
for kind in ('mapper','allocator'):
    name=f'android.hardware.graphics.{kind}@2.0-impl'
    root=I/'graphics'/kind/'2.0/default';bp=(root/'Android.bp').read_text()
    block=bp.split('name: "'+name+'"',1)[1].split('\n}',1)[0]
    def array(k):return re.findall(r'"([^"]+)"',re.search(r'\b'+k+r':\s*\[(.*?)\]',block,re.S).group(1))
    sources=array('srcs');deps=list(dict.fromkeys(array('shared_libs')+['android.hardware.graphics.common@1.0','android.hidl.base@1.0','libc++','libc','libdl','libm','libhwbinder']))
    if kind=='allocator':deps.append('android.hardware.graphics.mapper@2.0')
    assert len(sources)==3 and all((root/n).is_file() for n in sources)
    d=E/name;d.mkdir(exist_ok=True);shutil.copyfile(root/'Android.bp',d/'Android.bp')
    r={'name':name,'source_commit':(E/'interfaces.commit').read_text().strip(),'objects':[],'link':'NOT_TESTED'}
    for i,n in enumerate(sources):
        src=root/n;obj=d/(str(i)+'.o');shutil.copyfile(src,d/n)
        rc=run([cc,*flags,'-c',src,'-o',obj],d/(str(i)+'.compile.log'))
        r['objects'].append({'source':n,'source_sha256':sha(src),'exit':rc,'object':str(obj.name),'sha256':sha(obj) if rc==0 else None})
    rows.append(r)
    if all(x['exit']==0 for x in r['objects']):
        out=d/(name+'.so')
        cmd=[cc,'-shared','-nostdlib','-Wl,-soname,'+out.name+',--no-undefined,-z,relro,-z,now,-z,noexecstack,--hash-style=sysv',C/'crtbegin_so.c.o',C/'crtbrand.S.o',*[d/x['object'] for x in r['objects']],builtins,'-Wl,--exclude-libs,'+builtins.name,'-Wl,--no-as-needed',*[F/(n+'.so') for n in deps],'-Wl,-rpath-link,'+str(F),C/'crtend_so.S.o','-o',out]
        r['link']=run(cmd,d/'link.log')
        if r['link']==0:
            elf=subprocess.check_output(['readelf','-h','-dW','--dyn-syms','-W',out],text=True);(d/'candidate.elf.txt').write_text(elf)
            assert 'AArch64' in elf and f'HIDL_FETCH_I{kind.capitalize()}' in elf
            needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',elf)
            assert set(needed)<=set(n+'.so' for n in deps)
            r.update(sha256=sha(out),needed=needed)
    (E/'result.json').write_text(json.dumps({'modules':rows,'classification':'source build and strict ELF link only; no service registration or runtime claimed'},indent=2))
    print(name,'compiled',sum(x['exit']==0 for x in r['objects']),'/3','link',r['link'],flush=True)
assert all(r['link']==0 for r in rows),rows

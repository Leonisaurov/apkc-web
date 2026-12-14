#!/usr/bin/env python3
"""Strict source-built framework DisplayService and VR Composer HIDL DSOs."""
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
# Verify the framework interface build declarations against the pinned git index.
A=G.parent/'framework-interfaces'
pin='e2d38b281b9dd7e72621d21a070cf226fb8ba694'
assert (A/'commit.txt').read_text().strip()==pin
index={}
for line in (A/'index.txt').read_text().splitlines():
    meta,path=line.split('\t',1)
    mode,blob,stage=meta.split()
    assert stage=='0'
    index[path]=blob
def verified_spec(sub,version):
    rel=f'{sub}/{version}/Android.bp'
    data=(A/rel).read_bytes()
    assert hashlib.sha1(b'blob '+str(len(data)).encode()+b'\0'+data).hexdigest()==index[rel]
    return A/rel,data.decode()
# Reuse the already strict-linked L6.27 provider only if its generated
# source bytes match L6.29. Never add unverified libraries to the stable profile.
X=pathlib.Path('composer').resolve()
D=T/'extra-providers';D.mkdir()
provider_rows=json.loads((X/'result.json').read_text())
composer=next(x for x in provider_rows if x['name']=='android.hardware.graphics.composer@2.1')
assert composer['strict_link']==0 and composer['compiled']==4==len(composer['units'])
assert all(x['exit']==0 and sha(G/x['source'])==x['source_sha256'] for x in composer['units'])
provider=X/composer['name']/(composer['name']+'.so')
assert sha(provider)==composer['sha256']
assert 'AArch64' in subprocess.check_output(['readelf','-h',provider],text=True)
shutil.copyfile(provider,D/provider.name)
(E/'reused-providers.json').write_text(json.dumps([{'artifact_run':49240555926,'name':provider.name,'sha256':sha(provider),'generated_sources_match':True}],indent=2))
(E/'framework-interfaces.commit').write_text(pin+'\n')
def resolve(n):
    name=n+'.so'
    matches=[root/name for root in [F,D] if (root/name).is_file()]
    assert len(matches)==1,(name,matches)
    return matches[0]
def block(spec,name,kind):
    pattern=r'(?m)^'+re.escape(kind)+r'\s*\{\s*\n\s*name:\s*"'+re.escape(name)+r'"\s*,(.*?)^\}'
    match=re.search(pattern,spec,re.S|re.M)
    assert match,(name,kind)
    return match.group(1)
def array(s,key):
    match=re.search(r'\b'+re.escape(key)+r':\s*\[(.*?)\]',s,re.S)
    assert match,key
    return re.findall(r'"([^"]+)"',match.group(1))
results=[]
for sub,version,expected in [('displayservice','1.0',4),('vr/composer','1.0',1)]:
    name='android.frameworks.'+sub.replace('/','.')+'@'+version
    d=E/name;d.mkdir()
    bp,spec=verified_spec(sub,version);shutil.copyfile(bp,d/'Android.bp')
    names=array(block(spec,name+'_genc++','genrule'),'out')
    sources=[G/n for n in names]
    assert len(sources)==expected and len(set(sources))==expected
    assert set(sources)==set((G/'android/frameworks'/sub/version).glob('*.cpp'))
    assert all(x.is_file() for x in sources)
    declared=array(block(spec,name,'cc_library_shared'),'shared_libs')
    deps=list(dict.fromkeys(declared+['libc++','libc','libm','libdl','android.hidl.base@1.0']))
    def one(item):
        i,src=item;obj=d/(str(i)+'.o')
        rc=run([cc,*flags,'-c',src,'-o',obj],d/(str(i)+'.compile.log'))
        return {'source':str(src.relative_to(G)),'source_sha256':sha(src),'object':obj.name,'exit':rc,'sha256':sha(obj) if rc==0 else None}
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rows=list(pool.map(one,enumerate(sources)))
    report={'name':name,'units':rows,'compiled':sum(r['exit']==0 for r in rows),'total':expected,'declared_deps':declared,'link_deps':deps,'strict_link':'NOT_TESTED','runtime':'NOT_TESTED'}
    if report['compiled']==expected:
        out=d/(name+'.so')
        libs=[resolve(n) for n in deps]
        report['strict_link']=run([cc,'-shared','-nostdlib','-Wl,-soname,'+out.name+',--no-undefined,-z,relro,-z,now,-z,noexecstack,--hash-style=sysv',C/'crtbegin_so.c.o',C/'crtbrand.S.o',*[d/r['object'] for r in rows],builtins,'-Wl,--exclude-libs,'+builtins.name,'-Wl,--no-as-needed',*libs,'-Wl,-rpath-link,'+str(F),'-Wl,-rpath-link,'+str(D),C/'crtend_so.S.o','-o',out],d/'link.log')
        if report['strict_link']==0:
            elf=subprocess.check_output(['readelf','-h','-dW','--dyn-syms','-W',out],text=True);(d/'candidate.elf.txt').write_text(elf)
            assert 'AArch64' in elf and f'[{out.name}]' in elf
            needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',elf);assert set(needed)<=set(n+'.so' for n in deps)
            report.update(sha256=sha(out),needed=needed)
    results.append(report)
    (E/'result.json').write_text(json.dumps(results,indent=2))
    print(name,report['compiled'],expected,report['strict_link'],flush=True)
# The immutable 60r profile must still match its manifest after both links.
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
assert all(r['strict_link']==0 for r in results),results

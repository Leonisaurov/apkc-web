#!/usr/bin/env python3
"""L6.31: build actual AOSP FMQ and audit remaining dependencies, without altering 60r."""
import pathlib,os,re,json,hashlib,subprocess,shlex,shutil,collections
T=pathlib.Path(os.environ['T']);E=pathlib.Path('evidence').resolve();F=T/'profile/lib'
G=pathlib.Path('hidl/generated').resolve();C=pathlib.Path('crt/crt-l64').resolve()
S=T/'core';B=T/'bionic';H=T/'libhidl';N=T/'native';I=T/'interfaces';Q=T/'fmq';V=T/'vvl'
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
p=json.loads((F.parent/'profile.json').read_text());assert len(p['libraries'])==60
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
assert (G.parent/'status').read_text().strip()=='PASS'
for line in (G.parent/'generated.sha256').read_text().splitlines():
    h,n=line.split(maxsplit=1);assert sha(G/n.lstrip('*').removeprefix('./'))==h
assert json.loads((C/'results.json').read_text())[-1]['status']=='PASS'
cc=T/'android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang++'
builtins=pathlib.Path(subprocess.check_output([cc,'-print-libgcc-file-name'],text=True).strip())
inc=[G,H/'base/include',H/'transport/include',T/'libhwbinder/include',T/'libhwbinder/fast_msgq/include',Q/'include',S/'base/include',S/'include',S/'libutils/include',S/'liblog/include',S/'libcutils/include',S/'libsystem/include',S/'libsync/include',T/'hardware/include',N/'include',N/'libs/nativebase/include',N/'libs/arect/include',N/'libs/ui/include',N/'libs/gui/include',N/'libs/nativewindow/include',N/'libs/binder/include',N/'opengl/include',N/'vulkan/include',B/'libc',B/'libc/include',B/'libc/arch-arm64/include',B/'libc/kernel/uapi',B/'libc/kernel/uapi/asm-arm64',B/'libc/kernel/android/uapi']
flags=['-O2','-g0','-fPIC','-march=armv8-a','-mno-outline-atomics','-fcommon','-ffunction-sections','-fdata-sections','-D_GNU_SOURCE','-DPLATFORM_SDK_VERSION=26','-D__STDC_CONSTANT_MACROS','-D__STDC_FORMAT_MACROS','-D__STDC_LIMIT_MACROS','-Wno-error','-std=gnu++14','-nostdinc++','-fno-rtti','-fno-exceptions','-U__ANDROID_API__','-D__ANDROID_API__=10000','-I'+str(T/'libcxx/include'),'-include','atomic','-include','memory']+['-I'+str(x) for x in inc]
def run(cmd,log):
    cmd=list(map(str,cmd));r=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(cmd)+'\n'+r.stdout);return r.returncode
# Preserve original declarations and sources for exact dependency recovery.
for root in [Q,N/'libs/vr',N/'services/vr',N/'vulkan',N/'services/displayservice',I/'graphics/composer',V/'libs/vkjson',T/'jsoncpp']:
    if not root.exists():continue
    for f in root.rglob('*'):
        if not f.is_file() or '.git' in f.parts or 'tests' in f.parts:continue
        if f.name in ['Android.bp','Android.mk','LICENSE','NOTICE'] or (root!=T/'jsoncpp' and f.suffix in ['.h','.cpp','.cc','.c','.py','.aidl']):
            d=E/'source-frontier'/f.relative_to(T);d.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(f,d)
sf=pathlib.Path('sf').resolve();sf_report=json.loads((sf/'result.json').read_text())
assert sf_report['compiled']==sf_report['total']==35 and sf_report['relocatable_link']==0
assert sha(sf/'surfaceflinger-combined.o')==sf_report['combined_object_sha256']
extra=T/'extra-providers';extra.mkdir()
providers=[]
for folder,run_id in [('composer',49240555926),('framework',49289187268)]:
    root=pathlib.Path(folder)
    for row in json.loads((root/'result.json').read_text()):
        n=row['name'];src=root/n/(n+'.so')
        assert row['strict_link']==0 and sha(src)==row['sha256']
        assert all(sha(G/x['source'])==x['source_sha256'] for x in row['units'])
        shutil.copyfile(src,extra/src.name)
        providers.append({'name':src.name,'run':run_id,'sha256':sha(src)})
root=pathlib.Path('protobuf')
r=json.loads((root/'result.json').read_text())
for n,k in [('libprotobuf-cpp-lite.so','sha256'),('trace.pb.o','trace_object_sha256')]:
    src=root/n;assert r['strict_link']==r['trace_link']==0 and sha(src)==r[k]
    shutil.copyfile(src,extra/n);providers.append({'name':n,'run':49241050720,'sha256':sha(src)})
(E/'reused-providers.json').write_text(json.dumps(providers,indent=2))
def compile_units(name,root,sources,extra_flags=()):
    d=E/name;d.mkdir(exist_ok=True)
    rows=[]
    for i,src in enumerate(sources):
        src=root/src;assert src.is_file()
        obj=d/(str(i)+'.o');rc=run([cc,*flags,*extra_flags,'-c',src,'-o',obj],d/(str(i)+'.compile.log'))
        rows.append({'source':str(src.relative_to(T)),'source_sha256':sha(src),'object':obj.name,'exit':rc,'sha256':sha(obj) if rc==0 else None})
        print(name,src.name,rc,flush=True)
    return {'name':name,'units':rows,'compiled':sum(x['exit']==0 for x in rows),'total':len(rows),'strict_link':'NOT_ATTEMPTED','runtime':'NOT_TESTED'}
def link(name,rows,deps):
    d=E/name;out=d/(name+'.so')
    libs=[F/(n+'.so') for n in deps];assert all(x.is_file() for x in libs),libs
    rc=run([cc,'-shared','-nostdlib','-Wl,-soname,'+out.name+',--no-undefined,-z,relro,-z,now,-z,noexecstack,--hash-style=sysv',C/'crtbegin_so.c.o',C/'crtbrand.S.o',*[d/r['object'] for r in rows],builtins,'-Wl,--exclude-libs,'+builtins.name,'-Wl,--no-as-needed',*libs,'-Wl,-rpath-link,'+str(F),C/'crtend_so.S.o','-o',out],d/'link.log')
    if rc==0:
        elf=subprocess.check_output(['readelf','-h','-dW','--dyn-syms','-W',out],text=True);(d/'candidate.elf.txt').write_text(elf)
        assert 'AArch64' in elf
        return rc,sha(out)
    return rc,None
def arrays(spec,key):
    return [s for m in re.finditer(r'\b'+re.escape(key)+r':\s*\[(.*?)\]',spec,re.S) for s in re.findall(r'"([^"]+)"',m.group(1))]
report={}
def save(): (E/'result.json').write_text(json.dumps(report,indent=2))
bp=(Q/'Android.bp').read_text()
# Select original production C++ units from the manifest, excluding test modules.
prod=bp.split('cc_test',1)[0];assert 'name: "libfmq"' in prod
sources=list(dict.fromkeys(x for x in arrays(prod,'srcs') if x.endswith('.cpp') and (Q/x).is_file()))
assert set(sources)=={'EventFlag.cpp','FmqInternal.cpp'},sources
deps=list(dict.fromkeys(arrays(prod,'shared_libs')+['libc++','libc','libm','libdl']))
fmq=compile_units('libfmq',Q,sources)
report['fmq']=fmq;fmq['deps']=deps;save()
if fmq['compiled']==fmq['total']:
    fmq['strict_link'],fmq['sha256']=link('libfmq',fmq['units'],deps)
    if fmq['strict_link']==0:shutil.copyfile(E/'libfmq/libfmq.so',extra/'libfmq.so')
save()
# Original vkjson source candidates; verify actual module declaration before compiling.
root=V/'libs/vkjson'
spec='\n'.join(x.read_text() for x in [root/'Android.mk',root/'Android.bp'] if x.is_file())
if not spec:
    spec='\n'.join(x.read_text() for x in [V/'Android.mk',V/'Android.bp'] if x.is_file())
flat=spec.replace(chr(92)+'\n',' ')
names=sorted(set(re.findall(r'[\w/.-]*vkjson[\w.-]*\.(?:cpp|cc|c)\b',flat)))
sources=list(dict.fromkeys(pathlib.Path(n).name for n in names if (root/pathlib.Path(n).name).is_file() and 'test' not in n.lower()))
report['vkjson']={'declared_candidates':sources,'classification':'object build only, Vulkan and JSON link not yet tested'}
if 'libvkjson' in spec and sources:
    report['vkjson'].update(compile_units('libvkjson',root,sources,['-I'+str(root),'-I'+str(T/'jsoncpp/include'),'-I'+str(V/'include'),'-I'+str(V/'layers')]))
save()
# Symbol coverage is not a link claim. Verify candidate definitions using ELF symbol tables.
undefined={l.split()[0] for l in (sf/'unresolved-symbols.txt').read_text().splitlines()};assert len(undefined)==sf_report['unresolved_symbols']
defs=collections.defaultdict(set)
for f in list(F.glob('*.so'))+list(extra.glob('*.so'))+[extra/'trace.pb.o',C/'crtbegin_so.c.o']:
    for l in subprocess.check_output(['readelf','-Ws' if f.suffix=='.o' else '--dyn-syms','-W',f],text=True).splitlines():
        t=l.split()
        if len(t)>=8 and t[0].endswith(':') and t[4] in ['GLOBAL','WEAK','UNIQUE'] and t[6]!='UND' and (t[5] in ['DEFAULT','PROTECTED'] or f.suffix=='.o'):
            defs[t[7].split('@')[0]].add(f.name)
missing=sorted(undefined-defs.keys())
demangled=subprocess.check_output(['c++filt'],input='\n'.join(missing)+'\n',text=True).splitlines()
report['coverage']={'total':len(undefined),'covered':len(undefined)-len(missing),'unresolved':dict(zip(missing,demangled))}
(E/'symbol-providers.json').write_text(json.dumps({k:sorted(defs[k]) for k in sorted(undefined&defs.keys())},indent=2))
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
save();print(json.dumps(report,indent=2),flush=True)
assert fmq['strict_link']==0,'FMQ strict link not yet complete'
assert report['vkjson'].get('compiled',0)==report['vkjson'].get('total',-1)>0,'VkJson object compilation not yet complete'

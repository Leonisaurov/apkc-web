#!/usr/bin/env python3
"""Compile actual Oreo SurfaceFlinger HWC2 source units; audit the exact frontier.
This is an object build only. Missing headers and generated dependencies are explicit.
"""
import pathlib, os, re, json, hashlib, subprocess, shlex, shutil, concurrent.futures
T=pathlib.Path(os.environ['T']); E=pathlib.Path('evidence').resolve()
P=T/'profile';F=P/'lib';G=pathlib.Path('hidl/generated').resolve();C=pathlib.Path('crt/crt-l64').resolve()
S=T/'core'; B=T/'bionic'; H=T/'libhidl'; N=T/'native'; I=T/'interfaces'; R=N/'services/surfaceflinger'
Q=pathlib.Path('proto').resolve()
assert (Q/'status').read_text().strip()=='PASS_SOURCE_PROTO_GENERATION'
for line in (Q/'generated.sha256').read_text().splitlines():
    h,n=line.split(maxsplit=1);assert hashlib.sha256((Q/n.lstrip('*').removeprefix('./')).read_bytes()).hexdigest()==h
assert (Q/'native.commit').read_text().strip()=='7d951867416234a6f3228eb9d888009184b1d0b7'
assert (Q/'protoc-version.txt').read_text().strip()=='libprotoc 3.0.0'
shutil.copyfile(Q/'protobuf.commit',E/'protobuf.commit')
shutil.copyfile(Q/'generated.sha256',E/'proto-generated.sha256')
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
assert (G.parent/'status').read_text().strip()=='PASS'
for line in (G.parent/'generated.sha256').read_text().splitlines():
    h,p=line.split(maxsplit=1);assert sha(G/p.lstrip('*').removeprefix('./'))==h
p=json.loads((P/'profile.json').read_text());assert len(p['libraries'])==60
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
assert json.loads((C/'results.json').read_text())[-1]['status']=='PASS'
mk=R/'Android.mk';bp=R/'Android.bp'
spec='\n'.join(f.read_text() for f in [mk,bp] if f.is_file())
assert spec
# Select the actual HWC2 branch of the first Android.mk module.
original=mk.read_text().split('include $(BUILD_SHARED_LIBRARY)',1)[0]
flat=original.replace(chr(92)+'\n',' ')
common=re.search(r'^LOCAL_SRC_FILES\s*:=\s*(.*)$',flat,re.M)
hwc=re.search(r'ifeq \(\$\(TARGET_USES_HWC2\),true\)(.*?)else',flat,re.S)
assert common and hwc
added=re.search(r'^\s*LOCAL_SRC_FILES\s*\+=\s*(.*)$',hwc.group(1),re.M)
assert added
sources=[n for n in (common.group(1)+' '+added.group(1)).split() if n.endswith('.cpp')]
assert len(sources)>=30 and len(set(sources))==len(sources) and all((R/s).is_file() for s in sources),sources
assert 'SurfaceFlinger.cpp' in sources and 'DisplayHardware/HWComposer.cpp' in sources and 'SurfaceFlinger_hwc1.cpp' not in sources
(E/'source-units.txt').write_text('\n'.join(sources)+'\n')
# Actual original source units required by the platform build only.
for f in [mk,bp]:
    if f.is_file():shutil.copyfile(f,E/f.name)
for f in R.rglob('*'):
    if f.is_file() and f.suffix in ('.cpp','.h','.logtags') and 'tests' not in f.parts:
        out=E/'sources'/f.relative_to(R);out.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(f,out)
cc=T/'android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang++'
builtins=pathlib.Path(subprocess.check_output([cc,'-print-libgcc-file-name'],text=True).strip())
inc=[Q/'generated',Q/'protobuf-headers',R,R/'RenderEngine',N/'include',N/'opengl/include',N/'libs/gui/include',N/'libs/gui',N/'libs/ui/include',N/'libs/nativewindow/include',N/'libs/nativebase/include',N/'libs/arect/include',N/'libs/math/include',N/'libs/binder/include',N/'libs/gralloc/types/include',G,H/'base/include',H/'transport/include',H/'transport/token/1.0/utils/include',T/'libhwbinder/fast_msgq/include',I/'configstore/utils/include',I/'graphics/composer/2.1/utils/command-buffer/include',T/'libhwbinder/include',S/'base/include',S/'include',S/'libutils/include',S/'liblog/include',S/'libcutils/include',S/'libsystem/include',S/'libsync/include',T/'hardware/include',B/'libc',B/'libc/include',B/'libc/arch-arm64/include',B/'libc/kernel/uapi',B/'libc/kernel/uapi/asm-arm64',B/'libc/kernel/android/uapi']
inc += [T/'fmq/include',T/'vvl/libs/vkjson',N/'vulkan/include']
for root in [N/'libs/vr',N/'services/vr']:
    if root.is_dir():inc.extend(sorted(x for x in root.rglob('include') if x.is_dir()))
# Select one coherent original PDX transport. The Oreo source tree contains
# both UDS and ServiceFS headers with the same public names. UDS is the
# explicit experimental build target; do not mix the two implementations.
pdx=N/'libs/vr'
pdx_transport=pdx/'libpdx_default_transport/private/uds'
assert (pdx_transport/'pdx/default_transport/service_dispatcher.h').is_file()
inc.extend([pdx_transport,pdx/'libpdx_uds/private',pdx/'libpdx/private'])
assert (pdx/'libpdx/private/pdx/file_handle.h').is_file()
assert not any('/private/servicefs' in str(x) for x in inc)
(E/'pdx-transport.txt').write_text('uds (experimental explicit selection; no runtime claim)\n')
# Locate the exact original includes from their pinned source trees.
for root,relative in [(I,'IComposerCommandBuffer.h'),(pdx_transport,'pdx/default_transport/service_dispatcher.h'),(pdx/'libpdx/private','pdx/file_handle.h')]:
    matches=[p for p in root.rglob(pathlib.Path(relative).name) if p.is_file() and p.as_posix().endswith('/'+relative)]
    assert len(matches)==1,(relative,[str(x) for x in matches])
    header=matches[0]
    base=header
    for part in pathlib.Path(relative).parts:base=base.parent
    assert (base/relative).is_file()
    inc.append(base)
    with (E/'extra-header-pins.txt').open('a') as log:log.write(f'{relative} {sha(header)} {header.relative_to(root)}\n')
(E/'include-dirs.txt').write_text('\n'.join(map(str,inc)))
flags=['-O1','-g0','-fPIC','-march=armv8-a','-mno-outline-atomics','-fcommon','-ffunction-sections','-fdata-sections','-D_GNU_SOURCE','-DPLATFORM_SDK_VERSION=26','-DUSE_HWC2','-DLOG_TAG="SurfaceFlinger"','-DGL_GLEXT_PROTOTYPES','-DEGL_EGLEXT_PROTOTYPES','-D__STDC_CONSTANT_MACROS','-D__STDC_FORMAT_MACROS','-D__STDC_LIMIT_MACROS','-Wno-error','-std=gnu++14','-nostdinc++','-fno-rtti','-fno-exceptions','-U__ANDROID_API__','-D__ANDROID_API__=10000','-I'+str(T/'libcxx/include'),'-include','atomic','-include','memory']+['-I'+str(x) for x in inc]
def run(cmd,log):
    cmd=list(map(str,cmd));r=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(cmd)+'\n'+r.stdout);return r.returncode
def compile(item):
    i,n=item;src=R/n;obj=E/(str(i)+'.o')
    rc=run([cc,*flags,'-c',src,'-o',obj],E/(str(i)+'.compile.log'))
    return {'source':n,'source_sha256':sha(src),'exit':rc,'object':obj.name,'sha256':sha(obj) if rc==0 else None}
with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rows=list(pool.map(compile,enumerate(sources)))
report={'source_commit':(E/'native.commit').read_text().strip(),'units':rows,'compiled':sum(x['exit']==0 for x in rows),'total':len(rows),'strict_link':'NOT_TESTED','runtime':'NOT_TESTED','classification':'original libsurfaceflinger HWC2 module C++ object compilation only, no daemon or link claim'}
def save(): (E/'result.json').write_text(json.dumps(report,indent=2))
save()
for r in rows:print(r['source'],r['exit'],flush=True)
# Audit full compositor dependencies even if some units fail.
# Parse only declared Makefile shared/static dependency lists; comments,
# include paths and own module names are not library dependencies.
blocks=re.findall(r'(?m)^LOCAL_(?:SHARED|STATIC|WHOLE_STATIC)_LIBRARIES\s*:?=\s*(.*(?:\\\n[^\n]*)*)',spec)
# Join Makefile continuations before extracting each declared library token.
flat=spec.replace('\\\n',' ')
shared=set();static=set()
for line in flat.splitlines():
    m=re.match(r'^LOCAL_(SHARED|STATIC|WHOLE_STATIC)_LIBRARIES\s*:?=\s*(.*)$',line)
    if not m:continue
    names=[x for x in m.group(2).split() if re.fullmatch(r'(?:lib|android\.)[\w.@+-]+',x)]
    (shared if m.group(1)=='SHARED' else static).update(names)
report['surfaceflinger_declared_shared_libs']=sorted(shared)
report['surfaceflinger_declared_static_libs']=sorted(static)
report['missing_profile_providers']=[n for n in report['surfaceflinger_declared_shared_libs'] if not (F/(n+'.so')).exists()]
save()
# Report the first actual diagnostic per failed unit. Never synthesize missing headers.
for row in rows:
    if row['exit']:
        log=(E/(row['object'].split('.')[0]+'.compile.log')).read_text()
        row['first_error']=next((line for line in log.splitlines() if 'error:' in line), 'see compile log')
report['strict_link']='NOT_ATTEMPTED'
report['runtime']='NOT_ATTEMPTED'
report['all_objects_pass']=report['compiled']==report['total']
# Separate the original shared module from the executable/tests when auditing
# declarations; the global union above is retained for historical comparisons.
primary=original.replace(chr(92)+'\n',' ')
for kind in ('SHARED','STATIC','WHOLE_STATIC'):
    names=set()
    for m in re.finditer(r'(?m)^\s*LOCAL_'+kind+r'_LIBRARIES\s*[:+]?=\s*([^\n]*)
print(json.dumps(report,indent=2),flush=True)
assert report['all_objects_pass'],f"{report['compiled']}/{report['total']} original units compiled"
assert report['relocatable_link']==0, 'relocatable link failed'
,primary):
        names.update(x for x in m.group(1).split() if re.fullmatch(r'(?:lib|android\.)[\w.@+-]+',x))
    report['primary_declared_'+kind.lower()+'_libs']=sorted(names)
# A relocatable link detects duplicate definitions, then provides a complete
# unresolved-symbol inventory for the future DSO link. It is not a DSO link.
report['relocatable_link']='NOT_ATTEMPTED'
if report['all_objects_pass']:
    combined=E/'surfaceflinger-combined.o'
    report['relocatable_link']=run([cc.parent/'ld.lld','-r','-o',combined,*[E/x['object'] for x in rows]],E/'relocatable-link.log')
    if report['relocatable_link']==0:
        nm=cc.parent/'llvm-nm'
        undef=subprocess.check_output([nm,'--undefined-only','--format=posix',combined],text=True)
        (E/'unresolved-symbols.txt').write_text(undef)
        (E/'unresolved-demangled.txt').write_text(subprocess.check_output([nm,'--undefined-only','--demangle',combined],text=True))
        report['unresolved_symbols']=len(undef.splitlines())
        report['combined_object_sha256']=sha(combined)
save()
print(json.dumps(report,indent=2),flush=True)
assert report['all_objects_pass'],f"{report['compiled']}/{report['total']} original units compiled"

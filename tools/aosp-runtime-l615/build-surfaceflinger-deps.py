#!/usr/bin/env python3
"""L6.31: build actual AOSP FMQ and audit remaining dependencies, without altering 60r."""
import pathlib,os,re,json,hashlib,subprocess,shlex,shutil,collections,concurrent.futures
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
inc=[G,H/'base/include',H/'transport/include',H/'transport/token/1.0/utils/include',T/'libhwbinder/include',T/'libhwbinder/fast_msgq/include',Q/'include',S/'base/include',S/'include',S/'libutils/include',S/'liblog/include',S/'libcutils/include',S/'libsystem/include',S/'libsync/include',T/'hardware/include',N/'include',N/'libs/nativebase/include',N/'libs/arect/include',N/'libs/ui/include',N/'libs/gui/include',N/'libs/nativewindow/include',N/'libs/binder/include',N/'opengl/include',N/'vulkan/include',B/'libc',B/'libc/include',B/'libc/arch-arm64/include',B/'libc/kernel/uapi',B/'libc/kernel/uapi/asm-arm64',B/'libc/kernel/android/uapi']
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
def link(name,rows,deps,static=()):
    d=E/name;out=d/(name+'.so')
    libs=[(F if (F/(n+'.so')).is_file() else extra)/(n+'.so') for n in deps];assert all(x.is_file() for x in libs),libs
    rc=run([cc,'-shared','-nostdlib','-Wl,-soname,'+out.name+',--no-undefined,-z,relro,-z,now,-z,noexecstack,--hash-style=sysv',C/'crtbegin_so.c.o',C/'crtbrand.S.o',*[d/r['object'] for r in rows],*static,builtins,'-Wl,--exclude-libs,'+builtins.name,'-Wl,--no-as-needed',*libs,'-Wl,-rpath-link,'+str(F),'-Wl,-rpath-link,'+str(extra),C/'crtend_so.S.o','-o',out],d/'link.log')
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
# The original manifest explicitly lists cJSON from the same pinned VVL tree.
root=V/'libs/vkjson';spec=(root/'Android.mk').read_text()
assert 'LOCAL_MODULE := libvkjson' in spec
m=re.search(r'(?m)^vkjson_sources\s*:=\s*(.*)$',spec.replace(chr(92)+'\n',' '))
sources=m.group(1).split()
assert sources==['vkjson.cc','vkjson_instance.cc','../../loader/cJSON.c'],sources
vk=compile_units('libvkjson',root,sources[:2],['-I'+str(root),'-I'+str(V/'include'),'-I'+str(V/'loader')])
d=E/'libvkjson';csrc=(root/sources[2]).resolve();cobj=d/'2.o'
assert csrc.is_file() and (csrc.parent/'cJSON.h').is_file()
for pth in [csrc,csrc.parent/'cJSON.h']:shutil.copyfile(pth,d/pth.name)
cflags=['-O2','-fPIC','-march=armv8-a','-mno-outline-atomics','-ffunction-sections','-fdata-sections','-D_GNU_SOURCE','-U__ANDROID_API__','-D__ANDROID_API__=10000','-I'+str(csrc.parent)]+['-I'+str(pth) for pth in inc]
rc=run([cc.parent/'aarch64-linux-android26-clang',*cflags,'-c',csrc,'-o',cobj],d/'2.compile.log')
vk['units'].append({'source':str(csrc.relative_to(T)),'source_sha256':sha(csrc),'object':cobj.name,'exit':rc,'sha256':sha(cobj) if rc==0 else None})
vk['compiled']=sum(x['exit']==0 for x in vk['units']);vk['total']=3;report['vkjson']=vk
def archive(name,row):
    if row['compiled']!=row['total']:return
    d=E/name;out=d/(name+'.a')
    row['archive']=run([cc.parent/'llvm-ar','rcs',out,*[d/x['object'] for x in row['units']]],d/'archive.log')
    if row['archive']==0:row['archive_sha256']=sha(out)
archive('libvkjson',vk);save()
# Compile the actual platform Vulkan loader and gralloc usage converter.
def declared_array(spec,key):
    m=re.search(r'\b'+re.escape(key)+r'\s*[:=]\s*\[(.*?)\]',spec,re.S)
    assert m,key
    return re.findall(r'"([^"]+)"',m.group(1))
gr_candidates=[x for parent in (S,N,I) for x in parent.rglob('GrallocUsageConversion.cpp')]
assert len(gr_candidates)==1,gr_candidates
gr=gr_candidates[0];gr_root=gr.parent
gr_spec=next(x for x in [gr_root/'Android.bp',gr_root/'Android.mk'] if x.is_file())
assert 'libgrallocusage' in gr_spec.read_text() and gr.name in gr_spec.read_text()
gr_inc=[x.parent.parent for x in gr_root.rglob('GrallocUsageConversion.h')];assert len(gr_inc)==1,gr_inc
gr_row=compile_units('libgrallocusage',gr_root,[gr.name],['-I'+str(x) for x in gr_inc])
report['grallocusage']=gr_row;archive('libgrallocusage',gr_row);save()
vl=N/'vulkan/libvulkan';vl_spec=(vl/'Android.bp').read_text().split('cc_library_shared {',1)[1]
assert 'name: "libvulkan"' in vl_spec
vl_sources=declared_array(vl_spec,'srcs');assert len(vl_sources)==9
vl_deps=list(dict.fromkeys(declared_array(vl_spec,'shared_libs')+declared_array(gr_spec.read_text(),'shared_libs')+['libc++','libc','libm','libdl']))
vl_flags=['-DLOG_TAG="vulkan"','-DVK_USE_PLATFORM_ANDROID_KHR','-DVK_NO_PROTOTYPES','-fvisibility=hidden','-I'+str(S/'libziparchive/include'),*['-I'+str(x) for x in gr_inc]]
vl_row=compile_units('libvulkan',vl,vl_sources,vl_flags)
vl_row['deps']=vl_deps;report['vulkan']=vl_row;save()
if vl_row['compiled']==vl_row['total'] and gr_row.get('archive')==0:
    vl_row['strict_link'],vl_row['sha256']=link('libvulkan',vl_row['units'],vl_deps,[E/'libgrallocusage/libgrallocusage.a'])
    if vl_row['strict_link']==0:shutil.copyfile(E/'libvulkan/libvulkan.so',extra/'libvulkan.so')
save()
# Two narrowly scoped compatibility corrections for contemporary Clang.
# Keep the exact changes as a git diff; no replacement implementations.
q=N/'libs/vr/libbufferhubqueue/buffer_hub_queue_client.cpp'
old=q.read_text();a='return {imported_buffers};'
assert old.count(a)==1
q.write_text(old.replace(a,'return {static_cast<size_t>(imported_buffers)};'))
q=N/'libs/vr/libpdx/private/pdx/rpc/variant.h'
old=q.read_text();new=old
for a,count in [('rest_.template get(',2),('rest_.template index(',1),('value_.template get(',4),('value_.template index(',1)]:
    assert new.count(a)==count,(a,new.count(a))
    new=new.replace(a,a.replace('.template ','.'))
q.write_text(new)
(E/'vr-compiler-compat.patch').write_text(subprocess.check_output(['git','-C',N,'diff','--','libs/vr'],text=True))
# UDS is the transport selected by Oreo libpdx_default_transport's defaults.
vr=N/'libs/vr'
pdx_bp=(vr/'libpdx_default_transport/Android.bp').read_text()
assert re.search(r'name:\s*"libpdx_default_transport".*?"pdx_use_transport_uds"',pdx_bp,re.S)
vr_inc=[x/'include' for x in sorted(vr.iterdir()) if (x/'include').is_dir()]
vr_inc += [vr/'libpdx/private',vr/'libpdx_uds/private',vr/'libpdx_default_transport/private/uds',I/'graphics/composer/2.1/default',N/'services/surfaceflinger',N/'services/surfaceflinger/RenderEngine',N/'libs/gui',N/'libs/math/include',N/'include/vr/vr_manager',T/'eigen',T/'selinux/libselinux/include']
assert (T/'eigen/Eigen/Core').is_file() and (T/'selinux/libselinux/include/selinux/selinux.h').is_file()
# No runtime replacement of VrFlinger; build all declared C++ units of its
# static-library closure. Header-only modules are recorded separately.
vr_modules=[('libpdx','srcs',3),('libpdx_uds','srcs',7),('libbufferhub','sourceFiles',3),('libbufferhubqueue','sourceFiles',2),('libdisplay','sourceFiles',4),('libperformance','sourceFiles',2),('libvrsensor','sourceFiles',3),('libvr_manager','src_files',2),('libvrflinger','sourceFiles',8)]
vr_rows=[]
for name,key,count in vr_modules:
    r=vr/name;bp=(r/'Android.bp').read_text()
    if name in ('libpdx','libpdx_uds'):bp=bp.split('cc_test',1)[0]
    assert re.search(r'name:\s*"'+name+'"',bp)
    srcs=declared_array(bp,key);assert len(srcs)==count and len(set(srcs))==count,(name,srcs)
    vf=['-DUSE_HWC2','-DGL_GLEXT_PROTOTYPES','-DEGL_EGLEXT_PROTOTYPES','-DTRACE=0','-DATRACE_TAG=ATRACE_TAG_GRAPHICS','-DLOG_TAG="'+name+'"',*['-I'+str(x) for x in vr_inc]]
    vr_row=compile_units(name,r,srcs,vf);archive(name,vr_row);vr_rows.append(vr_row)
    report['vr']=vr_rows;save()
report['vr_header_only']=['libdvrcommon','libhwcomposer-command-buffer','libpdx_default_transport (aggregates libpdx and libpdx_uds)']
# Also build the real DisplayService implementation needed by the final executable.
ds=N/'services/displayservice';ds_spec=(ds/'Android.bp').read_text()
assert 'name: "libdisplayservicehidl"' in ds_spec
ds_sources=declared_array(ds_spec,'srcs');assert len(ds_sources)==2
ds_deps=list(dict.fromkeys(declared_array(ds_spec,'shared_libs')+['libc++','libc','libm','libdl','libhwbinder','android.hidl.base@1.0']))
ds_row=compile_units('libdisplayservicehidl',ds,ds_sources,['-I'+str(ds/'include')])
report['displayservice']=ds_row;ds_row['deps']=ds_deps;save()
if ds_row['compiled']==ds_row['total']:
    ds_row['strict_link'],ds_row['sha256']=link('libdisplayservicehidl',ds_row['units'],ds_deps)
    if ds_row['strict_link']==0:shutil.copyfile(E/'libdisplayservicehidl/libdisplayservicehidl.so',extra/'libdisplayservicehidl.so')
save()
# The raw SELinux symbols are intentionally hidden by the public DSO's
# version script. PDX originally whole-links the static libselinux target.
# Reuse the 42 authentic source-built objects from the certified L6.12 CI.
sl=pathlib.Path('selinux-build').resolve();slr=json.loads((sl/'build-result.json').read_text())
assert slr['source_commit']=='513d660a96626a5e00256986d7a45cff3044b70d'
assert slr['link']==0 and slr['abi']==slr['functional']=='PASS'
assert sha(sl/'libselinux.so')==sha(F/'libselinux.so')==slr['sha256']
sl_sources=T/'selinux/libselinux'
sl_objects=[];sl_manifest=[]
assert len(slr['objects'])==42
for row in slr['objects']:
    src=sl_sources/row['source'];obj=sl/pathlib.Path(row['object']).name
    assert row['exit']==0 and sha(src)==row['sha256'] and obj.is_file()
    assert 'AArch64' in subprocess.check_output(['readelf','-h',obj],text=True)
    sl_objects.append(obj);sl_manifest.append({'source':row['source'],'source_sha256':sha(src),'object':obj.name,'object_sha256':sha(obj)})
sd=E/'libselinux-static';sd.mkdir();sl_archive=sd/'libselinux.a'
assert run([cc.parent/'llvm-ar','rcs',sl_archive,*sl_objects],sd/'archive.log')==0
report['selinux_static']={'artifact_run':49179452798,'compiled':42,'archive_sha256':sha(sl_archive),'source_objects':sl_manifest}
save()
# Strict candidate link uses the authentic original module object closure.
# The original VR static libutils/libbinder are represented by the verified
# shared providers in this experimental lab; SELinux is whole-linked as declared.

report['surfaceflinger_link']='NOT_ATTEMPTED'
if all(x.get('archive')==0 for x in [vk,*vr_rows]) and vl_row['strict_link']==0 and fmq['strict_link']==0:
    d=E/'libsurfaceflinger';d.mkdir()
    sf_deps=list(dict.fromkeys(sf_report['primary_declared_shared_libs']+['libc++','libc','libm','libdl','libnativewindow','libcrypto','libpcre2','libpackagelistparser','android.hardware.graphics.common@1.0','android.hidl.base@1.0']))
    static=[extra/'trace.pb.o',E/'libvkjson/libvkjson.a',*[E/x['name']/(x['name']+'.a') for x in vr_rows]]
    shutil.copyfile(sf/'surfaceflinger-combined.o',d/'0.o')
    report['surfaceflinger_link'],report['surfaceflinger_sha256']=link('libsurfaceflinger',[{'object':'0.o'}],sf_deps,['-Wl,--start-group',*static,'-Wl,--whole-archive',sl_archive,'-Wl,--no-whole-archive,--end-group,--exclude-libs,libselinux.a'])
    report['surfaceflinger_link_deps']=sf_deps
    if report['surfaceflinger_link']==0:shutil.copyfile(d/'libsurfaceflinger.so',extra/'libsurfaceflinger.so')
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
assert report['vkjson'].get('archive')==0,'VkJson original archive not yet complete'
assert vl_row['strict_link']==0,'Vulkan strict link not yet complete'
assert all(x.get('archive')==0 for x in vr_rows),'VR static module compilation not yet complete'
assert ds_row['strict_link']==0,'DisplayService strict link not yet complete'
assert report['surfaceflinger_link']==0,'SurfaceFlinger strict link not yet complete'

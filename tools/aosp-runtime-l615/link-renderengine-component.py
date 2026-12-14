#!/usr/bin/env python3
"""Link the eight certified original RenderEngine objects in isolation.
The only undefined symbol from the strict full-unit link is the compositor's
static useContextPriority flag. For a standalone component test, reproduce
its EXACT source definition, not a made-up setting or stub method.
Never use this component DSO together with the real SurfaceFlinger daemon.
"""
import os,pathlib,re,json,hashlib,shlex,subprocess,shutil
T=pathlib.Path(os.environ['T']);E=pathlib.Path('evidence').resolve()
A=pathlib.Path('render').resolve();F=T/'profile/lib';C=pathlib.Path('crt/crt-l64').resolve()
R=T/'native/services/surfaceflinger';Q=pathlib.Path('proto').resolve();G=pathlib.Path('hidl/generated').resolve()
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
p=json.loads((F.parent/'profile.json').read_text());assert len(p['libraries'])==60
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
r=json.loads((A/'result.json').read_text());assert r['compiled']==r['total']==8 and r['strict_link']==1
assert r['source_commit']=='7d951867416234a6f3228eb9d888009184b1d0b7'
errs=re.findall(r'undefined symbol: ([^\n]+)',(A/'link.log').read_text())
assert set(errs)=={'android::SurfaceFlinger::useContextPriority'},errs
for unit in r['units']:
    assert unit['exit']==0 and sha(A/unit['object'])==unit['sha256']
    assert sha(R/unit['source'])==unit['source_sha256']
    shutil.copyfile(A/unit['object'],E/unit['object'])
assert json.loads((C/'results.json').read_text())[-1]['status']=='PASS'
# This is the source-defined default only. Property reading and live
# compositor configuration still belong to the real daemon.
src=R/'SurfaceFlinger_hwc1.cpp';s=src.read_text()
# Static data with no explicit initializer is zero-initialized by C++.
# Preserve the exact original spelling, including that case.
matches=re.findall(r'(?m)^\s*bool\s+SurfaceFlinger::useContextPriority\s*(?:=\s*(?:true|false)\s*)?;',s)
(E/'context-priority-source-lines.txt').write_text('\n'.join(x for x in s.splitlines() if 'useContextPriority' in x)+'\n')
assert len(matches)==1,matches
definition=matches[0].strip()
(E/'context-priority-source.txt').write_text(str(src.relative_to(R))+'\n'+sha(src)+'\n'+definition+'\n')
p=E/'context-priority.cpp';p.write_text('#include "SurfaceFlinger.h"\nnamespace android {\n'+definition+'\n}\n')
cc=T/'android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang++'
builtins=pathlib.Path(subprocess.check_output([cc,'-print-libgcc-file-name'],text=True).strip())
N=T/'native';S=T/'core';B=T/'bionic';H=T/'libhidl';I=T/'interfaces'
inc=[Q/'generated',Q/'protobuf-headers',R,R/'RenderEngine',N/'include',N/'opengl/include',N/'libs/gui/include',N/'libs/gui',N/'libs/ui/include',N/'libs/nativewindow/include',N/'libs/nativebase/include',N/'libs/arect/include',N/'libs/math/include',N/'libs/binder/include',N/'libs/gralloc/types/include',G,H/'base/include',H/'transport/include',H/'transport/token/1.0/utils/include',T/'libhwbinder/fast_msgq/include',I/'configstore/utils/include',I/'graphics/composer/2.1/utils/command-buffer/include',T/'libhwbinder/include',S/'base/include',S/'include',S/'libutils/include',S/'liblog/include',S/'libcutils/include',S/'libsystem/include',S/'libsync/include',T/'hardware/include',B/'libc',B/'libc/include',B/'libc/arch-arm64/include',B/'libc/kernel/uapi',B/'libc/kernel/uapi/asm-arm64',B/'libc/kernel/android/uapi']
flags=['-O2','-g0','-fPIC','-march=armv8-a','-mno-outline-atomics','-fcommon','-ffunction-sections','-fdata-sections','-D_GNU_SOURCE','-DPLATFORM_SDK_VERSION=26','-DGL_GLEXT_PROTOTYPES','-DEGL_EGLEXT_PROTOTYPES','-D__STDC_CONSTANT_MACROS','-D__STDC_FORMAT_MACROS','-D__STDC_LIMIT_MACROS','-Wno-error','-std=gnu++14','-nostdinc++','-fno-rtti','-fno-exceptions','-U__ANDROID_API__','-D__ANDROID_API__=10000','-I'+str(T/'libcxx/include'),'-include','atomic','-include','memory']+['-I'+str(x) for x in inc]
def run(cmd,log):
    cmd=list(map(str,cmd));r=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(cmd)+'\n'+r.stdout);return r.returncode
report={'source_commit':r['source_commit'],'original_units':r['units'],'source_flag_definition':definition,'source_flag_file_sha256':sha(src),'classification':'standalone source RenderEngine HWC1 build, exact static source default extracted; not SurfaceFlinger daemon','compile_flag':'NOT_TESTED','strict_link':'NOT_TESTED','runtime':'NOT_TESTED'}
def save():(E/'result.json').write_text(json.dumps(report,indent=2))
o=E/'context-priority.o'
report['compile_flag']=run([cc,*flags,'-c',p,'-o',o],E/'flag-compile.log');save();assert report['compile_flag']==0
deps=['libEGL','libGLESv2','libGLESv1_CM','libgui','libui','libnativewindow','libutils','libcutils','liblog','libsync','libbinder','libhardware','libbase','android.hardware.configstore-utils','android.hardware.configstore@1.0','libhidlbase','libhidltransport','libhwbinder','libc++','libc','libdl','libm']
out=E/'libapkc_renderengine.so'
report['strict_link']=run([cc,'-shared','-nostdlib','-Wl,-soname,'+out.name+',--no-undefined,-z,relro,-z,now,-z,noexecstack,--hash-style=sysv',C/'crtbegin_so.c.o',C/'crtbrand.S.o',*[E/x['object'] for x in r['units']],o,builtins,'-Wl,--exclude-libs,'+builtins.name,'-Wl,--no-as-needed',*[F/(n+'.so') for n in deps],'-Wl,-rpath-link,'+str(F),C/'crtend_so.S.o','-o',out],E/'link.log')
save();assert report['strict_link']==0
elf=subprocess.check_output(['readelf','-h','-dW','--dyn-syms','-W',out],text=True);(E/'candidate.elf.txt').write_text(elf)
assert 'AArch64' in elf
needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',elf);assert set(needed)<=set(n+'.so' for n in deps)
report.update(sha256=sha(out),needed=needed);save()
print('SOURCE_RENDERENGINE_STANDALONE_STRICT_LINK_PASS')

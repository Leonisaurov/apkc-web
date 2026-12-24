#!/usr/bin/env python3
"""Build matching protobuf-lite and generated Trace ARM64 objects, strict 60r link."""
import pathlib,os,json,hashlib,re,subprocess,shlex,concurrent.futures,shutil
T=pathlib.Path(os.environ['T']);E=pathlib.Path('evidence').resolve();P=T/'profile';F=P/'lib'
Q=pathlib.Path('proto').resolve();R=T/'protobuf';C=pathlib.Path('crt/crt-l64').resolve()
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
pin='4566a1da7dd83ad573f1778068b0b432ec0e9afc'
assert (Q/'protobuf.commit').read_text().strip()==pin
assert (Q/'status').read_text().strip()=='PASS_SOURCE_PROTO_GENERATION'
for line in (Q/'generated.sha256').read_text().splitlines():
    h,p=line.split(maxsplit=1);assert sha(Q/p.lstrip('*').removeprefix('./'))==h
p=json.loads((P/'profile.json').read_text());assert len(p['libraries'])==60
for n in p['libraries']:assert sha(F/n)==p['sha256'][n]
assert json.loads((C/'results.json').read_text())[-1]['status']=='PASS'
assert subprocess.check_output(['git','-C',R,'rev-parse','HEAD'],text=True).strip()==pin
cc=T/'android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang++'
builtins=pathlib.Path(subprocess.check_output([cc,'-print-libgcc-file-name'],text=True).strip())
mk=R/'src/Makefile.am';s=mk.read_text().replace(chr(92)+'\n',' ')
m=re.search(r'^libprotobuf_lite_la_SOURCES\s*=\s*(.*)$',s,re.M);assert m
sources=list(dict.fromkeys(x for x in m.group(1).split() if x.endswith('.cc')))
assert len(sources)>=15 and all((R/'src'/x).is_file() for x in sources),sources
(E/'source-units.txt').write_text('\n'.join(sources)+'\n')
B=T/'bionic';cfg=T/'target-config'
assert (cfg/'config.h').is_file()
shutil.copyfile(cfg/'config.h',E/'target-config.h')
flags=['-O2','-g0','-fPIC','-march=armv8-a','-mno-outline-atomics','-ffunction-sections','-fdata-sections','-D_GNU_SOURCE','-DHAVE_CONFIG_H','-DHAVE_PTHREAD=1','-DGOOGLE_PROTOBUF_NO_RTTI','-Wno-error','-std=gnu++14','-nostdinc++','-fno-rtti','-fno-exceptions','-U__ANDROID_API__','-D__ANDROID_API__=10000','-I'+str(T/'libcxx/include')]+['-I'+str(x) for x in [cfg,R/'src',B/'libc',B/'libc/include',B/'libc/arch-arm64/include',B/'libc/kernel/uapi',B/'libc/kernel/uapi/asm-arm64',B/'libc/kernel/android/uapi']]
def run(cmd,log):
    cmd=list(map(str,cmd));r=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(cmd)+'\n'+r.stdout);return r.returncode
def one(item):
    i,n=item;src=R/'src'/n;obj=E/(str(i)+'.o')
    rc=run([cc,*flags,'-c',src,'-o',obj],E/(str(i)+'.compile.log'))
    return {'source':n,'source_sha256':sha(src),'object':obj.name,'exit':rc,'sha256':sha(obj) if rc==0 else None}
with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:rows=list(pool.map(one,enumerate(sources)))
report={'source_commit':pin,'units':rows,'compiled':sum(r['exit']==0 for r in rows),'strict_link':'NOT_TESTED','trace_link':'NOT_TESTED','runtime':'NOT_TESTED'}
def save(): (E/'result.json').write_text(json.dumps(report,indent=2))
save()
assert report['compiled']==len(rows),rows
deps=['libc++','libc','libm','libdl']
out=E/'libprotobuf-cpp-lite.so'
def link(name,objs,libs,log):
    return run([cc,'-shared','-nostdlib','-Wl,-soname,'+name.name+',--no-undefined,-z,relro,-z,now,-z,noexecstack,--hash-style=sysv',C/'crtbegin_so.c.o',C/'crtbrand.S.o',*objs,builtins,'-Wl,--exclude-libs,'+builtins.name,'-Wl,--no-as-needed',*libs,'-Wl,-rpath-link,'+str(F),C/'crtend_so.S.o','-o',name],log)
report['strict_link']=link(out,[E/r['object'] for r in rows],[F/(x+'.so') for x in deps],E/'link.log')
save();assert report['strict_link']==0
report['sha256']=sha(out)
elf=subprocess.check_output(['readelf','-h','-dW','--dyn-syms','-W',out],text=True);(E/'candidate.elf.txt').write_text(elf)
assert 'AArch64' in elf;assert set(re.findall(r'\(NEEDED\).*?\[(.*?)\]',elf))<=set(x+'.so' for x in deps)
# Generate a reusable ARM64 trace object, using the real generated classes.
trace=Q/'generated/frameworks/native/cmds/surfacereplayer/proto/src/trace.pb.cc'
obj=E/'trace.pb.o'
report['trace_compile']=run([cc,*flags,'-I'+str(trace.parent),'-c',trace,'-o',obj],E/'trace-compile.log')
save();assert report['trace_compile']==0
traceout=E/'libapkc_trace_proto.so'
report['trace_link']=link(traceout,[obj],[out,*[F/(x+'.so') for x in deps]],E/'trace-link.log')
save();assert report['trace_link']==0
report['trace_sha256']=sha(traceout);report['trace_source_sha256']=sha(trace);report['trace_object_sha256']=sha(obj)
(E/'trace.elf.txt').write_text(subprocess.check_output(['readelf','-h','-dW','--dyn-syms','-W',traceout],text=True))
save();print('SOURCE_PROTOBUF_LITE_AND_TRACE_LINK_PASS',report['compiled'],flush=True)

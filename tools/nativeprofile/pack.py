#!/usr/bin/env python3
"""Build a bounded, hash-manifested APKC v2 system profile from an extracted Android lib64.
No NDK import stubs, fabricated providers, or host libraries. A source is supplied by the caller;
manifest digests bind bytes, not authenticity. Missing dependencies fail unless diagnostic mode.
"""
import argparse, hashlib, json, pathlib, re, subprocess, zipfile, sys
PUBLIC=set('libc.so libm.so libdl.so ld-android.so liblog.so libandroid.so libz.so libstdc++.so libEGL.so libGLESv1_CM.so libGLESv2.so libGLESv3.so libOpenSLES.so libjnigraphics.so libvulkan.so libmediandk.so libnativewindow.so libcamera2ndk.so libaaudio.so libamidi.so libbinder_ndk.so libneuralnetworks.so'.split())
DEFAULT='libOpenSLES.so libEGL.so libGLESv3.so libcamera2ndk.so libmediandk.so libc.so libm.so libdl.so liblog.so libandroid.so libz.so'.split()
NAME=re.compile(r'^(?:lib[a-zA-Z0-9_.+@-]+|android\.[a-zA-Z0-9_.+@-]+|ld-android)\.so$')
MAX_LIBS=128; MAX_TOTAL=256<<20; MAX_FILE=128<<20
p=argparse.ArgumentParser(description=__doc__);p.add_argument('libdir',type=pathlib.Path);p.add_argument('output',type=pathlib.Path);p.add_argument('--source',required=True);p.add_argument('--root',action='append');p.add_argument('--inventory',type=pathlib.Path,required=True);p.add_argument('--allow-incomplete',action='store_true');p.add_argument('--oreo-source-linker-marker',action='store_true',help='opt in to the exact audited Oreo ld-android.so marker; not an executable provider');a=p.parse_args();root=a.libdir.resolve();roots=a.root or DEFAULT
if not root.is_dir():p.error('libdir not found')
if any(n not in PUBLIC for n in roots):p.error('roots must be public Android SONAMEs')
def inspect(n):
 if not NAME.fullmatch(n) or '..' in n or len(n)>255:raise ValueError('invalid SONAME '+n)
 f=(root/n).resolve(strict=True)
 if not f.is_relative_to(root) or not f.is_file():raise ValueError('unsafe library path '+n)
 size=f.stat().st_size
 if not 0<size<=MAX_FILE:raise ValueError('invalid library size '+n)
 with f.open('rb') as fh:hdr=fh.read(20)
 if hdr[:6]!=b'\x7fELF\x02\x01' or int.from_bytes(hdr[16:18],'little')!=3 or int.from_bytes(hdr[18:20],'little')!=183:raise ValueError('not executable AArch64 ET_DYN: '+n)
 # Dynamic tags and executable segment presence, not symbols in an SDK import-only archive.
 d=subprocess.check_output(['readelf','-dW',str(f)],text=True);ph=subprocess.check_output(['readelf','-lW',str(f)],text=True)
 soname=re.findall(r'\(SONAME\).*?\[(.*?)\]',d);needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',d)
 if soname!=[n]:raise ValueError('invalid SONAME: '+n)
 b=f.read_bytes();digest=hashlib.sha256(b).hexdigest()
 executable=bool(re.search(r'^\s*LOAD\s+.*\bE\b',ph,re.M))
 kind='executable-dso'
 if not executable:
  # Bionic's source-built ld_android.c is an empty link-name marker.
  # No generic non-executable DSO exemption: pin the exact audited ELF,
  # verify its shape and keep the usual strict path/ELF/hash/closure checks.
  if not (a.oreo_source_linker_marker and n=='ld-android.so' and digest=='5a28116b326a0f91c53f2a6b3170429b403fc6a207afc5d37cdd986c77f5597e'):
   raise ValueError('no executable PT_LOAD: '+n)
  symbols=subprocess.check_output(['readelf','--dyn-syms','--wide',str(f)],text=True)
  rows=[l for l in symbols.splitlines() if re.match(r'^\s*\d+:',l)]
  if needed or len(rows)!=1 or not re.search(r'\bUND\s*
queue=list(roots);seen=set();items={};files={};missing={};total=0
while queue:
 n=queue.pop(0)
 if n in seen:continue
 seen.add(n)
 if len(seen)>MAX_LIBS:raise SystemExit('closure exceeds 128 libraries')
 try:f,m=inspect(n)
 except (OSError,ValueError,subprocess.CalledProcessError) as e:missing[n]=str(e);continue
 total+=m['bytes']
 if total>MAX_TOTAL:raise SystemExit('closure exceeds 256 MiB')
 files[n]=f;items[n]=m;queue+=m['needed']
report=dict(apiLevel=26,abi='arm64-v8a',source=a.source,roots=roots,libraries=items,missing=missing,totalBytes=total)
a.inventory.parent.mkdir(parents=True,exist_ok=True);a.inventory.write_text(json.dumps(report,indent=2,sort_keys=True)+'\n')
print(f'{len(items)} libraries, {sum(x["visibility"]=="private" for x in items.values())} private, {len(missing)} missing, {total} bytes')
if missing and not a.allow_incomplete:raise SystemExit('incomplete closure; see inventory')
if not items:raise SystemExit('no system libraries recovered')
manifest=dict(version=2,apiLevel=26,abi='arm64-v8a',source=a.source,libraries=sorted(items),privateLibraries=sorted(n for n in items if n not in PUBLIC),sha256={n:items[n]['sha256'] for n in sorted(items)})
a.output.parent.mkdir(parents=True,exist_ok=True)
with zipfile.ZipFile(a.output,'w',zipfile.ZIP_DEFLATED) as z:
 z.writestr('profile.json',json.dumps(manifest,sort_keys=True,separators=(',',':')))
 for n in sorted(files):z.write(files[n],'lib/'+n)
print('profile SHA256',hashlib.sha256(a.output.read_bytes()).hexdigest())
,rows[0]) or re.search(r'\((?:INIT|FINI|INIT_ARRAY|FINI_ARRAY|REL|RELA|JMPREL|RELR|TEXTREL|ANDROID_REL|ANDROID_RELA)\)',d):
   raise ValueError('unexpected dynamic content in source linker marker')
  kind='oreo-source-linker-marker-no-code'
 return f,dict(sha256=digest,bytes=size,needed=sorted(set(needed)),visibility='public' if n in PUBLIC else 'private',kind=kind)
queue=list(roots);seen=set();items={};files={};missing={};total=0
while queue:
 n=queue.pop(0)
 if n in seen:continue
 seen.add(n)
 if len(seen)>MAX_LIBS:raise SystemExit('closure exceeds 128 libraries')
 try:f,m=inspect(n)
 except (OSError,ValueError,subprocess.CalledProcessError) as e:missing[n]=str(e);continue
 total+=m['bytes']
 if total>MAX_TOTAL:raise SystemExit('closure exceeds 256 MiB')
 files[n]=f;items[n]=m;queue+=m['needed']
report=dict(apiLevel=26,abi='arm64-v8a',source=a.source,roots=roots,libraries=items,missing=missing,totalBytes=total)
a.inventory.parent.mkdir(parents=True,exist_ok=True);a.inventory.write_text(json.dumps(report,indent=2,sort_keys=True)+'\n')
print(f'{len(items)} libraries, {sum(x["visibility"]=="private" for x in items.values())} private, {len(missing)} missing, {total} bytes')
if missing and not a.allow_incomplete:raise SystemExit('incomplete closure; see inventory')
if not items:raise SystemExit('no system libraries recovered')
manifest=dict(version=2,apiLevel=26,abi='arm64-v8a',source=a.source,libraries=sorted(items),privateLibraries=sorted(n for n in items if n not in PUBLIC),sha256={n:items[n]['sha256'] for n in sorted(items)})
a.output.parent.mkdir(parents=True,exist_ok=True)
with zipfile.ZipFile(a.output,'w',zipfile.ZIP_DEFLATED) as z:
 z.writestr('profile.json',json.dumps(manifest,sort_keys=True,separators=(',',':')))
 for n in sorted(files):z.write(files[n],'lib/'+n)
print('profile SHA256',hashlib.sha256(a.output.read_bytes()).hexdigest())

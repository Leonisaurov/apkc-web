#!/usr/bin/env python3
"""Real X11 clicks for a pinned review update, no imported owner APK."""
import argparse, pathlib, subprocess as sp, time, os, re, hashlib, json, csv, io, unicodedata
p=argparse.ArgumentParser()
for arg in ('gtk','core','fixture','icon','out'): p.add_argument('--'+arg,required=True,type=pathlib.Path)
p.add_argument('--base',required=True);p.add_argument('--target',required=True)
p.add_argument('--xdotool',required=True)
p.add_argument('--expected-manifest',required=True,type=pathlib.Path)
p.add_argument('--expected-manifest-sha',required=True)
p.add_argument('--expected-zip-sha',required=True)
a=p.parse_args(); out=a.out.resolve(); out.mkdir(mode=0o700,parents=True);data=pathlib.Path(os.environ['XDG_DATA_HOME'])/'apkc-emulator'
def xdo(*args):
 return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def window(name):
 try:return xdo('search','--onlyvisible','--name',name).splitlines()[-1]
 except (sp.CalledProcessError,IndexError):return None
def geometry(win):
 d=xdo('getwindowgeometry','--shell',win)
 return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',d,re.M)}
def screenshot(name):
 sp.run(['import','-window','root',str(out/(name+'.png'))],check=True)
def click(win,x,y):
 g=geometry(win);xdo('mousemove',g['X']+x,g['Y']+y,'click',1);time.sleep(.4)
def until(fn,seconds=15):
 deadline=time.monotonic()+seconds
 while time.monotonic()<deadline:
  x=fn()
  if x:return x
  time.sleep(.3)
 raise RuntimeError('timeout esperando '+str(fn))
env=os.environ.copy();env.pop('APKC_DESKTOP_OFFLINE',None); env.pop('GH_TOKEN',None); env.pop('GITHUB_TOKEN',None); env['XDG_CACHE_HOME']=str(out / 'cache'); env['PATH']=str(out / 'empty-PATH'); (out / 'empty-PATH').mkdir(); [(out / 'empty-PATH' / name).symlink_to('/usr/bin/'+name) for name in ('id','cat','grep','uname')]; assert not (out/'empty-PATH'/'go').exists() and not (out/'empty-PATH'/'git').exists()
expected_bytes=a.expected_manifest.read_bytes()
assert hashlib.sha256(expected_bytes).hexdigest()==a.expected_manifest_sha
expected=json.loads(expected_bytes)
assert expected['commit']==a.target and expected['os']=='linux' and expected['arch']=='arm64'
assert expected['archive_sha256']==a.expected_zip_sha
(out/'expected-arm64-release.json').write_bytes(expected_bytes)
print('Verified official aarch64 release metadata',a.expected_manifest_sha,'ZIP',a.expected_zip_sha,flush=True)
log=open(out/'gtk.log','w');proc=sp.Popen([str(a.gtk.resolve()),'--import',str(a.fixture.resolve())],env=env,stdout=log,stderr=sp.STDOUT,cwd=out)
try:
 win=until(lambda:window('APKC Emulator · Linux nativo GTK'));xdo('windowfocus',win)
 assert not (data/'updates').exists(), 'x86 updates namespace must remain absent'
 assert os.readlink('/proc/'+str(proc.pid)+'/exe')==str(data/'bootstrap-arm64'/a.base/'apkc-gtk')
 scanner=(data/'apps.json');until(scanner.exists);before=scanner.read_bytes()
 g=geometry(win)
 print(g,flush=True)
 assert len(json.loads(before)) == 1
 def installed_hashes():
  return {str(f.relative_to(data/'installed')):hashlib.sha256(f.read_bytes()).hexdigest() for f in (data/'installed').rglob('*') if f.is_file()}
 apks_before=installed_hashes(); assert apks_before
 print('APK registry SHA256 before',hashlib.sha256(before).hexdigest(), 'installed files', apks_before, flush=True)
 def locate_button(name):
  # Observe actual GTK text before clicking. Native runner font/geometry may
  # differ from x86. Never repeat API checks by clicking a disabled/error state.
  screenshot('wait')
  output=(out/'gtk.log').read_text(errors='replace')
  if any(line.startswith('Actualización:') for line in output.splitlines()): raise RuntimeError(output)
  rect=geometry(win); x0=rect['X']; y0=rect['Y']+rect['HEIGHT']//2
  crop=out/'status-crop.png'
  sp.run(['convert',str(out/'wait.png'),'-crop',f'420x{rect["HEIGHT"]-rect["HEIGHT"]//2}+{x0}+{y0}','-resize','200%',str(crop)],check=True)
  tsv=sp.check_output(['tesseract',str(crop),'stdout','--psm','6','tsv'],stderr=sp.DEVNULL,text=True)
  (out/'status.tsv').write_text(tsv)
  lines={}
  for token in csv.DictReader(io.StringIO(tsv),delimiter='\t'):
   if token.get('level')=='5' and token.get('text','').strip():
    key=tuple(token[k] for k in ('page_num','block_num','par_num','line_num'))
    lines.setdefault(key,[]).append(token)
  def normalize(text):return ''.join(c for c in unicodedata.normalize('NFKD',text.lower()) if not unicodedata.combining(c))
  for words in lines.values():
   text=normalize(' '.join(w['text'] for w in words))
   if name in text:
    left=min(int(w['left']) for w in words); right=max(int(w['left'])+int(w['width']) for w in words)
    top=min(int(w['top']) for w in words); bottom=max(int(w['top'])+int(w['height']) for w in words)
    return (int(x0-rect['X']+(left+right)/4),int(y0-rect['Y']+(top+bottom)/4))
  return None
 pos=until(lambda:locate_button('instalar actualizaci'),seconds=60)
 screenshot('before-click')
 click(win,*pos)
 dialog=until(lambda:window('Actualizar APKC Emulator'))
 screenshot('01-actualizacion-disponible')
 screenshot('02-consentimiento')
 # Esc first proves cancellation leaves registry and version pointer untouched.
 xdo('windowfocus',dialog);xdo('key','Escape');time.sleep(.6)
 assert not (data/'updates-arm64'/'current').exists()
 assert scanner.read_bytes()==before and installed_hashes()==apks_before
 screenshot('03-cancelada')
 click(win,*pos)
 dialog=until(lambda:window('Actualizar APKC Emulator'))
 gd=geometry(dialog)
 xdo('windowfocus',dialog)
 # GTK action buttons have Cancelar on the left, Descargar e instalar on the right.
 click(dialog,gd['WIDTH']-100,gd['HEIGHT']-19)
 screenshot('04-descargando')
 marker=data/'updates-arm64'/'current'
 def build_complete():
  if marker.exists():return True
  log.flush()
  output=(out/'gtk.log').read_text(errors='replace')
  if proc.poll() is not None or any(line.startswith('Actualización:') for line in output.splitlines()):
   raise RuntimeError(output)
  return False
 until(build_complete,seconds=730)
 assert proc.poll() is None,(out/'gtk.log').read_text()
 assert marker.read_text().strip()==a.target,marker.read_text()
 assert scanner.read_bytes()==before and installed_hashes()==apks_before
 assert not list((data/'updates-arm64').glob('.download-*')),"staging no eliminado"
 targetdir=data/'updates-arm64'/'versions'/a.target
 manifest=json.loads((targetdir/'manifest.json').read_text())
 assert manifest['from']==a.base and manifest['commit']==a.target and manifest['arch']=='arm64'
 assert manifest['studio']==expected['studio'] and manifest['emulator']==expected['emulator']
 assert manifest['sha256']==expected['sha256']
 assert {p.name for p in targetdir.iterdir()}=={'apkc','apkc-gtk','android-default-app-icon-api34.png','manifest.json'}
 for name in ('apkc','apkc-gtk'):
  header=(targetdir/name).read_bytes()[:20]
  assert header[:4]==b'\x7fELF' and header[4:6]==b'\x02\x01' and int.from_bytes(header[18:20],'little')==183, name
 print('PASS picked exact published ARM64 assets; both ELF e_machine=EM_AARCH64 (183), no x86 files',flush=True)
 for name,digest in manifest['sha256'].items():
  assert hashlib.sha256((targetdir/name).read_bytes()).hexdigest()==digest
 revision=sp.check_output([str(targetdir/'apkc-gtk'),'--version'],text=True,env=env).strip()
 assert revision=='APKC Emulator Linux '+a.target,revision
 print('ELF --version',revision,flush=True)
 time.sleep(.6);screenshot('05-instalada-reinicio-pendiente')
 restart_button=until(lambda:locate_button('reiniciar apk'),seconds=15)
 click(win,*restart_button)
 until(lambda:os.readlink('/proc/'+str(proc.pid)+'/exe')==str(targetdir/'apkc-gtk'),seconds=15)
 win=until(lambda:window('APKC Emulator · Linux nativo GTK'))
 xdo('windowfocus',win);time.sleep(3)
 screenshot('06-reiniciada-nueva-revision')
 assert scanner.read_bytes()==before and installed_hashes()==apks_before
 assert not (data/'updates').exists(), 'x86 update directory created by ARM client'
 xdo('key','ctrl+q');proc.wait(timeout=8);assert proc.returncode==0
 print('PASS HTTPS+confirmación/cancelación+descarga real precompilada sin Go/Git+exec nuevo ELF+registro idéntico')
 print('VERIFICADO',json.dumps(manifest,ensure_ascii=False))
 print('APK registry SHA256 after',hashlib.sha256(scanner.read_bytes()).hexdigest(), 'installed files', installed_hashes(), flush=True)
finally:
 if proc.poll() is None:
  proc.terminate()
  try:proc.wait(timeout=8)
  except sp.TimeoutExpired:proc.kill();proc.wait()
 log.close()

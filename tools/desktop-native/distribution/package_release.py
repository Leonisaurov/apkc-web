#!/usr/bin/env python3
"""Empaqueta exactamente los ELF ya calificados por CI; sin APK ni claves."""
import argparse, hashlib, json, pathlib, re, shutil, struct, subprocess, platform, tarfile, tempfile, zipfile
p=argparse.ArgumentParser()
for n in ('repo','core','gtk','out'): p.add_argument('--'+n,required=True,type=pathlib.Path)
for n in ('commit','studio','emulator'): p.add_argument('--'+n,required=True)
p.add_argument('--arch',choices=('amd64','arm64'),default='amd64')
a=p.parse_args()
suffix, machine = {'amd64':('x86_64',62), 'arm64':('aarch64',183)}[a.arch]
if platform.system() != 'Linux' or platform.machine() != suffix:
 raise SystemExit('El empaquetado requiere ejecución nativa de la arquitectura objetivo')
for v in (a.commit,a.studio,a.emulator): assert re.fullmatch('[a-f0-9]{40}',v),v
repo=a.repo.resolve()
def git(dir,*args):return subprocess.check_output(['git','-C',dir,*args],text=True).strip()
assert git(repo,'rev-parse','HEAD')==a.commit
assert git(repo,'ls-tree','HEAD','--','studio').split()==['160000','commit',a.studio,'studio']
assert git(repo/'studio','rev-parse','HEAD')==a.studio
assert git(repo/'studio','ls-tree','HEAD','--','apkc-emulador').split()==['160000','commit',a.emulator,'apkc-emulador']
assert git(repo/'studio/apkc-emulador','rev-parse','HEAD')==a.emulator

assets={'apkc':a.core.resolve(),'apkc-gtk':a.gtk.resolve(),'android-default-app-icon-api34.png':repo/'studio/apkc-emulador/assets/android-default-app-icon-api34.png'}
def sha(path):
 h=hashlib.sha256()
 with pathlib.Path(path).open('rb') as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
for name in ('apkc','apkc-gtk'):
 with assets[name].open('rb') as binary:
  header=binary.read(20)
 if len(header)!=20 or header[:7]!=b'\x7fELF\x02\x01\x01' or struct.unpack_from('<HH',header,16) not in ((2,machine),(3,machine)):
  raise SystemExit('ELF inesperado para '+a.arch+': '+name)
assert subprocess.check_output([a.gtk.resolve(),'--version'],text=True).strip()=='APKC Emulator Linux '+a.commit
a.out.mkdir(parents=True,exist_ok=False)
archive=a.out/f'apkc-linux-{suffix}.zip'
with zipfile.ZipFile(archive,'w',compression=zipfile.ZIP_DEFLATED,compresslevel=6) as z:
 for name,path in assets.items():z.write(path,name)
with tempfile.TemporaryDirectory() as t:
 pkg=pathlib.Path(t)/f'apkc-linux-{a.arch}';pkg.mkdir()
 for name,path in assets.items():
  shutil.copyfile(path,pkg/name)
  (pkg/name).chmod(0o755 if name in ('apkc','apkc-gtk') else 0o644)
 dist=repo/'tools/desktop-native/distribution'
 for name in ('run.sh','install.sh','launcher.sh','uninstall.sh'):shutil.copyfile(dist/name,pkg/name);(pkg/name).chmod(0o755)
 shutil.copyfile(repo/'studio/icons/icon-512.png',pkg/'project-icon.png')
 (pkg/'VERSION').write_text(a.commit+'\n')
 (pkg/'ARCH').write_text(a.arch+'\n')
 (pkg/'LEEME.txt').write_text(f'''APKC Emulator native Linux {suffix} — revisión {a.commit}
Arch Linux/GNOME: instala GTK 3 si falta (sudo pacman -S gtk3 vte3 desktop-file-utils).
NO necesita Go ni Git, ni para ejecutar ni para actualizar.
Para instalar por usuario: ./install.sh
o ./install.sh --no-global para omitir pregunta opcional sudo.
Comando: apkc-emulator (instalación en ~/.local/bin).
Si falta en PATH, el instalador configura nuevas sesiones GNOME/systemd.
En la terminal actual: export PATH="$HOME/.local/bin:$PATH".
También puedes ejecutar ~/.local/bin/apkc-emulator directamente.
Menú GNOME: APKC Emulator. Para probar sin instalar: ./run.sh.
Actualizaciones: revisiones de GitHub publicadas como binarios verificados,
con consentimiento y reinicio manual; --no-updates para desactivar el canal.
Desinstalador: ~/.local/share/apkc-emulator/uninstall-apkc (o XDG_DATA_HOME).
Conserva apps.json/installed al desinstalar. No ejecutes con sudo.
Studio: {a.studio}
Emulador: {a.emulator}
SHA256SUMS verifica los ficheros incluidos; no contiene APK de usuario.
''')
 licenses=pkg/'licenses';licenses.mkdir()
 for src,name in ((repo/'LICENSE','apkc-web.txt'),(repo/'apkc/LICENSE','apkc.txt'),(repo/'studio/LICENSE','apkc-studio.txt')):
  shutil.copyfile(src,licenses/name)
 shutil.copytree(repo/'studio/apkc-emulador/LICENSES',licenses/'emulador',dirs_exist_ok=True)
 if (repo/'NOTICE.md').is_file():shutil.copyfile(repo/'NOTICE.md',licenses/'NOTICE.md')
 modcache=pathlib.Path(subprocess.check_output(['go','env','GOMODCACHE'],text=True).strip())
 shutil.copyfile(modcache/'github.com/ebitengine/purego@v0.9.1/LICENSE',licenses/'purego.txt')
 checks=[]
 for path in sorted(pkg.rglob('*')):
  if path.is_file():checks.append(f'{sha(path)}  {path.relative_to(pkg).as_posix()}')
 (pkg/'SHA256SUMS').write_text('\n'.join(checks)+'\n')
 installer=a.out/f'apkc-linux-{suffix}.tar.gz'
 with tarfile.open(installer,'w:gz',compresslevel=6) as tar:tar.add(pkg,arcname=pkg.name)
manifest={'schema':1,'commit':a.commit,'studio':a.studio,'emulator':a.emulator,'os':'linux','arch':a.arch,'archive_sha256':sha(archive),'archive_bytes':archive.stat().st_size,'installer_sha256':sha(installer),'installer_bytes':installer.stat().st_size,'sha256':{k:sha(v) for k,v in assets.items()}}
(a.out/f'apkc-linux-{suffix}.json').write_text(json.dumps(manifest,indent=2,sort_keys=True)+'\n')
print(json.dumps(manifest,indent=2,sort_keys=True))

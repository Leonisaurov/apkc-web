#!/usr/bin/env bash
# Native ARM64 Linux hardware Binder transport differential, not a HIDL service manager.
set -euo pipefail
E=$(realpath "$1"); ART=$(realpath "$2"); SDK=$(realpath "$3"); CROSS=$(realpath "$4")
mkdir -p "$E"
test "$(uname -m)" = aarch64
uname -a | tee "$E/uname.txt"
getconf PAGESIZE | tee "$E/pagesize.txt"
if ! grep -qw binder /proc/filesystems; then
 sudo modprobe binder_linux 2>&1 | tee "$E/modprobe.log" || true
fi
if ! grep -qw binder /proc/filesystems; then
 sudo apt-get install -y "linux-modules-extra-$(uname -r)" >"$E/modules-install.log" 2>&1 || true
 sudo modprobe binder_linux >>"$E/modprobe.log" 2>&1 || true
fi
grep -w binder /proc/filesystems | tee "$E/filesystem.txt"
cat > "$E/binderfs-add.c" <<'C'
#include <linux/android/binderfs.h>
#include <fcntl.h>
#include <sys/ioctl.h>
#include <unistd.h>
#include <stdio.h>
#include <string.h>
int main(int argc,char**argv){
 if(argc!=3||strlen(argv[2])>=sizeof(((struct binderfs_device*)0)->name))return 2;
 int fd=open(argv[1],O_RDONLY|O_CLOEXEC);if(fd<0){perror("open control");return 3;}
 struct binderfs_device dev={0};strcpy(dev.name,argv[2]);
 if(ioctl(fd,BINDER_CTL_ADD,&dev)<0){perror("BINDER_CTL_ADD");return 4;}
 printf("%s %u:%u\n",dev.name,dev.major,dev.minor);close(fd);return 0;
}
C
cc -O2 -Wall -Wextra -Werror "$E/binderfs-add.c" -o "$E/binderfs-add"
BASE=$(mktemp -d)
cleanup(){ set +e; for root in "$BASE/original" "$BASE/candidate"; do sudo umount "$root/proc" 2>/dev/null; sudo umount "$root/dev/binderfs" 2>/dev/null; sudo umount "$root/dev" 2>/dev/null; done; sudo rm -rf "$BASE"; }
trap cleanup EXIT
for profile in original candidate; do
 R="$BASE/$profile"
 mkdir -p "$R/system/lib64" "$R/system/bin" "$R/dev" "$R/proc" "$R/data/local/tmp"
 if [ "$profile" = original ]; then
  cp -L "$SDK"/extracted/lib64/*.so "$R/system/lib64/"
  debugfs -R "dump /bin/linker64 $R/system/bin/linker64" "$SDK/system.raw.img" >> "$E/sdk-linker.log" 2>&1
  if ! test -s "$R/system/bin/linker64"; then debugfs -R "dump /system/bin/linker64 $R/system/bin/linker64" "$SDK/system.raw.img" >> "$E/sdk-linker.log" 2>&1; fi
 else
  cp "$ART"/nativebridge-order/candidate-lib64/*.so "$R/system/lib64/"
  cp "$ART/linker64" "$R/system/bin/linker64"
 fi
 chmod +x "$R/system/bin/linker64"
 cp "$ART/l6-build/libhwbinder/probe" "$R/local-probe"; cp "$CROSS" "$R/ipc-probe"; chmod +x "$R/"*-probe
 python3 - "$R" "$E/$profile-closure.json" <<'PY'
import pathlib,sys,hashlib,json,re,subprocess
r=pathlib.Path(sys.argv[1]); lib=r/'system/lib64'; visited={}; q=[r/'local-probe',r/'ipc-probe',r/'system/bin/linker64']
while q:
 p=q.pop()
 if p.name in visited: continue
 assert p.is_file(),p
 hdr=p.read_bytes()
 assert hdr[:6]==b'\x7fELF\x02\x01' and int.from_bytes(hdr[18:20],'little')==183,p
 d=subprocess.check_output(['readelf','-dW',p],text=True)
 deps=re.findall(r'\(NEEDED\).*?\[(.*?)\]',d)
 visited[p.name]={'sha256':hashlib.sha256(hdr).hexdigest(),'needed':deps}
 q.extend(lib/n for n in deps)
pathlib.Path(sys.argv[2]).write_text(json.dumps(visited,indent=2))
PY
 # Mount separate real Binder contexts; no host Android services are contacted.
 sudo mount -t tmpfs -o mode=0755 tmpfs "$R/dev"
 sudo mkdir "$R/dev/binderfs"
 sudo mount -t binder binder "$R/dev/binderfs"
 sudo "$E/binderfs-add" "$R/dev/binderfs/binder-control" hwbinder | tee "$E/$profile-device.txt"
 sudo ln -s binderfs/hwbinder "$R/dev/hwbinder"
 sudo test -c "$R/dev/hwbinder"
 sudo mknod -m 666 "$R/dev/null" c 1 3
 sudo mknod -m 666 "$R/dev/zero" c 1 5
 sudo mknod -m 666 "$R/dev/urandom" c 1 9
 sudo mount -t proc proc "$R/proc"
 set +e
 sudo timeout 30 strace -f -o "$E/$profile-parcel.strace" -e trace=openat,ioctl,mmap,exit_group chroot "$R" /local-probe >"$E/$profile-parcel.stdout" 2>"$E/$profile-parcel.stderr"; p=$?
 sudo timeout 30 strace -f -o "$E/$profile-local.strace" -e trace=openat,ioctl,mmap,exit_group chroot "$R" /ipc-probe local >"$E/$profile-local.stdout" 2>"$E/$profile-local.stderr"; l=$?
 sudo -n setsid --wait bash -c 'printf "%s\n" "$$" > "$1"; shift; exec "$@"' _ "$E/$profile-server.pid" timeout --kill-after=5s 75s strace -f -o "$E/$profile-server.strace" -e trace=execve,openat,ioctl,mmap,exit_group chroot "$R" /ipc-probe server >"$E/$profile-server.stdout" 2>"$E/$profile-server.stderr" &
 server=$!
 ready=0
 for i in $(seq 1 300); do
  if grep -qx READY "$E/$profile-server.stdout"; then ready=1;break;fi
  sleep .1
 done
 if [ "$ready" = 1 ]; then
  sudo timeout 30 strace -f -o "$E/$profile-client.strace" -e trace=openat,ioctl,mmap,exit_group chroot "$R" /ipc-probe client >"$E/$profile-client.stdout" 2>"$E/$profile-client.stderr"; c=$?
 else c=125;fi
 # Terminate only the dedicated server process group, not the host/sudo
 # wrapper. Avoid orphaned tracees holding /proc or binderfs mounted.
 if [ -s "$E/$profile-server.pid" ]; then
  pgid=$(cat "$E/$profile-server.pid")
  if [[ "$pgid" =~ ^[0-9]+$ ]] && [ "$pgid" -gt 1 ]; then
   sudo kill -TERM -- "-$pgid" 2>/dev/null
   for i in $(seq 1 30); do sudo kill -0 -- "-$pgid" 2>/dev/null || break; sleep .1; done
   sudo kill -KILL -- "-$pgid" 2>/dev/null
  fi
 fi
 for i in $(seq 1 50); do kill -0 "$server" 2>/dev/null || break; sleep .1; done
 kill -KILL "$server" 2>/dev/null
 wait "$server" 2>/dev/null; sr=$?; set -e
 printf 'parcel=%s\nlocal=%s\nserver_ready=%s\nclient=%s\nserver_wait=%s\n' "$p" "$l" "$ready" "$c" "$sr" >"$E/$profile.status"
 sudo chmod -R a+rX "$E"
 sudo umount "$R/proc"; sudo umount "$R/dev/binderfs"; sudo umount "$R/dev"
done
python3 - "$E" <<'PY'
import pathlib,re,json,sys
e=pathlib.Path(sys.argv[1]); rows={}
for name in ('original','candidate'):
 st=dict(x.split('=') for x in (e/(name+'.status')).read_text().splitlines())
 rows[name]=st
 st['local_outputs']=[(e/(name+'-'+x+'.stdout')).read_text() for x in ('parcel','local')]
 t=(e/(name+'-client.stdout')).read_text() if (e/(name+'-client.stdout')).exists() else ''
 s=(e/(name+'-server.stdout')).read_text()
 client=[tuple(map(int,m)) for m in re.findall(r'CLIENT pid=(\d+) server=(\d+) request=(-?\d+) reply=(-?\d+)',t)]
 server=[tuple(map(int,m)) for m in re.findall(r'SERVER pid=(\d+) caller=(\d+) request=(-?\d+)',s)]
 st['messages']=len(client)
 st['cross_process_verified']=len(client)==len(server)==4 and all(c!=p and y==x+1 and (p,c,x) in server for c,p,x,y in client) and [x[2] for x in client]==[0,41,1234567,-19]
 st['real_driver']=all((e/(name+'-'+role+'.strace')).exists() and re.search(r'BINDER_WRITE_READ|0xc0306201', (e/(name+'-'+role+'.strace')).read_text()) for role in ('server','client'))
 st['hardware_device_verified']=all((e/(name+'-'+role+'.strace')).exists() and re.search(r'openat\([^\n]*"/dev/hwbinder"[^\n]*\)\s+=\s+[0-9]+', (e/(name+'-'+role+'.strace')).read_text()) for role in ('server','client'))
 st['context_manager_verified']=bool(re.search(r'BINDER_SET_CONTEXT_MGR[^\n]*=\s*0', (e/(name+'-server.strace')).read_text()))
 st['provider_verified']='PROVIDER /system/lib64/libhwbinder.so' in t and 'PROVIDER /system/lib64/libhwbinder.so' in s
 st['pass']=st['parcel']==st['local']==st['client']=='0' and st['server_ready']=='1' and st['cross_process_verified'] and st['real_driver'] and st['provider_verified'] and st['hardware_device_verified'] and st['context_manager_verified']
report={'profiles':rows,'local_equal':rows['original']['local_outputs']==rows['candidate']['local_outputs'],'domain':'hwbinder','hidl_service_manager':'NOT_TESTED','android_services':'NOT_TESTED','gpu':'NOT_TESTED'}
(e/'result.json').write_text(json.dumps(report,indent=2));print(json.dumps(report,indent=2))
assert report['local_equal'] and all(x['pass'] for x in rows.values()),report
PY

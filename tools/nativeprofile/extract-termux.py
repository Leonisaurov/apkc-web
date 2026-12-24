#!/usr/bin/env python3
"""Extract original ARM64 ELF and bootstrap member without executing or modifying the APK."""
import argparse,io,zipfile,struct,pathlib,hashlib
p=argparse.ArgumentParser();p.add_argument('apk',type=pathlib.Path);p.add_argument('out',type=pathlib.Path);a=p.parse_args();a.out.mkdir(parents=True,exist_ok=True)
with zipfile.ZipFile(a.apk) as apk:
 bootstrap=apk.read('lib/arm64-v8a/libtermux-bootstrap.so');termux=apk.read('lib/arm64-v8a/libtermux.so')
 end=bootstrap.rfind(b'PK\x05\x06');assert end>=0 and end+22<=len(bootstrap)
 with zipfile.ZipFile(io.BytesIO(bootstrap[:end+22+struct.unpack_from('<H',bootstrap,end+20)[0]])) as z:
  binary=z.read('bin/update-alternatives')
 for n,b in [('libtermux.so',termux),('update-alternatives',binary)]:
  assert b[:6]==b'\x7fELF\x02\x01' and int.from_bytes(b[18:20],'little')==183
  (a.out/n).write_bytes(b);print(hashlib.sha256(b).hexdigest(),n,len(b))
 print(hashlib.sha256(a.apk.read_bytes()).hexdigest(),'original APK')

#!/bin/bash
# Official SDK system image used transiently for integration tests; do not redistribute its DSOs.
set -euxo pipefail
OUT=$(realpath -m "${1:?output directory}"); mkdir -p "$OUT"; cd "$OUT"
BASE=https://dl.google.com/android/repository/sys-img
# Prefer the historical default AOSP image. The SDK metadata may have retired it.
URL="$BASE/android/arm64-v8a-26_r01.zip"
if ! curl -fL --retry 1 --connect-timeout 20 --max-time 300 "$URL" -o image.zip; then
  URL="$BASE/google_apis/arm64-v8a-26_r03.zip"
  curl -fL --retry 1 --connect-timeout 20 --max-time 300 "$URL" -o image.zip
fi
printf '%s\n' "$URL" > source-url.txt
sha256sum image.zip > source.sha256
# Only extract the named system image; avoid ZIP path traversal and unbounded inflation.
python3 - <<'PY'
import zipfile,shutil
with zipfile.ZipFile('image.zip') as z:
 xs=[x for x in z.infolist() if x.filename.rsplit('/',1)[-1]=='system.img']
 assert len(xs)==1 and 0<xs[0].file_size<=8<<30, 'ambiguous or oversized system image'
 with z.open(xs[0]) as src,open('system.img','wb') as dst:shutil.copyfileobj(src,dst,1<<20)
PY
if [[ $(od -An -tx4 -N4 system.img | tr -d ' ') == ed26ff3a ]]; then
  simg2img system.img system.raw.img
else
  mv system.img system.raw.img
fi
# Read ext4 without mounting the image or executing code from it.
file system.raw.img
debugfs -R 'ls -l /' system.raw.img | tee root-list.txt
debugfs -R 'cat /build.prop' system.raw.img > build.prop 2>debugfs.log || true
grep -E 'ro.build.version|ro.product.cpu.abi' build.prop || true
if ! grep -qx 'ro.build.version.sdk=26' build.prop; then
 debugfs -R 'cat /system/build.prop' system.raw.img > build.prop 2>>debugfs.log
fi
grep -E 'ro.build.version|ro.product.cpu.abi' build.prop || true
grep -qE '^ro\.build\.version\.sdk=26[[:space:]]* -p extracted
debugfs -R 'rdump /lib64 extracted' system.raw.img >>debugfs.log 2>&1 || true
if [[ ! -f extracted/lib64/libc.so ]]; then debugfs -R 'rdump /system/lib64 extracted' system.raw.img >>debugfs.log 2>&1; fi
find extracted -maxdepth 3 -name 'libc.so' -o -name 'libOpenSLES.so'
test -f extracted/lib64/libc.so || { tail -60 debugfs.log; exit 1; }
printf 'SDK %s, image %s\n' "$URL" "$(cut -d' ' -f1 source.sha256)"
 build.prop || { cat debugfs.log; exit 1; }
mkdir -p extracted
debugfs -R 'rdump /lib64 extracted' system.raw.img >>debugfs.log 2>&1 || true
if [[ ! -f extracted/lib64/libc.so ]]; then debugfs -R 'rdump /system/lib64 extracted' system.raw.img >>debugfs.log 2>&1; fi
test -f extracted/lib64/libc.so
printf 'SDK %s, image %s\n' "$URL" "$(cut -d' ' -f1 source.sha256)"

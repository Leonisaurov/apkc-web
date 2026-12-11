#!/bin/sh
set -eu
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
OUT=$1
mkdir -p "$OUT"
# TEST ONLY: these are linker conformance fixtures, never system service implementations.
CC=${CLANG:-clang}
"$CC" --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O2 -Wl,-soname,libn3private.so -Wl,--pack-dyn-relocs=android -o "$OUT/libn3private.so" "$HERE/n3-private.c"
"$CC" --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O2 -Wl,-soname,libOpenSLES.so -Wl,--pack-dyn-relocs=android -L"$OUT" -ln3private -o "$OUT/libOpenSLES.so" "$HERE/n3-public.c"
"$CC" --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O2 -Wl,-soname,libn3consumer.so -Wl,--pack-dyn-relocs=android -L"$OUT" -lOpenSLES -o "$OUT/libn3consumer.so" "$HERE/n3-consumer.c"
"$CC" --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O2 -Wl,-soname,libn3direct.so -L"$OUT" -ln3private -o "$OUT/libn3direct.so" "$HERE/n3-direct.c"
"$CC" --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -pie -fPIC -O2 -Wl,-e,_start -Wl,--dynamic-linker=/system/bin/linker64 -L"$OUT" -lOpenSLES -o "$OUT/n3-process" "$HERE/n3-process.c"
for f in "$OUT"/lib*.so "$OUT/n3-process"; do readelf -dW "$f"; done

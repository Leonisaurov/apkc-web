#!/bin/sh
set -eu
HERE=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
OUT=$1
mkdir -p "$OUT"
sh "$HERE/n3-build.sh" "$OUT"
"${CLANG:-clang}" --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O2 -Wl,-soname,libn4consumer.so -Wl,--pack-dyn-relocs=android -Wl,-z,relro,-z,now -L"$OUT" -lOpenSLES -o "$OUT/libn4consumer.so" "$HERE/n4-consumer.c"
readelf -lWd "$OUT/libn4consumer.so"

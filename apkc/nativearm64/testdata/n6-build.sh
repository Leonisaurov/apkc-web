#!/bin/sh
set -eu
OUT=${1:?output directory}
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$OUT"
clang --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -femulated-tls -shared -fPIC -O2 -Wl,-soname,libn6consumer.so -Wl,--pack-dyn-relocs=android -o "$OUT/libn6consumer.so" "$HERE/n6-consumer.c"
readelf -rW "$OUT/libn6consumer.so"
readelf -Ws "$OUT/libn6consumer.so" | grep -E 'emutls|JNI_OnLoad|Java_apkc_N6_probe'
sha256sum "$OUT/libn6consumer.so"

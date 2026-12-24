#!/bin/sh
set -eu
OUT=${1:?output directory}
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$OUT"
clang --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O2 -Wl,-soname,libn5consumer.so -Wl,--pack-dyn-relocs=android -o "$OUT/libn5modern.so" "$HERE/n5-consumer.c"
python3 "$HERE/n5-pack-legacy.py" "$OUT/libn5modern.so" "$OUT/libn5consumer.so"
readelf -dW "$OUT/libn5consumer.so"
sha256sum "$OUT/libn5consumer.so"

#!/bin/sh
set -eu
OUT=${1:?output directory}
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$OUT"
clang --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O1 -fno-vectorize -fno-slp-vectorize -Wl,-soname,libn7consumer.so -Wl,--pack-dyn-relocs=android -o "$OUT/libn7consumer.so" "$HERE/n7-vectors.S" "$HERE/n7-consumer.c"
sha256sum "$OUT/libn7consumer.so"

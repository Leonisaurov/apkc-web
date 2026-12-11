#!/bin/sh
set -eu
OUT=${1:?output directory}
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$OUT"
clang --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O1 -fno-vectorize -fno-slp-vectorize -Wl,-soname,libn8consumer.so -Wl,--pack-dyn-relocs=android -o "$OUT/libn8consumer.so" "$HERE/n8-vectors.S" "$HERE/n8-consumer.c"
sha256sum "$OUT/libn8consumer.so"

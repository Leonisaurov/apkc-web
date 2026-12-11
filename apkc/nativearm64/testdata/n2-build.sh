#!/bin/sh
set -eu
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
OUT=$1
mkdir -p "$OUT"
# The camera SONAME is a deliberately isolated test of namespace selection, not a camera implementation.
clang --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O2 -Wl,-soname,libcamera2ndk.so -Wl,--pack-dyn-relocs=android -o "$OUT/libcamera2ndk.so" "$HERE/n2-provider.c"
clang --target=aarch64-linux-android26 -fuse-ld=lld -nostdlib -shared -fPIC -O2 -Wl,-soname,libn2consumer.so -Wl,--pack-dyn-relocs=android -Wl,--no-as-needed -L"$OUT" -lcamera2ndk -o "$OUT/libn2consumer.so" "$HERE/n2-consumer.c"
readelf -dW "$OUT/libn2consumer.so"

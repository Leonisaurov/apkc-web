#!/bin/sh
set -eu
out="$1"
mkdir -p "$out"
clang --target=aarch64-linux-android26 -fPIC -fno-stack-protector -shared -nostdlib -fuse-ld=lld -Wl,--hash-style=sysv,-soname,librenderprobe.so -O1 -o "$out/librenderprobe.so" "$(dirname "$0")/render.c"

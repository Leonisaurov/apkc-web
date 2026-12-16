#!/usr/bin/env bash
set -euo pipefail
out=${1:?output directory}
mkdir -p "$out"
clang --target=aarch64-linux-android26 -fPIC -fno-stack-protector -ffreestanding -O1 -nostdlib -fuse-ld=lld -shared -Wl,--hash-style=sysv,-soname,libn10.so -o "$out/libn10.so" "$(dirname "$0")/n10-threads.c"

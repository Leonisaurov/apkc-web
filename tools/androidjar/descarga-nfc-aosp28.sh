#!/usr/bin/env bash
# Fetch only the Apache framework sources backing the API 28 compile projection.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
out=$(realpath -m -- "${1:?indica un directorio de salida nuevo}")
test ! -e "$out"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
base=https://android.googlesource.com/platform/frameworks/base/+/6549309f6c473b792ec62d1aebadec62bcf07827/core/java/android/nfc/tech
while read -r hash name; do
  [[ "$hash" =~ ^[0-9a-f]{64}$ && "$name" =~ ^[A-Za-z]+\.java$ ]]
  curl --fail --silent --show-error --retry 2 --max-time 25 -- "$base/$name?format=TEXT" |
    base64 --decode > "$scratch/$name"
done < "$root/aosp/28-nfc-inherited.sha256"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/28-nfc-inherited.sha256")
mkdir -- "$out"
cp -- "$scratch"/*.java "$out/"

#!/usr/bin/env bash
# Public declaration file + original license metadata only (no SDK).
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
out=$(realpath -m -- "${1:?indica un directorio de salida nuevo}")
test ! -e "$out"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
while read -r file repo path; do
  [[ "$repo" = external/icu && "$file" =~ ^[a-zA-Z0-9.-]+$ && "$path" =~ ^[a-zA-Z0-9_./-]+$ ]]
  curl --fail --silent --show-error --retry 2 --max-time 25 --     "https://android.googlesource.com/platform/$repo/+/ad6f46bf612dd9babe50f6ba3382b5509f32d7a9/$path?format=TEXT" |
    base64 --decode >"$scratch/$file"
done < "$root/aosp/32-icu.fuentes"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/32-icu.sha256")
mkdir -- "$out"
cp -- "$scratch"/* "$out/"

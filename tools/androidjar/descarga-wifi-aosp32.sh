#!/usr/bin/env bash
# Public declarations and license metadata only.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
out=$(realpath -m -- "${1:?indica un directorio de salida nuevo}")
test ! -e "$out"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
while read -r file repo path; do
  [[ "$file" =~ ^[a-zA-Z0-9.-]+$ && "$path" =~ ^[a-zA-Z0-9_./-]+$ ]]
  case "$repo" in
    packages/modules/Wifi) commit=e9563385825fb468b80da9fd4966b28bfd28aaa7 ;;
    build/soong) commit=ca3328fb3c28ecf5a10a17abda2337ac1733c286 ;;
    *) exit 1 ;;
  esac
  curl --fail --silent --show-error --retry 2 --max-time 25 -- \
    "https://android.googlesource.com/platform/$repo/+/$commit/$path?format=TEXT" |
    base64 --decode >"$scratch/$file"
done <"$root/aosp/32-wifi.fuentes"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/32-wifi.sha256")
mkdir -- "$out"
cp -- "$scratch"/* "$out/"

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
    packages/modules/Wifi) commit=b582c6a0e870930b6959baaffb439c96235eb2b7 ;;
    build/soong) commit=1e61b62adce50e5af56b08545da08efddba5c6c9 ;;
    *) exit 1 ;;
  esac
  curl --fail --silent --show-error --retry 2 --max-time 25 -- \
    "https://android.googlesource.com/platform/$repo/+/$commit/$path?format=TEXT" |
    base64 --decode >"$scratch/$file"
done <"$root/aosp/31-wifi.fuentes"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/31-wifi.sha256")
mkdir -- "$out"
cp -- "$scratch"/* "$out/"

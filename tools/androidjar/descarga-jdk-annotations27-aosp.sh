#!/usr/bin/env bash
# Only pinned declarations and original license attribution.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
api=${1:?indica API 27 o 28}
[[ "$api" == 27 || "$api" == 28 ]]
out=$(realpath -m -- "${2:?indica directorio de salida nuevo}")
test ! -e "$out"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
while read -r file repo commit path; do
  [[ "$file" =~ ^[a-zA-Z0-9.-]+$ && "$commit" =~ ^[a-f0-9]{40}$ && "$path" =~ ^[a-zA-Z0-9_./-]+$ ]]
  case "$repo" in libcore|prebuilts/sdk) ;; *) exit 1 ;; esac
  curl --fail --silent --show-error --retry 2 --max-time 25 -- \
    "https://android.googlesource.com/platform/$repo/+/$commit/$path?format=TEXT" |
    base64 --decode >"$scratch/$file"
done <"$root/aosp/$api-jdkannotations27.fuentes"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/$api-jdkannotations27.sha256")
mkdir -- "$out"
cp -- "$scratch"/* "$out/"

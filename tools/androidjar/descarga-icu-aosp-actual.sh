#!/usr/bin/env bash
# Version-pinned public declarations and the module's complete attribution.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
api=${1:?indica la API 34 o 35}
out=$(realpath -m -- "${2:?indica un directorio de salida nuevo}")
test ! -e "$out"
case "$api" in
  34) commit=29f149a06ec84c4da6da53f36a354042140a7af6 ;;
  35) commit=cf305aeb6df416fa81cfc98bd73d913ee781175d ;;
  *) exit 1 ;;
esac
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
while read -r file repo path; do
  [[ "$repo" = external/icu && "$file" =~ ^[a-zA-Z0-9.-]+$ && "$path" =~ ^[a-zA-Z0-9_./-]+$ ]]
  curl --fail --silent --show-error --retry 2 --max-time 25 -- \
    "https://android.googlesource.com/platform/$repo/+/$commit/$path?format=TEXT" |
    base64 --decode >"$scratch/$file"
done <"$root/aosp/$api-icu.fuentes"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/$api-icu.sha256")
mkdir -- "$out"
cp -- "$scratch"/* "$out/"

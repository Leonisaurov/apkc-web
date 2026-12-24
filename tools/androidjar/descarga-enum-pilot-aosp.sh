#!/usr/bin/env bash
# Public declaration evidence only. No SDK binaries.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
api=${1:?indica API34 o API35}
[[ "$api" == 34 || "$api" == 35 ]]
out=$(realpath -m -- "${2:?indica directorio nuevo}")
profile=${3:-enum-pilot}
case "$profile" in enum-pilot|enum-extra) ;; *) exit 2 ;; esac
test ! -e "$out"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
while read -r file repo commit path; do
 [[ "$file" =~ ^[a-zA-Z0-9.-]+$ && "$commit" =~ ^[a-f0-9]{40}$ && "$path" =~ ^[a-zA-Z0-9_./-]+$ ]]
 case "$repo" in libcore|prebuilts/sdk) ;; *) exit 1 ;; esac
 curl --fail --silent --show-error --retry 2 --max-time 30 -- \
  "https://android.googlesource.com/platform/$repo/+/$commit/$path?format=TEXT" |
  base64 --decode >"$scratch/$file"
done <"$root/aosp/$api-$profile.fuentes"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/$api-$profile.sha256")
mkdir -- "$out"
cp -- "$scratch"/* "$out/"

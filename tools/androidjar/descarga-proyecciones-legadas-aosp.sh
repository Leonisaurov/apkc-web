#!/usr/bin/env bash
# Pinned source and attribution only, no SDK binaries.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
api=${1:?indica API 27 o 28}
[[ "$api" == 27 || "$api" == 28 ]]
profile=${2:?indica legacy-keyset, legacy-backup, legacy-websync o flaky27}
case "$profile" in legacy-keyset|legacy-backup|legacy-websync) ;; flaky27) [[ "$api" == 27 ]] ;; *) exit 2 ;; esac
out=$(realpath -m -- "${3:?indica directorio nuevo}")
test ! -e "$out"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
while read -r file repo commit path; do
 [[ "$file" =~ ^[a-zA-Z0-9.-]+$ && "$commit" =~ ^[a-f0-9]{40}$ && "$path" =~ ^[a-zA-Z0-9_./-]+$ ]]
 case "$repo" in libcore|frameworks/base|prebuilts/sdk) ;; *) exit 1 ;; esac
 curl --fail --silent --show-error --retry 2 --max-time 25 -- \
  "https://android.googlesource.com/platform/$repo/+/$commit/$path?format=TEXT" |
  base64 --decode >"$scratch/$file"
done <"$root/aosp/$api-$profile.fuentes"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/$api-$profile.sha256")
mkdir -- "$out"
cp -- "$scratch"/* "$out/"

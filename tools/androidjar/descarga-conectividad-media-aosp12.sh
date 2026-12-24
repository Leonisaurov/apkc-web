#!/usr/bin/env bash
# Descarga solo declaraciones de API pública y atribución, no binarios SDK.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
api=${1:?indica API 31 o 32}
case "$api" in 31|32) ;; *) exit 2 ;; esac
modulo=${2:?indica connectivity o mediaprovider}
case "$modulo" in connectivity|mediaprovider) ;; *) exit 2 ;; esac
out=$(realpath -m -- "${3:?indica directorio de salida nuevo}")
test ! -e "$out"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
while read -r file repo commit path; do
  [[ "$file" =~ ^[a-zA-Z0-9.-]+$ && "$commit" =~ ^[a-f0-9]{40}$ && "$path" =~ ^[a-zA-Z0-9_./-]+$ ]]
  case "$modulo/$repo" in
    connectivity/packages/modules/Connectivity|connectivity/build/soong|mediaprovider/packages/providers/MediaProvider) ;;
    *) exit 1 ;;
  esac
  curl --fail --silent --show-error --retry 2 --max-time 25 -- \
    "https://android.googlesource.com/platform/$repo/+/$commit/$path?format=TEXT" |
    base64 --decode >"$scratch/$file"
done <"$root/aosp/$api-$modulo.fuentes"
(cd "$scratch"; sha256sum --strict --check "$root/aosp/$api-$modulo.sha256")
mkdir -- "$out"
cp -- "$scratch"/* "$out/"

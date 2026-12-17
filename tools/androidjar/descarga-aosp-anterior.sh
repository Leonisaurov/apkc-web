#!/usr/bin/env bash
# Solo baja firmas públicas y atribuciones. No abre ni descarga JARs de SDK.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
api=${1:?nivel de API obligatorio}
out=${2:?directorio nuevo obligatorio}
case "$api" in
  27) tag=android-8.1.0_r1 ;;
  28) tag=android-9.0.0_r1 ;;
  29) tag=android-10.0.0_r1 ;;
  30) tag=android-11.0.0_r1 ;;
  31) tag=android-12.0.0_r1 ;;
  32) tag=android-12.1.0_r1 ;;
  33) tag=android-13.0.0_r1 ;;
  *) echo "Nivel no admitido por esta descarga: $api" >&2; exit 2 ;;
esac
mkdir -- "$out"
while read -r nombre repo ruta; do
  curl --fail --silent --show-error --location --retry 2 --max-time 90 \
    "https://android.googlesource.com/platform/$repo/+/refs/tags/$tag/$ruta?format=TEXT" |
    base64 -d > "$out/$nombre"
done < "$here/aosp/$api.fuentes"
(cd -- "$out" && sha256sum --strict -c "$here/aosp/$api.sha256")

#!/bin/sh
# Lanzador Linux: frontend GTK en Go, núcleo APKC ELF. El frontend web queda disponible por --web.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
if [ "${1:-}" = "--web" ]; then shift; exec sh "$ROOT/tools/desktop-web-linux.sh" "$@"; fi
DATA=${APKC_DESKTOP_DATA:-${XDG_DATA_HOME:-$HOME/.local/share}/apkc-emulator}
CACHE=${APKC_DESKTOP_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/apkc-emulator}
mkdir -p "$DATA" "$CACHE"
chmod 700 "$DATA" "$CACHE"
umask 077
sh "$ROOT/tools/materializar-emulador.sh" "$ROOT"
GOOS=linux GOARCH="$(go env GOARCH)" CGO_ENABLED=0 go build -C "$ROOT/apkc" -o "$CACHE/apkc" .
GOOS=linux GOARCH="$(go env GOARCH)" CGO_ENABLED=0 go build -C "$ROOT/tools/desktop-native" -o "$CACHE/apkc-gtk" .
exec "$CACHE/apkc-gtk" --apkc "$CACHE/apkc" --data "$DATA" --default-icon "$ROOT/studio/apkc-emulador/assets/android-default-app-icon-api34.png" "$@"

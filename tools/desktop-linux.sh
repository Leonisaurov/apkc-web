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
REV=
CHANNEL=review/linux-native-parity-20270102
HEAD_SHA=$(git -C "$ROOT" rev-parse HEAD)
BRANCH=$(git -C "$ROOT" symbolic-ref --short -q HEAD || true)
CHANNEL_SHA=$(git -C "$ROOT" rev-parse --verify "refs/remotes/origin/$CHANNEL" 2>/dev/null || true)
if [ "$BRANCH" = "$CHANNEL" ] || [ "$HEAD_SHA" = "$CHANNEL_SHA" ]; then REV=$HEAD_SHA; fi
GOOS=linux GOARCH="$(go env GOARCH)" CGO_ENABLED=0 go build -C "$ROOT/tools/desktop-native" -ldflags "-X main.releaseCommit=$REV" -o "$CACHE/apkc-gtk" .
exec "$CACHE/apkc-gtk" --apkc "$CACHE/apkc" --data "$DATA" --default-icon "$ROOT/studio/apkc-emulador/assets/android-default-app-icon-api34.png" "$@"

#!/bin/sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
DATA=${APKC_DESKTOP_DATA:-${XDG_DATA_HOME:-$HOME/.local/share}/apkc-emulator}
CACHE=${APKC_DESKTOP_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/apkc-emulator}
mkdir -p "$DATA" "$CACHE"
chmod 700 "$DATA" "$CACHE"
umask 077
# Un proceso por registro, para impedir escrituras simultáneas.
exec 9>"$DATA/.lock"
flock -n 9 || { echo "Ya hay una instancia usando $DATA" >&2; exit 2; }
sh "$ROOT/tools/materializar-emulador.sh" "$ROOT"
GOOS=linux GOARCH="$(go env GOARCH)" CGO_ENABLED=0 go build -C "$ROOT/apkc" -o "$CACHE/apkc" .
exec node "$ROOT/tools/desktop/server.mjs" "$CACHE/apkc" "$DATA"

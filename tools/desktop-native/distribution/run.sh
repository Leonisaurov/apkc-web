#!/bin/sh
set -eu
[ "$(id -u)" -ne 0 ] || { echo 'APKC Emulator se ejecuta como usuario, nunca como root.' >&2; exit 1; }
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
DATA=${APKC_DESKTOP_DATA:-${XDG_DATA_HOME:-"$HOME/.local/share"}/apkc-emulator}
exec "$HERE/apkc-gtk" --apkc "$HERE/apkc" --data "$DATA" --default-icon "$HERE/android-default-app-icon-api34.png" "$@"

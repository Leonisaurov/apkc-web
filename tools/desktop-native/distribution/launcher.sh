#!/bin/sh
# APKC-LINUX-REVIEW-MANAGED-LAUNCHER-v1
set -eu
[ "$(id -u)" -ne 0 ] || { echo 'APKC Emulator se ejecuta como usuario, nunca como root.' >&2; exit 1; }
if [ -z "${HOME:-}" ]; then echo 'HOME no definido' >&2; exit 1; fi
ROOT=${XDG_DATA_HOME:-"$HOME/.local/share"}/apkc-emulator
[ -f "$ROOT/bootstrap-current" ] || { echo 'APKC Emulator no está instalado para este usuario.' >&2; exit 1; }
REV=$(cat "$ROOT/bootstrap-current")
printf '%s\n' "$REV" | grep -Eq '^[a-f0-9]{40}$' || { echo 'Puntero de instalación inválido' >&2; exit 1; }
DIR=$ROOT/bootstrap/$REV
DATA=${APKC_DESKTOP_DATA:-"$ROOT"}
exec "$DIR/apkc-gtk" --apkc "$DIR/apkc" --data "$DATA" --default-icon "$DIR/android-default-app-icon-api34.png" "$@"

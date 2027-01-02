#!/bin/sh
set -eu
[ "$(id -u)" -ne 0 ] || { echo 'APKC Emulator se ejecuta como usuario, nunca como root.' >&2; exit 1; }
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
[ "$(uname -s)" = Linux ] || { echo 'Sólo Linux.' >&2; exit 1; }
case "$(uname -m)" in
  x86_64) ARCH=amd64; MACHINE=3e;;
  aarch64) ARCH=arm64; MACHINE=b7;;
  *) echo 'Arquitectura no admitida.' >&2; exit 1;;
esac
[ "$(cat "$HERE/ARCH")" = "$ARCH" ] || { echo 'Paquete de otra arquitectura.' >&2; exit 1; }
same_arch_elf() (
  set -- $(LC_ALL=C od -An -tx1 -N20 -- "$1")
  [ "$#" -eq 20 ] && [ "$1 $2 $3 $4 $5 $6 $7" = '7f 45 4c 46 02 01 01' ] &&
    { [ "${17}" = 02 ] || [ "${17}" = 03 ]; } &&
    [ "${18} ${19} ${20}" = "00 $MACHINE 00" ]
)
same_arch_elf "$HERE/apkc" && same_arch_elf "$HERE/apkc-gtk" || { echo 'ELF de otra arquitectura o inválido.' >&2; exit 1; }
DATA=${APKC_DESKTOP_DATA:-${XDG_DATA_HOME:-"$HOME/.local/share"}/apkc-emulator}
exec "$HERE/apkc-gtk" --apkc "$HERE/apkc" --data "$DATA" --default-icon "$HERE/android-default-app-icon-api34.png" "$@"

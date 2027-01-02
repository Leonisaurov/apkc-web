#!/bin/sh
set -eu
[ "$(id -u)" -ne 0 ] || { echo 'Ejecuta uninstall-apkc sin sudo.' >&2; exit 1; }
[ -n "${HOME:-}" ] || exit 1
XDG=${XDG_DATA_HOME:-"$HOME/.local/share"}
case "$HOME:$XDG" in /*:/*) ;; *) echo 'Ruta XDG no válida.' >&2; exit 1;; esac
ROOT=$XDG/apkc-emulator
[ "$(uname -s)" = Linux ] || { echo 'Sólo Linux.' >&2; exit 1; }
case "$(uname -m)" in
  x86_64) SUFFIX=; OTHER=-arm64;;
  aarch64) SUFFIX=-arm64; OTHER=;;
  *) echo 'Arquitectura no admitida.' >&2; exit 1;;
esac
MARKER=$ROOT/install-managed-v1
[ -f "$MARKER" ] && [ ! -L "$MARKER" ] && grep -Fxq 'APKC Linux native review install v1' "$MARKER" || { echo 'Instalación gestionada no encontrada.' >&2; exit 1; }
# Rechaza retirar ejecutables mientras el propio registro está en uso.
if [ -e "$ROOT/.lock" ] || [ -L "$ROOT/.lock" ]; then
  [ -f "$ROOT/.lock" ] && [ ! -L "$ROOT/.lock" ] || { echo 'Bloqueo de registro no válido.' >&2; exit 1; }
  if command -v flock >/dev/null 2>&1; then
    exec 9< "$ROOT/.lock"
    flock -n 9 || { echo 'Cierra APKC Emulator antes de desinstalar.' >&2; exit 1; }
  fi
fi
case "${1:-}" in --yes) ANSWER=s;; '') printf '¿Desinstalar APKC Emulator de tu usuario? Se conservan APK y registro. [s/N] '; IFS= read -r ANSWER || ANSWER=n;; *) echo 'Uso: uninstall-apkc [--yes]' >&2; exit 2;; esac
case "$ANSWER" in s|S|si|SI|sí|Sí) ;; *) echo 'Cancelado.'; exit 0;; esac
# Se elimina sólo la instalación de esta arquitectura. Si HOME también
# aloja otra arquitectura, conservamos los launchers, icono, PATH y marcador.
rm -rf -- "$ROOT/bootstrap$SUFFIX" "$ROOT/updates$SUFFIX"
rm -f -- "$ROOT/bootstrap-current$SUFFIX"
if [ -e "$ROOT/bootstrap-current$OTHER" ] || [ -L "$ROOT/bootstrap-current$OTHER" ]; then
  printf 'Desinstalada esta arquitectura. Se conservan el registro y la otra instalación.
'
  exit 0
fi
LAUNCHER=$HOME/.local/bin/apkc-emulator
DESKTOP=$XDG/applications/apkc-emulator.desktop
if [ -f "$LAUNCHER" ] && [ ! -L "$LAUNCHER" ] && grep -Fxq '# APKC-LINUX-REVIEW-MANAGED-LAUNCHER-v1' "$LAUNCHER"; then rm -f -- "$LAUNCHER"; fi
if [ -f "$DESKTOP" ] && [ ! -L "$DESKTOP" ] && grep -Fxq 'X-APKC-Managed=true' "$DESKTOP"; then
  rm -f -- "$DESKTOP"
  rm -f -- "$XDG/icons/hicolor/512x512/apps/apkc-emulator.png"
fi
# Sólo se retira nuestro archivo environment.d exacto, no el directorio ni
# una configuración que el usuario haya modificado. No altera la sesión actual.
CONFIG=${XDG_CONFIG_HOME:-"$HOME/.config"}
case "$CONFIG" in /*) ;; *) CONFIG=$HOME/.config;; esac
ENV_DIR=$CONFIG/environment.d
if [ ! -L "$CONFIG" ] && [ ! -L "$ENV_DIR" ]; then
  for ENV_FILE in "$ENV_DIR/99-zz-apkc-emulator-path.conf" "$ENV_DIR/90-apkc-emulator-path.conf"; do
    if [ -f "$ENV_FILE" ] && [ ! -L "$ENV_FILE" ]; then
      if expected=$(printf '%s\n' '# APKC Linux native review PATH v1' 'PATH=${HOME}/.local/bin${PATH:+:${PATH}}' | sha256sum) && actual=$(sha256sum < "$ENV_FILE") && [ "${expected%% *}" = "${actual%% *}" ]; then
        rm -f -- "$ENV_FILE"
        echo 'Integración PATH de GNOME eliminada; el entorno de esta sesión no cambia.'
      else
        echo "Configuración PATH modificada, se conserva: $ENV_FILE"
      fi
    fi
  done
fi
# Sólo almacenamiento de programa; installed/ y apps.json no se tocan.
rm -f -- "$MARKER" "$ROOT/uninstall-apkc"
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database "$XDG/applications" || true; fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then gtk-update-icon-cache -f -t "$XDG/icons/hicolor" || true; fi
printf 'Desinstalado. Las APK/registro se conservan en %s\n' "$ROOT"
ANSWER=n
if [ -t 0 ] && [ -f /usr/local/bin/apkc-emulator ]; then
  printf '¿Retirar también el wrapper global (afecta a otros usuarios)? [s/N] '
  IFS= read -r ANSWER || ANSWER=n
fi
case "$ANSWER" in s|S|si|SI|sí|Sí)
  sudo sh -c '
    dst=/usr/local/bin/apkc-emulator
    if [ -f "$dst" ] && [ ! -L "$dst" ] && grep -Fxq "# APKC-LINUX-REVIEW-MANAGED-GLOBAL-v1" "$dst"; then rm -f -- "$dst"; else echo "Wrapper global ajeno; se conserva." >&2; fi'
  ;;
esac

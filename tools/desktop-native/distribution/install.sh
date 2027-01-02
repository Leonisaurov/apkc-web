#!/bin/sh
# Instalación por usuario. No necesita Go, Git ni sudo para la ruta normal.
set -eu
umask 077
[ "$(uname -s)" = Linux ] || { echo 'Sólo Linux.' >&2; exit 1; }
case "$(uname -m)" in
  x86_64) ARCH=amd64; SUFFIX=; MACHINE=3e;;
  aarch64) ARCH=arm64; SUFFIX=-arm64; MACHINE=b7;;
  *) echo 'Sólo Linux x86_64 y aarch64.' >&2; exit 1;;
esac
# Coreutils od valida el encabezado de ambos ELF antes de ejecutar cualquiera.
# Los archivos antiguos amd64 siguen usando su ruta bootstrap sin migración.
same_arch_elf() (
  set -- $(LC_ALL=C od -An -tx1 -N20 -- "$1")
  [ "$#" -eq 20 ] && [ "$1 $2 $3 $4 $5 $6 $7" = '7f 45 4c 46 02 01 01' ] &&
    { [ "${17}" = 02 ] || [ "${17}" = 03 ]; } &&
    [ "${18} ${19} ${20}" = "00 $MACHINE 00" ]
)
[ "$(id -u)" -ne 0 ] || { echo 'Ejecuta install.sh sin sudo.' >&2; exit 1; }
HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
case "${1:-}" in ''|--no-global) ;; *) echo 'Uso: ./install.sh [--no-global]' >&2; exit 2;; esac
[ -n "${HOME:-}" ] || { echo 'HOME no definido' >&2; exit 1; }
XDG=${XDG_DATA_HOME:-"$HOME/.local/share"}
case "$HOME:$XDG" in /*:/*) ;; *) echo 'HOME/XDG_DATA_HOME deben ser absolutos.' >&2; exit 1;; esac
LOCALBIN=$HOME/.local/bin
LAUNCHER=$LOCALBIN/apkc-emulator
# Evita escapes ambiguos del campo Exec de desktop-entry. Se admiten espacios.
if printf '%s' "$LAUNCHER" | LC_ALL=C grep -q '[[:cntrl:]"\%$`]' ; then
  echo 'Ruta HOME contiene caracteres no admitidos para Desktop Exec.' >&2; exit 1
fi
ROOT=$XDG/apkc-emulator
DESKTOP=$XDG/applications/apkc-emulator.desktop
ICONDIR=$XDG/icons/hicolor/512x512/apps
ICON=$ICONDIR/apkc-emulator.png
MARKER=$ROOT/install-managed-v1
BOOTSTRAP=$ROOT/bootstrap$SUFFIX
CURRENT=$ROOT/bootstrap-current$SUFFIX
(cd "$HERE" && sha256sum -c SHA256SUMS)
[ "$(cat "$HERE/ARCH")" = "$ARCH" ] || { echo 'Paquete de otra arquitectura.' >&2; exit 1; }
same_arch_elf "$HERE/apkc" && same_arch_elf "$HERE/apkc-gtk" || { echo 'ELF de otra arquitectura o inválido.' >&2; exit 1; }
REV=$(cat "$HERE/VERSION")
printf '%s\n' "$REV" | grep -Eq '^[a-f0-9]{40}$' || { echo 'VERSION inválida.' >&2; exit 1; }
[ "$("$HERE/apkc-gtk" --version)" = "APKC Emulator Linux $REV" ] || { echo 'ELF no coincide con VERSION.' >&2; exit 1; }
if [ -e "$LAUNCHER" ] || [ -L "$LAUNCHER" ]; then
  [ -f "$LAUNCHER" ] && [ ! -L "$LAUNCHER" ] && grep -Fxq '# APKC-LINUX-REVIEW-MANAGED-LAUNCHER-v1' "$LAUNCHER" || { echo "No se reemplazará lanzador ajeno: $LAUNCHER" >&2; exit 1; }
fi
if [ -e "$DESKTOP" ] || [ -L "$DESKTOP" ]; then
  [ -f "$DESKTOP" ] && [ ! -L "$DESKTOP" ] && grep -Fxq 'X-APKC-Managed=true' "$DESKTOP" || { echo "No se reemplazará desktop ajeno: $DESKTOP" >&2; exit 1; }
fi
if [ -e "$ICON" ] || [ -L "$ICON" ]; then
  [ -f "$ICON" ] && [ ! -L "$ICON" ] && [ -f "$MARKER" ] || { echo "No se reemplazará icono ajeno: $ICON" >&2; exit 1; }
fi
[ ! -L "$ROOT" ] || { echo 'Directorio de datos no puede ser enlace simbólico.' >&2; exit 1; }
if [ -e "$MARKER" ] || [ -L "$MARKER" ]; then
  [ -f "$MARKER" ] && [ ! -L "$MARKER" ] && grep -Fxq 'APKC Linux native review install v1' "$MARKER" || { echo 'Marcador de instalación ajeno.' >&2; exit 1; }
fi
if [ -e "$BOOTSTRAP" ] || [ -L "$BOOTSTRAP" ]; then
  [ -d "$BOOTSTRAP" ] && [ ! -L "$BOOTSTRAP" ] && [ -f "$MARKER" ] || { echo 'Directorio de programa existente no gestionado.' >&2; exit 1; }
fi
mkdir -p "$ROOT" "$BOOTSTRAP" "$LOCALBIN" "$XDG/applications" "$ICONDIR"
chmod 700 "$BOOTSTRAP"
printf 'APKC Linux native review install v1\n' > "$MARKER"
STAGE=$(mktemp -d "$BOOTSTRAP/.install-XXXXXX")
trap 'rm -rf -- "$STAGE"' EXIT HUP INT TERM
install -m 700 "$HERE/apkc" "$HERE/apkc-gtk" "$STAGE/"
install -m 600 "$HERE/android-default-app-icon-api34.png" "$STAGE/"
DIR=$BOOTSTRAP/$REV
# Coreutils sha256sum ya valida el paquete; no exigimos diffutils en Arch.
# Entrada por stdin: la salida no depende de nombres, espacios ni escapes.
same_bytes() {
  sha_a=$(sha256sum < "$1") && sha_b=$(sha256sum < "$2") && [ "${sha_a%% *}" = "${sha_b%% *}" ]
}
if [ -e "$DIR" ] || [ -L "$DIR" ]; then
  [ -d "$DIR" ] && [ ! -L "$DIR" ] || { echo 'Versión existente no válida.' >&2; exit 1; }
  for name in apkc apkc-gtk android-default-app-icon-api34.png; do
    [ -f "$DIR/$name" ] && [ ! -L "$DIR/$name" ] && same_bytes "$DIR/$name" "$STAGE/$name" || { echo 'Versión existente distinta; se conserva.' >&2; exit 1; }
  done
else
  mv -T "$STAGE" "$DIR"
fi
# Instala desde ficheros propios; no reemplaza un programa de otro proyecto.
atomic_install() {
  source=$1 dest=$2 mode=$3
  tmp=$(mktemp "$(dirname "$dest")/.apkc-XXXXXX")
  if install -m "$mode" "$source" "$tmp"; then mv -fT "$tmp" "$dest"; else rm -f "$tmp"; return 1; fi
}
atomic_install "$HERE/launcher.sh" "$LAUNCHER" 700
atomic_install "$HERE/uninstall.sh" "$ROOT/uninstall-apkc" 700
atomic_install "$HERE/project-icon.png" "$ICON" 644
TMP=$(mktemp "$ROOT/.apkc-current-XXXXXX"); printf '%s\n' "$REV" > "$TMP"; mv -fT "$TMP" "$CURRENT"
TMP=$(mktemp "$XDG/applications/.apkc-desktop-XXXXXX")
cat > "$TMP" <<DESKTOP
[Desktop Entry]
Type=Application
Name=APKC Emulator
Comment=Ejecuta aplicaciones Android con APKC Emulator nativo
Exec="$LAUNCHER"
Icon=apkc-emulator
Terminal=false
Categories=Development;
StartupNotify=true
StartupWMClass=apkc-gtk
X-APKC-Managed=true
DESKTOP
chmod 644 "$TMP"; mv -fT "$TMP" "$DESKTOP"
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database "$XDG/applications" || echo 'Aviso: no se pudo refrescar desktop cache.' >&2; fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then gtk-update-icon-cache -f -t "$XDG/icons/hicolor" || echo 'Aviso: no se pudo refrescar icon cache.' >&2; fi
printf 'Instalado: %s\nMenú GNOME: APKC Emulator\nDesinstalar: %s\n' "$LAUNCHER" "$ROOT/uninstall-apkc"
# GNOME/systemd importa environment.d al iniciar sesión. No se toca el perfil
# del shell, /etc/environment ni el entorno del proceso padre. Un archivo
# dedicado, sólo si falta PATH, nunca sobreescribe configuración del usuario.
path_conf_content() {
  printf '%s\n' '# APKC Linux native review PATH v1' 'PATH=${HOME}/.local/bin${PATH:+:${PATH}}'
}
path_conf_owned() {
  [ -f "$1" ] && [ ! -L "$1" ] || return 1
  expected=$(path_conf_content | sha256sum) && actual=$(sha256sum < "$1") && [ "${expected%% *}" = "${actual%% *}" ]
}
CONFIG=${XDG_CONFIG_HOME:-"$HOME/.config"}
case "$CONFIG" in /*) ;; *) CONFIG=$HOME/.config;; esac
ENV_DIR=$CONFIG/environment.d
# systemd incluye /etc/environment como 99-environment.conf. Procesamos
# después de esa compatibilidad y conservamos un override posterior del usuario.
ENV_FILE=$ENV_DIR/99-zz-apkc-emulator-path.conf
ENV_OLD=$ENV_DIR/90-apkc-emulator-path.conf
NEED_PATH=1
case ":${PATH:-}:" in *":$LOCALBIN:"*) NEED_PATH=0;; esac
if [ -L "$CONFIG" ] || [ -L "$ENV_DIR" ]; then
  [ "$NEED_PATH" = 0 ] || echo 'Aviso: configuración de entorno enlazada; no se modifica.' >&2
elif [ -e "$ENV_FILE" ] || [ -L "$ENV_FILE" ]; then
  if path_conf_owned "$ENV_FILE"; then
    echo 'Integración PATH de GNOME ya instalada; se conserva.'
    if path_conf_owned "$ENV_OLD"; then rm -f -- "$ENV_OLD"; fi
  else
    echo "Aviso: no se reemplaza la configuración existente: $ENV_FILE" >&2
  fi
elif { [ -e "$ENV_OLD" ] || [ -L "$ENV_OLD" ]; } && ! path_conf_owned "$ENV_OLD"; then
  echo "Aviso: configuración PATH anterior modificada; no se crea otro archivo: $ENV_OLD" >&2
elif [ "$NEED_PATH" = 1 ] || path_conf_owned "$ENV_OLD"; then
  if mkdir -p "$ENV_DIR" && TMP_ENV=$(mktemp "$ENV_DIR/.apkc-path-XXXXXX"); then
    # link crea el destino sólo si no existe, incluso si aparece justo ahora.
    if path_conf_content > "$TMP_ENV" && ln -T "$TMP_ENV" "$ENV_FILE"; then
      # La migración sólo borra el anterior archivo exacto tras crear el nuevo.
      if path_conf_owned "$ENV_OLD"; then rm -f -- "$ENV_OLD"; fi
      echo "PATH GNOME/systemd configurado en $ENV_FILE. Cierra sesión y vuelve a entrar."
    else
      echo 'Aviso: no se pudo integrar PATH; no se reemplazó la configuración.' >&2
    fi
    rm -f -- "$TMP_ENV"
  else
    echo 'Aviso: no se pudo crear integración PATH; el lanzador sigue disponible.' >&2
  fi
fi
if [ "$NEED_PATH" = 1 ]; then
  printf '%s\n' 'Para usar el comando en esta terminal (Bash/Zsh):' '  export PATH="$HOME/.local/bin:$PATH"' 'En Fish: set -gx PATH "$HOME/.local/bin" $PATH' 'También puedes ejecutar ~/.local/bin/apkc-emulator directamente.'
fi
# Sólo previa respuesta afirmativa interactiva; no hay sudo por defecto.
ANSWER=n
if [ "${1:-}" != --no-global ] && [ -t 0 ]; then
  printf '¿Instalar wrapper global /usr/local/bin/apkc-emulator con sudo? [s/N] '
  IFS= read -r ANSWER || ANSWER=n
fi
case "$ANSWER" in s|S|si|SI|sí|Sí)
  command -v sudo >/dev/null 2>&1 || { echo 'sudo no disponible; se mantiene la instalación de usuario.'; exit 0; }
  # El código root es estático y entra por stdin; no enlaza/copia un ELF mutable
  # del usuario. Un global wrapper nunca ejecuta el emulador como root.
  if sudo sh -c '
    set -eu
    umask 022
    dst=/usr/local/bin/apkc-emulator
    tmp=$(mktemp /usr/local/bin/.apkc-global-XXXXXX)
    trap "rm -f -- \"$tmp\"" EXIT HUP INT TERM
    cat > "$tmp"
    chmod 755 "$tmp"
    if [ -e "$dst" ] || [ -L "$dst" ]; then
      [ -f "$dst" ] && [ ! -L "$dst" ] || { echo "No se reemplazará un comando global existente." >&2; exit 1; }
      a=$(sha256sum < "$tmp") && b=$(sha256sum < "$dst") && [ "${a%% *}" = "${b%% *}" ] || { echo "No se reemplazará un comando global existente." >&2; exit 1; }
      exit 0
    fi
    mv -T "$tmp" "$dst"
  ' <<'GLOBAL'
#!/bin/sh
# APKC-LINUX-REVIEW-MANAGED-GLOBAL-v1
[ "$(id -u)" -ne 0 ] || { echo 'No ejecutes APKC Emulator como root.' >&2; exit 1; }
[ -n "${HOME:-}" ] || exit 1
LAUNCHER=$HOME/.local/bin/apkc-emulator
[ -x "$LAUNCHER" ] || { echo 'Instala APKC Emulator para tu propio usuario.' >&2; exit 1; }
exec "$LAUNCHER" "$@"
GLOBAL
  then echo 'Wrapper global instalado.'; else echo 'No se instaló el wrapper global; la instalación del usuario permanece.' >&2; fi
  ;;
esac

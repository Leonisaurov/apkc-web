#!/bin/sh
# Prueba con paquete Linux AMD64 extraído (ELF real); no usa sudo ni toca HOME real.
set -eu
[ "$(id -u)" -ne 0 ] || { echo 'Ejecuta como usuario.' >&2; exit 1; }
PKG=$(CDPATH= cd -- "${1:?ruta al paquete extraído}" && pwd)
TESTROOT=$(mktemp -d "${TMPDIR:-/tmp}/apkc-path-test.XXXXXX")
trap 'rm -rf -- "$TESTROOT"' EXIT HUP INT TERM
mkdir "$TESTROOT/commands"
cat > "$TESTROOT/commands/sudo" <<SUDO
#!/bin/sh
printf '%s\\n' 'sudo inesperado' > "$TESTROOT/sudo-called"
exit 23
SUDO
chmod +x "$TESTROOT/commands/sudo"
SYSTEM_PATH=$TESTROOT/commands:/usr/bin:/bin
EXPECTED=$TESTROOT/expected
printf '%s\n' '# APKC Linux native review PATH v1' 'PATH=${HOME}/.local/bin${PATH:+:${PATH}}' > "$EXPECTED"
select_home() {
  export HOME="$TESTROOT/$1 home" XDG_DATA_HOME="$TESTROOT/$1 data" XDG_CONFIG_HOME="$TESTROOT/$1 config" XDG_CACHE_HOME="$TESTROOT/$1 cache"
  export PATH=$SYSTEM_PATH
  mkdir -p "$HOME" "$XDG_CONFIG_HOME/environment.d"
  CONF=$XDG_CONFIG_HOME/environment.d/90-apkc-emulator-path.conf
  OTHER=$XDG_CONFIG_HOME/environment.d/30-own.conf
  printf 'UNRELATED=preserve\n' > "$OTHER"
}
install_apkc() { "$PKG/install.sh" --no-global > "$TESTROOT/install.log" 2>&1; }
uninstall_apkc() { "$XDG_DATA_HOME/apkc-emulator/uninstall-apkc" --yes > "$TESTROOT/uninstall.log" 2>&1; }
verify_other() { grep -Fxq 'UNRELATED=preserve' "$OTHER"; }
select_home missing
install_apkc
cmp -s "$EXPECTED" "$CONF"
verify_other
# El generador de entorno real de systemd debe interpretar el archivo.
GEN=/usr/lib/systemd/user-environment-generators/30-systemd-environment-d-generator
if [ -x "$GEN" ]; then
  "$GEN" > "$TESTROOT/generated.env"
  grep -Fxq "PATH=\"$HOME/.local/bin:$PATH\"" "$TESTROOT/generated.env"
  grep -Fxq 'UNRELATED=preserve' "$TESTROOT/generated.env"
else
  echo 'SKIP generador systemd no presente; se verifica contenido exacto.'
fi
# La terminal actual sólo cambia luego del export explícito.
if command -v apkc-emulator >/dev/null 2>&1; then echo 'PATH de prueba no es aislado.' >&2; exit 1; fi
export PATH="$HOME/.local/bin:$PATH"
[ "$(command -v apkc-emulator)" = "$HOME/.local/bin/apkc-emulator" ]
[ "$(apkc-emulator --version)" = "APKC Emulator Linux $(cat "$PKG/VERSION")" ]
install_apkc # no duplica / no quita configuración gestionada si PATH presente
cmp -s "$EXPECTED" "$CONF"
mkdir -p "$XDG_DATA_HOME/apkc-emulator/installed"
printf 'registry-preserved\n' > "$XDG_DATA_HOME/apkc-emulator/apps.json"
uninstall_apkc
[ ! -e "$CONF" ] && [ ! -L "$CONF" ]
[ -d "$XDG_DATA_HOME/apkc-emulator/installed" ]
grep -Fxq 'registry-preserved' "$XDG_DATA_HOME/apkc-emulator/apps.json"
verify_other
printf '%s\n' 'PASS PATH ausente: integración, generador, comando, reinstalación y desinstalación.'

select_home present
export PATH="$HOME/.local/bin:$PATH"
install_apkc
[ ! -e "$CONF" ] && [ ! -L "$CONF" ]
uninstall_apkc
verify_other
printf '%s\n' 'PASS PATH presente: no se añade archivo redundante.'

select_home existing
printf 'PATH=/my/personal/path\n' > "$CONF"
install_apkc
uninstall_apkc
grep -Fxq 'PATH=/my/personal/path' "$CONF"
verify_other
printf '%s\n' 'PASS nombre ocupado por usuario: no sobrescribe ni desinstala.'

select_home edited
install_apkc
printf 'EDITOR=nano\n' >> "$CONF"
uninstall_apkc
grep -Fxq 'EDITOR=nano' "$CONF"
verify_other
printf '%s\n' 'PASS archivo modificado tras instalar: se conserva.'

select_home symlink
printf 'PATH=/custom\n' > "$TESTROOT/target"
ln -s "$TESTROOT/target" "$CONF"
install_apkc
uninstall_apkc
[ -L "$CONF" ] && grep -Fxq 'PATH=/custom' "$TESTROOT/target"
verify_other
printf '%s\n' 'PASS enlace simbólico ajeno: se conserva.'

select_home fallback
unset XDG_CONFIG_HOME
CONF=$HOME/.config/environment.d/90-apkc-emulator-path.conf
install_apkc
cmp -s "$EXPECTED" "$CONF"
uninstall_apkc
[ ! -e "$CONF" ]
printf '%s\n' 'PASS HOME/.config por defecto.'
[ ! -e "$TESTROOT/sudo-called" ]
printf '%s\n' 'PASS no se llamó sudo.'

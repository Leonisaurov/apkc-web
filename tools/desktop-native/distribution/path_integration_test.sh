#!/bin/sh
# Prueba con paquete Linux AMD64 extraído (ELF real); no usa sudo ni toca HOME real.
set -eu
[ "$(id -u)" -ne 0 ] || { echo 'Ejecuta como usuario.' >&2; exit 1; }
PKG=$(CDPATH= cd -- "${1:?ruta al paquete extraído}" && pwd)
TESTROOT=$(mktemp -d "${TMPDIR:-/tmp}/apkc-path-test.XXXXXX")
STAGE=setup
cleanup() {
  rc=$?
  trap - EXIT HUP INT TERM
  if [ "$rc" -ne 0 ]; then
    printf 'FAIL PATH test stage: %s (exit %s)\n' "$STAGE" "$rc" >&2
    for log in install.log uninstall.log; do
      if [ -f "$TESTROOT/$log" ]; then printf '\n--- %s ---\n' "$log" >&2; cat "$TESTROOT/$log" >&2; fi
    done
    for generated in baseline.env generated.env restored.env; do
      if [ -f "$TESTROOT/$generated" ]; then
        printf '\n--- systemd %s PATH / fixture variable ---\n' "$generated" >&2
        grep -E '^(PATH|UNRELATED)=' "$TESTROOT/$generated" >&2 || true
      fi
    done
  fi
  rm -rf -- "$TESTROOT"
  exit "$rc"
}
trap cleanup EXIT
trap 'exit 130' HUP INT TERM
mkdir "$TESTROOT/commands"
cat > "$TESTROOT/commands/sudo" <<SUDO
#!/bin/sh
printf '%s\\n' 'sudo inesperado' > "$TESTROOT/sudo-called"
exit 23
SUDO
cat > "$TESTROOT/commands/cmp" <<CMP
#!/bin/sh
printf '%s\\n' 'cmp inesperado' > "$TESTROOT/cmp-called"
exit 127
CMP
chmod +x "$TESTROOT/commands/cmp"
chmod +x "$TESTROOT/commands/sudo"
SYSTEM_PATH=$TESTROOT/commands:/usr/bin:/bin
EXPECTED=$TESTROOT/expected
printf '%s\n' '# APKC Linux native review PATH v1' 'PATH=${HOME}/.local/bin${PATH:+:${PATH}}' > "$EXPECTED"
select_home() {
  STAGE=$1
  export HOME="$TESTROOT/$1 home" XDG_DATA_HOME="$TESTROOT/$1 data" XDG_CONFIG_HOME="$TESTROOT/$1 config" XDG_CACHE_HOME="$TESTROOT/$1 cache"
  export PATH=$SYSTEM_PATH
  mkdir -p "$HOME" "$XDG_CONFIG_HOME/environment.d"
  CONF=$XDG_CONFIG_HOME/environment.d/99-zz-apkc-emulator-path.conf
  OLD=$XDG_CONFIG_HOME/environment.d/90-apkc-emulator-path.conf
  OTHER=$XDG_CONFIG_HOME/environment.d/30-own.conf
  printf 'UNRELATED=preserve\n' > "$OTHER"
}
install_apkc() { echo "Testing $STAGE: installation"; "$PKG/install.sh" --no-global > "$TESTROOT/install.log" 2>&1; }
uninstall_apkc() { echo "Testing $STAGE: removal"; "$XDG_DATA_HOME/apkc-emulator/uninstall-apkc" --yes > "$TESTROOT/uninstall.log" 2>&1; }
same_bytes() { python3 - "$1" "$2" <<'PYTHON'
import pathlib, sys
assert pathlib.Path(sys.argv[1]).read_bytes() == pathlib.Path(sys.argv[2]).read_bytes()
PYTHON
}
verify_other() { grep -Fxq 'UNRELATED=preserve' "$OTHER"; }
verify_absent() { if [ -e "$CONF" ] || [ -L "$CONF" ]; then echo "Unexpected PATH configuration: $CONF" >&2; return 1; fi; }
select_home missing
# Simula el archivo de compatibilidad del sistema /etc/environment que se
# procesa tarde; el launcher debe conservar su PATH efectivo, no sobreescribirlo.
EARLY=$XDG_CONFIG_HOME/environment.d/99-environment.conf
printf 'PATH="%s:/opt/fixture-tools"\n' "$PATH" > "$EARLY"
# Mide primero el entorno efectivo del generador real. Distribuciones como
# Ubuntu incorporan otras rutas (p. ej. /snap/bin) mediante archivos propios.
# No se sustituyen ni se codifican esas decisiones de la distribución.
GEN=/usr/lib/systemd/user-environment-generators/30-systemd-environment-d-generator
if [ -x "$GEN" ]; then "$GEN" > "$TESTROOT/baseline.env"; fi
install_apkc
same_bytes "$EXPECTED" "$CONF"
verify_other
# El generador de entorno real debe anteponer únicamente nuestro launcher
# conservando por completo el PATH efectivo anterior, incluidas rutas distro.
if [ -x "$GEN" ]; then
  "$GEN" > "$TESTROOT/generated.env"
  # Parse just the expected assignments, never execute generated shell.
  python3 - "$TESTROOT/baseline.env" "$TESTROOT/generated.env" "$HOME/.local/bin" "$PATH:/opt/fixture-tools" <<'PYTHON'
import pathlib, shlex, sys

def parse_assignments(path):
    values = {}
    for line in pathlib.Path(path).read_text().splitlines():
        key, sep, raw = line.partition('=')
        if sep and key in ('PATH', 'UNRELATED'):
            if key in values:
                raise AssertionError(f'duplicate systemd assignment: {key}')
            tokens = shlex.split(raw, posix=True)
            if len(tokens) != 1:
                raise AssertionError(f'invalid systemd output for {key}: {raw!r}')
            values[key] = tokens[0]
    return values

baseline = parse_assignments(sys.argv[1])
actual = parse_assignments(sys.argv[2])
# El fixture previo también debe estar presente, en orden, incluso si la
# distribución incluye entradas adicionales antes/después/entre las suyas.
path = baseline['PATH']
entries = iter(path.split(':'))
assert all(any(candidate == expected for candidate in entries)
           for expected in sys.argv[4].split(':')), (path, sys.argv[4])
assert sys.argv[3] not in path.split(':'), path
assert baseline.get('UNRELATED') == 'preserve', baseline
expected = sys.argv[3] + (':' + path if path else '')
assert actual.get('PATH') == expected, (actual.get('PATH'), expected)
assert actual.get('UNRELATED') == baseline['UNRELATED'], actual
print('PASS systemd prepends launcher; baseline preserved exactly:', path)
PYTHON
else
  echo 'SKIP generador systemd no presente; se verifica contenido exacto.'
fi
# La terminal actual sólo cambia luego del export explícito.
if command -v apkc-emulator >/dev/null 2>&1; then echo 'PATH de prueba no es aislado.' >&2; exit 1; fi
export PATH="$HOME/.local/bin:$PATH"
[ "$(command -v apkc-emulator)" = "$HOME/.local/bin/apkc-emulator" ]
[ "$(apkc-emulator --version)" = "APKC Emulator Linux $(cat "$PKG/VERSION")" ]
install_apkc # no duplica / no quita configuración gestionada si PATH presente
same_bytes "$EXPECTED" "$CONF"
mkdir -p "$XDG_DATA_HOME/apkc-emulator/installed"
printf 'registry-preserved\n' > "$XDG_DATA_HOME/apkc-emulator/apps.json"
uninstall_apkc
verify_absent
[ -d "$XDG_DATA_HOME/apkc-emulator/installed" ]
grep -Fxq 'registry-preserved' "$XDG_DATA_HOME/apkc-emulator/apps.json"
verify_other
grep -Fxq "PATH=\"$SYSTEM_PATH:/opt/fixture-tools\"" "$EARLY"
printf '%s\n' 'PASS PATH ausente: integración, generador, comando, reinstalación y desinstalación.'

select_home present
export PATH="$HOME/.local/bin:$PATH"
install_apkc
verify_absent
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
[ -L "$CONF" ]
grep -Fxq 'PATH=/custom' "$TESTROOT/target"
verify_other
printf '%s\n' 'PASS enlace simbólico ajeno: se conserva.'

select_home migrate
cp "$EXPECTED" "$OLD"
# Incluso si la sesión heredó PATH del archivo anterior, debe migrar.
export PATH="$HOME/.local/bin:$PATH"
install_apkc
same_bytes "$EXPECTED" "$CONF"
[ ! -e "$OLD" ] && [ ! -L "$OLD" ] || exit 1
uninstall_apkc
verify_absent
verify_other
printf '%s\n' 'PASS migración de archivo antiguo exacto sin duplicar.'

select_home old-edited
printf 'PATH=/old/personal/path\n' > "$OLD"
install_apkc
verify_absent
uninstall_apkc
grep -Fxq 'PATH=/old/personal/path' "$OLD"
verify_other
printf '%s\n' 'PASS archivo antiguo modificado: no crea override ni lo borra.'

select_home conflicting-new
cp "$EXPECTED" "$OLD"
printf 'PATH=/new/personal/path\n' > "$CONF"
install_apkc
same_bytes "$EXPECTED" "$OLD"
grep -Fxq 'PATH=/new/personal/path' "$CONF"
uninstall_apkc
[ ! -e "$OLD" ] && [ ! -L "$OLD" ] || exit 1
grep -Fxq 'PATH=/new/personal/path' "$CONF"
verify_other
printf '%s\n' 'PASS conflicto nuevo: preserva ambos al instalar y elimina sólo anterior propio al desinstalar.'

select_home fallback
unset XDG_CONFIG_HOME
CONF=$HOME/.config/environment.d/99-zz-apkc-emulator-path.conf
install_apkc
same_bytes "$EXPECTED" "$CONF"
uninstall_apkc
verify_absent
printf '%s\n' 'PASS HOME/.config por defecto.'
[ ! -e "$TESTROOT/sudo-called" ]
[ ! -e "$TESTROOT/cmp-called" ]
printf '%s\n' 'PASS no se llamó sudo ni se requirió cmp/diffutils.'

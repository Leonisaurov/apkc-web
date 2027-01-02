#!/bin/sh
# Test with an extracted package on its matching native Linux architecture.
# Opposite-architecture cache and mixed header are negative fixtures, not
# execution on the other architecture. No sudo or external HOME writes.
set -eu
PKG=$(CDPATH= cd -- "${1:?ruta al paquete extraído}" && pwd)
TESTROOT=$(mktemp -d "${TMPDIR:-/tmp}/apkc-arch-test.XXXXXX")
trap 'rm -rf -- "$TESTROOT"' EXIT HUP INT TERM
case "$(uname -m)" in
 x86_64) OWN=; OTHER=-arm64; ARCH=amd64; FOREIGN=arm64; FOREIGN_MACHINE=183;;
 aarch64) OWN=-arm64; OTHER=; ARCH=arm64; FOREIGN=amd64; FOREIGN_MACHINE=62;;
 *) echo 'host no admitido' >&2;exit 1;;
esac
[ "$(cat "$PKG/ARCH")" = "$ARCH" ]
export HOME="$TESTROOT/home" XDG_DATA_HOME="$TESTROOT/data" XDG_CONFIG_HOME="$TESTROOT/config" XDG_CACHE_HOME="$TESTROOT/cache"
export PATH=/usr/bin:/bin
mkdir -p "$HOME"
ROOT=$XDG_DATA_HOME/apkc-emulator
REV=$(cat "$PKG/VERSION")
[ "$("$PKG/run.sh" --version)" = "APKC Emulator Linux $REV" ]
"$PKG/install.sh" --no-global
[ "$(cat "$ROOT/bootstrap-current$OWN")" = "$REV" ]
[ "$("$HOME/.local/bin/apkc-emulator" --version)" = "APKC Emulator Linux $REV" ]
# Other architecture's pointer must never be preferred even if it is newer.
mkdir -p "$ROOT/bootstrap$OTHER/placeholder" "$ROOT/updates$OTHER/versions" "$ROOT/installed"
printf '%040d\n' 1 > "$ROOT/bootstrap-current$OTHER"
printf 'cache-foreign\n' > "$ROOT/updates$OTHER/current"
printf 'registry-preserved\n' > "$ROOT/apps.json"
[ "$("$HOME/.local/bin/apkc-emulator" --version)" = "APKC Emulator Linux $REV" ]
"$ROOT/uninstall-apkc" --yes
[ ! -e "$ROOT/bootstrap-current$OWN" ] && [ ! -e "$ROOT/bootstrap$OWN" ]
[ -e "$ROOT/bootstrap-current$OTHER" ] && [ -d "$ROOT/bootstrap$OTHER" ]
grep -Fxq 'cache-foreign' "$ROOT/updates$OTHER/current"
grep -Fxq 'registry-preserved' "$ROOT/apps.json"
[ -x "$HOME/.local/bin/apkc-emulator" ]
[ -f "$XDG_DATA_HOME/applications/apkc-emulator.desktop" ]
if "$HOME/.local/bin/apkc-emulator" --version > "$TESTROOT/foreign.launch.log" 2>&1; then
 echo 'El launcher usó la instalación extranjera.' >&2; exit 1
fi
grep -Fq 'no está instalado' "$TESTROOT/foreign.launch.log"
echo 'PASS coexistencia de arquitectura: directorio, puntero, desinstalación, launcher y registro.'
# Re-sign the checksum list after replacing the declared architecture, then
# restore it and modify only the core ELF machine. Both must fail before
# execution even when SHA256SUMS matches. No private APK/data.
cp -a "$PKG" "$TESTROOT/invalid"
B=$TESTROOT/invalid
sum_all() {
 (cd "$B" && find . -type f ! -name SHA256SUMS -print0 | LC_ALL=C sort -z | xargs -0 sha256sum) > "$B/SHA256SUMS"
}
printf '%s\n' "$FOREIGN" > "$B/ARCH"
sum_all
if "$B/install.sh" --no-global > "$TESTROOT/foreign.install.log" 2>&1; then exit 1; fi
grep -Fq 'Paquete de otra arquitectura' "$TESTROOT/foreign.install.log"
printf '%s\n' "$ARCH" > "$B/ARCH"
python3 - "$B/apkc" "$FOREIGN_MACHINE" <<'PY'
import sys
with open(sys.argv[1],"r+b") as f:
 f.seek(18); f.write(int(sys.argv[2]).to_bytes(2,"little"))
PY
sum_all
if "$B/install.sh" --no-global > "$TESTROOT/mixed.install.log" 2>&1; then exit 1; fi
grep -Fq 'ELF de otra arquitectura o inválido' "$TESTROOT/mixed.install.log"
if "$B/run.sh" --version > "$TESTROOT/mixed.run.log" 2>&1; then exit 1; fi
grep -Fq 'ELF de otra arquitectura o inválido' "$TESTROOT/mixed.run.log"
[ ! -e "$ROOT/bootstrap-current$OWN" ]
echo 'PASS rechazo del manifiesto extranjero y ELF mixto con SHA256SUMS correcto.'

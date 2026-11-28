#!/bin/sh
# vista previa local: construye apkc.wasm desde el árbol que se le pase y lo deja
# donde lo sirve studio/servidor.js. No publica nada y no toca sitio/.
# uso: tcr -c 2 -m 2G -r 256M -- sh tools/preview-local.sh [raiz-del-worktree]
set -eu

RAIZ=${1:-$(CDPATH= cd -P -- "$(dirname -- "$0")/.." && pwd)}
DESTINO=${APKC_PREVIEW_WASM:-$HOME/.cache/apkc-web/preview/apkc.wasm}
DIRECTORIO=$(dirname -- "$DESTINO")
mkdir -p "$DIRECTORIO"

# El guion se busca junto a este fichero (no bajo $RAIZ) porque el vigilante llama con un árbol
# temporal que solo contiene apkc/.
HERRAMIENTAS=$(CDPATH= cd -P -- "$(dirname -- "$0")" && pwd)

# La toolchain fijada por §312 no es opcional: el vigilante no pasa por entorno.sh y, sin esto,
# compilaría con el go del sistema (1.27.4-X:nodwarf5) mientras el servidor sirve un
# wasm_exec.js de otra versión. Falla cerrado en lugar de servir un par mezclado.
GOROOT=${APKC_GOROOT:-$HOME/sdk/go1.24.0}
if [ ! -x "$GOROOT/bin/go" ]; then
  printf 'falta la toolchain go1.24.0 en %s; el preview no sirve un par wasm/JS de versiones distintas\n' "$GOROOT" >&2
  exit 2
fi
PATH=$GOROOT/bin:$PATH
export GOROOT PATH
# Valida versión y SHA-256 del wasm_exec.js antes de compilar (el verificador es el único sitio
# de verdad); si la suma cambió, aquí se aborta y no se reemplaza el wasm servido.
. "$HERRAMIENTAS/wasm-exec-hash.sh"

# materializar el emulador antes del build.
materializar=${APKC_MATERIALIZAR:-$HERRAMIENTAS/materializar-emulador.sh}
SUBMODULO=${APKC_EMULADOR_DIR:-$RAIZ/studio/apkc-emulador}
sh "$materializar" "$RAIZ" "$SUBMODULO"

TEMPORAL=$DESTINO.tmp.$$
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -C "$RAIZ/apkc" -trimpath -ldflags='-s -w' -o "$TEMPORAL" .
mv -f "$TEMPORAL" "$DESTINO"
sha256sum "$DESTINO"

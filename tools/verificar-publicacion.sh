#!/bin/sh
# Comprueba que el binario publicado es byte a byte el que se empaquetó. Usa HTTP/1.1 porque el
# host actual (Surge) trunca respuestas grandes por HTTP/2 desde este entorno; con H1 llega entero.
# Uso: sh tools/verificar-publicacion.sh https://dominio/ /ruta/apkc.wasm.gz.local
set -eu
URL=${1:?falta la URL publicada}
GZ=${2:?falta el gz local empaquetado}
# TMP lo fija entorno.sh; si el guion se invoca suelto, se deriva del PREFIX activo y, en su
# defecto, de la caché en disco. Nunca /tmp: es tmpfs con cuota y aquí caben decenas de MB.
BASE_TMP=${TMP:-${PREFIX:-${XDG_CACHE_HOME:-${HOME:-.}/.cache}/apkc-web}/tmp}
mkdir -p "$BASE_TMP"
TMP=$(mktemp -d "$BASE_TMP/apkc-publicado.XXXXXX")
NOMBRE=$(printf '%s' "$URL" | sed 's#^https\?://##; s#/.*##')
curl --http1.1 -fsS -o "$TMP/apkc.wasm.gz" "https://$NOMBRE/apkc.wasm.gz"
LOCAL=$(sha256sum "$GZ" | cut -d ' ' -f 1)
REMOTO=$(sha256sum "$TMP/apkc.wasm.gz" | cut -d ' ' -f 1)
if [ "$LOCAL" != "$REMOTO" ]; then
  printf 'el wasm publicado no coincide con el local: %s contra %s\n' "$REMOTO" "$LOCAL" >&2
  exit 1
fi
printf 'publicación verificada: sha256 %s\n' "$REMOTO"

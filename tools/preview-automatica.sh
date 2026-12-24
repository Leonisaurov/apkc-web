#!/bin/sh
# Vigilante de la vista previa local: mantiene apkc.wasm sirviendo SIEMPRE el HEAD del repo.
# El servidor (studio/servidor.js) lee el fichero con readFileSync en cada peticion, asi que
# basta con reemplazarlo atomicamente con mv -f (lo que ya hace tools/preview-local.sh).
#
# Uso: sh tools/preview-automatica.sh &
# Estado: $HOME/.cache/apkc-web/preview-automatica/ (hash construido y log).
set -eu

HOME_DIR=${HOME:-/home/leonisauro}
# El repo es el directorio de llamada salvo override: antes estaba cableado a un árbol fijo y el
# vigilante seguía el HEAD de otro worktree. Se valida que sea un repo antes de entrar en el bucle.
REPO=${APKC_WEB_REPO:-$(pwd -P)}
if ! git -C "$REPO" rev-parse --git-dir >/dev/null 2>&1; then
  printf 'APKC_WEB_REPO no es un repo git: %s\n' "$REPO" >&2
  exit 2
fi
REPO=$(CDPATH= cd -P -- "$REPO" && pwd)
# El wasm servido y el estado del vigilante viven bajo el PREFIX de esta invocación (en escritorio,
# el mismo ~/.cache/apkc-web de siempre). Así dos worktrees no se pisan el binario ni el HEAD.
PREFIX=${PREFIX:-${XDG_CACHE_HOME:-$HOME_DIR/.cache}/apkc-web}
DEST=${APKC_PREVIEW_WASM:-$PREFIX/preview/apkc.wasm}
BASE=${APKC_PREVIEW_ESTADO:-$PREFIX/preview-automatica}
ESTADO="$BASE/head-construido"
LOG="$BASE/vigilante.log"
DEBOUNCE=8      # espera a que termine la rafaga de commits
SONDEO=4        # frecuencia de comprobacion de HEAD

mkdir -p "$BASE"
echo "[$(date -u +%FT%TZ)] vigilante iniciado; destino=$DEST" >> "$LOG"

while :; do
  head_actual=$(git -C "$REPO" rev-parse HEAD 2>/dev/null || echo "")
  construido=$(cat "$ESTADO" 2>/dev/null || echo "")
  if [ -n "$head_actual" ] && [ "$head_actual" != "$construido" ]; then
    sleep "$DEBOUNCE"
    head_estable=$(git -C "$REPO" rev-parse HEAD 2>/dev/null || echo "")
    if [ "$head_estable" != "$construido" ] && [ -n "$head_estable" ]; then
      TEMPORAL=$(mktemp -d "$BASE/build.XXXXXX")
      corto=$(echo "$head_estable" | cut -c1-8)
      echo "[$(date -u +%FT%TZ)] HEAD $corto: reconstruyendo wasm" >> "$LOG"
      # El archive de apkc/ no incluye los preview*.go generados: el submódulo se extrae aparte,
      # en el commit exacto que fija el gitlink anidado de HEAD, y preview-local.sh los materializa.
      # La propiedad git la tiene solo studio/: su gitlink anidado manda (§357); ya no hay pin
      # espejo en el padre al que caer si falta ese gitlink.
      estudio_sha=$(git -C "$REPO" ls-tree "$head_estable" studio | awk '{print $3}' 2>>"$LOG")
      subsha=""
      if [ -n "$estudio_sha" ]; then
        # Un gitlink nuevo puede no estar en el clon local: ls-tree calla y el bucle se queda
        # reintentando para siempre con el wasm viejo. Se intenta traer el objeto y, si aún
        # falta, el LOG dice el mando exacto en lugar de un aviso genérico.
        if ! git -C "$REPO/studio" cat-file -e "$estudio_sha^{commit}" 2>/dev/null; then
          echo "[$(date -u +%FT%TZ)] HEAD $corto: trayendo studio $estudio_sha" >> "$LOG"
          git -C "$REPO/studio" fetch --quiet origin "$estudio_sha" 2>>"$LOG" || true
        fi
        if git -C "$REPO/studio" cat-file -e "$estudio_sha^{commit}" 2>/dev/null; then
          subsha=$(git -C "$REPO/studio" ls-tree "$estudio_sha" apkc-emulador | awk '{print $3}' 2>>"$LOG")
        else
          echo "[$(date -u +%FT%TZ)] HEAD $corto: falta $estudio_sha en el clon de studio; " \
               "mando: git -C $REPO/studio fetch origin $estudio_sha" >> "$LOG"
        fi
      else
        echo "[$(date -u +%FT%TZ)] HEAD $corto: HEAD no fija studio/; se reintentará" >> "$LOG"
      fi
      if [ -z "$subsha" ]; then
        echo "[$(date -u +%FT%TZ)] HEAD $corto: sin gitlink de apkc-emulador en studio; se reintentara" >> "$LOG"
        rm -rf "$TEMPORAL"
        continue
      fi
      origen_emulador=$REPO/studio/apkc-emulador
      # Lo mismo para el gitlink anidado: archive de un objeto ausente falla sin decir cual falta.
      if ! git -C "$origen_emulador" cat-file -e "$subsha^{commit}" 2>/dev/null; then
        echo "[$(date -u +%FT%TZ)] HEAD $corto: trayendo apkc-emulador $subsha" >> "$LOG"
        git -C "$origen_emulador" fetch --quiet origin "$subsha" 2>>"$LOG" || true
      fi
      if ! git -C "$origen_emulador" cat-file -e "$subsha^{commit}" 2>/dev/null; then
        echo "[$(date -u +%FT%TZ)] HEAD $corto: falta $subsha en el clon del emulador; " \
             "mando: git -C $origen_emulador fetch origin $subsha" >> "$LOG"
        rm -rf "$TEMPORAL"
        continue
      fi
      dir_emulador=$TEMPORAL/studio/apkc-emulador
      mkdir -p "$dir_emulador"
      if git -C "$REPO" archive "$head_estable" apkc -o "$TEMPORAL/apkc.tar" 2>>"$LOG" \
         && tar -x -f "$TEMPORAL/apkc.tar" -C "$TEMPORAL" 2>>"$LOG" \
         && [ -n "$subsha" ] \
         && git -C "$origen_emulador" archive "$subsha" -o "$TEMPORAL/emulador.tar" 2>>"$LOG" \
         && tar -x -f "$TEMPORAL/emulador.tar" -C "$dir_emulador" 2>>"$LOG" \
         && APKC_PREVIEW_WASM="$DEST" APKC_EMULADOR_DIR="$dir_emulador" HOME="$HOME_DIR" \
            tcr -c 2 -m 2G -r 256M -- sh "$REPO/tools/preview-local.sh" "$TEMPORAL" >>"$LOG" 2>&1; then
        # Revalida HEAD tras el mv atomico: si hubo un commit durante el build, NO escribas
        # el estado (así el siguiente ciclo vuelve a construir ese HEAD) y sirve solo el nuevo.
        head_tras=$(git -C "$REPO" rev-parse HEAD 2>/dev/null || echo "")
        if [ "$head_tras" = "$head_estable" ]; then
          printf '%s\n' "$head_estable" > "$ESTADO"
          echo "[$(date -u +%FT%TZ)] HEAD $corto: wasm actualizado" >> "$LOG"
        else
          # Caso ABA: si HEAD volvio al valor que ya estaba en ESTADO, dejarlo tal cual haria que el
          # siguiente ciclo no reconstruya y sirva B para siempre. Vacia el estado: siempre se reconstruye.
          : > "$ESTADO"
          echo "[$(date -u +%FT%TZ)] HEAD $corto: HEAD cambio a $(echo "$head_tras" | cut -c1-8) durante el build; " \
               "wasm servido, estado vaciado para reconstruir" >> "$LOG"
        fi
      else
        echo "[$(date -u +%FT%TZ)] HEAD $corto: FALLO al reconstruir; se reintentara" >> "$LOG"
      fi
      rm -rf "$TEMPORAL"
    fi
  fi
  sleep "$SONDEO"
done

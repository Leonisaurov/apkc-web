## §450 — El SW de desarrollo precachea el grafo ESM completo

Fecha: 2026-11-28. Sin gate, publicación ni push. Cierra la deuda offline que quedó declarada en
`§448` tras el 403 operativo de `registro-sesion.js`.

### Causa y sitio

El SW servido en 8791 lo genera `serviceWorkerDeDesarrollo()` (`servidor.js:316-320`) a partir del
`SHELL` de `servidor.js:183-194`, usado por `cache.add` en `:229`. `registro-sesion.js` estaba en la
lista blanca (`:111`) pero no en el `SHELL`, junto con otros doce módulos del grafo. `sw.js:64-76` es
el SW del **sitio publicado** (`tools/sitio.sh:205-208`) y no gobierna 8791, así que no se tocó.

La sonda del plan encontró 13 módulos fuera del `SHELL`; los 13 existen y se sirven 200.

### Cambio

Commit `23b1a3d` (integrado en `studio/` como `65b15db`): `servidor.js:192-204` añade las 13
entradas, una por línea, con `"./registro-sesion.js"` en `:197` (falsificable con `sed`).
`prueba.js:8501-8535` conserva íntegro el guard de lista blanca de §439 (`:8525-8527`) y añade,
sobre el mismo `visitados`, el guard
`mal("módulo … fuera del SHELL precacheado de servidor.js (SW de 8791)")` y el log
`grafo ESM precacheado: 41/41`. El regex del plan no emparejaba el bloque real (comprobado con
`node -e` → `null`); se usó el inequívoco de `sonda.mjs:7`, verificado por el crítico.

### Falsificación y offline

```
node prueba.js (worktree)  → grafo ESM servible: 41 / precacheado: 41/41 / prueba: todo en orden
node prueba.js (falso/)    → FALLO: módulo registro-sesion.js fuera del SHELL …
                             PRUEBA FALLA: 1 problemas (rc 1)
node prueba.js (bueno/)    → 41/41 / prueba: todo en orden (rc 0)
node sonda-layout.js       → [sonda] 7/7 casos en PASS
```

Sonda offline `~/.cache/apkc-web/plan-shell-registro/offline.mjs`, con red cortada **en el target
del SW** y aserto de que ese target existe (`SW con red cortada: 1`):

- Buena (8791): `caché: 200 (text/javascript)`, `registro-sesion.js: 200 fromServiceWorker=true
  mime=text/javascript cuerpo=JS`, `módulos desde SW: 42 (JS: 42)`,
  `403/Failed/ERR_ABORTED: 0`, `SONDA: PASA` rc 0.
- Falsa (8794, servidor falso vivo: módulo 200 y `curl /sw.js | grep -c` → 0): `caché: sin entrada`,
  200 con `mime=text/html cuerpo=NO-JS` (fallback de `servidor.js:268-270`), `SONDA: FALLA` rc 1.

El aserto de cuerpo no exige que empiece por `const`/`export` porque `registro-sesion.js:1` empieza
por `//`: exige MIME `text/javascript`, sin `<` inicial y presencia de `export `; el crítico falsificó
que el HTML del fallback no contiene `export `. El crítico (`~/.cache/apkc-web/critico-shell-diff.md`)
dio `APROBAR` en la ronda 2 sin `CONFIRMADO`.

### Reinicio del servicio

El servidor había quedado atado al worktree durante la entrega; al integrar se detuvo su PID y se
relanzó desde `studio/` con `APKC_WASM=/home/leonisauro/.cache/apkc-web/preview/apkc.wasm`:

```
readlink /proc/60337/cwd  → /home/leonisauro/Develop/Go/apkc-web/studio
curl /registro-sesion.js  → 200 text/javascript; charset=utf-8
curl /sw.js | grep -c '"\./registro-sesion\.js"' → 1
curl -sI / → 200 + COOP same-origin + COEP require-corp
curl /apkc.wasm | sha256sum → 2d2e2274dce44c99dd9f5283441bee7c47caf07f2e4a9aa6e97cb4d35f665ac4
```

Vigilante PID `54242` intacto. Quedan fuera de este frente, con vía propia: la paridad del `sw.js`
publicado (el builder midió 25 módulos fuera) y hacer que `preview-automatica.sh` vigile también
`servidor.js`, para no depender del reinicio manual. No se afirma «0 pendientes» (regla 11).

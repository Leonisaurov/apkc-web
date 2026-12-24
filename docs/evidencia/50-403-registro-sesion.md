## §448 — El 403 de `registro-sesion.js` era operativo, no de código

Fecha: 2026-11-28. Sin gate, publicación ni push. Este `§` registra el `Failed to load resource: the
server responded with a status of 403 (Forbidden)` que reportó el usuario tras `§447`.

### URL y causa

Sonda CDP en `http://127.0.0.1:8791/` con `Network`/`Log` activos antes de navegar:

```
Network.responseReceived  → 403 text/plain  http://127.0.0.1:8791/registro-sesion.js
Log.entryAdded            → "Failed to load resource… 403 (Forbidden)"
Network.loadingFailed     → net::ERR_ABORTED
initiator                 → studio/previa-panel.js:66:41  (import en :67)
cuerpo                    → "fuera de la lista blanca"  (servidor.js:405-407)
serviceWorkers            → []   (no era el service worker)
```

`visor-recurso.js` daba 200, así que no era el 403 de `§439`. El código integrado estaba bien:
`servidor.js:111` ya incluía `"registro-sesion.js"` en `FICHEROS_SERVIBLES`, y un servidor fresco en
puerto 8793 devolvía 200. La causa fue que el proceso servidor vivo (PID `5889`) había arrancado a
las 16:56:03, **antes** de que `§447` escribiera los ficheros a las 17:02:38: la lista blanca estaba
congelada en memoria y `tools/preview-automatica.sh:3` solo renueva `apkc.wasm`, no reinicia el
servidor. Deuda operativa hecha visible por el import nuevo, no regresión de fuente.

Informe: `~/.cache/apkc-web/diag-403-consola/informe.md`.

### Arreglo y verificación

Se detuvo el PID `5889` y se relanzó `servidor.js 8791` con PID `44241`; el vigilante sigue en PID
`5890`. Verificación por fichero y por HTTP:

```
curl -s -o /dev/null -w '%{http_code} %{content_type}\n' http://127.0.0.1:8791/registro-sesion.js
200 text/javascript; charset=utf-8
curl -sI http://127.0.0.1:8791/  → 200 + COOP same-origin + COEP require-corp
curl -s http://127.0.0.1:8791/apkc.wasm | sha256sum
75250111bb88ad91cf0c80c16c1c1f488f67a74d6df9b2988b5d1899b36876dc
```

Sonda CDP repetida (`salida-reinicio.json`): `rc=0`, 10 eventos, **cero** respuestas 403, cero
`Failed to load resource… 403`, cero `net::ERR_ABORTED` (`grep -c` → 0). En esta ronda el SW sí
aparece como target (`sw.js?v=__APKC_VERSION__`), a diferencia de la primera. Chromium, perfil y
procesos de la sonda apagados; 44241 y 5890 intactos.

### Deuda abierta (no confundir con el 403)

`registro-sesion.js` no figura en el `SHELL` precaché (`servidor.js:183-196`, `sw.js:64-81`). Los
`.js` son `network-first` (`sw.js:127-146`), así que no causó el 403, pero offline podría faltar.
Además `preview-automatica.sh` no vigila `servidor.js`, por lo que un cambio en la lista blanca
sigue exigiendo reinicio manual. Ambas cosas quedan como vía concreta en un plan aparte; no se
afirma que estén resueltas. No se afirma «0 pendientes» (regla 11).

## §451 — El 404 de `android-stub.json` también era operativo

Fecha: 2026-11-28. Sin gate, publicación ni push. Registra el mensaje de consola que reportó el
usuario: `pestana.js:3468 GET http://localhost:8791/android-stub.json 404 (Not Found)`.

### Causa

El servidor de 8791 servía desde `/home/leonisauro/.cache/apkc-web/wt-shell-registro` (PID 54647),
una raíz que no contiene `android-stub.json` ni el jar publicado, y su entorno no tenía
`ANDROID_STUB_JAR`. `servidor.js:26-29` toma `RAIZ_SITIO = SITIO_DIR || AQUI`, `:74-89` exige el JSON
en esa raíz antes de mirar la variable, y `:335-342` responde 404 con el cuerpo
`no hay android stub publicado; usa el SDK local o el selector de fichero`.

La página **sí maneja** el 404: `pestana.js:3468` pide el recurso, `:3469` actúa solo si
`respuesta.ok`, `:3482` tiene un `catch` silencioso y `:3483-3497` cae al `android.jar` del SDK;
`:3498-3508` deshabilita el botón si todo falla. El comentario de `:3464-3465` ya preveía el 404 en
desarrollo. No hay bug de página ni fallo enmascarado del `android.jar`.

Falsación del diagnóstico con servidores auxiliares, sin tocar 8791: con JSON + `ANDROID_STUB_JAR`
en 8795 → `200` y cuerpo con `sha256: e2ddfb55…`; con la variable pero sin JSON en 8796 → `404`.

### Arreglo y verificación

Se detuvo el PID 54647 y se relanzó `servidor.js 8791` desde
`/home/leonisauro/Develop/Go/apkc-web/studio` con
`APKC_WASM=/home/leonisauro/.cache/apkc-web/preview/apkc.wasm` (PID **60337**); el vigilante 54242
quedó intacto. En esa raíz sí están `android-stub.json` (158 bytes) y `android-stub-34.jar`
(2916833 bytes), así que el endpoint se sirve sin necesidad de la variable:

```
readlink /proc/60337/cwd  → /home/leonisauro/Develop/Go/apkc-web/studio
curl /android-stub.json   → 200
curl /android-jar-info    → 200
curl /apkc.wasm | sha256sum → 2d2e2274dce44c99dd9f5283441bee7c47caf07f2e4a9aa6e97cb4d35f665ac4
```

Sonda CDP con `Network`/`Log`/`Page` activos antes de navegar y recarga sin `ignoreCache`:
dos respuestas `200` para `/android-stub.json`, `TOTAL 404: 0`, `TOTAL logs 'Failed to load
resource … 404': 0`; chromium y puerto CDP propios apagados. Informe
`~/.cache/apkc-web/diag-404-stub/informe.md`.

### Alcance

Como en `§448`, la causa fue un servidor atado a un worktree, no el código: al integrar `§450` se
devolvió 8791 al árbol canónico y ambos errores de consola desaparecieron. Queda declarado, sin
ejecutar en este `§`, si `/home/leonisauro/opt/android-sdk/platforms/android-34/android.jar` existe
y si un build completo desde la pestaña consume el stub con SHA verificado (`pestana.js:3441`).
No se afirma «0 pendientes» (regla 11).

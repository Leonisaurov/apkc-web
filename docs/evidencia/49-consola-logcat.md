## §447 — La consola de la pestaña conserva el registro de la sesión

Fecha: 2026-11-28. Sin gate, publicación ni push. Este frente toca solo `studio/`; el emulador no
cambia y el menú del Gestor (`§446`) se conserva en el mismo fichero `previa-panel.js`.

### Comportamiento anterior y causa

Tres canales con vidas distintas: la consola de compilación acumulaba hasta 300000 caracteres
(`consola.js:132-153`), pero el registro del emulador se **borrasaba y repintaba** desde el modelo en
cada render (`previa-panel.js:2150,2210` antes del cambio), de modo que los `println`, avisos y
errores de carga se perdían en el siguiente repintado. El aviso de fin de carga permanecía hasta un
`pointerdown` (`:3220-3244,6170`). Diagnóstico: `~/.cache/apkc-web/diag-consola-logcat/informe.md`.

### Cambio

Commit `05737bf` (integrado en `studio/` como `430db3c`): módulo nuevo `registro-sesion.js` con
buffer de sesión (tope 1200 entradas y 4000 caracteres por texto, recorte por la cabeza conservando
la cola, ERROR y separadores fijados), niveles INFO/WARN/ERROR, tiempo relativo con
`performance.now()` y dedupe por `claveBase@generacion`. `reiniciarDedupe()` toma una marca y
`entradas({desdeUltimoReinicio})` permite repintar solo el arranque actual sin borrar el historial.
`pintarConsola`/`pintarLog` ingestionan desde el modelo y pintan desde el buffer con
`replaceChildren`; `registrarSoltada`/`registrarSwap` escriben en el buffer (ERROR espejado en
ambas listas). Auto-expiración: 4500 ms solo en `listo`, una reprogramación a 12 s si
`hayErrorReciente(4000)`, nunca en `error`, con `clearTimeout` y token. Chips Todo/INFO/WARN/ERROR.

No se tocó `consolaHtml`, `RE_SALTO` ni la paleta ANSI; el buffer se pinta por `textContent`.

### Verificación sobre el árbol integrado

```
node prueba.js                     → "grafo ESM servible: 41 módulos" / "prueba: todo en orden"
node sonda-layout.js               → "[sonda] 7/7 casos en PASS", "[origen] … 412 observadas"
node sonda-logcat.mjs  (env -i)    → 5/5, "jobs vivos: 0"
```

Salida de la sonda (registro en `~/.cache/apkc-web/plan-consola-logcat/resultado-logcat.json`):

```
(a) PASS carga válida: el aviso se retira solo y sin clase error (3 barras en hidden=true).
(b) PASS apk corrupta: error visible en registro y consola, con la barra en error.
(c) PASS una marca, dos avisos idénticos y cero li sin modelo, con historial en el buffer.
(d) PASS ANSI y ruta:línea intactos; el clic abre Main.java:12; 31→consola-fg-1 y 33→consola-fg-3.
(e) PASS locale: println nuevo una sola vez y sin separador espurio.
jobs vivos: 0
```

El plan citaba mal `\u001b[31m` como `consola-fg-3`; `consola.js:72` da `fg-1` para 31 y `fg-3` para
33, así que la sonda falsifica los dos colores. No es una rebaja del aserto.

`prueba-pestana.js` con `STUDIO_SERVIDOR_PORT=8792 STUDIO_PORT=9352` sigue rojo: 35 fallos, el
**mismo conjunto** que el árbol prístino con idéntico entorno (`pestana3-base.log` frente a
`pestana4.log`). El crítico corrigió una frase de la entrega: el `diff` de los `FALLA` completos no
está vacío —una línea de detalle con espacios y tiempos de build—; al quitar el detalle
(`sed 's/ — .*//'`) queda vacío. «Cero regresiones» se sostiene; **no** se afirma que el oráculo esté
en verde. Crítico `~/.cache/apkc-web/critico-consola-diff.md`: `APROBAR` sin `CONFIRMADO` de código.

### Guardia y alcance

El worktree del builder conservaba el pin `e887126…`; el `studio/` canónico ya estaba en
`037948bb…` porque el frente de fidelidad de Compose avanzó mientras trabajaba. La disparidad se
reporta, no se disfraza: este frente no toca el emulador. No se afirma «0 pendientes» (regla 11).

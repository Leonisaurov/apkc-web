## 404. Reparación del layout móvil y del modo teléfono (2026-11-27)

### Oráculo

Sonda CDP propia en `~/.cache/apkc-web/movil-reparacion/sonda.mjs`: servidor local efímero del studio, chromium headless y `Emulation.setDeviceMetricsOverride` con `deviceScaleFactor: 1` (`sonda.mjs:39-44` y `sonda.mjs:90-91`). Comando literal guardado en caché: `node sonda.mjs <directorio-studio> <anchos|verificacion>` (`sonda.mjs:2`). Barrido de `(360,640)`, `(390,844)` y `(844,390)` por `mobile:false/true`, midiendo antes y después de pulsar el modo teléfono (`sonda.mjs:220-233`). Salidas leídas: `verificacion-base.txt`, `verificacion-final.txt`, `prueba-navegador-final.txt` y `PETICIONES FUERA DEL ORIGEN []`. Reparación en `studio`, commits `3cd2105` y `262ec0f`.

### Medición

Doce casos: tres tamaños por dos valores de `mobile` por con y sin modo teléfono. `sw/iw` es el ancho de pantalla y de la ventana; `rect` es `l,t,r,b,w,h` del canvas en píxeles.

| Caso | sw/iw | rect del canvas | dentro | fuera | peticiones ajenas |
| --- | --- | --- | --- | --- | --- |
| 360x640 escritorio sin teléfono | 360/360 | 146,398,259,599,113,201 | true | 0 | 0 |
| 360x640 escritorio con teléfono | 360/360 | 21,8,340,576,319,568 | true | 0 | 0 |
| 360x640 móvil sin teléfono | 360/360 | 146,398,259,599,113,201 | true | 0 | 0 |
| 360x640 móvil con teléfono | 360/360 | 21,8,340,576,319,568 | true | 0 | 0 |
| 390x844 escritorio sin teléfono | 390/390 | 138,398,296,803,158,405 | true | 0 | 0 |
| 390x844 escritorio con teléfono | 390/390 | 8,62,382,726,374,664 | true | 0 | 0 |
| 390x844 móvil sin teléfono | 390/390 | 138,398,296,803,158,405 | true | 0 | 0 |
| 390x844 móvil con teléfono | 390/390 | 8,62,382,726,374,664 | true | 0 | 0 |
| 844x390 escritorio sin teléfono | 844/844 | 552,262,600,349,48,87 | true | 0 | 0 |
| 844x390 escritorio con teléfono | 844/844 | 333,8,511,326,178,318 | true | 0 | 0 |
| 844x390 móvil sin teléfono | 844/844 | 552,262,600,349,48,87 | true | 0 | 0 |
| 844x390 móvil con teléfono | 844/844 | 333,8,511,326,178,318 | true | 0 | 0 |

Línea base (`verificacion-base.txt`): en los cuatro casos de retrato sin modo teléfono el canvas empezaba en `t=744` a 360x640 y en `t=700` a 390x844, siempre con `dentro:false`; a 844x390 ya era `dentro:true` con `t=262`. El modo teléfono ya estaba dentro antes de la reparación.

Causa: `style.css:2880` dejaba `.previa-cuerpo-vista` con `flex-direction:column; height:auto` y `style.css:452` junto con `index.html:1019-1025` no ponía techo de altura, de modo que el canvas se apilaba y caía fuera de la pantalla. El culpable de los 429 px era `.estado-izq` y `.estado-der` con `white-space:nowrap` en `style.css:2826`.

### Fronteras

- `prueba-navegador.js` conserva 3 problemas preexistentes y no empeora: las pestañas, la barra de actividad y el punto de la pestaña que no cae sobre el canvas del panel (`prueba-navegador-final.txt:3-4`, `:7` y `:10`).
- A 360x640 el canvas queda 113x201 px: visible, pero no aprovecha el ancho (`verificacion-final.txt:1`).
- En 360×640 el canvas mide 113×201 px dentro del viewport: cumple la visibilidad medida, pero no aprovecha todo el ancho; no se afirma legibilidad plena sin CDP con wasm y APK cargados.
- No se afirma parecido con la app real: solo se mide el rect del canvas y su contención.
- Sin gate, sin publicación y sin peticiones fuera del origen.

### Done esperado

Borrador integrado como `§404` con su fichero en `docs/evidencia/` y su fila en `docs/evidencia.md`. Recuento esperado: 374 entradas, o 375 si el índice cuenta también la cabecera, frente a las 373 actuales. Comprobaciones: `grep -c '^| §[0-9]' docs/evidencia.md` y `grep -rn '§404' docs/ AGENTS.md`.

### Fila propuesta

| §404 | Reparación del layout móvil y del modo teléfono: doce casos dentro y fuera igual a cero, sin peticiones ajenas; base con `t=744` y `t=700` fuera de pantalla; tres problemas preexistentes en `prueba-navegador.js`, sin gate ni publicación | [31-reparacion-movil.md](evidencia/31-reparacion-movil.md) |

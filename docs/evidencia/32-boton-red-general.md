## 405. Botón de red general con consentimiento sin escalada (2026-11-27)

Borrador del §405. Commits `df0fd19` (`feat(studio): boton de red general con
consentimiento sin escalada`) y `8c61a6f` (`fix(studio): no anuncia nucleo vivo
para wisp-general-get`), del submódulo `studio`, integrados en `b7eef9d`
(`integra el boton de red general con consentimiento sin escalada`) del padre.
No duplica el §400: allí se separan los dos niveles WISP; aquí se mide el botón.

### Oráculo

- Ids: `#vista-pedir-red` (`studio/index.html:1066`), `#vista-red-url`
  (`studio/index.html:1072`), `#vista-red-estado` (`studio/index.html:1097`) y
  `#wisp-general-aviso` (`studio/index.html:1546`, atendido en `studio/wisp.js:547`).
- Módulo `studio/red-general.js`: consentimiento por `#wisp-general-aviso`
  con testigo privado; sin ese testigo la clave no se fija y el panel no
  expone `decidirGeneral` ni `eleccion`.
- Núcleo: `wisp-general-get` en `apkc/wisp_get_general.go`, despachado en
  `apkc/main.go:24` y `apkc/main.go:79`.
- Comando: `node sonda-red-general.mjs` (`studio/sonda-red-general.mjs:1-4`).

### Salidas medidas

Ejecutado `node sonda-red-general.mjs` en el checkout principal; salida literal:

```text
JSON rechazo: {"url":"https://ejemplo.org/recurso","estado":"red-sin-respuesta: consentimiento general rechazado en el diálogo","codigo":0,"cabeceras":{},"cuerpo":""}
JSON aceptado: {"url":"https://ejemplo.org/recurso","estado":"OK","codigo":200,"cabeceras":{"Content-Length":"44","Content-Type":"text/plain; charset=utf-8"},"cuerpo":"apkc-red-general: cuerpo real de la fixture\n"}
contadores 0/1/0/0
sonda: todo en orden
(node:393384) ExperimentalWarning: localStorage is not available because --localstorage-file was not provided.
(Use `node --trace-warnings ...` to show where the warning was created)
```

Condición corregida, verificada en `studio/hospedador.js:412`:

```js
const anunciaNucleo = argv[0] !== "wisp-get" && argv[0] !== "wisp-general-get";
```

### Fronteras

- La sonda usa una fixture local con `Content-Length`; el cuerpo con `chunked` no se afirma.
- **No** se afirma que la pestaña haya obtenido cuerpo del relay real hasta la medición CDP en marcha.
- No se afirma que las apps funcionen.
- Sin gate, sin CDP, sin chromium, sin red, sin publicación y sin commit de este borrador.

### Done esperado

Borrador integrado como `§405` con su fichero en `docs/evidencia/` y su fila en `docs/evidencia.md`. Recuento esperado: 375 entradas, o 376 si el índice cuenta también la cabecera, frente a las 374 actuales. Comprobaciones: `grep -c '^| §[0-9]' docs/evidencia.md`, `grep -c '^| §' docs/evidencia.md` y `grep -rn '§405' docs/ AGENTS.md`.

### Fila propuesta (recuento esperado 375/376; baseline medido aquí: 374 filas de índice y 374 cabeceras `## N.`)

| §405 | Botón de red general con consentimiento sin escalada: ids `#vista-pedir-red`, `#vista-red-url` y `#vista-red-estado`, diálogo `#wisp-general-aviso` con testigo privado, módulo `studio/red-general.js` y `wisp-general-get` en `apkc/wisp_get_general.go`; commits `df0fd19` y `8c61a6f` integrados en `b7eef9d`; `node sonda-red-general.mjs` da `contadores 0/1/0/0` y `sonda: todo en orden`, rechazo con `codigo:0` y `red-sin-respuesta:` y aceptado con cuerpo real de fixture y `Content-Length`; condición corregida `anunciaNucleo = argv[0] !== "wisp-get" && argv[0] !== "wisp-general-get"`. Fixture local, sin `chunked`, cuerpo del relay real y apps sin afirmar, sin gate ni publicación | [32-boton-red-general.md](evidencia/32-boton-red-general.md) |

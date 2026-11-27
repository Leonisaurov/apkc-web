## 402. Panel de apps instaladas junto al teléfono con persistencia real (2026-11-27)

Integrado en el checkout principal en `6b493e6` y enrutado en `docs/evidencia.md:417`. El índice vigente es `§1` al `§402`: 373 entradas numéricas, 374 filas con cabecera; `AGENTS.md:11` registra 373 mediciones.

### Oráculo

Ids: `#lado-apps`, `#lado-apps-lista`, `#lado-apps-vacias`, `#lado-apps-estado`, `#lado-apps-borrar-todas`, `#lado-apps-abrir-N`.
Persistencia: `localStorage["apkc-studio/instaladas/sesion"]="v2:compartido"` y OPFS `/sdk/instaladas/compartido/`.
Migración SHA-verificada desde `VENTANA`.
Borrados bajo `navigator.locks` exclusivo con `borradoDelDisco === true`.

### Salidas medidas

- `persistencia: la recarga conserva la ficha y el sha`
- `borrar una: bytes y ficha ausentes`
- `borrar todas: manifiesto apps=[]`
- `interleaved: manifiesto y bytes coherentes`
- `launcher: modelos iguales (paquete, actividad, layout, pantalla, aproximado, nodos, raiz, ejecucion)`
- `visibleEnCuatro: true`
- `canvasEnViewportEnCuatro: true`
- `sinSolapeEnCuatro: true`
- `peticiones: 44`
- `fueraDeOrigen: 0`
- móvil 390×844: `cerradoPorDefecto: true`, `paddingLeft` 8px→163.8px.

### Fronteras

- La persistencia es de **origen**, no entre orígenes.
- El worker devuelve `tipo:"contenido", bytes:null` para fichero ausente (no `tipo:"error"`).
- Sin `navigator.locks` el borrado se rechaza.
- `prueba-launcher.js` sin `APKC_WASM` queda `incierto`.
- No se afirma que las apps funcionen.

### Done esperado

Comandos: `node --check`, `node prueba.js`, `node prueba-instaladas.js`, `node prueba-launcher.js` con `APKC_WASM`; sonda CDP de cuatro estados; sin gate ni publicación.

### Fila propuesta

| § | Medición | Fichero |
| --- | --- | --- |
| §402 | Panel de apps instaladas junto al teléfono con persistencia real | [30-panel-apps-instaladas.md](evidencia/30-panel-apps-instaladas.md) |

Recuento final: 373 entradas numéricas en `docs/evidencia.md` (374 filas con cabecera); `AGENTS.md:11` registra 373 mediciones.

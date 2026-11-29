## §468. Regresión de la tinta de botones en Termux y su reparación

Fecha 2026-11-29. Investigación del investigador `ses_dd6bccc74ffeg4rqi3Y3E97Hvq`, parche del
builder `ses_dd6b83ae9ffeLPMpvESzC7lfPL` y auditoría del auditor `ses_dd6b364b4ffeSIEvEDU6ctXDIZ`
(APROBAR, sin hallazgos `CONFIRMADO`). Commits: `studio 6fe485d42c610fb8bb837054ef60104dbfe1f1a7`
y padre `91d122353eb30a06ce1670d1c78a4f01ba38399d`. Sin gate, `e2e.sh`, publicación ni push.

**Regresión.** El commit `studio/53b9456` (2026-11-27 21:04, «fix(previa): normaliza el ARGB del
modelo y deriva la paleta del tema efectivo») cambió la tinta de los botones sin color declarado:
antes `#30323a` sobre el gris de tema `#d6d7d7`; después `#ffffff` sobre el gris claro («cosas
blancas»). No era un preview obsoleto: `dumpsys` y git mostraron que el preview servía el `HEAD`
actual.

**Medición.** En la franja y=25..83:

```text
blanco=96 gris=1890 oscuro=18370
[(214,215,215),1751],[(0,0,0),257],[(255,255,255),31]
```

Con `node medir.mjs`:

```text
viejo.mjs colorTexto=#30323a
nuevo53.mjs colorTexto=#ffffff
actual.mjs colorTexto=#ffffff
```

**Causa.** Al derivar la paleta del tema efectivo, un botón sin color declarado tomaba la tinta de
contraste del tema del modelo (`temaNodo.texto`, blanco) en vez de la tinta medida del aparato.
El gris que ART pinta en el drawable del botón es el del aparato, no el del fondo declarado en la
raíz de la pantalla, así que la tinta debía venir de `TEMA_APARATO.texto`.

**Parche.** `studio/vista-previa.js:645-650`, en `aparienciaDe`, rama sin `declarado`:

```js
: ((boton && !fondo) ? TEMA_APARATO.texto : (temaNodo.texto || TEMA_APARATO.texto));
```

Sin tocar `temaEfectivo`, `TEMA_APARATO`, ids, esquema ni golden. En el nodo «New session» de
`~/.cache/apkc-web/fase-h/termux.json` la tinta pasó de `#ffffff` a `#30323a` con y sin tema; un
nodo con `colorTexto:"#ff0000"` y un botón con `fondo` declarado no cambiaron (`#ff0000` y
`#ffffff`, respectivamente).

**Verificación.** `node --check vista-previa.js && node prueba.js` dio `prueba: todo en orden`
(24 reglas, 9/9 contra salidas reales); tres golden Go dieron `--- PASS` ×3 y `ok … 0.042s`
(reverificado por el orquestador). Con `metricas.py`: menú pantalla 0,7959, menú 0,5885,
título 0,7668; las cinco apps quedaron en 0,2423 / 0,787 / 0,4767 / 0,7731 / 0,8336
(reverificado por el orquestador).

**Guardias.** `git rev-parse HEAD:studio` = `6fe485d42c610fb8bb837054ef60104dbfe1f1a7`; el pin del
emulador `f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768` sigue intacto y `AGENTS.md:124,128,181` quedan
coherentes. Sin push.

**Frontera (segundo defecto medido, NO implementado).** Un `rect` crudo
`{x:123,y:0,ancho:120,alto:0}` se escala a `{x:328,y:0,ancho:320,alto:1}`; con el piso de 40 dp de
`modeloConMinimos` (`vista-previa.js:181`, exigido en `prueba.js:1070`) resulta
`{x:123,y:-20,ancho:120,alto:40}`, que saca media caja por arriba; anclando `y=0` da alto 40 sin
desplazar. Decidir el anclaje y re-medir el SSIM de la franja antes de integrarlo.

Recuento verificado: 438 entradas / 439 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 439).

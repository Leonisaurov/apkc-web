## 456. Separador de la vista dividida y secciones del emulador

Medido el 2026-11-29 sobre `studio/`, sin gate, sin `e2e.sh` y sin publicación. Tercera pasada del
mismo frente: cuatro decisiones que funcionaban pero estaban mal planteadas.

**Antes.** Un solo `nivelFiltro`/`CLAVE_NIVEL_FILTRO` (`previa-panel.js:79-80`) gobernaba los cuatro
juegos de chips Todo/INFO/WARN/ERROR (Registro y Consola, panel y Pantalla): `aplicarFiltroNivel`
recorría todos los botones y `aplicarFilasOcultas` todas las filas de la página. Elegir ERROR en el
registro cambiaba la consola sin avisar. Los seis botones de sección no apuntaban al mismo nivel
(`index.html`: Pulsos al `<section>` exterior, Registro/Consola a los `<div>` interiores) y solo los
paneles interiores llevaban `aria-labelledby`. `pintarMedidas` escribía `claves.arriba` aunque
`efectiva.alto` no fuera finito. El HTML repetía `aria-valuemin/max/now` de cinco tiradores que el JS
recalcula.

**Cambios.** `previa-panel.js`: cuatro grupos `panel/registro`, `panel/consola`, `vista/registro` y
`vista/consola` con clave propia (`CLAVE_NIVEL_FILTRO/<grupo>`), `grupoDeFiltro()` los distingue por
`[data-seccion]` y contenedor, la clave antigua se lee solo como migración del registro del panel, y
`pintarMedidas` borra `alto`/`arriba` cuando no hay alto propio. `index.html`: los seis botones
controlan su `<section>` exterior, las seis secciones declaran `aria-labelledby`, se retiran los
`role="tabpanel"` interiores y los valores ARIA que calcula `actualizarAria()`.

**Después** (sonda CDP `node /home/leonisauro/Develop/.tmp/apkc-ui-probe/probe.mjs`, salida
`salida-tercera.json`):

```text
ariaSecciones.botones  → 6 pares id/aria-controls con la sección exterior
ariaSecciones.etiquetadas → 6 secciones con aria-labelledby
filtro.pulsadosERROR   → ["true","false","false","false"]
filtro.claves          → 4 claves registro-nivel/<grupo>
arribaPref             → {arriba:null, alto:null, ancho:"300"}
```

`node prueba.js` → `prueba: todo en orden`; `node prueba-flotante.js` → 71/71;
`CHROME_BIN=/usr/bin/chromium node prueba-navegador.js` → `navegador: todo en orden`. Sin gate,
`e2e.sh`, `prueba-pestana.js` ni publicación, por petición expresa.

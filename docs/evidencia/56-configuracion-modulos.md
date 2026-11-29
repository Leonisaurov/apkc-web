## 455. Configuración y contratos de los módulos, corregidos

Medido el 2026-11-29 sobre `studio/`, sin gate, sin `e2e.sh` y sin publicación. Segunda pasada del
mismo frente que `§454`: no había fallos funcionales nuevos, pero diez decisiones estaban mal
tomadas o eran configuración muerta.

**Comando** (sonda focal `node /home/leonisauro/Develop/.tmp/apkc-ui-probe/probe.mjs`, que sirve
`studio/` con COOP/COEP y conduce chromium a 1280×800 por CDP) y medición antes del cambio:

```text
zInicial.lateral   {z:"40", zCalculado:"80"}
zInicial.inferior  {z:"40", zCalculado:"80"}
dobleTiradorMarco  {generico:"tirador-previa tirador-este", tiradoresGenericos:8, zPropio:"3"}
```

Además, en node: `instanciaModulo("explorador","")` daba `{ancho:340,alto:240,z:40}` aunque el
registro declara `260×240`; `siguienteZ(40)` devolvía 19 (el primer clic al asa bajaba la capa de
80 a 59). En el fuente: `siguienteZFlotante` exportada sin llamadores, `flotanteModo` sin ninguna
asignación a `"en-vez"`, `claves: {}`/`esperarCaja` muertos en los cinco módulos del DOM, y tres
listeners de `window` registrados para toda la sesión por asa.

**Cambios.** `paneles.js`: `estadoInicial` admite ancho/alto y `instanciaModulo` pasa los del
registro; el respaldo de z pasa de 40 a 1; se retira `siguienteZFlotante`; `MODULOS` declara
`anchoPropio`/`altoPropio` y `modos`, y deja de declarar `claves`/`esperarCaja`. `pestana.js`: el
ancho preferido se aplica al módulo dueño de su medida, `data-modo`/`data-borde` y la cesión de la
geometría solo se hacen donde el CSS implementa el estado, y los listeners del asa se retiran al
soltar. `style.css`: `height` y `max-height` del panel inferior usan el mismo `min()` con
`--modulo-alto`, y el tope móvil de 42dvh gana sobre los 480 px de escritorio. `index.html`: se
quitan los ocho tiradores genéricos duplicados de `#marco-previa` (los de `.previa-marco-vista`
se conservan: allí son el único medio de redimensionar) y se añade `#previa-flotante-en-vez`.
`previa-panel.js`: el botón conmuta el modo y se sincroniza en `aplicarFlotante`; las dos capas
flotantes dejan de escribir las claves antiguas y solo escriben las versionadas, que las leen como
migración. `EDITOR.md` corrige la capa del aviso de conflicto (46 → 97) y documenta el botón.

**Después** (misma sonda):

```text
zInicial.lateral         {z:"1", zCalculado:"41"}
zInicial.inferior        {z:"1", zCalculado:"41"}
dobleTiradorMarco        {generico:null, tiradoresGenericos:0, propio:"tirador-previa tirador-este"}
enVez.despues            {panel:false, pulsado:"true", pref:"en-vez"}
enVezTrasRecarga         {pulsado:"true", pref:"en-vez", panelOculto:true}
movilTrasRecarga         {anchoInline:"", izquierdaInline:""}
```

Las comprobaciones de `§454` siguen en verde (7/7 de la sonda). `node prueba.js` → `prueba: todo
en orden` con aserciones nuevas para los diez contratos; `node prueba-flotante.js` → 71/71;
`CHROME_BIN=/usr/bin/chromium node prueba-navegador.js` → `navegador: todo en orden`. Sin gate,
`e2e.sh`, `prueba-pestana.js` ni publicación, por petición expresa.

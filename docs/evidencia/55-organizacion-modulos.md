## 454. Organización de módulos: tiradores, aristas, arrastre y persistencia

Medido el 2026-11-29 sobre el submódulo `studio/`, sin gate, sin `e2e.sh` y sin publicación.
El usuario pidió revisar «ventanas flotantes, organización, secciones como módulo y cambio de
tamaño de las secciones». La sonda CDP de ventanas flotantes (`node prueba-flotante.js`) salió
en verde (71 comprobaciones, 0 fallos), así que los defectos estaban en la capa de módulos
`data-modulo` de `pestana.js`, que no cubre esa sonda.

**Comando** (sonda focal `~/.cache/apkc-web/...`, no versionada): `node /home/leonisauro/Develop/.tmp/apkc-ui-probe/probe.mjs`, que sirve `studio/` por HTTP con COOP/COEP, conduce chromium a 1280×800 por CDP y mide `getBoundingClientRect` y `elementFromPoint` antes y después de cada gesto.

**Antes.** Cuatro defectos confirmados con salida literal:

- `punteroSur` sobre `#panel-inferior .modulo-tirador[data-eje="sur"]`: `{"id":"hotswap-ayuda","clase":"nota","esTirador":false}`. El párrafo del panel tapaba el tirador; un `mousePressed` real no cambiaba la altura (`hInline:""`).
- Tirador oeste del explorador: `right` pasó de `308` a `248` al arrastrar +60 px. `cajaRedimensionada` devolvía `izquierda:108` para dejar fija la arista derecha, pero `montarModulosBasicos` solo aplicaba `width`, así que se movía el borde equivocado.
- Arrastre del explorador por `.modulo-asa`: `bottom:808` en una ventana de 800 px, solapando el editor; la posición volvía a `(48,32)` al recargar.
- Reserva de altura: `max-height: min(34dvh, 300px)` daba 272 px a 800 px de alto, frente a los 480 px de `MODULOS.compilacion.altoPref`. Poner `height` en línea no cambiaba lo que se veía.

**Después** (misma sonda, salida `salida-final.json`):

```text
ok   tirador sur alcanzable
ok   resize panel
ok   arista oeste fija
ok   arrastre dentro del viewport
ok   acoplado al borde
ok   sin geometria por defecto al soltar
ok   persiste tras recarga
```

Las cifras concretas: `punteroSur.esTirador=true`; `trasResizePanel` pasa a `hInline:"240px"` con `maxH:"240px"`; `trasResizeOeste.right=308` (igual que antes del gesto); `trasArrastre.bottom=792` y `right=388` dentro del viewport; `acoplado` vuelve a `x=8,y=352,w=1264,h=440`; `trasRecarga` conserva `x=188,y=46,w=200`. Un quinto defecto apareció al verificar la corrección: si el panel se acoplaba y se soltaba sin haberlo redimensionado, la restauración aplicaba los 340×240 por defecto y lo encogía; ahora `tieneGeometriaGuardada()` impide aplicar valores no guardados, y `acoplarSoltarSinGeometria.despues` conserva `w=972,h=272`.

**Cambios.** `studio/style.css` da `z-index:1` a `.modulo-tiradores` (por encima del contenido, por debajo del asa flotante en nivel 2). `studio/pestana.js` aplica `caja.izquierda`/`caja.arriba` como `left`/`top` acumulativos en el tirador, levanta `max-height` al alto elegido, recorta el arrastre del asa contra la ventana, persiste solo los campos cambiados con `clavesDePanel`/`preferenciaDeEstado`/`estadoDePreferencia`, cede la geometría en línea al CSS al acoplar y no aplica geometría de escritorio en móvil. `studio/prueba.js` añade ocho aserciones de regresión sobre esos contratos.

**Frontera de `§454`.** `node prueba.js` → `prueba: todo en orden`; `node prueba-flotante.js` → `flotante: 71 comprobaciones, 0 fallos`; `CHROME_BIN=/usr/bin/chromium node prueba-navegador.js` → `navegador: todo en orden`. No se corrieron `tools/entorno.sh gate`, `studio/e2e.sh`, `prueba-pestana.js` ni publicación, por petición expresa. No se afirma nada sobre el sitio publicado ni sobre el emulador de F-Droid.

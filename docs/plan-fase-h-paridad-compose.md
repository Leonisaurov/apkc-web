# Plan de Fase H (§457) — paridad visual y funcional de Compose

**Decisión del usuario (2026-11-29)**: «Centrate en Compose… que se centre en la paridad visual y
funcional, todo super perfecto». Fase F tiene el criterio Go en verde (§434) y la cláusula de pestaña
medida (§438), pero no se dice «Fase F hecha». Fase G (§364) sigue pendiente y su puerta de CDP
quedó cubierta por esta autorización. Esta fase nueva cierra la deuda visual de §445 y la de interacción
de Compose; no reabre F ni G por analogía.

## 1. Objetivo y criterio de hecho

Que la portada de F-Droid en la pestaña se parezca a la captura del cell y que sus controles respondan
como en el aparato, sin pantalla inventada ni color a ojo.

1. **Texto**: `F-Droid`, `New apps` y `Recently updated` se pintan cada uno en UNA línea, sin
   fragmentos, con el ancho medido por `getClientRects` sobre el lienzo real. Criterio: sonda CDP en
   8791 con la fuente efectiva; cero líneas partidas para esas tres cadenas.
2. **Iconos**: los siete iconos de la fila publican su etiqueta de texto medida o, si no se puede
   medir, se declara la limitación con evidencia; no se inventa texto. **Cerrado como frontera**:
   el oráculo del cell no publica esas siete etiquetas (`§445:49-51`), así que no se inventan; el
  imagen de los siete iconos medidos sí se publica y `sonda-compose-g.mjs` lo pinta.
3. **Interacción**: `--pulsar` sobre la barra y navegación devuelve `error=""` y un modelo con nodos
   comparables al cell (§445), sin avisos nuevos de Compose. **Cerrado**: `NavigationBarItem` usa
   `SelectableKt.selectable-*`, no `clickable`; se capturan sus tres `Function0` con idRef sintético
   y `pulsa` invoca el cuerpo real. Tres clics → `error=""`, 22 nodos, `oyentes` con tres idRefs.

**Fronteras adicionales (declaradas en §457.7-.8, no incluidas en los criterios)**: las cinco apps de
ejemplo tienen captura real pero el modelo no publica la barra de título del tema; NewPipe corta en un
iterador nulo después de cerrarse el error de `performRestore`. Ninguna de las dos se da por corregida.

**Captura real del menú del Gestor (resuelta)**: el crash no era de la APK ni del permiso de
almacenamiento. `MainActivity.onCreate` llama a `getIntent().getAction()` y después a
`Object.getClass()` sobre esa acción; lanzada con `am start -n` sin acción, el action es null y la
app muere. Con `am start -a android.intent.action.MAIN --display <id> -n …/MainActivity` arranca.
Se capturó el menú cerrado y el abierto en display virtual 4 (960×640 a 240 dpi) en
`~/.cache/apkc-web/fase-h/gestor-real-menu-{cerrado,abierto}.png`. Frente a esa captura, el pintor
mostraba el desplegable en mayúsculas, centrado, con una caja gris por ítem y dos etiquetas
elipsizadas; se corrigió a panel continuo, minúsculas, alineado a la derecha y una sola línea.
El oráculo está cerrado, sin decisión externa pendiente.
4. **No regresión**: los focales `TestRectosBarraFdroid|TestFidelidadCel` siguen PASS y el golden no
   Compose queda byte a byte (§444, §445).

## 2. Fronteras

- Sin gate, `e2e.sh`, `prueba-pestana.js`, `surge`, `git push` ni publicación salvo petición expresa.
- Sin cambiar el esquema del JSON ni `layout`; la procedencia de cada medida se declara en el `§`.
- Sin afirmar «F-Droid funciona» ni «0 pendientes»: cada fila se cierra con su comando y salida.
- El pin canónico del emulador lo fija la regla 14; `sh tools/materializar-emulador.sh` antes de cada
  compilación y `cmp` byte a byte de los 35 ficheros.

## 3. Dependencias y orden

`§434` (Go green) → `§438` (pestaña) → `§440` (frontera visual) → `§444` (centros de barra) →
`§445` (17 nodos del cell) → **H1** medición CDP de texto → **H2** corrección de fuente/ancho →
**H3** interacción con pulsos → **H4** cierre con `critico`.

## 4. Comandos base

```sh
sh tools/materializar-emulador.sh
tcr -c 2 -m 2G -r 256M -- env GOTOOLCHAIN=local PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH \
  go test -count=1 -run 'TestRectosBarraFdroid|TestFidelidadCel' -v .
node --check studio/vista-previa.js && cd studio && node prueba.js
```

El oráculo visual es `~/.cache/apkc-web/medicion-cel-compose/informe.md` y `celda-fdroid.png`; la
captura del cell se tomó en display virtual 2 (960×640 a 240 dpi) con remuestreo anisótropo declarado
`x·0,375`, `y·1,0`.

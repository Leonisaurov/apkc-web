## 407. Fidelidad visual de apps reales: framebuffer del cell, layouts, iconos y texto (2026-11-26)

Integración de las mediciones ya auditadas del frente de fidelidad visual y del frente del oráculo visual, transferidas el 2026-11-26. Ordena lo medido sin reabrir la aproximación histórica de tres nodos y sin convertir ninguna mejora en afirmación de funcionamiento. No duplica `§395`-`§397`: allí se resolvió el oráculo y se obtuvieron las capturas; aquí se registran las métricas de comparación, los ids y el texto, con sus fronteras. Los datos marcados como transferidos no se reejecutaron en este frente.

### Oráculo

Oráculo permitido: solo el framebuffer del cell por su ADB, en un display virtual.
El `screencap` del display 0 sale negro por `FLAG_SECURE`. Comandos literales de
la skill `droidloom-launch`, **sin ejecutar en este frente**:

```bash
adb devices -l | grep -iE 'model:Droidloom|device:droidloom'
adb -s <serial> shell cmd virtualdevice create-device NAME
adb -s <serial> shell cmd virtualdevice create-display ID
adb -s <serial> shell dumpsys SurfaceFlinger --display-id
adb -s <serial> shell am force-stop PAQUETE
adb -s <serial> shell am start --display ID_LOGICO -n PAQUETE/.Actividad
adb -s <serial> exec-out screencap -p -d ID_DE_64_BITS > salida.png
adb -s <serial> shell cmd virtualdevice close-device ID
```

Prohibido capturar escritorio, root window, ventanas Wayland/X11 o el compositor;
tampoco mover ventanas del usuario ni cambiar de workspace. El ID de 64 bits es
volátil y se recalcula tras cada arranque; `am force-stop` va antes del lanzamiento.

**Oráculo visual: medición transferida del frente terminado.** Datos transferidos
el 2026-11-26 por el frente del oráculo visual, no reejecutados aquí. Artefactos:
`~/.cache/apkc-web/oracle-visual/metricas.json`,
`metricas-tinta.txt`, `oracle.py`, `comandos.txt`, `salida-*.png` y
`diagnostico-gestor.txt`.

Estado literal: `droidloomctl status --json` -> `state: running`;
`lsmod | grep -i veth` -> `veth 40960 0`; `adb devices -l` -> un único dispositivo
`10.177.0.2:5555` con `model:Droidloom`.

Comandos ejecutados por ese frente; el cell quedó `running` al cerrar:

```bash
adb -s 10.177.0.2:5555 shell cmd virtualdevice create-device oracle-visual-26   # -> 2
adb -s 10.177.0.2:5555 shell cmd virtualdevice create-display 2                 # -> 3
adb -s 10.177.0.2:5555 shell dumpsys SurfaceFlinger --display-id                # -> 11529215047590474917
adb -s 10.177.0.2:5555 shell am force-stop <paquete>
adb -s 10.177.0.2:5555 shell am start --display 3 -n <componente>
adb -s 10.177.0.2:5555 exec-out screencap -p -d 11529215047590474917 > salida-<app>.png
adb -s 10.177.0.2:5555 shell cmd virtualdevice close-device 2
```

Tres capturas válidas: Termux con SHA-256 `636e4c46…`, NewPipe con `ae4c44b6…` y
ApkShare con `3e1c104f…`. La del gestor es inválida: byte-idéntica a la de
ApkShare y con `NullPointerException` en `MainActivity.onCreate`.

### Layouts

El estado de tres nodos es **histórico**, no vigente: `docs/evidencia/15-apps-reales.md:302`
lo fechó tras `§358` (`res/A1.xml` en F-Droid y NewPipe y `res/layout/abc_action_bar_title_item.xml`
en Termux, 3 nodos, `LinearLayout` con `id/action_bar_title` e `id/action_bar_subtitle`,
`aproximado=true`). `§359` (`docs/evidencia/15-apps-reales.md:641`, `:650`, `:676`) y `§394`
(`docs/evidencia/15-apps-reales.md:2748`, `:2874-2878`) lo sustituyeron. Cifras vigentes:

- Termux: 13 nodos y `res/layout/activity_termux.xml`: `docs/evidencia/15-apps-reales.md:823`,
  `:1388`, `:2874` y `:2967` (lienzo casi negro).
- NewPipe: 6 nodos y `res/v9.xml`: `docs/evidencia/15-apps-reales.md:822`, `:2876` y `:2968`
  (rectángulo blanco y aviso `Stream.filter`).
- Gestor: 1 nodo centinela, cifra recibida y **pendiente** de cotejo: el centinela `sin-layout-xml:`
  de 1 nodo citado en `docs/evidencia/15-apps-reales.md:650`, `:676` y `:821` corresponde a F-Droid,
  y `:824` y `:2878` dan 30 y 32 nodos al gestor; se conserva la cifra recibida sin atribuirla a otra
  app. Su captura Droidloom es byte-idéntica a Lienzo, negativo medido y no éxito:
  `docs/evidencia/15-apps-reales.md:2941-2945`.

Medición transferida ya auditada sobre los `<include>`: los `<include>` de NewPipe se pliegan y
la jerarquía pasa de 6 a 12 nodos, con los ids `layout/drawer_layout` y `layout/toolbar_layout`
verificados en `resources.arsc`. Termux sigue en 13 nodos y ApkShare en 6, sin cambio.
`preparaVistasDelLayout` aún no pliega includes para ejecución, y la `visibility` y los parámetros
del include se descartan (documentado); el plegado es del modelo, no de la corrida.

Lienzo real frente al emulador: coinciden colores y figuras, no el viewport (960×640 frente a
199×355 de la caja del canvas) ni tipografía y cabecera, sin imagen superponible:
`docs/evidencia/15-apps-reales.md:2980-2988`. A 360×640 el canvas queda 113×201 px, sin legibilidad
plena afirmada ni parecido con la app real: `docs/evidencia/31-reparacion-movil.md:33-35`.

**Nota del frente.** Este frente no reabre la aproximación de 3 nodos: mide la coincidencia de ids,
textos y nodos contra los recursos reales del APK y conserva `aproximado=true`, `error` y `layout`
sin cambiarlos. Mantiene las fronteras: no afirma que la app funcione, ni superposición 1:1
(viewport 960×640 frente a canvas 199×355), ni iconos sin CDP; la legibilidad plena sigue pendiente.

### Iconos

Medición transferida ya auditada: los ids se resuelven por identidad de vista, con
`map[*objetoDalvik]uint32`, sin deducir por extensión. En el gestor, el icono real es
`0x7f020003/folder` y `0x7f020005/unknown`; en Termux y NewPipe, `mipmap/ic_launcher` con
densidad 160. Sin CDP no se afirma que los iconos se vean ni parecido al APK:
`docs/evidencia/15-apps-reales.md:1659-1660`.

### Texto

El pintado de los nodos usa `fillText` con tres argumentos (`vista-previa.js:829` y
`:832`): no se pasa el cuarto argumento `maxWidth`. Por tanto la compresión media
contrafactual de `0,825` (`sonda-texto.mjs:125`, donde se calcula `hueco / antesAncho`;
`compresionMedia` en `sonda-texto.json:87`) **no se aplicó**: ningún nodo se comprimió
horizontalmente en el pintado. Eso no equivale a ausencia de ajuste de tamaño: en
`id/menu_toggle_hidden` el piso pasa de 6 px a 12 px y la tinta de 152 px a 541 px
(`sonda-texto-tinta.json:2-11`). La tinta de `TOGGLE HIDDEN` pasa de 152 px a 541 px en el
canvas de 113×201 y doce estados móviles salen byte a byte iguales, con SHA-256
`43c3be17…`. No se afirma legibilidad plena ni parecido con la app real.

### Métricas

Resultados del frente del oráculo: dHash y pHash de 64 bits, SSIM sobre el recorte central y
porcentaje de píxeles no-fondo cell/emulador (`metricas.json` y `metricas-tinta.txt`):

| App | Cell | Emulador | dHash/pHash | SSIM recorte | No-fondo cell/emu | Veredicto |
| --- | --- | --- | --- | --- | --- | --- |
| Termux | 960x640, sha `636e4c46...` | 197x353, sha `ea68f02f...`, `#040404` al 100 % | 14/33 | 0,8305 | 3,22 %/0 % | Captura válida; fidelidad `incierto`: el 0,83 es engañoso porque el emulador no muestra texto |
| NewPipe | 960x640, sha `ae4c44b6...` | 197x353 blanca, sha `ea68f02f...` | 20/32 | 0,0034 | 42,12 %/0 % | **Falla de fidelidad** |
| ApkShare | 960x640, sha `3e1c104f...` | 194x327, sha `c1b298ad...` | 22/39 | 0,4297 | 15,09 %/4,28 % | **Divergencia CONFIRMADA** |
| Gestor | captura byte-idéntica a ApkShare, sha `3e1c104f...` | 197x353, sha `99301264...` | 32/33 | 0,6773 | 15,09 %/45,18 % | **Inválida**: dato transferido `topResumedActivity=share.apps.util/.MainActivity`; `NullPointerException` en `MainActivity.onCreate(SourceFile:6)` (`diagnostico-gestor.txt:14-18`) |

Límites de la medición:

- Las capturas del emulador son artefactos fechados de `§396`, **no una corrida
  nueva**: aquí solo se compararon archivos ya guardados bajo
  `~/.cache/apkc-web/cdp-visual/capturas/` y `emulador-apkshare-canvas.png`.
- El display virtual es `FLAG_OWN_CONTENT_ONLY`: valida píxeles internos del cell,
  no la ruta DMA-BUF a Wayland.
- El SSIM se calculó sobre un recorte central y **no es superponible**; no se afirma
  parecido 1:1 ni coincidencia píxel a píxel.
- La captura del gestor es byte-idéntica a la de ApkShare y su proceso terminó en
  `FATAL EXCEPTION: main` (`diagnostico-gestor.txt:14-20`), así que no es evidencia
  de la pantalla del gestor.
- La cadena `topResumedActivity=share.apps.util/.MainActivity` es dato transferido:
  no aparece en el `diagnostico-gestor.txt` conservado (22 líneas) y queda sin
  verificar aquí.

### Fronteras

No se afirma parecido 1:1, superponibilidad píxel a píxel, ni que las apps
funcionen. Lo medido son píxeles dentro del cell; el display virtual valida
píxeles internos, no la ruta DMA-BUF a Wayland. El gestor queda **ensuciado por
Lienzo**: su fotograma es idéntico al del lienzo de toques, así que no es
evidencia de la pantalla del gestor
(`docs/evidencia/15-apps-reales.md:2941-2945`).

Campos que siguen **abiertos** y que este `§` no inventa:

| Campo | Mejora que se está midiendo en otro frente | Estado |
| --- | --- | --- |
| Layout: rect del canvas a 360x640 | Aprovechamiento del ancho frente al 113x201 medido | **PENDIENTE**: sin cifra sobre la versión con tipografía integrada; comando abajo |
| Layout: jerarquía de los tres nodos | Nodos reales frente al `LinearLayout` falso | **Cerrado con medición**: modelos canónicos en `629bb82…`: gestor 32 nodos, NewPipe 12 (`toolbar_layout`/`drawer_layout`) y Termux 13 (`activity_termux.xml`); el `LinearLayout` de 3 nodos solo queda en artefactos históricos (`358/`, `fase-d-evidencia/`). Es jerarquía del modelo, no píxeles |
| Layout: visibilidad `gone` de siete paneles | modelo emitido frente a la pantalla del cell | **Cerrado con medición**: 7 paneles con `visible:false` en `gestor.json` canónico: `drive_list`, `menu_list`, `quick_selection`, `share_selected`, `single_select_operation`, `select_operation` y `paste_operation`; la captura del cell del gestor sigue inválida |
| Icono: lista de F-Droid | Iconos citados frente a píxeles del framebuffer | **PENDIENTE**: sin `screencap` de F-Droid en display virtual; comando abajo |
| Icono: caché del catálogo | Refresco de `mimeinfo.cache` e `icon-theme.cache` | **Cerrado con medición**: `mimeinfo.cache` e `icon-theme.cache` con mtime `2026-11-26 18:43:55` y `application/vnd.android.package-archive=org.droidloom.install-apk.desktop;`; es refrescado de cachés, no prueba visual |
| Texto: tipografía y cabecera del cell | Comparación con la pestaña | **PENDIENTE**: sin cifra CDP cell/pestaña; cita abajo |
| Texto: `id/label` de ApkShare | Texto visible en el canvas | **Cerrado con medición**: `apkshare.json` canónico, 6 nodos, `res/layout/main.xml`, id `0x7f020007`, texto `Cargando paquetes. . .`, visible, rect `0,64,360,24`; `json_igual=True` frente a `fidelidad-layout/apkshare.despues.json` |
| Texto: `id/action_bar_subtitle` | Subtítulo del layout falso | **PENDIENTE**: no aparece en el Termux canónico de 13 nodos; solo en el histórico forzando `--layout abc_action_bar_title_item`. No se cierra ni se toma del histórico |
| Conjunto: superponibilidad del lienzo | Coincidencia píxel a píxel real frente a emulador | **Medido, sin superponibilidad**: ver «Métricas» arriba. NewPipe, falla de fidelidad; ApkShare, divergencia CONFIRMADA; Termux, `incierto`; gestor, inválida |

Comandos o citas que faltan para los cuatro campos abiertos, sin ejecutar en este frente:

```bash
# Rect del canvas con ancho mejorado, sobre la versión con tipografía integrada
node ~/.cache/apkc-web/movil-reparacion/sonda.mjs <directorio-studio> verificacion

# Iconos de F-Droid: ya dio res/BW.xml, falta la captura del cell en display virtual
aapt dump badging ~/Downloads/F-Droid.apk | grep -i application-icon

# Tipografía y cabecera del cell: docs/evidencia/15-apps-reales.md:2985 dice que no coinciden;
# falta la cifra CDP cell/pestaña
```

El campo `id/action_bar_subtitle` no tiene comando propio transferido: solo aparece en el
histórico forzando `--layout abc_action_bar_title_item`, y de ahí no se toma la cifra.

Sin gate, sin CDP, sin red, sin publicación y sin commit de este contenido en el
frente que lo midió. Ninguna app se da por funcionando y la Fase F de Compose sigue
abierta, en curso por decisión del usuario (`docs/plan.md:84`).

### Done esperado

Integrado como `§407` con su fichero en `docs/evidencia/`, su fila en `docs/evidencia.md` y su
nota en el bloque de notas; recuento vigente 377 entradas numéricas / 378 filas con cabecera y
`AGENTS.md:11` = 377. Comprobaciones: `grep -c '^| §[0-9]' docs/evidencia.md` → 377,
`grep -c '^| §' docs/evidencia.md` → 378, duplicados 0, `git diff --check` rc 0, caracteres
ajenos 0, guardia `git -C studio rev-parse HEAD:apkc-emulador` →
`629bb82e5ce204cf57199f5b149df50b6eb26ef5`, `grep -n 'abierta, en curso' docs/plan.md` → 1.
Sin marcar la Fase G ni la Fase F como hechas (regla 11); sin afirmar que las apps funcionen.

Fila del índice:

| § | Medición | Fichero |
| --- | --- | --- |
| §407 | Fidelidad visual de apps reales por framebuffer del cell en display virtual: `running`, `veth 40960 0`, ADB `10.177.0.2:5555` e ID de 64 bits `11529215047590474917`; tres capturas válidas (Termux `636e4c46…`, NewPipe `ae4c44b6…`, ApkShare `3e1c104f…`) y gestor inválido (idéntico a ApkShare, `NullPointerException` en `MainActivity.onCreate`); SSIM Termux `0,8305` engañoso (sin texto en el emulador), NewPipe `0,0034` falla y ApkShare `0,4297` divergencia CONFIRMADA, sobre artefactos fechados de `§396` y con `FLAG_OWN_CONTENT_ONLY`, sin parecido 1:1; includes de NewPipe plegados 6→12 nodos con `layout/drawer_layout` y `layout/toolbar_layout` en `resources.arsc`, sin plegado en `preparaVistasDelLayout`; iconos por identidad de vista (`0x7f020003/folder`, `0x7f020005/unknown`, `mipmap/ic_launcher` a 160); `fillText` sin `maxWidth`, piso 6→12 px y tinta 152→541 px con doce estados móviles byte a byte iguales (`43c3be17…`), compresión `0,825` contrafactual no aplicada. Sin gate ni publicación, ninguna app dada por funcionando y Fase F abierta | [33-fidelidad-visual.md](evidencia/33-fidelidad-visual.md) |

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
Esa es la cifra histórica; con la tipografía integrada el rect al entrar en pantalla pasa
a 53x95, sin que ello suponga un aprovechamiento del ancho (campo #1 más abajo).

**Nota del frente.** Este frente no reabre la aproximación de 3 nodos: mide la coincidencia de ids,
textos y nodos contra los recursos reales del APK y conserva `aproximado=true`, `error` y `layout`
sin cambiarlos. Mantiene las fronteras: no afirma que la app funcione, ni superposición 1:1
(viewport 960×640 frente a canvas 199×355), ni parecido de iconos más allá de lo que muestra
el framebuffer del cell; la legibilidad plena sigue pendiente.

### Iconos

Medición transferida ya auditada: los ids se resuelven por identidad de vista, con
`map[*objetoDalvik]uint32`, sin deducir por extensión. Los nombres se resuelven desde la
APK actual con
`aapt dump resources ~/Downloads/com.martinmimigames.simplefileexplorer_20.apk | grep -E '0x7f020002|0x7f020003|0x7f020005'`,
que da `drawable/file`, `drawable/folder` y `drawable/unknown`, respectivamente. En el
gestor, `fotos` lleva `0x7f020003/folder` en los dos artefactos; `leeme.txt` no coincide:
el de `§382` (guard `b89691c`, 37 nodos) registra `0x7f020002/file`
(`docs/evidencia/15-apps-reales.md:1629,1655`), y el canónico vigente (pin `629bb82e`,
32 nodos) registra `0x7f020005/unknown`
(`studio/apkc-emulador/previewvisual_test.go:513-516,535,558`).
**Nota del 2026-11-27:** la cita anterior `docs/evidencia/15-apps-reales.md:1659-1660`
solo daba la frontera sin CDP y no contiene ese drawable; la causa del cambio de id entre
artefactos sigue `incierto` hasta re-medir. En Termux y NewPipe, `mipmap/ic_launcher` con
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
- `salida-gestor.png` queda marcada **inválida**: SHA-256 `3e1c104f…`, byte-idéntica a
  `salida-apkshare.png`, y su proceso terminó en `FATAL EXCEPTION: main` con
  `NullPointerException` en `MainActivity.onCreate(SourceFile:6)`
  (`diagnostico-gestor.txt:14-18`, el proceso muere en `:20`). No se usa como
  evidencia de la pantalla del gestor ni como métrica de fidelidad: los números de su
  fila solo documentan por qué se descarta.
- Otra captura histórica, `lienzo-tras-toque.png` (SHA-256 `19b28aa6…`), pertenece al
  oráculo de `§395`, medido el 2026-11-26 (`docs/evidencia/15-apps-reales.md:2941-2945`):
  es un registro distinto, no una contradicción de este descarte. Allí el fotograma del
  gestor ya era byte-idéntico al del lienzo de toques y tampoco se entregó como captura
  del gestor.
- La cadena `topResumedActivity=share.apps.util/.MainActivity` es dato transferido:
  no aparece en el `diagnostico-gestor.txt` conservado (22 líneas) y queda sin
  verificar aquí.

**Nota del 2026-11-27 — decoro del Gestor (`DECORO_SISTEMA`).** La calificación
pasa de «hipótesis de una sola captura» a «hipótesis falsada con segunda captura;
insets medidos». Segunda captura del cell en otro display virtual:
`~/.cache/apkc-web/gestor-oraculo/gestor-5.png`, PNG 960×640 RGBA, SHA-256
`f1dbd552fcfeac361b0e6dd1c43cc8201622d2056c71463768d3d76aa9dc8db9`, `cmp` =
byte-idéntica a `gestor-4.png`. `top-resumed-5.txt`, guardado antes del screencap:
`topResumedActivity=…simplefileexplorer/.MainActivity t207`; ID de 64 bits distinto
(`11529215050130816198`), device virtual `gestor-falsar-5` cerrado al final y cell
`running`. PIL: banda superior 48 px `#000000` alpha 255 en 960/960 px, inferior
24 px idem; fila 48 dominante `#3c3c3c` (793/960 px) y fila 616 `#000000` (960/960).
`logcat-5.txt:156`: `WindowInsets changed: 960x640 statusBars:[0,48,0,0]
navigationBars:[0,0,0,24] mandatorySystemGestures:[0,0,0,24]` — causa probable
SystemUI de AOSP, no contenido de la app. Esto no rehabilita `salida-gestor.png`:
no afirma que la app funcione ni parecido 1:1, y la paridad a tamaño real sigue en
verificación.

**Nota del 2026-11-27 — paridad integrada del Gestor (reconciliación de arneses).**
Dato validado por reconciliación de arneses sobre el código integrado, no reejecutado
en este frente: `studio@a946b82`, padre `608f47a`, cell `gestor-4.png` (SHA-256
`f1dbd552…`). El arnés que sigue la ruta real de la página,
`~/.cache/apkc-web/gestor-reconciliacion/arnes-A.mjs` con `oracle-A.json`, usa
`modeloParaFramebuffer` y da `ssim_rejilla 0,847004`, `paridad=true`, los cuatro
criterios del oráculo en `true`, `tamano_cell/tamano_emu 960x640` y SHA del canvas
`6a64b2…`. El arnés B, que toma el atajo `modeloConMinimos` sobre
`integra-emulador/canonico/gestor.json` con tres interacciones, da `0,857943`
pero `paridad=false`: no es la ruta de la página, así que su cifra mayor no
sustituye a la de A. El cambio `escalaY=(escala+encajeY)/2` solo vive en una copia
aislada y, en la ruta real A, produce el mismo PNG: **no se aplicó**. Frontera:
los cuatro criterios del oráculo pasan, pero el detalle semántico no coincide del
todo —el modelo integrado muestra `fotos`/`leeme.txt` y la captura del cell muestra
`Alarms/Android/Audiobooks/DCIM`—, y el oráculo no mide cadenas. No se afirma que
la app funcione ni identidad 1:1 de textos.

### Fronteras

No se afirma parecido 1:1, superponibilidad píxel a píxel, ni que las apps
funcionen. Lo medido son píxeles dentro del cell; el display virtual valida
píxeles internos, no la ruta DMA-BUF a Wayland. El gestor queda **ensuciado por
Lienzo**: su fotograma es idéntico al del lienzo de toques, así que no es
evidencia de la pantalla del gestor
(`docs/evidencia/15-apps-reales.md:2941-2945`).

Campos seguidos aquí y su estado final; solo #8 sigue **abierto**:

| Campo | Mejora que se está midiendo en otro frente | Estado |
| --- | --- | --- |
| Layout: rect del canvas a 360x640 | Aprovechamiento del ancho frente al 113x201 medido | **Cerrado con medición, hipótesis falsada**: con la versión con tipografía integrada, al entrar en pantalla a 360x640 el canvas mide 53x95, **menor** que el 113x201 histórico; en modo teléfono mide 319x568 de 360x640. `dentro=true`, `fuera=0`, `PETICIONES FUERA DEL ORIGEN []`. La causa es `7a81d6b` (reparto flexible con `#lado-apps`), **no** `b5120b4` (tipografía): md5 idénticos (`2cbae6ba…`) entre la corrida principal y `7a81d6b` (`~/.cache/apkc-web/campo1-rect/verificacion.log:1-2,7`, `~/.cache/apkc-web/movil-reparacion/verificacion-final.txt:1-2`) |
| Layout: jerarquía de los tres nodos | Nodos reales frente al `LinearLayout` falso | **Cerrado con medición**: modelos canónicos en `629bb82…`: gestor 32 nodos, NewPipe 12 (`toolbar_layout`/`drawer_layout`) y Termux 13 (`activity_termux.xml`); el `LinearLayout` de 3 nodos solo queda en artefactos históricos (`358/`, `fase-d-evidencia/`). Es jerarquía del modelo, no píxeles |
| Layout: visibilidad `gone` de siete paneles | modelo emitido frente a la pantalla del cell | **Cerrado con medición**: 7 paneles con `visible:false` en `gestor.json` canónico: `drive_list`, `menu_list`, `quick_selection`, `share_selected`, `single_select_operation`, `select_operation` y `paste_operation`; la captura del cell del gestor sigue inválida |
| Icono: lista de F-Droid | Iconos citados frente a píxeles del framebuffer | **Cerrado con evidencia persistida, con un extremo incierto**: captura `~/.cache/apkc-web/campo4-fdroid/campo4-fdroid.png`, PNG 960x640 RGBA, sha `4d5288250b069c3c72f91aef48eedb545869a0d0eb85df926f68fe181a4e1bca`; cell `running` (`host_pid 6126`, serial `10.177.0.2:5555` en `estado-cell.txt`); componente `org.fdroid.fdroid/org.fdroid.IconActivity` (`componente.txt`); `aapt` → `res/BW.xml` (`aapt-icon.txt`); imagen no negra, leída con `read`: 4035 colores, dominante `#111318` (63,51 %), 36,49 % no dominantes y 1606 píxeles claros en la franja superior (`pixel-stats.txt`). Queda **incierto** comparar el vector `res/BW.xml` con el icono propio de la app: `IconActivity` no lo muestra |
| Icono: caché del catálogo | Refresco de `mimeinfo.cache` e `icon-theme.cache` | **Cerrado con medición**: `mimeinfo.cache` e `icon-theme.cache` con mtime `2026-11-26 18:43:55` y `application/vnd.android.package-archive=org.droidloom.install-apk.desktop;`; es refrescado de cachés, no prueba visual |
| Texto: tipografía y cabecera del cell | Comparación con la pestaña | **Cerrado con medición y matiz obligatorio**: cell Termux/ApkShare, cabecera de 48 px (`#0c0c14`/`#fcfcfc`), NewPipe 191 px con núcleo `#9c2424`; texto «Live» de 36x16 px. Pestaña: barra del editor de 32 px `rgb(50, 50, 51)`, `font-size 12px`, canvas sin franja de cabecera; diferencias de +16 px (Termux/ApkShare) y +159 px (NewPipe), y ancho de «Live» -2,628 px a 18 px / +4,788 px a 22 px. **Matiz**: se compara una cabecera de app en el cell con la barra del editor y un canvas sin `statusbar`/`actionbar`; son elementos distintos y las cifras cuantifican divergencia, no equivalencia ni parecido (`~/.cache/apkc-web/campo6-tipografia/comparacion.json`, `cdp-cabecera.json`, `cabecera-cell.json`) |
| Texto: `id/label` de ApkShare | Texto visible en el canvas | **Cerrado con medición**: `apkshare.json` canónico, 6 nodos, `res/layout/main.xml`, id `0x7f020007`, texto `Cargando paquetes. . .`, visible, rect `0,64,360,24`; `json_igual=True` frente a `fidelidad-layout/apkshare.despues.json` |
| Texto: `id/action_bar_subtitle` | Subtítulo del layout falso | **PENDIENTE**: no aparece en el Termux canónico de 13 nodos; solo en el histórico forzando `--layout abc_action_bar_title_item`. No se cierra ni se toma del histórico |
| Conjunto: superponibilidad del lienzo | Coincidencia píxel a píxel real frente a emulador | **Medido, sin superponibilidad**: ver «Métricas» arriba. NewPipe, falla de fidelidad; ApkShare, divergencia CONFIRMADA; Termux, `incierto`; gestor, inválida |

Los campos #1, #4 y #6 se midieron en sus frentes propios, sin ejecutarlos aquí, y sus
salidas quedaron persistidas en `~/.cache/apkc-web/campo1-rect/`,
`~/.cache/apkc-web/campo4-fdroid/` y `~/.cache/apkc-web/campo6-tipografia/`.
El campo `id/action_bar_subtitle` (#8) no tiene comando propio transferido: solo aparece
en el histórico forzando `--layout abc_action_bar_title_item`, y de ahí no se toma la cifra.

Sin gate, sin red y sin publicación en este frente; el CDP del campo #6 se corrió en su
frente propio sobre un servidor local, no contra un host publicado. Ninguna app se da
por funcionando y la Fase F de Compose sigue abierta, en curso por decisión del usuario
(`docs/plan.md:84`).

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

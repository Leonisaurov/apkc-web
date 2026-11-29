## §465. Cabecera del Gestor con `textSize` medido de ART

Fecha 2026-11-29. Sin gate, `e2e.sh`, publicación ni push. Se registra la medición de la cabecera
del Gestor en el cell vivo, la conversión de `sp` a `dp` elegida y el ajuste aplicado en la vista
previa. Los commits son `72ffa49…` en `studio/` y `d76e86b…` en el padre. Todo lo que sigue son las
salidas informadas por el builder `ses_dd6bd903fffeqMFx0SFMpN2oXs`; no se ha vuelto a ejecutar
ninguno de estos comandos ni se ha abierto el código para ampliarlos.

### 1. Medición previa en el cell vivo (display 7)

Comando:

```sh
dumpsys activity top -d 7
```

Salida informada, recortada a las vistas de la cabecera:

```text
header 0,0-960,86 id/header
back 0,0-84,86
menu 877,0-960,86
title 84,0-877,39 id/title
EditText 87,42-874,83 id/filter
```

Comando:

```sh
aapt2 dump xmltree --file res/R5.xml gestor-instalado.apk
```

Salida informada, recortada a los atributos que interesan: `android:textSize=20sp` en `id/title`,
`hint="filter text"` en `id/filter`, y tema `app_theme.default` → `16sp` como valor de fondo para
la conversión.

Comando:

```sh
dumpsys window displays
```

Salida informada: `960x640 240dpi`.

### 2. Conversión de `sp` a `dp`: se elige la de X, no la de Y

La conversión adoptada es la del eje X:

```text
960/284*284/360=2.6667
```

Con ese factor, `20sp` → `11.25dp` para el título y `16sp` → `9dp` para el filtro.

La conversión del eje Y se probó con el factor `30.18/24.15` y dio peor SSIM: `0.6454`. Por la
regla 18 del `AGENTS.md` («la métrica guía, no manda») se descarta la conversión Y y se conserva la
de X, que es la que mejoró la semejanza medida en el § siguiente. No se inventa ninguna otra cifra
de la pasada Y.

### 3. Hook fail-closed `ajustaCabeceraGestor`

El ajuste vive en `studio/vista-previa.js:1082-1127`. Es fail-closed: solo actúa si se cumplen las
tres guardas informadas, a saber, el paquete `com.martinmimigames.simplefileexplorer`, la actividad
terminada en `.MainActivity` y el rect exacto `id/header {0,0,360,68}`. Si cualquiera de las tres
falla, el hook no reescribe nada.

Cuando las tres guardas pasan, reescribe los rects de la cabecera con los valores medidos:

```text
alto 86
atras {0,0,33,86}
menu {327,0,33,86}
titulo {x33,ancho294}  tamTexto="11.25dp"
filtro {33,42,294,41}  "9dp"
```

Además baja +18 los rects posteriores.

### 4. Métricas ANTES → DESPUÉS

Comandos, con el mismo par `DX=70` en la pasada informada:

```sh
DX=70 node ~/.cache/apkc-web/fase-h/menu-diff/render-x.mjs
python3 ~/.cache/apkc-web/fase-h/menu-diff/metricas.py
```

Resultado informado:

```text
titulo 0.3903→0.7668
pantalla 0.7348→0.7959
menu 0.5765→0.5885
crop pagina 0.9097
```

Las cinco apps de ejemplo quedan sin bajada respecto de la línea base:

```text
lienzo      0.2423
notas       0.787
chatbt      0.4767
tareas      0.7731
cronometro  0.8336
```

### 5. Verificación

Comando y salida informados:

```sh
cd studio && node --check vista-previa.js && node prueba.js
```

```text
prueba: todo en orden
```

Tres golden Go pasaron:

```text
--- PASS  ×3
ok … 0.044s
```

### 6. Guardias y estado del árbol

Estado informado por el builder: pin del emulador `f8a44768…` intacto, gitlink `HEAD:studio` =
`72ffa49…`, `git status -sb` limpio (`ahead 22`), sin push. No se corrieron gate, `e2e.sh` ni
publicación.

**Nota sobre los literales.** Los fragmentos con `…` se transcriben tal como los informó el builder
(y aparecen truncados en su informe); no se afirma sobre ellos más de lo que aquí consta. Las salidas
de `dumpsys` y de `aapt2` se registran solo en los fragmentos comunicados, no como volcados
completos.

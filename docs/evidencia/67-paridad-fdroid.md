## §466. Paridad de F-Droid contra el cell (pantalla completa)

Fecha 2026-11-29. Sin gate, `e2e.sh`, publicación ni push. Se registra la medición de paridad visual
de F-Droid frente a la captura real del cell Droidloom: oráculo de pantalla completa, desglose por
franjas, causa de la brecha y las dos vías abiertas. El investigador
`ses_dd6bc5667ffegvHP05aaRHXvTP` informó los comandos y las salidas que siguen; no se han vuelto a
ejecutar aquí ni se ha abierto el código para ampliarlos. Los artefactos están en
`~/.cache/apkc-web/fase-h/fdroid-diff/` y el registro numérico en `metricas-fdroid.json`.

### 1. Oráculo real en el cell

El lanzamiento se hace con la acción `android.intent.action.MAIN` y el componente que devuelve el
resolvedor del cell, no con el que declara el modelo.

```sh
adb -s 10.177.0.2:5555 shell am start -a android.intent.action.MAIN --display 7 -n org.fdroid.fdroid/org.fdroid.IconActivity
```

Salida informada:

```text
Starting: Intent { act=android.intent.action.MAIN cmp=org.fdroid.fdroid/org.fdroid.IconActivity }
```

Comando y salida informados sobre la sesión `adb shell` del cell:

```sh
cmd package resolve-activity
```

```text
org.fdroid.fdroid/org.fdroid.IconActivity
```

El modelo declara `org.fdroid.MainActivity`; pesa el resolvedor, por lo que la actividad contra la
que se compara es `org.fdroid.IconActivity`.

Captura:

```sh
exec-out screencap -p -d 11529215048842541667 > fdroid-real.png
```

Salida informada: `rc 0`; `fdroid-real.png` es PNG de `960×640`, RGBA, `99.119 B`. El `exec-out`
no escribió nada en la salida estándar.

### 2. Modelo y lienzo

```sh
apkc-actual preview ~/Downloads/F-Droid.apk > fdroid.json
```

Salida informada: `rc 0` y, en la salida del comando, literalmente:

```text
[apkc] finished in 3.276673449s
```

`fdroid.json` ocupa `119.390 B` y contiene `22` nodos, con pantalla `360×640`.

El lienzo se generó con `DX=70 node render-fdroid.mjs` y se remuestreó con Lanczos usando los
factores `X=3,3803` e `Y=1,2598`, dando `fdroid-emu-960.png`. No se informó otra salida literal de
estos dos pasos aparte del artefacto resultante. Los factores son **aproximación heredada de §463**,
no una medición nueva.

### 3. Métricas de pantalla completa y por franjas

Umbral de píxel sucio: `32`. Registro: `metricas-fdroid.json`.

| Región | SSIM | Píxeles sucios | MAE |
| --- | --- | --- | --- |
| pantalla completa | 0,7952 | 13,48 % | 21,76 |
| título, y=0..134 | 0,9493 | 2,05 % | 3,25 |
| lista, y=134..501 | 0,7088 | 21,4 % | 34,17 |
| inferior, y=501..640 | 0,8881 | 3,6 % | 6,84 |

Comparación informada con el banco de §458: lienzo `0,2423`, notas `0,787`, chatbt `0,4767`,
tareas `0,7731` y cronometro `0,8336`. El investigador informa que es el mejor «sucio» de los seis
medidos; aquí se transmite ese juicio, no se vuelve a derivar.

### 4. Causa de la brecha

El modelo trae solo siete cadenas —`F-Droid`, `New apps`, `Recently updated`, `Discover` (dos veces),
`Search` y `My apps`— y trece `ImageView` con drawables estáticos; no hay ningún nodo de texto para
los nombres de las apps. La lista se rellena en ejecución desde la base de repositorio y las apps
instaladas. El tooltip «Repositories» y el badge «1» son estado transitorio.

`studio/vista-previa.js:2396-2422` pinta solo lo que viaja en el JSON, y `:2398-2400` dice
«Ningún otro ImageView se inventa». Los golden comparan JSON, no píxeles, y no cubren fidelidad
visual; por eso pueden estar en verde con esta brecha.

### 5. Veredicto y vías siguientes

```text
paridad_fdroid: frontera
```

Vía (a): admitir la paridad del chrome estático —franjas de título `0,9493` e inferior `0,8881`— y
declarar la lista como frontera.

Vía (b): extender el modelo con `texto` e imágenes por fila alimentadas desde la ROM, como ya se
hace con los drawables muestreados del Gestor. No inventar contenido: cualquier fila que no venga de
la ROM o del JSON se queda fuera.

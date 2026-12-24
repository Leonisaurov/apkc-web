## §459. Geometría isotrópica bloqueada en el cell Droidloom

Fecha 2026-11-29. Sin gate, `e2e.sh`, publicación ni push.

**Bloqueo medido.** La sustitución del remuestreo anisótropo de §444 (x·0,375, y·1,0 sobre
960×640 a 240 dpi) por geometría isotrópica está **bloqueada** en el cell Droidloom: no se puede
forzar 360×640 ni 160 dpi en un display virtual de Android. Los dos intentos, sobre el display 4
(§457) y sobre el display 6 de esta medición, devuelven la geometría física del cell sin cambio.
La anisotropía de §444 sigue siendo, por tanto, una aproximación necesaria y declarada, no una
elección evitable.

**Estado del cell y del dispositivo**

```sh
droidloomctl status --json
```

```text
state: running
```

Dispositivo: `10.177.0.2:5555` (`model:Droidloom`).

**Intento sobre el display virtual 6**

```sh
adb -s 10.177.0.2:5555 shell cmd virtualdevice create-device fase-h-iso2
```

```text
5
```

```sh
adb -s 10.177.0.2:5555 shell cmd virtualdevice create-display 5
```

```text
6
```

```sh
adb -s 10.177.0.2:5555 shell wm size -d 6 360x640
```

```text
Physical size: 960x640
```

Sin cambio: el display virtual sigue en 960×640.

```sh
adb -s 10.177.0.2:5555 shell wm density -d 6 160
```

```text
Physical density: 240
```

Sin cambio: el display virtual sigue a 240 dpi.

```sh
adb -s 10.177.0.2:5555 shell dumpsys SurfaceFlinger --display-id
```

```text
Display 11529215048498070528 (Virtual display): displayName="fase-h-iso2-display"
```

**Vía de la política de ventanas, descartada para la geometría**

`droidloomctl window-mode --help` ofrece los modos `fit-output` y `windowed`, con
`--width`/`--height`/`--package`. Se probó:

```sh
droidloomctl window-mode windowed --width 360 --height 640 --package com.ejemplo.notas
```

```text
set persistent Droidloom window policy for com.ejemplo.notas
```

Pero `dumpsys window displays` sigue mostrando:

```text
Display: mDisplayId=0 init=1920x1080 213dpi cur=1920x1080
```

Ese cambio afecta a la política de ventanas, **no** a la geometría del display virtual de Android.
Se restauró el estado previo:

```sh
droidloomctl window-mode fit-output
```

```text
set persistent default Droidloom window policy
```

**Limpieza**

```sh
adb -s 10.177.0.2:5555 shell cmd virtualdevice close-device 5
```

Sin salida registrada en la medición.

**Confirmación previa sobre el display 4 (§457)**

```sh
adb -s 10.177.0.2:5555 shell wm size -d 4 360x640
```

```text
Physical size: 960x640
```

```sh
adb -s 10.177.0.2:5555 shell wm density -d 4 160
```

```text
Physical density: 240
```

**Conclusión.** Ni `wm size`/`wm density` sobre el display virtual ni la política `windowed` del
cell consiguen 360×640 a 160 dpi. La anisotropía de §444 no se puede sustituir por geometría
isotrópica medida en este cell y permanece como aproximación necesaria. No se inventa ninguna
geometría alternativa ni se afirma fidelidad; los valores 360×640 y 160 dpi son solo la
configuración intentada, no la geometría obtenida.

## §463. Geometría del menú del Gestor en el cell Droidloom (F0)

Fecha 2026-11-29. Sin gate, `e2e.sh`, publicación ni push. Se midió en el cell vivo (`u1000`)
el panel del menú del Gestor, con salidas literales y reproducibles, para cerrar la petición del
crítico de la medición `left`. No se tocó `studio/`, `apkc/`, `prueba.js` ni los golden.

### 1. Arrance, apertura del menú y captura ART

El cell está en marcha; el `am start` lleva la acción `android.intent.action.MAIN` porque sin ella
`getAction()` devuelve null y `MainActivity.onCreate` muere (§58:104-109). Se creó un dispositivo y
un display virtual nuevos porque el `fase-h-iso2-display` de §459 ya no estaba vivo al empezar.

```sh
droidloomctl status --json
```

```text
{
  "ok": true,
  "state": "running",
  "message": "cell u1000 is running from /etc/droidloom/cell.json; Android is ready",
  "host_pid": 352122
}
```

```sh
adb -s 10.177.0.2:5555 shell cmd virtualdevice create-device fase-h-f0
```

```text
6
```

```sh
adb -s 10.177.0.2:5555 shell cmd virtualdevice create-display 6
```

```text
7
```

```sh
adb -s 10.177.0.2:5555 shell dumpsys SurfaceFlinger --display-id
```

```text
Display 0 (HWC display 1): no display identification data
Display 11529215048842541667 (Virtual display): displayName="fase-h-f0-display" uniqueId="virtual:android,1000,fase-h-f0-display,5"
```

```sh
adb -s 10.177.0.2:5555 shell am force-stop com.martinmimigames.simplefileexplorer
adb -s 10.177.0.2:5555 shell am start -a android.intent.action.MAIN --display 7 -n com.martinmimigames.simplefileexplorer/.MainActivity
adb -s 10.177.0.2:5555 shell input -d 7 tap 912 108
adb -s 10.177.0.2:5555 exec-out screencap -p -d 11529215048842541667 > /home/leonisauro/.cache/apkc-web/fase-h/menu-diff/gestor-cell-F0.png
```

```text
Starting: Intent { act=android.intent.action.MAIN cmp=com.martinmimigames.simplefileexplorer/.MainActivity }
```

El `force-stop`, el `input tap` y el `screencap` no escriben nada. El PNG resultante es
`960×640`, 8-bit RGBA, 35.507 bytes, y es byte a byte igual en píxeles al capturado en §58
(`gestor-real-menu-abierto.png`): cero píxeles distintos. Procedencia, por tanto, **medición nueva
en el cell vivo**, no reutilización de la captura antigua; el `input tap` sí abrió el menú.

### 2. Geometría ART del panel

```sh
python3 -c '
import numpy as np
from PIL import Image
a = np.asarray(Image.open("/home/leonisauro/.cache/apkc-web/fase-h/menu-diff/gestor-cell-F0.png").convert("RGB"))
def bandas(ys):
    r = []
    if len(ys):
        ini = ant = int(ys[0])
        for y in ys[1:]:
            y = int(y)
            if y > ant + 1:
                r.append((ini, ant))
                ini = y
            ant = y
        r.append((ini, ant))
    return r
x95 = np.flatnonzero(np.all(a[200] == (95, 95, 95), axis=1))
print("x primer #5f5f5f en y=200:", int(x95[0]))
print("borde derecho del panel:", int(x95[-1]), "(exclusivo:", int(x95[-1])+1, ")")
for nombre, color in (("#3c3c3c", (60, 60, 60)), ("#2c2c2c", (44, 44, 44))):
    ys = np.flatnonzero(np.all(a[:, 500] == color, axis=1))
    print(nombre, "en x=500:", ", ".join("%d..%d" % b for b in bandas(ys)))
'
```

```text
x primer #5f5f5f en y=200: 742
borde derecho del panel: 959 (exclusivo: 960 )
#3c3c3c en x=500: 48..89, 131..133
#2c2c2c en x=500: 134..615
```

A x=500 la franja de filtro es `#ededed` en y=90..130, entre las dos bandas `#3c3c3c`.

### 3. Medición `left` reproducible

Umbral declarado: diferencia máxima de canal mayor que 60 respecto al fondo del panel `#5f5f5f`,
en la región x=742..959, y=134..433. Las bandas se agrupan con un hueco mayor de 3 filas.

```sh
python3 -c '
import numpy as np
from PIL import Image
a = np.asarray(Image.open("/home/leonisauro/.cache/apkc-web/fase-h/menu-diff/gestor-cell-F0.png").convert("RGB")).astype(int)
d = np.abs(a[134:434, 742:960] - 95).max(axis=2)
ys = np.flatnonzero((d > 60).any(axis=1)) + 134
print("filas con tinta:", ys[0], ys[-1])
bs = []
ini = ant = int(ys[0])
for y in ys[1:]:
    y = int(y)
    if y > ant + 3:
        bs.append((ini, ant))
        ini = y
    ant = y
bs.append((ini, ant))
for y0, y1 in bs:
    xs = np.flatnonzero((np.abs(a[y0:y1+1, 742:960] - 95).max(axis=2) > 60).any(axis=0)) + 742
    print("min x por banda", str(y0)+"-"+str(y1)+":", int(xs[0]))
'
```

```text
filas con tinta: 156 412
min x por banda 156-177: 771
min x por banda 216-237: 779
min x por banda 276-297: 764
min x por banda 335-352: 798
min x por banda 396-412: 758
```

El par `156 412` se reproduce literalmente con ese umbral; con un umbral de 40 las filas son
155..413, así que el umbral forma parte de la definición de la medición. De la triple citada por el
crítico, `764` y `798` se reproducen tal cual y `777` **no**: la banda 216-237 da `779` con el
umbral declarado (`776` si se descartan las cuatro primeras filas de la banda). Son cinco etiquetas,
no tres: se publican las cinco para que la medición sea completa y falsable.

### 4. Conversión declarada

```sh
python3 -c '
FX, FY, S = 960/284, 640/508, 0.789
print("factores heredados: X=%.4f Y=%.4f scala canvas=%.3f" % (FX, FY, S))
print("X: px ART -> canvas px -> dp (aproximacion heredada)")
for x in (742, 758, 764, 771, 779, 798, 959):
    c = x/FX
    print("  %3d -> %6.1f -> %6.1f" % (x, c, c/S))
print("Y: px ART -> canvas px -> dp (aproximacion heredada)")
for y in (48, 90, 134, 200, 412, 615):
    c = y/FY
    print("  %3d -> %6.1f -> %6.1f" % (y, c, c/S))
'
```

```text
factores heredados: X=3.3803 Y=1.2598 scala canvas=0.789
X: px ART -> canvas px -> dp (aproximacion heredada)
  742 ->  219.5 ->  278.2
  758 ->  224.2 ->  284.2
  764 ->  226.0 ->  286.5
  771 ->  228.1 ->  289.1
  779 ->  230.5 ->  292.1
  798 ->  236.1 ->  299.2
  959 ->  283.7 ->  359.6
Y: px ART -> canvas px -> dp (aproximacion heredada)
   48 ->   38.1 ->   48.3
   90 ->   71.4 ->   90.5
  134 ->  106.4 ->  134.8
  200 ->  158.8 ->  201.2
  412 ->  327.0 ->  414.5
  615 ->  488.2 ->  618.7
```

| Origen ART | px ART | canvas px | dp |
| --- | --- | --- | --- |
| panel, borde izquierdo | 742 | 219,5 | 278,2 |
| etiqueta 1, inicio de tinta | 771 | 228,1 | 289,1 |
| etiqueta 2, inicio de tinta | 779 | 230,5 | 292,1 |
| etiqueta 3, inicio de tinta | 764 | 226,0 | 286,5 |
| etiqueta 4, inicio de tinta | 798 | 236,1 | 299,2 |
| etiqueta 5, inicio de tinta | 758 | 224,2 | 284,2 |
| cabecera, alto | 48 | 38,1 | 48,3 |
| filtro, inicio | 90 | 71,4 | 90,5 |
| panel, inicio | 134 | 106,4 | 134,8 |
| última fila con tinta | 412 | 327,0 | 414,5 |

La conversión es **aproximación heredada de §444/§459**, no medición nueva: los factores X=960/284
e Y=640/508 y la scala de canvas 0,789 (`vista-previa.js:758`) vienen del remuestreo anisótropo ya
medido, y §459 cerró que el cell no acepta 360×640 ni 160 dpi. Lo que sí es medición nueva en este
§ es la geometría ART de las tres primeras secciones.

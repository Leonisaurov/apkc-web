## 458. Tema y color medidos de las cinco apps de ejemplo del banco

Fecha 2026-11-29. Sin gate, `e2e.sh`, publicación ni push.

**Frontera revocada.** Queda explícitamente revocada la frontera declarada en
`docs/evidencia/58-paridad-compose-y-gestor.md:193-197` («las cinco no declaran `android:theme` …
sintetizarla sería inventar un nodo que el JSON no publica. Frontera declarada con la vía concreta
de medir el tema primero en el cell»). La medición siguiente hace exactamente eso: mide el tema en
las cinco capturas reales del cell, de modo que la altura y el color de la cabecera ya no se
inventan. El título se sigue tomando del `android:label` del manifiesto de cada APK, resuelto por el
propio `leeAXML`; solo se sintetiza la franja medida, no un nodo ajeno al modelo.

**Comando reproducible** (Pillow + `collections.Counter`, sobre las cinco capturas reales de
`~/.cache/apkc-web/fase-h/*-real.png`, 960×640 a 240 dpi, ya tomadas en §457):

```sh
python3 - <<'PY'
import warnings
warnings.filterwarnings('ignore')
from PIL import Image
from collections import Counter
base='/home/leonisauro/.cache/apkc-web/fase-h'
for n in ['lienzo','notas','chatbt','tareas','cronometro']:
    im=Image.open(f'{base}/{n}-real.png').convert('RGB')
    bg=Counter(im.crop((0,0,im.width,1)).getdata()).most_common(1)[0][0]
    last=-1
    for y in range(im.height):
        if Counter(im.crop((0,y,im.width,y+1)).getdata()).most_common(1)[0][0]==bg:
            last=y
        elif y>140:
            break
    band=Counter(im.crop((0,60,im.width,100)).getdata())
    ink=[(c,k) for c,k in band.items() if min(c)>=200 and max(c)-min(c)<=3]
    ink.sort(key=lambda t:-t[1])
    tinta=('#%02x%02x%02x'%ink[0][0]+' '+str(ink[0][1])+'px') if ink else 'sin tinta clara'
    print('%-11s fondo=#%02x%02x%02x alto=%dpx=%ddp tinta=%s'%(n,bg[0],bg[1],bg[2],last+1,round((last+1)*160/240),tinta))
PY
```

**Salida literal:**

```text
lienzo      fondo=#1a1b20 alto=117px=78dp tinta=#e1e1e2 141px
notas       fondo=#1a1b20 alto=117px=78dp tinta=#e1e1e2 151px
chatbt      fondo=#0a0b0d alto=83px=55dp tinta=sin tinta clara
tareas      fondo=#1a1b20 alto=117px=78dp tinta=#e1e1e2 162px
cronometro  fondo=#1a1b20 alto=117px=78dp tinta=#e1e1e2 270px
```

El fondo de la franja es `#1a1b20` en cuatro apps, con **117 px sobre 640 a 240 dpi = 78 dp**;
chatbt usa `#0a0b0d` con **83 px = 55 dp** (barra de búsqueda, sin tinta clara en la banda). La
tinta del título medida en la banda de la barra es `(225,225,226)` = **`#e1e1e2`** en las cuatro
apps de fondo `#1a1b20` (141, 151, 162 y 270 píxeles del color exacto). La conversión a dp es
`px·160/240`: 117→78 y 83→55.

Estos tres números (78/55 dp, `#1a1b20`/`#0a0b0d`, `#e1e1e2`) son los que usa `barraCelEjemplo`
en `studio/apkc-emulador/preview.go` y los que se aplican ahora tanto en la pasada única como en
las tres salidas de la sesión viva de `modeloConResultado` (`previewsesion.go`). La tinta anterior
`#e1e2e9` no era la medida; se corrige a `#e1e1e2` y la cita `§457.7` (frontera del plan de Fase H,
no una medición) se sustituye por este `§458`.

**Regresión**: los tres golden byte a byte de `previewcoloca_test.go` siguen en verde: el modelo no
Compose de la plantilla Hola no cambia, y las dos fidelidades del cell sobre F-Droid no se tocan
(la franja se añade solo por actividad exacta de las cinco apps). Sin gate, `e2e.sh` ni publicación.

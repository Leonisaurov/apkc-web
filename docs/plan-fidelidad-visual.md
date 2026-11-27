# Hoja de ruta de paridad visual (plan propuesto)

Plan propuesto: convierte la fidelidad estructural ya medida en `§407` en paridad de píxeles
falsable. Registra una hoja de ruta, **no una medición nueva**: la única falsación cerrada que se
cita aquí es la de la rejilla ya ejecutada por el frente del oráculo visual (sección 3). Ninguna
fase F1-F6 se marca hecha (sección 7).

## 1. Objetivo

Pasar de la coincidencia de ids, textos y nodos de `§407` a una comparación de píxeles con
criterio de paso explícito y falsable. Línea base, transferida de
`docs/evidencia/33-fidelidad-visual.md:111-126` y enrutada en `docs/evidencia.md:422`:

| App | SSIM recorte `§407` | Veredicto de la línea base |
| --- | --- | --- |
| Termux | `0,8305` | **Engañoso**: el canvas del emulador es `#040404` uniforme y no muestra texto; la cifra alta no implica fidelidad |
| NewPipe | `0,0034` | Falla de fidelidad |
| ApkShare | `0,4297` | Divergencia CONFIRMADA |
| Gestor | sin captura válida | Fotograma byte-idéntico al de ApkShare y `NullPointerException` en `MainActivity.onCreate` |

La cifra de Termux es el motivo de la métrica compuesta de la sección 2: un SSIM alto sobre un
canvas vacío no debe contar como paridad.

## 2. Métrica

Cómputo propuesto sobre los artefactos fechados del oráculo
(`~/.cache/apkc-web/oracle-visual/`):

- **Rejilla**: ambas imágenes se llevan a `360x640` con `LANCZOS`
  (`Image.Resampling.LANCZOS`), la misma interpolación que ya usa
  `oracle.py:30,42,56` para hashes y SSIM.
- **SSIM**: ventana `win=7` (`p = 3`), con las constantes de `oracle.py:46-67`
  (`c1 = (0,01*255)^2`, `c2 = (0,03*255)^2`), sobre la rejilla.
- **No-fondo**: fracción de píxeles del emulador que no son del color de fondo
  (`frac_no_fondo_emu`), en la línea de `metricas-tinta.txt`.
- **Tinta**: fracción de píxeles con luminancia sobre el umbral de tinta
  (`tinta_emu`, `tinta_cell`); su diferencia absoluta se escribe `|tinta_emu - tinta_cell|`.
- **Bbox de colores clave**: caja envolvente de los colores dominantes
  (`oracle.py:69-75`), comparada con tolerancia.

**Umbrales marcados como HIPÓTESIS** (no medidos, no cerrados). Condición de paso compuesta:

```
ssim >= 0,75  Y  frac_no_fondo_emu > 0  Y  tinta_emu > 0
              Y  |tinta_emu - tinta_cell| <= 0,10  Y  bbox dentro de tolerancia
```

Ningún término se puede sustituir por otro. **Nota**: Termux con el canvas vacío no debe pasar
aunque su SSIM de recorte sea `0,8305`: `frac_no_fondo_emu = 0` y `tinta_emu = 0` invalidan la
condición compuesta. La tolerancia del bbox queda sin fijar hasta F1.

## 3. Falsación de la rejilla ya ejecutada (cerrada)

Falsación cerrada por el frente del oráculo visual, transferida aquí; **no es una hipótesis
pendiente** y no se reejecutó en este frente. El recorte y el estirado proceden de
`metricas.json` (`comparaciones[*].ssim_recortado` y `ssim_estirado`); la columna de rejilla es el
mismo `ssim(win=7)` de `oracle.py:46-67` con ambas imágenes llevadas a `360x640` con `LANCZOS`.

| App | Rejilla `360x640` | Recortado (línea base) | Estirado |
| --- | --- | --- | --- |
| Termux | `0,7401` | `0,8305` | `0,7655` |
| NewPipe | `0,0030` | `0,0034` | `0,0032` |
| ApkShare | `0,4054` | `0,4297` | `0,4121` |

Los valores anteriores 0,7404/0,0031/0,4071 correspondían a BICUBIC (por defecto de PIL); se
conservan solo como registro histórico, no como métrica del plan.

**Resultado cerrado**: la rejilla **no** eleva el SSIM en ninguna de las tres apps; en Termux la
cifra cae de `0,8305` a `0,7401`, por debajo del umbral hipotético `0,75`. Esto descarta la rejilla
como atajo para subir la métrica.

Comando resumido del frente (sobre `oracle.py` y `metricas.json`; forma del cómputo, valores
transferidos):

```bash
cd ~/.cache/apkc-web/oracle-visual && python3 -c '
import importlib.util, json, numpy as np
from PIL import Image
e = importlib.util.spec_from_file_location("oracle", "oracle.py")
o = importlib.util.module_from_spec(e); e.loader.exec_module(o)
m = json.load(open("metricas.json"))["comparaciones"]
g = lambda p: np.asarray(Image.open(p).convert("RGB").resize((360,640), Image.Resampling.LANCZOS), dtype=np.uint8)
for a in ("termux", "newpipe", "apkshare"):
    print(a, round(o.ssim(g(o.CELL[a]), g(o.EMU[a]))[0], 4), m[a]["ssim_recortado"], m[a]["ssim_estirado"])
'
```

Los umbrales de la sección 2 **siguen siendo hipótesis**; lo único cerrado en esta sección es la
falsación de la rejilla.

## 4. Fases F1-F6

| Fase | Objetivo falsable | Entrada / frontera |
| --- | --- | --- |
| **F1** | Oráculo de rejilla: fijar `360x640` + `LANCZOS`, no-fondo, tinta y bbox en un solo script, con comando y salida; dar valor a la tolerancia del bbox | Artefactos fechados de `§407`; en paralelo con F6, no depende del pintado |
| **F2** | Rect del canvas: medir el aprovechamiento del ancho frente al `113x201` de `docs/evidencia/33-fidelidad-visual.md:78-79` y decidir si el rect a `360x640` cambia la métrica | Sin suponer legibilidad ni superposición |
| **F3** | Listas de NewPipe y ApkShare: jerarquía real (NewPipe de 6 a 12 nodos con `toolbar_layout`/`drawer_layout`; ApkShare 6 nodos en `res/layout/main.xml`) y su efecto en la rejilla | Jerarquía del modelo, no píxeles aún |
| **F4** | Tipografía y cabecera: `fillText` sin `maxWidth`, piso de `6` a `12` px y tinta de `152` a `541` px (`docs/evidencia/33-fidelidad-visual.md:96-104`), con cifra cell/pestaña | Sin compresión contrafactual aplicada |
| **F5** | Iconos y colores: ids por identidad de vista (`0x7f020003`, `0x7f020005`, `mipmap/ic_launcher` a 160) y bbox de colores clave | Sin CDP, sin afirmación sobre lo que se ve |
| **F6** | Termux: exigir `frac_no_fondo_emu > 0` y `tinta_emu > 0` sobre el canvas `#040404`; sin eso la cifra `0,7401` no cuenta | En paralelo con F1; usa la condición compuesta de la sección 2 |

**Corrección de ubicación**: `studio/lienzo.js` **no existe** (`ls studio/lienzo.js`: «No such
file or directory»). El pintado está en `studio/vista-previa.js:666` (`pintarModelo`) y se
conecta en `studio/previa-panel.js:37,635-651` (importación y definición de superficies). Cualquier
cambio de pintado se dirige a esos ficheros, no a un `lienzo.js` inexistente.

## 5. Integración

- Orden de integración **F2, F3, F4 y F5, en ese orden**, con un solo `HEAD` y un worktree por frente; F1 y
  F6 corren en paralelo porque no tocan el pintado.
- `critico` antes de integrar cada frente; solo lo CONFIRMADO se aplica.
- `git status -sb` limpio entre cherry-picks; si hay `ahead/behind`, se reconcilia en ese mismo
  turno.
- Guardia del emulador al cerrar cada frente: `git -C studio rev-parse HEAD:apkc-emulador` debe
  dar `629bb82e5ce204cf57199f5b149df50b6eb26ef5` (`AGENTS.md:14`); si no, es un fallo.
- `PREFIX` y `TMP` únicos por frente; temporales bajo `$HOME/.cache/apkc-web/`, nunca en tmpfs
  (`AGENTS.md:12`).
- Sin gate, publicación ni red sin autorización expresa; las pruebas son puntuales (oráculo y
  hospedador de Node), no el gate completo.

## 6. Prohibición literal

No afirmar «la app funciona», «100 %» ni «parecido 1:1». La forma permitida de reportar un avance
es: «SSIM subió de X a Y en la rejilla 360×640 con tinta/bbox dentro del umbral», con X e Y
medidas y la condición compuesta verificada. Sin gate, publicación ni red sin autorización;
Droidloom solo framebuffer del cell por ADB en display virtual, sin capturar escritorio, root
window, ventanas ni compositor.

## 7. Estado

Plan propuesto; **ninguna fase marcada hecha**. Fase F sigue abierta, en curso por decisión del
usuario (`docs/plan.md:84`). La falsación de la rejilla (sección 3) está cerrada como dato
transferido; los umbrales de la sección 2 son hipótesis y las fases F1-F6 no tienen evidencia
propia sobre este árbol. Este frente solo escribe este fichero: no mide, no publica y no toca
`studio/`.

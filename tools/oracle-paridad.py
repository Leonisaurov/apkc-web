#!/usr/bin/env python3
"""Métrica falsable de paridad visual sobre una rejilla común de 360x640.

Compara una captura del cell (framebuffer de 960x640) con una del canvas del
emulador (197x353, 194x327...), sin recorte central: las dos se remuestrean a la
misma rejilla con LANCZOS y se miden SSIM, no-fondo, tinta y cajas envolventes
de los tres colores clave del cell.

uso:
  python3 tools/oracle-paridad.py --cell salida-termux.png --emu lienzo.png \
      --rejilla 360x640 --app termux --out resultado.json

Definiciones operativas (hipótesis, no verdades medidas):

- El fondo de cada imagen es el centro de la caja de color más frecuente tras
  cuantizar en cubos de 8 por canal, como en `oracle.py:69-75`.
- No-fondo es la fracción de píxeles cuya distancia euclídea al fondo supera 16.
- El `marco` es la caja envolvente de los píxeles no-fondo del cell; si el cell
  no tiene píxeles no-fondo, el marco es la rejilla completa. La tinta es la
  fracción de píxeles del marco cuya distancia al fondo supera 24.
- Los tres colores clave son los tres cubos más frecuentes del cell. Su caja se
  calcula en las dos imágenes con tolerancia +-8 por canal. El centro se da en
  píxeles de rejilla; `centro_l1` es la media de las dos diferencias de centro
  divididas por el ancho y el alto de la rejilla. El ratio de áreas es
  `area_emu / area_cell`.

Los umbrales de `UMBRALES` son propuestas todavía no validadas. La condición de
paridad es la conjunción de los cuatro criterios de
`docs/plan-fidelidad-visual.md:41-50`: `ssim`, `frac_no_fondo_emu`, `tinta_emu`
(con `|tinta_emu - tinta_cell|`) y `bbox`. El ratio de no-fondo y el criterio
suelto `tinta` se informan bajo `hipotesis_adicional`, rotulados como hipótesis
adicional: no son criterios del plan, no están en `CRITERIOS` y no pueden cambiar
`paridad`. Así, un canvas vacío con SSIM alto no pasa porque `frac_no_fondo_emu`
y `tinta_emu` son 0. Una métrica que pasa no demuestra que la app funcione ni
que las imágenes sean idénticas.

Medición de referencia (no hipótesis), 2026-11-26, ejecutada sobre
`~/.cache/apkc-web/oracle-visual/` con el comando literal
`python3 oracle.py` (`metricas.json`, donde `ssim_recortado` sale de
`oracle.ssim(ca, ea, recorte=True)` y `ssim_estirado` de
`oracle.ssim(ca, ea, False)`) y con esta herramienta a `--rejilla 360x640`
(`ssim_rejilla`); `delta = rejilla - recortado`:

  termux   rejilla 0.7404  recortado 0.8305  estirado 0.7655  delta -0.0901
  newpipe  rejilla 0.0031  recortado 0.0034  estirado 0.0032  delta -0.0003
  apkshare rejilla 0.4071  recortado 0.4297  estirado 0.4121  delta -0.0226

La rejilla 360x640 no eleva el SSIM: las tres apps quedan por debajo del
recorte central, y termux además por debajo de 0,75, lo que refuerza la regla
compuesta como HIPÓTESIS. Estas cifras son una medición de contraste, no un
cambio del método de este oráculo: se sigue sin recorte central y con LANCZOS
a la rejilla común.
"""

import argparse
import json
import re
from pathlib import Path

import numpy as np
from PIL import Image

# Umbrales propuestos: HIPÓTESIS. No están derivados de una medición de
# fidelidad y pueden cambiar cuando haya capturas nuevas con las que falsarlos.
UMBRALES = {
    "hipotesis": True,
    # Los cuatro criterios del plan (docs/plan-fidelidad-visual.md:41-50).
    "ssim_min": 0.75,
    "frac_no_fondo_emu_min": 0.0,
    "tinta_emu_min": 0.0,
    "delta_tinta_max": 0.10,
    "centro_l1_max": 0.10,
    "area_ratio_min": 0.5,
    "area_ratio_max": 2.0,
    # HIPÓTESIS ADICIONAL, no criterios del plan: se informan para contraste con
    # la medición anterior pero no entran en `criterios` ni en `paridad`.
    "hipotesis_adicional": {
        "no_fondo_ratio_min": 0.7,
        "no_fondo_ratio_max": 1.3,
        "delta_tinta_max": 0.10,
    },
}

# Los cuatro criterios documentados. `paridad` se calcula solo sobre estas claves,
# de modo que ningún criterio oculto pueda contradecir el plan.
CRITERIOS = ("ssim", "frac_no_fondo_emu", "tinta_emu", "bbox")

DISTANCIA_FONDO = 16.0
DISTANCIA_TINTA = 24.0
TOLERANCIA_COLOR = 8
SSIM_WIN = 7
# Constantes de ~/.cache/apkc-web/oracle-visual/oracle.py:65.
C1 = (0.01 * 255) ** 2
C2 = (0.03 * 255) ** 2

NOTAS = [
    "El cell es 960x640 y el canvas 199x355; las dimensiones reales de cada "
    "entrada se registran en tamano_cell y tamano_emu.",
    "FLAG_OWN_CONTENT_ONLY no valida la ruta DMA-BUF a Wayland.",
    "Sin recorte central: las dos imágenes se remuestrean a la rejilla común "
    "con Image.Resampling.LANCZOS.",
    "No se afirma que la app funcione ni que haya identidad visual; los "
    "umbrales son hipótesis y la métrica es falsable con nuevas capturas.",
    "`criterios` y `paridad` usan solo los cuatro criterios del plan; el ratio "
    "de no-fondo y `tinta` se informan bajo `hipotesis_adicional` y no cuentan.",
]


def rejilla(texto: str) -> tuple[int, int]:
    """Parsea ANCHOxALTO; devuelve (ancho, alto)."""
    m = re.fullmatch(r"(\d+)[xX](\d+)", texto)
    if not m:
        raise argparse.ArgumentTypeError("la rejilla debe tener forma ANCHOxALTO, p. ej. 360x640")
    ancho, alto = int(m.group(1)), int(m.group(2))
    if ancho < 2 or alto < 2:
        raise argparse.ArgumentTypeError("la rejilla necesita al menos 2x2 píxeles")
    return ancho, alto


def carga_rejilla(ruta: str, tamano: tuple[int, int]) -> tuple[Image.Image, np.ndarray]:
    """Abre la imagen y la remuestrea a la rejilla sin recortar."""
    imagen = Image.open(ruta).convert("RGB")
    return imagen, np.asarray(imagen.resize(tamano, Image.Resampling.LANCZOS), dtype=np.uint8)


def cubos(a: np.ndarray, k: int = 3) -> list[tuple[int, int, int, float]]:
    """Colores clave (centro del cubo) y su fracción, de mayor a menor frecuencia."""
    q = (a >> 3).reshape(-1, 3)
    claves, cuentas = np.unique(q, axis=0, return_counts=True)
    orden = np.argsort(-cuentas)[:k]
    return [
        (*[int(v) * 8 + 4 for v in claves[i]], round(float(cuentas[i]) / len(q), 6))
        for i in orden
    ]


def distancia(a: np.ndarray, color: tuple[int, int, int]) -> np.ndarray:
    """Distancia euclídea por píxel al color dado."""
    d = a.astype(np.float64) - np.asarray(color, dtype=np.float64)
    return np.sqrt(np.sum(d * d, axis=2))


def ssim(a: np.ndarray, b: np.ndarray, win: int = SSIM_WIN) -> float:
    """SSIM en gris con las constantes de oracle.py:65 y ventana `win`."""
    x = np.asarray(Image.fromarray(a).convert("L"), dtype=np.float64)
    y = np.asarray(Image.fromarray(b).convert("L"), dtype=np.float64)
    p = win // 2

    def filt(z: np.ndarray) -> np.ndarray:
        s = np.pad(z, ((p, p), (p, p)), mode="reflect")
        t = np.cumsum(np.cumsum(s, 0), 1)
        t = np.pad(t, ((1, 0), (1, 0)))
        return (t[win:, win:] - t[:-win, win:] - t[win:, :-win] + t[:-win, :-win]) / (win * win)

    mx, my = filt(x), filt(y)
    vx = filt(x * x) - mx * mx
    vy = filt(y * y) - my * my
    cov = filt(x * y) - mx * my
    s = ((2 * mx * my + C1) * (2 * cov + C2)) / ((mx * mx + my * my + C1) * (vx + vy + C2))
    return round(float(np.mean(s)), 6)


def caja(mascara: np.ndarray) -> list[int] | None:
    """Caja envolvente [x0, y0, x1, y1] inclusiva, o None si la máscara está vacía."""
    ys, xs = np.nonzero(mascara)
    if len(xs) == 0:
        return None
    return [int(xs.min()), int(ys.min()), int(xs.max()), int(ys.max())]


def centro(c: list[int]) -> tuple[float, float]:
    """Centro de una caja inclusiva en píxeles de rejilla."""
    return ((c[0] + c[2]) / 2.0, (c[1] + c[3]) / 2.0)


def tinta_en(a: np.ndarray, fondo: tuple[int, int, int], marco: list[int]) -> float:
    """Fracción de tinta dentro del marco, con umbral 24."""
    x0, y0, x1, y1 = marco
    return round(float(np.mean(distancia(a[y0:y1 + 1, x0:x1 + 1], fondo) > DISTANCIA_TINTA)), 6)


def cajas_colores(
    cell: np.ndarray, emu: np.ndarray, colores: list[tuple[int, int, int, float]], ancho: int, alto: int
) -> dict:
    """Cajas, centros, áreas, L1 de centros y ratio de áreas para los colores clave."""
    filas = []
    for r, g, b, fraccion in colores:
        color = (r, g, b)
        mc = np.all(np.abs(cell.astype(np.int16) - np.asarray(color)) <= TOLERANCIA_COLOR, axis=2)
        me = np.all(np.abs(emu.astype(np.int16) - np.asarray(color)) <= TOLERANCIA_COLOR, axis=2)
        cc, ce = caja(mc), caja(me)
        area_c, area_e = int(np.count_nonzero(mc)), int(np.count_nonzero(me))
        if cc is None or ce is None or area_c == 0:
            l1, ratio, pasa = None, None, False
        else:
            pc, pe = centro(cc), centro(ce)
            l1 = round((abs(pe[0] - pc[0]) / ancho + abs(pe[1] - pc[1]) / alto) / 2.0, 6)
            ratio = round(area_e / area_c, 6)
            pasa = (
                l1 <= UMBRALES["centro_l1_max"]
                and UMBRALES["area_ratio_min"] <= ratio <= UMBRALES["area_ratio_max"]
            )
        filas.append({
            "hex": "#%02x%02x%02x" % color,
            "frac_cell": fraccion,
            "caja_cell": cc,
            "caja_emu": ce,
            "centro_cell": [round(v, 3) for v in centro(cc)] if cc else None,
            "centro_emu": [round(v, 3) for v in centro(ce)] if ce else None,
            "area_cell": area_c,
            "area_emu": area_e,
            "centro_l1": l1,
            "ratio_area": ratio,
            "pasa": pasa,
        })
    l1s = [f["centro_l1"] for f in filas if f["centro_l1"] is not None]
    ratios = [f["ratio_area"] for f in filas if f["ratio_area"] is not None]
    return {
        "colores": filas,
        "colores_con_match": sum(1 for f in filas if f["pasa"]),
        "centro_l1_max": max(l1s) if l1s else None,
        "ratio_area_min": min(ratios) if ratios else None,
        "ratio_area_max": max(ratios) if ratios else None,
    }


def mide(cell_path: str, emu_path: str, ancho: int, alto: int, app: str | None = None) -> dict:
    """Mide la paridad de dos capturas sobre la rejilla indicada."""
    cell_im, cell = carga_rejilla(cell_path, (ancho, alto))
    emu_im, emu = carga_rejilla(emu_path, (ancho, alto))
    colores = cubos(cell)
    fondo_cell = colores[0][:3]
    fondo_emu = cubos(emu)[0][:3]
    dc, de = distancia(cell, fondo_cell), distancia(emu, fondo_emu)
    no_cell, no_emu = dc > DISTANCIA_FONDO, de > DISTANCIA_FONDO
    marco = caja(no_cell) or [0, 0, ancho - 1, alto - 1]
    bbox = cajas_colores(cell, emu, colores[:3], ancho, alto)

    frac_no_c, frac_no_e = round(float(no_cell.mean()), 6), round(float(no_emu.mean()), 6)
    if frac_no_c == 0.0:
        ratio_no = 1.0 if frac_no_e == 0.0 else None
    else:
        ratio_no = round(frac_no_e / frac_no_c, 6)

    tinta_c, tinta_e = tinta_en(cell, fondo_cell, marco), tinta_en(emu, fondo_emu, marco)
    ssim_r = ssim(cell, emu)
    delta_tinta = round(abs(tinta_e - tinta_c), 6)
    criterios = {
        # Cuatro criterios del plan, docs/plan-fidelidad-visual.md:41-50.
        "ssim": ssim_r >= UMBRALES["ssim_min"],
        "frac_no_fondo_emu": frac_no_e > UMBRALES["frac_no_fondo_emu_min"],
        # `tinta_emu > 0` y `|tinta_emu - tinta_cell| <= 0,10` son un solo
        # criterio del plan, no dos compuertas independientes.
        "tinta_emu": tinta_e > UMBRALES["tinta_emu_min"]
        and delta_tinta <= UMBRALES["delta_tinta_max"],
        # Un color clave sin píxeles en el emulador no cuenta como paridad: no
        # basta con que los que aparezcan estén cerca y tengan áreas parecidas.
        "bbox": len(bbox["colores"]) == 3 and all(f["pasa"] for f in bbox["colores"]),
    }
    assert set(criterios) == set(CRITERIOS), "los criterios deben ser solo los cuatro del plan"
    h = UMBRALES["hipotesis_adicional"]
    return {
        "app": app or Path(cell_path).stem,
        "rejilla": [ancho, alto],
        "ruta_cell": cell_path,
        "ruta_emu": emu_path,
        "tamano_cell": list(cell_im.size),
        "tamano_emu": list(emu_im.size),
        "fondo_cell": "#%02x%02x%02x" % fondo_cell,
        "fondo_emu": "#%02x%02x%02x" % fondo_emu,
        "ssim_rejilla": ssim_r,
        "frac_no_fondo_cell": frac_no_c,
        "frac_no_fondo_emu": frac_no_e,
        "no_fondo_cell": frac_no_c,
        "no_fondo_emu": frac_no_e,
        "ratio_no_fondo": ratio_no,
        "tinta_cell": tinta_c,
        "tinta_emu": tinta_e,
        "delta_tinta": delta_tinta,
        "marco": marco,
        "bbox": bbox,
        # Hipótesis adicional, explícitamente rotulada: se informa, nunca decide.
        "hipotesis_adicional": {
            "no_fondo_ratio": ratio_no,
            "no_fondo_ratio_pasa": ratio_no is not None
            and h["no_fondo_ratio_min"] <= ratio_no <= h["no_fondo_ratio_max"],
            "tinta": abs(tinta_e - tinta_c) <= h["delta_tinta_max"],
            "afecta_paridad": False,
        },
        "umbrales": UMBRALES,
        "criterios": criterios,
        "paridad": all(criterios[c] for c in CRITERIOS),
        "notas": NOTAS,
    }


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--cell", required=True, help="PNG del cell (framebuffer)")
    ap.add_argument("--emu", required=True, help="PNG del canvas del emulador")
    ap.add_argument("--rejilla", required=True, type=rejilla, help="ANCHOxALTO, p. ej. 360x640")
    ap.add_argument("--app", help="nombre de la app; por defecto, el stem del cell")
    ap.add_argument("--out", help="ruta del JSON; si falta, solo se escribe en la salida estándar")
    args = ap.parse_args()
    resultado = mide(args.cell, args.emu, args.rejilla[0], args.rejilla[1], args.app)
    texto = json.dumps(resultado, indent=2, ensure_ascii=False)
    if args.out:
        Path(args.out).write_text(texto + "\n", encoding="utf-8")
    print(texto)


if __name__ == "__main__":
    main()

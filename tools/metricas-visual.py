#!/usr/bin/env python3
"""Oraculo de diff: cell 960x640 frente al canvas del emulador realineado.

Uso: python3 tools/metricas-visual.py [DIR_CELL [DIR_SALIDA]]
Por defecto DIR_CELL=$HOME/.cache/apkc-web/fase-h y DIR_SALIDA=DIR_CELL/menu-diff.
Tambien se pueden fijar con APKC_METRICAS_DIR y APKC_METRICAS_SALIDA.
"""
import json, os, sys
import numpy as np
from PIL import Image
D = (sys.argv[1] if len(sys.argv) > 1 else
     os.environ.get("APKC_METRICAS_DIR", os.path.expanduser("~/.cache/apkc-web/fase-h")))
O = (sys.argv[2] if len(sys.argv) > 2 else
     os.environ.get("APKC_METRICAS_SALIDA", D + "/menu-diff"))
REG = {"pantalla": (0, 0, 960, 640), "menu": (742, 134, 960, 434),
       "titulo": (0, 48, 960, 134)}
FD = {"pantalla": (0, 0, 960, 640), "titulo": (0, 0, 960, 134),
      "lista": (0, 134, 960, 501), "inferior": (0, 501, 960, 640)}

def carga(p):
    return np.asarray(Image.open(p).convert("RGB"), dtype=np.uint8)

def gris(a):
    return np.asarray(Image.fromarray(a).convert("L"), dtype=np.float64)

def ssim(a, b, win=7):
    x, y = gris(a), gris(b)
    p = win // 2
    def filt(z):
        s = np.pad(z, ((p, p), (p, p)), mode="reflect")
        t = np.cumsum(np.cumsum(s, 0), 1)
        t = np.pad(t, ((1, 0), (1, 0)))
        return (t[win:, win:] - t[:-win, win:] - t[win:, :-win] + t[:-win, :-win]) / (win * win)
    mx, my = filt(x), filt(y)
    vx, vy = filt(x*x)-mx*mx, filt(y*y)-my*my
    cov = filt(x*y)-mx*my
    c1, c2 = (0.01*255)**2, (0.03*255)**2
    return float(np.mean(((2*mx*my+c1)*(2*cov+c2)) / ((mx*mx+my*my+c1)*(vx+vy+c2))))

def diff(a, b, umbral=32):
    d = np.abs(a.astype(np.int16) - b.astype(np.int16)).max(axis=2)
    return round(float(np.mean(d > umbral)), 4), round(float(np.mean(d)), 2)

def alinear(canvas):
    # 284x508 -> 960x640: X x3.3803, Y x1.2598 (anisotropia de la pantalla del cell)
    return np.asarray(Image.fromarray(canvas).resize((960, 640), Image.Resampling.LANCZOS),
                      dtype=np.uint8)

def region(a, r):
    x0, y0, x1, y1 = r
    return a[y0:y1, x0:x1]

salida = {}
# comprobacion: el crop de la pagina y el canvas crudo deben coincidir
pag = carga(O + "/gestor-pagina.png")
rec = np.asarray(Image.fromarray(pag).crop((968, 211, 1254, 721)).resize((284, 508),
        Image.Resampling.LANCZOS), dtype=np.uint8)
crudo = carga(O + "/gestor-canvas.png")
print("crop pagina (968,211,1254,721) 286x510 -> 284x508: SSIM=" +
      str(round(ssim(rec, crudo), 4)) + " diff=" + str(diff(rec, crudo)))
real = carga(D + "/gestor-real-menu-abierto.png")
emu = alinear(crudo)
salida["gestor-menu"] = {}
for nombre, r in REG.items():
    a, b = region(real, r), region(emu, r)
    s = ssim(a, b)
    f, m = diff(a, b)
    salida["gestor-menu"][nombre] = {"ssim": round(s, 4), "sucio": f, "mae": m}
    print("gestor-menu " + nombre + ": SSIM=" + str(round(s, 4)) + " sucio=" + str(f) + " MAE=" + str(m))
for app in ("lienzo", "notas", "chatbt", "tareas", "cronometro"):
    r = carga(D + "/" + app + "-real.png")
    e = alinear(carga(O + "/" + app + "-canvas.png"))
    s, (f, m) = ssim(r, e), diff(r, e)
    salida[app] = {"ssim": round(s, 4), "sucio": f, "mae": m}
    print(app + ": SSIM=" + str(round(s, 4)) + " sucio=" + str(f) + " MAE=" + str(m))
with open(O + "/metricas-diff.json", "w") as fh:
    json.dump(salida, fh, indent=2)
print("json: " + O + "/metricas-diff.json")

# F-Droid: el canvas ya fue realineado a 960x640 por render-fdroid.mjs
FR = D + "/fdroid-diff"
fr_real, fr_canvas = FR + "/fdroid-real.png", FR + "/fdroid-emu-960.png"
if os.path.exists(fr_real) and os.path.exists(fr_canvas):
    r, e = carga(fr_real), carga(fr_canvas)
    fd = {}
    for nombre, rect in FD.items():
        s, (f, m) = ssim(region(r, rect), region(e, rect)), diff(region(r, rect), region(e, rect))
        fd[nombre] = {"ssim": round(s, 4), "sucio": f, "mae": m}
        print("fdroid " + nombre + ": SSIM=" + str(round(s, 4)) + " sucio=" + str(f) + " MAE=" + str(m))
    with open(FR + "/metricas-fdroid.json", "w") as fh:
        json.dump(fd, fh, indent=2)
    print("json: " + FR + "/metricas-fdroid.json")

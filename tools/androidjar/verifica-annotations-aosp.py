#!/usr/bin/env python3
"""Verifica la proyección de las dos anotaciones de Lint y ningún otro cambio."""
import argparse
import json
from pathlib import Path
from zipfile import ZipFile

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("base", type=Path)
    p.add_argument("perfil", type=Path)
    p.add_argument("base_jar", type=Path)
    p.add_argument("perfil_jar", type=Path)
    a = p.parse_args()
    old, new = (json.loads(x.read_text()) for x in (a.base, a.perfil))
    def expected(original):
        out = dict(original)
        out["miembros_iguales"] += 2
        out["miembros_faltantes_con_clase"] -= 2
        out["miembros_solo_jar"] -= 2
        return out
    if expected(old["total"]) != new["total"]:
        p.error("diferencia inesperada en el inventario total")
    old["por_paquete"]["android.annotation"] = expected(old["por_paquete"]["android.annotation"])
    if old["por_paquete"] != new["por_paquete"]:
        p.error("diferencia inesperada en paquetes")
    with ZipFile(a.base_jar) as x, ZipFile(a.perfil_jar) as y:
        sx, sy = set(x.namelist()), set(y.namelist())
        if len(sx) != len(x.namelist()) or len(sy) != len(y.namelist()) or sx != sy:
            p.error("el inventario ZIP cambió")
        diff = {n for n in sx if x.read(n) != y.read(n)}
        if diff != {"android/annotation/SuppressLint.class", "android/annotation/TargetApi.class"}:
            p.error("entradas ZIP ajenas a la proyección")
    print("+2 firmas públicas; −2 constructores sintéticos; solo cambian las dos anotaciones.")

if __name__ == "__main__":
    main()

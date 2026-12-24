#!/usr/bin/env python3
"""Comprueba el alcance exacto de las anotaciones públicas ViewDebug."""
import argparse
import json
from pathlib import Path
from zipfile import ZipFile

def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("base", "perfil", "base_jar", "perfil_jar"):
        p.add_argument(name, type=Path)
    a = p.parse_args()
    old, new = [json.loads(x.read_text()) for x in (a.base, a.perfil)]
    for row in (old["total"], old["por_paquete"]["android.view"]):
        row["miembros_jar"] += 12
        row["miembros_iguales"] += 16
        row["miembros_faltantes_con_clase"] -= 16
        row["miembros_solo_jar"] -= 4
    if old != new:
        p.error("cobertura ajena a las cuatro anotaciones")
    with ZipFile(a.base_jar) as x, ZipFile(a.perfil_jar) as y:
        sx, sy = set(x.namelist()), set(y.namelist())
        if sx != sy or len(sx) != len(x.namelist()) or len(sy) != len(y.namelist()):
            p.error("inventario ZIP distinto")
        diff = {n for n in sx if x.read(n) != y.read(n)}
        expected = {"android/view/ViewDebug.class"}
        expected |= {"android/view/ViewDebug$" + n + ".class" for n in
                     ("ExportedProperty", "CapturedViewProperty", "IntToString", "FlagToString")}
        if diff != expected:
            p.error("cambios ajenos a ViewDebug")
    print("+16 elementos públicos y −4 constructores sintéticos; 5 clases modificadas.")

if __name__ == "__main__":
    main()

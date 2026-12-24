#!/usr/bin/env python3
"""Verifica solo las proyecciones públicas NFC (40) y texto (17), sin extras."""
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
    expected = dict(old["total"])
    expected["miembros_iguales"] += 57
    expected["miembros_jar"] += 57
    expected["miembros_faltantes_con_clase"] -= 57
    if expected != new["total"]:
        p.error("el inventario total no coincide con la proyección")
    for package, original in old["por_paquete"].items():
        projected = dict(original)
        added = {"android.nfc.tech": 40, "android.text": 17}.get(package, 0)
        projected["miembros_iguales"] += added
        projected["miembros_jar"] += added
        projected["miembros_faltantes_con_clase"] -= added
        if new["por_paquete"][package] != projected:
            p.error(f"la proyección del paquete no coincide: {package}")
    with ZipFile(a.base_jar) as x, ZipFile(a.perfil_jar) as y:
        sx, sy = set(x.namelist()), set(y.namelist())
        if len(sx) != len(x.namelist()) or len(sy) != len(y.namelist()) or sx != sy:
            p.error("el inventario ZIP cambió")
        diff = {n for n in sx if x.read(n) != y.read(n)}
        if (len(diff) != 13 or any(not n.endswith(".class") for n in diff)
                or sum(n.startswith("android/nfc/tech/") for n in diff) != 10
                or sum(n.startswith("android/text/") for n in diff) != 3):
            p.error("entradas ZIP ajenas a la proyección")
    print("API 27: +57 firmas públicas, sin cambiar clases base fuera de NFC/texto ni recursos/avisos.")

if __name__ == "__main__":
    main()

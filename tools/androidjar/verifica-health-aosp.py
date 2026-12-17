#!/usr/bin/env python3
"""Verifica que el perfil HealthFitness es estrictamente aditivo."""
import argparse
import json
from pathlib import Path
from zipfile import ZipFile

ADICIONES = {34: (153, 802), 35: (182, 925)}
AVISOS = {"health-framework-license.bp", "health-soong-license.bp", "health-license.txt"}

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("api", type=int, choices=ADICIONES)
    p.add_argument("base", type=Path)
    p.add_argument("perfil", type=Path)
    p.add_argument("base_jar", type=Path)
    p.add_argument("perfil_jar", type=Path)
    a = p.parse_args()
    old, new = (json.loads(x.read_text())["total"] for x in (a.base, a.perfil))
    classes, signatures = ADICIONES[a.api]
    for metric, delta in {
        "clases_iguales": classes, "clases_faltantes": -classes,
        "clases_solo_jar": 0, "miembros_iguales": signatures, "miembros_solo_jar": 0,
        "clases_oraculo": 0, "miembros_oraculo": 0,
    }.items():
        if new[metric] - old[metric] != delta:
            p.error(f"delta inesperado: {metric}")
    with ZipFile(a.base_jar) as oldzip, ZipFile(a.perfil_jar) as newzip:
        os, ns = set(oldzip.namelist()), set(newzip.namelist())
        if len(os) != len(oldzip.namelist()) or len(ns) != len(newzip.namelist()) or not os <= ns:
            p.error("entradas repetidas o faltantes")
        if any(oldzip.read(n) != newzip.read(n) for n in os):
            p.error("una entrada base cambió")
        if not AVISOS <= ns - os:
            p.error("faltan los avisos de HealthFitness")
        extra = ns - os - AVISOS
        if len(extra) != classes or any(not (n.startswith("android/health/") and n.endswith(".class")) for n in extra):
            p.error("entradas nuevas ajenas al perfil")
    print(f"API {a.api}: +{classes} clases, +{signatures} firmas, ninguna entrada base modificada")

if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Comprueba que un perfil público amplía el JAR de forma estrictamente aditiva."""
import argparse
import json
from pathlib import Path
from zipfile import ZipFile

PERFILES = {
    "health": (("android/health/",), {34: (153, 802), 35: (182, 925)}),
    "conn34": (("android/net/", "android/app/usage/"), {34: (81, 673)}),
    "wifi35": (("android/net/wifi/",), {35: (114, 1238)}),
}

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--perfil", dest="tipo_perfil", default="health", choices=PERFILES)
    p.add_argument("api", type=int)
    p.add_argument("base", type=Path)
    p.add_argument("perfil", type=Path)
    p.add_argument("base_jar", type=Path)
    p.add_argument("perfil_jar", type=Path)
    a = p.parse_args()
    old, new = (json.loads(x.read_text())["total"] for x in (a.base, a.perfil))
    namespaces, additions = PERFILES[a.tipo_perfil]
    if a.api not in additions:
        p.error("el perfil no está fijado para esta API")
    classes, signatures = additions[a.api]
    notices = {a.tipo_perfil + n for n in ("-framework-license.bp", "-soong-license.bp", "-license.txt")}
    if a.tipo_perfil == "conn34":
        notices.add("conn34-framework-t-license.bp")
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
        if not notices <= ns - os:
            p.error("faltan los avisos del perfil")
        extra = ns - os - notices
        if len(extra) != classes or any(not (n.startswith(namespaces) and n.endswith(".class")) for n in extra):
            p.error("entradas nuevas ajenas al perfil")
    print(f"API {a.api}: +{classes} clases, +{signatures} firmas, ninguna entrada base modificada")

if __name__ == "__main__":
    main()

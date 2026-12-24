#!/usr/bin/env python3
"""Compara las clases de un JAR propio con el inventario público Metalava 2.0."""
import argparse
import re
import zipfile
from collections import Counter
from pathlib import Path


def clases_api(path):
    paquete = ""
    nombres = set()
    for linea in path.read_text().splitlines():
        if match := re.fullmatch(r"package ([\w.]+) \{", linea):
            paquete = match[1].replace(".", "/")
        if match := re.match(r"^  (?:\S+ )*(?:class|interface|enum|@interface) ([\w.$]+)", linea):
            if not paquete:
                raise ValueError(linea)
            nombres.add(f"{paquete}/{match[1].replace('.', '$')}")
    if not nombres:
        raise ValueError("inventario Metalava sin clases")
    return nombres


def clases_jar(path):
    with zipfile.ZipFile(path) as jar:
        return {n.removesuffix(".class") for n in jar.namelist() if n.endswith(".class")}


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("firma", type=Path)
    p.add_argument("jar", type=Path)
    p.add_argument("--detalle", action="store_true")
    p.add_argument("--exigir-igualdad", action="store_true")
    args = p.parse_args()
    esperado, generado = clases_api(args.firma), clases_jar(args.jar)
    faltan, sobran = esperado - generado, generado - esperado
    for etiqueta, clases in [("faltan", faltan), ("solo generado", sobran)]:
        print(f"{etiqueta}: {len(clases)}")
        for pkg, total in Counter(c.rsplit("/", 1)[0] for c in clases).most_common(15):
            print(f"  {pkg:45} {total:4}")
        if args.detalle:
            print("\n".join(sorted(clases)))
    print(f"coinciden: {len(esperado & generado)} de {len(esperado)} clases públicas en el inventario")
    if args.exigir_igualdad and (faltan or sobran):
        raise SystemExit(1)

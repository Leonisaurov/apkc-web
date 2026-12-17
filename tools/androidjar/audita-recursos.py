#!/usr/bin/env python3
"""Audita el formato de recursos mínimo emitido por androidjar, no cualquier ARSC."""
import argparse
import collections
import json
import struct
import xml.etree.ElementTree as ET
import zipfile


def inventario(b):
    def u16(p):
        return struct.unpack_from("<H", b, p)[0]

    def u32(p):
        return struct.unpack_from("<I", b, p)[0]

    def chunks(i, limite):
        while i < limite:
            tipo, cab, largo = struct.unpack_from("<HHI", b, i)
            if cab < 8 or largo < cab or i + largo > limite:
                raise ValueError("chunk ARSC fuera de rango")
            yield tipo, i, cab, largo
            i += largo

    def pool(p):
        if u16(p) != 1 or u32(p+16) & 0x100:
            raise ValueError("se esperaba el pool UTF-16 de androidjar")
        base = p + u32(p+20)
        res = []
        for i in range(u32(p+8)):
            s = base + u32(p+u16(p+2)+4*i)
            units = u16(s)
            res.append(b[s+2:s+2+2*units].decode("utf-16le"))
        return res

    (t, p, cab, total), = chunks(0, len(b))
    if t != 2:
        raise ValueError("se esperaba la tabla de recursos")
    tipos = set()
    conf = set()
    entradas = {}
    detalle = collections.Counter()
    estilos = {}
    for t, p, cab, largo in chunks(cab, total):
        if t == 1:
            detalle["textos_globales"] = len(pool(p))
            continue
        if t != 0x200 or u32(p+8) != 1:
            raise ValueError("se esperaba el paquete android")
        nombres = pool(p + u32(p+268))
        claves = pool(p + u32(p+276))
        for t, q, h, _ in chunks(p+cab, p+largo):
            if t != 0x201:
                continue
            tipo = b[q+8]
            nombre = nombres[tipo-1]
            tipos.add(tipo)
            conf.add(b[q+24:q+20+u32(q+20)])
            detalle["bloques_tipo"] += 1
            base = q + u32(q+16)
            for n in range(u32(q+12)):
                off = u32(q+h+4*n)
                if off == 0xffffffff:
                    continue
                e = base + off
                entradas[0x01000000 | (tipo << 16) | n] = (nombre, claves[u32(e+4)])
                if u16(e) == 16:
                    detalle[f"{nombre}_complejos"] += 1
                    if nombre == "style":
                        registros = []
                        for nreg in range(u32(e+12)):
                            r = e+16+12*nreg
                            registros.append([u32(r), b[r+7], u32(r+8)])
                        estilos[0x01000000 | (tipo << 16) | n] = {
                            "flags": u16(e+2), "padre": u32(e+8), "items": registros}
                else:
                    detalle[f"{nombre}_nulos" if b[e+11] == 0 else f"{nombre}_con_valor"] += 1
                    if b[e+11] == 1:
                        detalle["alias_simples"] += 1
    detalle["tipos"] = len(tipos)
    detalle["configuraciones_no_default"] = sum(any(c) for c in conf)
    return entradas, detalle, estilos


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("public_xml")
    p.add_argument("jar")
    p.add_argument("--estilos", action="store_true", help="imprime bolsas normalizadas como JSON")
    args = p.parse_args()
    esperado = {
        int(e.get("id"), 16): (e.get("type"), e.get("name"))
        for e in ET.parse(args.public_xml).iter("public")
        if e.get("id") and e.get("type") and e.get("name")
    }
    with zipfile.ZipFile(args.jar) as jar:
        real, d, estilos = inventario(jar.read("resources.arsc"))
    f = sum(esp != real.get(i) for i, esp in esperado.items())
    print(f"IDs públicos explícitos exactos: {len(esperado)-f}/{len(esperado)}; "
          f"IDs presentes sin entrada pública explícita: {len(real.keys()-esperado.keys())}")
    for k in sorted(d):
        print(f"{k}: {d[k]}")
    print("No valida valores de ejecución de la plataforma ni IDs sintéticos.")
    if args.estilos:
        print(json.dumps(estilos, sort_keys=True))
    if f:
        raise SystemExit(1)


if __name__ == "__main__":
    main()

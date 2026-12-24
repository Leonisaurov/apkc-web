#!/usr/bin/env python3
"""Compara la superficie compilable de un JAR propio con entradas AOSP locales."""
import argparse
from collections import defaultdict
import hashlib
import json
from pathlib import Path
import re
import runpy
import subprocess
import xml.etree.ElementTree as ET
import zipfile


def hash_verificado(ruta, esperado):
    if re.fullmatch(r"[0-9a-f]{64}", esperado) is None:
        raise ValueError("se requiere un SHA-256 hexadecimal de 64 dígitos")
    with ruta.open("rb") as f:
        real = hashlib.file_digest(f, "sha256").hexdigest()
    if real != esperado:
        raise ValueError(f"SHA-256 no coincide para {ruta.name}")
    return real


def valida_procedencia(texto, api, tag, xml_hash):
    if re.findall(r"^- API: ([0-9]+)$", texto, re.M) != [str(api)]:
        raise ValueError("la procedencia no confirma inequívocamente API")
    for k, v in (("etiqueta", tag), ("`public-final.xml`", xml_hash)):
        if re.findall(rf"^- {re.escape(k)}: `([^`]+)`$", texto, re.M) != [v]:
            raise ValueError(f"la procedencia no confirma inequívocamente {k}")



def coteja_recursos(esperados, actuales):
    tipos = defaultdict(lambda: {
        "esperados": 0, "exactos": 0, "ausentes": 0, "id_con_otro_tipo_o_nombre": 0,
    })
    for rid, (tipo, nombre) in esperados.items():
        c = tipos[tipo]
        c["esperados"] += 1
        real = actuales.get(rid)
        if real == (tipo, nombre):
            c["exactos"] += 1
        elif real is None:
            c["ausentes"] += 1
        else:
            c["id_con_otro_tipo_o_nombre"] += 1
    return {
        "esperados": sum(v["esperados"] for v in tipos.values()),
        "exactos": sum(v["exactos"] for v in tipos.values()),
        "ausentes": sum(v["ausentes"] for v in tipos.values()),
        "id_con_otro_tipo_o_nombre": sum(v["id_con_otro_tipo_o_nombre"] for v in tipos.values()),
        "sin_id_publico_explicito_en_xml": len(actuales.keys() - esperados.keys()),
        "por_tipo": dict(tipos),
    }


def recursos(publico, jar):
    esperado = {}
    for e in ET.parse(publico).iter("public"):
        if not all(e.get(k) for k in ("id", "type", "name")):
            continue
        rid = int(e.get("id"), 16)
        dato = (e.get("type"), e.get("name"))
        if rid in esperado and esperado[rid] != dato:
            raise ValueError(f"el oráculo público asigna dos nombres a {rid:#010x}")
        esperado[rid] = dato
    if not esperado:
        raise ValueError("el XML no declara IDs públicos explícitos")
    inventario = runpy.run_path(str(Path(__file__).with_name("audita-recursos.py")))["inventario"]
    with zipfile.ZipFile(jar) as z:
        real, detalle, _ = inventario(z.read("resources.arsc"))
    for clave in ("style_nulos", "style_complejos", "alias_simples"):
        detalle.setdefault(clave, 0)
    return {"ids_publicos_explicitos": coteja_recursos(esperado, real), "estructura_arsc": dict(detalle)}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--api", type=int, required=True)
    p.add_argument("--perfil", required=True, help="etiqueta local para distinguir opciones experimentales")
    p.add_argument("--tag-fuentes", required=True)
    p.add_argument("--tag-oraculo", required=True)
    p.add_argument("--procedencia", type=Path, required=True)
    p.add_argument("--oraculo", type=Path, required=True)
    p.add_argument("--oraculo-sha256", required=True)
    p.add_argument("--public-xml", type=Path, required=True)
    p.add_argument("--public-xml-sha256", required=True)
    p.add_argument("--jar", type=Path, required=True)
    p.add_argument("--jar-sha256", required=True)
    args = p.parse_args()
    try:
        valida_procedencia(args.procedencia.read_text(), args.api, args.tag_fuentes, args.public_xml_sha256)
        comprobados = (
            (args.oraculo, args.oraculo_sha256),
            (args.public_xml, args.public_xml_sha256),
            (args.jar, args.jar_sha256),
        )
        for ruta, pin in comprobados:
            hash_verificado(ruta, pin)
        auditor = Path(__file__).resolve().parent
        resultado = subprocess.run(
            ["go", "-C", str(auditor), "run", ".", "-audit-json",
             "-audit-api", str(args.oraculo.resolve()), "-audit-jar", str(args.jar.resolve())],
            check=True, capture_output=True, text=True,
        )
        firmas = json.loads(resultado.stdout)
        res = recursos(args.public_xml, args.jar)
        # Evita mezclar los resultados de lecturas de ficheros que se modificaron durante la auditoría.
        for ruta, pin in comprobados:
            hash_verificado(ruta, pin)
    except (OSError, ValueError, ET.ParseError, zipfile.BadZipFile, KeyError) as e:
        p.error(str(e))
    except subprocess.CalledProcessError as e:
        p.error(e.stderr.strip())
    print(json.dumps({
        "formato": "apkc-cobertura-1",
        "api_declarada": args.api,
        "perfil": args.perfil,
        "alcance": "solo superficie de compilación",
        "no_verifica": ["ejecución Android", "firmas genéricas", "herencia y flags", "valores de recursos"],
        "entradas": {
            "fuentes_aosp": {"etiqueta": args.tag_fuentes, "public_xml_sha256": args.public_xml_sha256},
            "oraculo_publico": {"etiqueta": args.tag_oraculo, "sha256": args.oraculo_sha256},
            "jar": {"sha256": args.jar_sha256},
        },
        "firmas": firmas,
        "recursos": res,
    }, ensure_ascii=False, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()

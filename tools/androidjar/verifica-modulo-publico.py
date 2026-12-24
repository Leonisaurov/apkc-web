#!/usr/bin/env python3
"""Comprueba que un perfil público amplía el JAR de forma estrictamente aditiva."""
import argparse
import json
from pathlib import Path
from zipfile import ZipFile

PERFILES = {
    "extraapitypes": (("android/net/eap/", "android/net/ipsec/ike/", "android/net/ssl/"), {34: (66, 259), 35: (66, 262)}),
    "platformtypes": (("android/devicelock/", "android/os/Profiling"), {34: (2, 10), 35: (4, 33)}),
    "platformactual": (("android/graphics/ColorMatrix", "android/os/ext/SdkExtensions", "android/util/StatsLog"), {34: (3, 22), 35: (3, 22)}),
    "pdf35": (("android/graphics/pdf/",), {35: (21, 187)}),
    "mediaactual": (("android/media/",), {34: (28, 178), 35: (28, 178)}),
    "nfcactual": (("android/nfc/",), {34: (31, 307), 35: (32, 341)}),
    "odp": (("android/adservices/ondevicepersonalization/",), {35: (53, 187)}),
    "adservices": (("android/adservices/",), {34: (51, 226), 35: (88, 438)}),
    "app": (("android/app/role/", "android/app/sdksandbox/"), {34: (9, 69), 35: (10, 83)}),
    "health": (("android/health/",), {34: (153, 802), 35: (182, 925)}),
    "conn35": (("android/net/", "android/app/usage/"), {35: (85, 703)}),
    "conn34": (("android/net/", "android/app/usage/"), {34: (81, 673)}),
    "location": (("android/location/",), {34: (40, 479), 35: (40, 482)}),
    "provider": (("android/provider/",), {34: (37, 112), 35: (37, 114)}),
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
    if a.tipo_perfil == "app":
        notices = {"app-role-license.bp", "app-sandbox-license.bp", "app-soong-license.bp", "app-license.txt"}
    if a.tipo_perfil in {"location", "nfcactual"}:
        notices = {a.tipo_perfil + n for n in ("-framework-license.bp", "-base-license.bp", "-NOTICE")}
    if a.tipo_perfil == "extraapitypes":
        notices = {"extraapitypes-" + n for n in ("ike-license.bp", "soong-license.bp", "license.txt", "ssl-license.bp", "ssl-LICENSE", "ssl-NOTICE", "ssl-licenses-LICENSE.harmony.txt", "ssl-licenses-LICENSE.netty.txt")}
    if a.tipo_perfil == "platformtypes":
        notices = {"platformtypes-" + n for n in ("devicelock-license.bp", "soong-license.bp", "license.txt")}
        if a.api == 35:
            notices.add("platformtypes-profiling-license.bp")
    if a.tipo_perfil == "platformactual":
        notices = {"platformactual-" + name for name in ("graphics-license.bp", "graphics-NOTICE", "stats-license.bp", "extensions-license.bp", "soong-license.bp", "license.txt")}
    if a.tipo_perfil == "pdf35":
        notices.add("pdf35-framework-v-license.bp")
    if a.tipo_perfil in {"conn34", "conn35"}:
        notices.add(a.tipo_perfil + "-framework-t-license.bp")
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

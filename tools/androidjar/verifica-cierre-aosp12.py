#!/usr/bin/env python3
"""Comprueba el cierre aditivo con dos informes emitidos por -audit-json."""
import argparse
import json
from pathlib import Path
from zipfile import BadZipFile, ZipFile

BASELINES = {31: (5065, 70409, 2525), 32: (5071, 70489, 2528)}
ADDITIONS = {"android.app.role": 11, "android.graphics": 15, "android.util": 4}
MISSING_KEYS = ("clases_faltantes", "miembros_faltantes_con_clase", "miembros_faltantes_por_clase")


def verify(api, before, after):
    classes, members, legacy_extras = BASELINES[api]
    previous, current = before["total"], after["total"]
    expected_final = {
        "clases_oraculo": classes,
        "clases_jar": classes,
        "clases_iguales": classes,
        "clases_solo_jar": 0,
        "miembros_oraculo": members,
        "miembros_iguales": members,
        "miembros_jar": members + legacy_extras,
        "miembros_solo_jar": legacy_extras,
        **dict.fromkeys(MISSING_KEYS, 0),
    }
    if previous["clases_faltantes"] != 3 or previous["miembros_faltantes_por_clase"] != 30:
        raise ValueError("La comparación anterior no refleja los tres módulos pendientes.")
    if current != expected_final or previous["miembros_solo_jar"] != legacy_extras:
        raise ValueError(f"Cobertura final no coincide con el cierre aditivo: {current!r}")
    previous_packages, current_packages = before["por_paquete"], after["por_paquete"]
    if previous_packages.keys() != current_packages.keys():
        raise ValueError("Se añadieron o retiraron paquetes inesperadamente.")
    for package, prior in previous_packages.items():
        delta = ADDITIONS.get(package)
        expected = dict(prior)
        if delta is not None:
            expected.update(
                clases_jar=prior["clases_jar"] + 1,
                clases_iguales=prior["clases_iguales"] + 1,
                clases_faltantes=prior["clases_faltantes"] - 1,
                miembros_jar=prior["miembros_jar"] + delta,
                miembros_iguales=prior["miembros_iguales"] + delta,
                miembros_faltantes_por_clase=prior["miembros_faltantes_por_clase"] - delta,
            )
        if current_packages[package] != expected:
            raise ValueError(f"Cambios inesperados en {package}.")
    return classes, members, legacy_extras


def verify_jars(before, after):
    new_entries = {
        "android/graphics/ColorMatrix.class", "android/app/role/RoleManager.class",
        "android/util/StatsLog.class", "graphics-Android.bp", "graphics-NOTICE.txt",
        "stats-Android.bp", "role-Android.bp", "modulos-soong-license.bp",
        "modulos-license.txt",
    }
    with ZipFile(before) as prior, ZipFile(after) as current:
        old_names, new_names = set(prior.namelist()), set(current.namelist())
        if (len(old_names) != len(prior.namelist()) or len(new_names) != len(current.namelist())
                or not old_names <= new_names or new_names - old_names != new_entries):
            raise ValueError("Inventario de entradas JAR inesperado.")
        for name in sorted(old_names):
            if prior.read(name) != current.read(name):
                raise ValueError(f"Se modificó la entrada JAR preexistente {name}.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("api", type=int, choices=BASELINES)
    parser.add_argument("before", type=Path)
    parser.add_argument("after", type=Path)
    parser.add_argument("--jars", type=Path, nargs=2, metavar=("ANTES", "DESPUES"))
    args = parser.parse_args()
    try:
        counts = verify(args.api, json.loads(args.before.read_text()), json.loads(args.after.read_text()))
        if args.jars:
            verify_jars(*args.jars)
    except (BadZipFile, OSError, ValueError, KeyError, TypeError) as exc:
        parser.exit(1, f"{exc}\n")
    print(f"API {args.api}: {counts[0]} clases, {counts[1]} firmas públicas coinciden; "
          f"{counts[2]} miembros auxiliares preexistentes, ninguno nuevo.")


if __name__ == "__main__":
    main()

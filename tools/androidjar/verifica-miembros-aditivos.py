#!/usr/bin/env python3
"""Verify exact member gains and preserved declaration semantics for SDK stubs."""
import argparse
import collections
import json
import subprocess
from zipfile import ZipFile


def semantic(javap, jar, names):
    out = subprocess.run([javap, "-p", "-s", "-constants", "-classpath", jar, *names],
                         check=True, text=True, stdout=subprocess.PIPE).stdout
    records = {}
    current = None
    for line in out.splitlines():
        if line.endswith(" {"):
            current = line
            if current in records:
                raise AssertionError("repeated class header")
            records[current] = collections.Counter()
        elif line == "}":
            current = None
        elif current is not None and line.strip():
            records[current][line.strip()] += 1
    assert len(records) == len(names), (len(records), len(names))
    return records


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("api", type=int, choices=(34, 35))
    p.add_argument("base_json")
    p.add_argument("candidate_json")
    p.add_argument("base_jar")
    p.add_argument("candidate_jar")
    p.add_argument("--javap", default="javap")
    p.add_argument("--perfil", choices=("health-location", "provider", "connectivity"), default="health-location")
    a = p.parse_args()
    old, new = (json.load(open(f)) for f in (a.base_json, a.candidate_json))
    profiles = {
        "health-location": ({34: (235, 53), 35: (253, 59)}, ("android/location/", "android/health/")),
        "provider": ({34: (302, 35), 35: (308, 35)}, ("android/provider/",)),
        "connectivity": ({34: (145, 46), 35: (378, 122)}, ("android/net/", "android/app/usage/")),
    }
    counts, scopes = profiles[a.perfil]
    expected = counts[a.api]
    signatures, classes = expected
    deltas = {"miembros_iguales": signatures, "miembros_faltantes_con_clase": -signatures,
              "miembros_jar": signatures}
    assert all(new["total"][k] - v == deltas.get(k, 0) for k, v in old["total"].items())
    assert not new["comparacion"]["perdidas"]["clases"]
    assert not new["comparacion"]["perdidas"]["miembros"]
    with ZipFile(a.base_jar) as x, ZipFile(a.candidate_jar) as y:
        assert len(x.namelist()) == len(set(x.namelist()))
        assert len(y.namelist()) == len(set(y.namelist()))
        assert set(x.namelist()) == set(y.namelist())
        changes = sorted(n for n in x.namelist() if x.read(n) != y.read(n))
    assert len(changes) == classes
    assert all(n.endswith(".class") and n.startswith(scopes)
               for n in changes)
    names = [n[:-6].replace("/", ".") for n in changes]
    before, after = (semantic(a.javap, jar, names) for jar in (a.base_jar, a.candidate_jar))
    assert before.keys() == after.keys()
    assert all(not (prior - after[head]) for head, prior in before.items())
    assert sum(sum((after[h] - prior).values()) for h, prior in before.items()) == 2 * signatures
    remaining = sum(v["miembros_faltantes_con_clase"] for k, v in new["por_paquete"].items()
                    if k.startswith(tuple(scope.rstrip("/").replace("/", ".") for scope in scopes)))
    assert remaining == (1 if a.perfil == "connectivity" and a.api == 34 else 0)
    print(f"API {a.api}: +{signatures} firmas; {classes} clases ampliadas sin pérdida, demás entradas idénticas")


if __name__ == "__main__":
    main()

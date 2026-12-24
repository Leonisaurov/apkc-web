#!/usr/bin/env python3
"""Check the optional StringBuilder/StringBuffer closure for one API."""
import argparse
import json
import subprocess
import tempfile
import zipfile
from pathlib import Path

if not __debug__:
    raise SystemExit("el verificador requiere aserciones de Python habilitadas")

p = argparse.ArgumentParser(description=__doc__)
p.add_argument("api", type=int, choices=(27, 28))
p.add_argument("androidjar", type=Path, help="compiled local generator")
p.add_argument("baseline", type=Path)
p.add_argument("candidate", type=Path)
p.add_argument("recipe", type=Path, help="pinned source input folder")
p.add_argument("--javac", default="javac")
a = p.parse_args()

classes = {"java/lang/StringBuilder"}
if a.api == 27:
    classes.add("java/lang/StringBuffer")
with zipfile.ZipFile(a.baseline) as before, zipfile.ZipFile(a.candidate) as after:
    assert set(after.namelist()) - set(before.namelist()) == {"NOTICE-ojluni"}
    assert set(before.namelist()) <= set(after.namelist())
    assert {n for n in before.namelist() if before.read(n) != after.read(n)} == {
        c + ".class" for c in classes
    }
    assert after.read("NOTICE-ojluni") == (a.recipe / "NOTICE-ojluni").read_bytes()
    assert before.read("NOTICE-libcore") == after.read("NOTICE-libcore")

def audit(jar):
    args = [str(a.androidjar.resolve()), "-audit-api", str(a.recipe / "strings-public-oracle.txt"),
            "-audit-jar", str(jar), "-audit-json", "-audit-detalle"]
    result = subprocess.run(args, capture_output=True, text=True, check=True)
    report = json.loads(result.stdout)
    assert not report["detalle"]["clases_faltantes"]
    return {(m["clase"], m["firma"]) for m in report["detalle"]["miembros_faltantes_con_clase"]}

before, after = audit(a.baseline), audit(a.candidate)
closed = {entry for entry in before if entry[0] in classes}
assert len(closed) == (21 if a.api == 27 else 15)
assert before - closed == after

with tempfile.TemporaryDirectory() as tmp:
    def compile_(jar, src):
        return subprocess.run(
            [a.javac, "-J-Duser.language=en", "-J-Duser.country=US", "-proc:none",
             "-source", "8", "-target", "8", "-bootclasspath", str(jar), "-d", tmp, str(src)],
            capture_output=True, text=True, check=False,
        )

    witness = Path(__file__).resolve().parent / "pruebas" / "CadenasPublicasWitness.java"
    red, green = compile_(a.baseline, witness), compile_(a.candidate, witness)
    assert red.returncode != 0 and "method ensureCapacity(int)" in red.stderr, red.stderr
    assert green.returncode == 0, green.stderr
    missing = Path(tmp) / "Inexistente.java"
    missing.write_text("class Inexistente { char[] f(StringBuilder b) {return b.getValue();} }")
    result = compile_(a.candidate, missing)
    assert result.returncode != 0 and "getValue()" in result.stderr, result.stderr

print(f"OK: API {a.api}: {len(closed)} descriptores restaurados; {len(after)} descriptores aún ausentes.")

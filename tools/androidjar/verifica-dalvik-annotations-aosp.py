#!/usr/bin/env python3
"""Compare one exact API level with its baseline (same profiles and inputs)."""
import argparse
import json
import subprocess
import tempfile
import zipfile
from pathlib import Path

if not __debug__:
    raise SystemExit("el verificador requiere aserciones de Python habilitadas")

p = argparse.ArgumentParser(description=__doc__)
p.add_argument("androidjar", type=Path, help="compiled local generator")
p.add_argument("baseline", type=Path)
p.add_argument("candidate", type=Path)
p.add_argument("public_signatures", type=Path)
p.add_argument("--javac", default="javac")
p.add_argument("--javap", default="javap")
a = p.parse_args()
classes = {"dalvik/annotation/TestTarget.class", "dalvik/annotation/TestTargetClass.class"}
with zipfile.ZipFile(a.baseline) as before, zipfile.ZipFile(a.candidate) as after:
    assert set(before.namelist()) == set(after.namelist())
    assert {n for n in before.namelist() if before.read(n) != after.read(n)} == classes
    assert "NOTICE-libcore" in after.namelist()

witness = Path(__file__).resolve().parent / "pruebas" / "DalvikAnnotationsWitness.java"
with tempfile.TemporaryDirectory() as tmp:
    def compile_(jar, java):
        return subprocess.run(
            [a.javac, "-J-Duser.language=en", "-J-Duser.country=US", "-proc:none", "-classpath", str(jar), "-d", tmp, str(java)],
            capture_output=True, text=True, check=False,
        )
    red = compile_(a.baseline, witness)
    assert red.returncode and "is not an annotation interface" in red.stderr, red.stderr
    green = compile_(a.candidate, witness)
    assert green.returncode == 0, green.stderr
    for source, message in [
        ("@dalvik.annotation.TestTargetClass final class Bad {}", "missing a default value"),
        ("@dalvik.annotation.TestTarget final class Bad {}", "not applicable"),
    ]:
        bad = Path(tmp) / "Bad.java"
        bad.write_text(source)
        result = compile_(a.candidate, bad)
        assert result.returncode and message in result.stderr, result.stderr
    text = a.public_signatures.read_text()
    subset = text.split("\npackage dalvik.annotation {\n", 1)[1].split("\n}\n", 1)[0]
    # The full inventory resolves these names via java.lang declarations;
    # qualify them before isolating this two-class closure.
    subset = subset.replace("abstract String ", "abstract java.lang.String ")
    subset = subset.replace("abstract Class<", "abstract java.lang.Class<")
    oracle = Path(tmp) / "public-dalvik.txt"
    oracle.write_text("// Signature format: 2.0\npackage dalvik.annotation {\n" + subset + "\n}\n")
    def strict(jar, expect):
        res = subprocess.run(
            [str(a.androidjar.resolve()), "-audit-api", str(oracle), "-audit-jar", str(jar),
             "-audit-json", "-audit-detalle", "-audit-exigir"],
            capture_output=True, text=True, check=False,
        )
        assert res.returncode == expect, res.stderr
        return json.loads(res.stdout)["detalle"]
    assert strict(a.baseline, 1)["miembros_faltantes_con_clase"] == [
        {"clase": "dalvik/annotation/TestTarget", "firma": "m conceptName ()Ljava/lang/String;"},
        {"clase": "dalvik/annotation/TestTarget", "firma": "m methodArgs ()[Ljava/lang/Class;"},
        {"clase": "dalvik/annotation/TestTarget", "firma": "m methodName ()Ljava/lang/String;"},
        {"clase": "dalvik/annotation/TestTargetClass", "firma": "m value ()Ljava/lang/Class;"},
    ]
    assert strict(a.candidate, 0) == {
        "clases_faltantes": [], "miembros_faltantes_con_clase": []
    }

decl = subprocess.check_output(
    [a.javap, "-v", "-classpath", str(a.candidate),
     "dalvik.annotation.TestTarget", "dalvik.annotation.TestTargetClass"], text=True
)
for expected in (
    "()[Ljava/lang/Class<*>;", "()Ljava/lang/Class<*>;", "RetentionPolicy;.RUNTIME",
    "ElementType;.ANNOTATION_TYPE", "ElementType;.TYPE",
):
    assert expected in decl, expected
assert decl.count("AnnotationDefault:") == 3
assert decl.count("Deprecated: true") == 2
print("OK: dos clases Dalvik exactas, cuatro descriptores, predeterminados, destinos y NOTICE-libcore conservado.")

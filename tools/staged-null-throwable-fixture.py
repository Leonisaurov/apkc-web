#!/usr/bin/env python3
"""Add a real catchable null invocation to a disposable copy acceptance fixture.

The browser-built APK must execute its actual DEX catch to increment the counter.
"""
from pathlib import Path
import sys

if len(sys.argv) != 2:
    raise SystemExit("usage: staged-null-throwable-fixture.py <shortcircuit test harness>")
src = Path(sys.argv[1])
if src.name != ".prueba-build-copia-shortcircuit-review.cjs":
    raise SystemExit("unexpected test fixture")
target = src.with_name(".prueba-build-copia-typed-null-review.cjs")
if target.exists():
    raise SystemExit("refusing to overwrite existing test harness")
s = src.read_text(encoding="utf-8")
before = "if ((pulsos != 0 && 1 / pulsos >= 0) || pulsos == 0) { pulsos = pulsos + 1; }"
after = ("try { String receptorNulo = null; receptorNulo.length(); pulsos = -1000; } "
         "catch (NullPointerException e) { " + before + " }")
if s.count(before) != 2:
    raise SystemExit("fixture guard failed: expected initial and restored sources")
target.write_text(s.replace(before, after), encoding="utf-8")
print("Prepared disposable real typed-exception + short-circuit browser fixture.")

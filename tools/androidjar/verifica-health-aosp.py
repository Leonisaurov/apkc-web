#!/usr/bin/env python3
"""Alias conservado para la auditoría aditiva de HealthFitness."""
import runpy
from pathlib import Path

if __name__ == "__main__":
    runpy.run_path(str(Path(__file__).with_name("verifica-modulo-publico.py")), run_name="__main__")

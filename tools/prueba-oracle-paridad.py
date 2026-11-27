#!/usr/bin/env python3
"""Falsaciones pequeñas y deterministas de tools/oracle-paridad.py, sin capturas ni red."""

import importlib.util
import tempfile
from pathlib import Path

import numpy as np
from PIL import Image

# El nombre del módulo lleva guion, así que se carga por ruta en vez de importarse.
ruta_modulo = Path(__file__).resolve().with_name("oracle-paridad.py")
especificacion = importlib.util.spec_from_file_location("oracle_paridad", ruta_modulo)
op = importlib.util.module_from_spec(especificacion)
especificacion.loader.exec_module(op)

ANCHO, ALTO = 120, 80
BASE = (30, 30, 30)
ROJO = (200, 40, 40)
BLANCO = (240, 240, 240)


def imagen(x_inicio: int, con_parches: bool = True) -> np.ndarray:
    """Lienzo sintético con un cuadrado rojo y una franja blanca."""
    a = np.full((ALTO, ANCHO, 3), BASE, dtype=np.uint8)
    if con_parches:
        a[10:30, x_inicio:x_inicio + 20] = ROJO
        a[60:64, 80:100] = BLANCO
    return a


def escribe(directorio: Path, nombre: str, a: np.ndarray) -> str:
    ruta = directorio / nombre
    Image.fromarray(a).save(ruta)
    return str(ruta)


def main() -> None:
    cache = Path.home() / ".cache" / "apkc-web" / "oracle-rejilla"
    cache.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=cache) as tmp:
        d = Path(tmp)
        cell = escribe(d, "cell.png", imagen(10))
        igual = escribe(d, "igual.png", imagen(10))
        movido = escribe(d, "movido.png", imagen(60))
        vacio = escribe(d, "vacio.png", imagen(10, False))

        r1 = op.mide(cell, igual, ANCHO, ALTO, "identica")
        assert abs(r1["ssim_rejilla"] - 1.0) < 1e-6, r1["ssim_rejilla"]
        assert r1["no_fondo_cell"] == r1["no_fondo_emu"]
        assert r1["tinta_cell"] == r1["tinta_emu"]
        assert set(r1["criterios"]) == set(op.CRITERIOS), r1["criterios"]
        assert r1["hipotesis_adicional"]["afecta_paridad"] is False
        assert all(r1["criterios"].values()), r1["criterios"]
        assert r1["paridad"] is True, r1["criterios"]

        r2 = op.mide(cell, movido, ANCHO, ALTO, "desplazada")
        assert r2["bbox"]["centro_l1_max"] > op.UMBRALES["centro_l1_max"]
        assert r2["paridad"] is False, r2["criterios"]

        r3 = op.mide(cell, vacio, ANCHO, ALTO, "sin-parches")
        assert r3["frac_no_fondo_emu"] == 0.0
        assert r3["no_fondo_emu"] == 0.0
        assert r3["tinta_emu"] == 0.0
        assert r3["criterios"]["frac_no_fondo_emu"] is False, r3["criterios"]
        assert r3["criterios"]["tinta_emu"] is False, r3["criterios"]
        assert r3["paridad"] is False, r3["criterios"]

    print("oracle-paridad: 3 falsaciones en verde (idéntica, desplazada, sin parches)")


if __name__ == "__main__":
    main()

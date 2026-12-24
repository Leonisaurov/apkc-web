#!/usr/bin/env python3
"""Falsa la compuerta compuesta con las capturas reales de `oracle-visual/metricas.json`.

No mide nada nuevo: vuelve a correr `oracle-paridad.py` sobre los mismos PNG que
produjeron `metricas.json:265-304` y comprueba los cuatro criterios del plan
(`docs/plan-fidelidad-visual.md:41-50`): `ssim`, `frac_no_fondo_emu`, `tinta_emu`
(con `|tinta_emu - tinta_cell|`) y `bbox`. La falsación que importa es Termux: su
SSIM estirado registrado es 0,7655 (por encima de 0,75) y sin embargo el canvas
del emulador es `#040404` uniforme, así que `frac_no_fondo_emu` y `tinta_emu` son
0 y la paridad debe ser falsa.

La rejilla de esta falsación es 960x640 porque es el ancho de
`ssim_ancho_estirado` (`metricas.json:269,279,289`) y la métrica no recorta, así
que su referencia es la estirada. La rejilla del plan sigue siendo 360x640: esto
reproduce una cifra ya registrada para falsar la compuerta, no redefine la
métrica.

Salida: ~/.cache/apkc-web/oracle-rejilla/compuesto.json
"""

import importlib.util
import json
from pathlib import Path

CACHE = Path.home() / ".cache" / "apkc-web"
METRICAS = CACHE / "oracle-visual" / "metricas.json"
SALIDA = CACHE / "oracle-rejilla" / "compuesto.json"
REJILLA = (960, 640)
CRITERIOS_ESPERADOS = {"ssim", "frac_no_fondo_emu", "tinta_emu", "bbox"}

# El nombre del módulo lleva guion, así que se carga por ruta en vez de importarse.
ruta_modulo = Path(__file__).resolve().with_name("oracle-paridad.py")
especificacion = importlib.util.spec_from_file_location("oracle_paridad", ruta_modulo)
op = importlib.util.module_from_spec(especificacion)
especificacion.loader.exec_module(op)


def main() -> None:
    datos = json.loads(METRICAS.read_text(encoding="utf-8"))
    apps = {}
    for nombre in ("termux", "newpipe", "apkshare"):
        captura = datos["capturas"][nombre]
        comparacion = datos["comparaciones"][nombre]
        resultado = op.mide(
            captura["ruta"],
            captura["emu_ruta"],
            REJILLA[0],
            REJILLA[1],
            nombre,
        )
        apps[nombre] = {
            "ruta_cell": captura["ruta"],
            "ruta_emu": captura["emu_ruta"],
            "referencia_metricas": {
                "ssim_estirado": comparacion["ssim_estirado"],
                "ssim_recortado": comparacion["ssim_recortado"],
                "emu_dominantes": captura["emu_dominantes"],
            },
            "medicion": {
                "ssim_rejilla": resultado["ssim_rejilla"],
                "frac_no_fondo_emu": resultado["frac_no_fondo_emu"],
                "tinta_cell": resultado["tinta_cell"],
                "tinta_emu": resultado["tinta_emu"],
                "delta_tinta": resultado["delta_tinta"],
                "criterios": resultado["criterios"],
                "hipotesis_adicional": resultado["hipotesis_adicional"],
                "bbox": {
                    "centro_l1_max": resultado["bbox"]["centro_l1_max"],
                    "ratio_area_min": resultado["bbox"]["ratio_area_min"],
                    "ratio_area_max": resultado["bbox"]["ratio_area_max"],
                },
                "paridad": resultado["paridad"],
            },
            "ssim_cerca_de_metricas": abs(
                resultado["ssim_rejilla"] - comparacion["ssim_estirado"]
            ) <= 0.001,
        }

    termux = apps["termux"]["medicion"]
    veredicto = {
        "termux_ssim_sobre_umbral": (
            termux["ssim_rejilla"] >= op.UMBRALES["ssim_min"]
            and apps["termux"]["referencia_metricas"]["ssim_estirado"] >= op.UMBRALES["ssim_min"]
            and apps["termux"]["referencia_metricas"]["ssim_recortado"] >= op.UMBRALES["ssim_min"]
        ),
        "termux_canvas_vacio_segun_metricas": (
            apps["termux"]["referencia_metricas"]["emu_dominantes"]
            == [{"hex": "#040404", "frac": 1.0}]
        ),
        # Los cuatro criterios, uno por uno, sobre la captura de Termux.
        "termux_ssim_pasa": termux["criterios"]["ssim"] is True,
        "termux_frac_no_fondo_emu_falla": termux["criterios"]["frac_no_fondo_emu"] is False,
        "termux_tinta_emu_falla": termux["criterios"]["tinta_emu"] is False,
        "termux_bbox_falla": termux["criterios"]["bbox"] is False,
        "termux_paridad_false": termux["paridad"] is False,
        # La compuerta no admite criterios ocultos que contradigan el plan.
        "cuatro_criterios_del_plan": set(op.CRITERIOS) == CRITERIOS_ESPERADOS,
        "solo_cuatro_criterios": all(
            set(a["medicion"]["criterios"]) == CRITERIOS_ESPERADOS for a in apps.values()
        ),
        "paridad_sin_criterios_ocultos": all(
            a["medicion"]["paridad"]
            == all(a["medicion"]["criterios"][c] for c in op.CRITERIOS)
            and a["medicion"]["hipotesis_adicional"]["afecta_paridad"] is False
            for a in apps.values()
        ),
        "todas_paridad_false": all(not a["medicion"]["paridad"] for a in apps.values()),
        "todas_las_referencias_cuadran": all(a["ssim_cerca_de_metricas"] for a in apps.values()),
    }
    veredicto["falso_positivo_eliminado"] = all(veredicto.values())

    documento = {
        "hipotesis": True,
        "regla": (
            "ssim >= %s Y frac_no_fondo_emu > %s Y tinta_emu > %s "
            "Y |tinta_emu - tinta_cell| <= %s Y bbox dentro de tolerancia"
        ) % (
            op.UMBRALES["ssim_min"],
            op.UMBRALES["frac_no_fondo_emu_min"],
            op.UMBRALES["tinta_emu_min"],
            op.UMBRALES["delta_tinta_max"],
        ),
        "fuente_regla": "docs/plan-fidelidad-visual.md:41-50",
        "criterios": list(op.CRITERIOS),
        "umbrales": op.UMBRALES,
        "fuentes": {
            "metricas": str(METRICAS),
            "comparaciones": "metricas.json:265-304",
            "emu_dominantes_termux": "metricas.json:48-58",
            "emu_dominantes_newpipe": "metricas.json:105-115",
            "emu_dominantes_apkshare": "metricas.json:162-183",
        },
        "rejilla": list(REJILLA),
        "por_que_esta_rejilla": "ancho de ssim_ancho_estirado (metricas.json:269,279,289); sin recorte",
        "apps": apps,
        "veredicto": veredicto,
    }
    SALIDA.parent.mkdir(parents=True, exist_ok=True)
    texto = json.dumps(documento, indent=2, ensure_ascii=False)
    SALIDA.write_text(texto + "\n", encoding="utf-8")
    print(f"escrito {SALIDA}")
    print(json.dumps(veredicto, indent=2, ensure_ascii=False))
    assert veredicto["falso_positivo_eliminado"], veredicto


if __name__ == "__main__":
    main()

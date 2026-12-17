#!/usr/bin/env python3
import pathlib
import runpy
import tempfile
import unittest

h = runpy.run_path(str(pathlib.Path(__file__).resolve().parents[1] / "informe-cobertura.py"))


class Informe(unittest.TestCase):
    def test_separa_ausencia_y_nombre_incorrecto(self):
        tipos = h["coteja_recursos"](
            {1: ("attr", "a"), 2: ("color", "b"), 3: ("color", "c")},
            {1: ("attr", "a"), 2: ("color", "otra"), 4: ("id", "extra")},
        )
        self.assertEqual((tipos["exactos"], tipos["ausentes"], tipos["id_con_otro_tipo_o_nombre"]), (1, 1, 1))
        self.assertEqual(tipos["sin_id_publico_explicito_en_xml"], 1)
        self.assertEqual(tipos["por_tipo"]["color"]["esperados"], 2)

    def test_procedencia_no_intercambiable(self):
        texto = '- etiqueta: `android-x`\n- API: 33\n- `public-final.xml`: `abc`\n'
        h["valida_procedencia"](texto, 33, "android-x", "abc")
        for api, tag, sha in [(34, "android-x", "abc"), (33, "android-y", "abc"), (33, "android-x", "def")]:
            with self.assertRaises(ValueError):
                h["valida_procedencia"](texto, api, tag, sha)
        with self.assertRaises(ValueError):
            h["valida_procedencia"](texto + "- API: 33\n", 33, "android-x", "abc")

    def test_rechaza_entrada_modificada(self):
        import hashlib
        with tempfile.TemporaryDirectory() as d:
            p = pathlib.Path(d) / "oraculo.txt"
            p.write_bytes(b"exacto")
            sha = hashlib.sha256(b"exacto").hexdigest()
            self.assertEqual(h["hash_verificado"](p, sha), sha)
            p.write_bytes(b"distinto")
            with self.assertRaises(ValueError):
                h["hash_verificado"](p, sha)


if __name__ == "__main__":
    unittest.main()

# §656 — Tipos declarativos adicionales API34/35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac 17.0.12
y compilador Go/WASM local. Las fuentes públicas de firma (no código de
implementación) de IPsec y Conscrypt provienen de las revisiones exactas
Android 14 r75 y Android 15 r1, con sus fuentes de atribución y licencias
originales. Los commits y hashes se fijan en
`tools/androidjar/aosp/{34,35}-extraapitypes.{fuentes,sha256}`.
Solo declaraciones públicas concordantes con el inventario; sin red,
servicios, credenciales, conexiones ni operaciones de runtime.

| API | Clases/firmas nuevas | Pérdidas | Clases totales | Firmas totales |
| --- | ---: | ---: | ---: | ---: |
| 34 | 66/259 | 0/0 | 5714/5716 | 78036/78216 |
| 35 | 66/262 | 0/0 | 5972/5972 | 80803/81183 |

Todos los tipos faltantes de los módulos quedan recuperados. API35
alcanza todas las clases del inventario; todavía no todas las firmas.
API34 conserva dos anotaciones sin miembros que no se hallaron en las
declaraciones públicas originales. No es paridad funcional, genérica ni
de anotaciones. Todas las entradas previas se mantienen byte a byte.
Dos generaciones independientes dan JAR y PROCEDENCIA.md idénticos.

* API34 SHA-256: `b1a091c2edff9e05e94ef711a692505b98a080a6da7d1266d18ab01d1384ea94`
* API35 SHA-256: `b91d95ba7cc2523d449d0b1cbf30a7ed887ce2e0955cc68a7b632f59dc51cab8`

## Reproducción

Mantener entradas fijas de §655. Descargar y añadir perfil opcional.

```sh
bash tools/androidjar/descarga-extra-api-types-aosp.sh "$api" "$p/extra$api"
# Añadir -extra-api-types-aosp "$p/extra$api" y escribir "$p/con-extra$api".
jar="$p/con-extra$api/android-stub-$api.jar"
"$p/androidjar" -audit-api "$p/extra$api/extraapitypes-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/extra-delta$api.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil extraapitypes "$api" \
  "$base_json" "$p/extra-delta$api.json" "$base" "$jar"
go -C tools/androidjar test -count=1 ./...
```

ExtraAPITypesWitness.java solo declara parámetros de métodos abstractos;
no llama ningún método de plataforma. Javac y Go/WASM pasan 2 positivos
y 4 negativos por compilador (base previo y tipo inexistente por API,
ningún negativo emite clases). 36 pruebas Go aprobadas.
Sin publicación, catálogo ni pines.

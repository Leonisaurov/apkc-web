# §651 — Perfil declarativo PDF API35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac 17.0.12 y
compilador Go/WASM local. Fuente: MediaProvider del tag Android 15 r1,
commit `8a53c6d378a9c6ff61ef751d260a1281985b93fe`.
`pdf/framework/api/current.txt` y
`pdf/framework-v/api/current.txt` son las declaraciones originales,
ambos Android.bp remiten a Android-Apache-2.0. Las firmas y licencias
quedan fijadas por hashes; el oráculo solo filtra.
No se incluye implementación PDF, ni acceso a archivos o servicios.

| API | Clases/firmas nuevas | Pérdidas | Clases totales | Firmas totales |
| --- | ---: | ---: | ---: | ---: |
| 35 | 21/187 | 0/0 | 5899/5972 | 79925/81183 |

Los cuatro paquetes android.graphics.pdf, .content, .models y
.models.selection alcanzan 25/25 clases y 202/202 firmas en el inventario.
No implica paridad de atributos genéricos ni ejecución. Todas las
entradas anteriores del JAR se conservan byte a byte. Dos generaciones
independientes producen JAR y PROCEDENCIA.md idénticos.

SHA-256 del JAR: `9ea167813a36dc89ff89305c84c13098a2558bc247dc640762458a9b08372465`.

## Reproducción

Mantener entradas fijas de §650 (Media y anteriores).

```sh
bash tools/androidjar/descarga-pdf35-aosp.sh 35 "$p/pdf35"
# Añadir -pdf35-aosp "$p/pdf35" y escribir "$p/con-pdf35".
jar="$p/con-pdf35/android-stub-35.jar"
"$p/androidjar" -audit-api "$p/pdf35/pdf35-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/pdf-delta.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil pdf35 35 \
  "$base_json" "$p/pdf-delta.json" "$base" "$jar"
go -C tools/androidjar test -count=1 ./...
```

PDF35PublicWitness.java solo declara tipos y getters de metadatos.
Cada compilador (javac y Go/WASM) acepta el candidato API35 y rechaza
el candidato base anterior API35, el API34 completo y el testigo de
tipo de retorno incorrecto PDF35SignatureNegative.java (1 positivo,
3 negativos sin clases emitidas). 32 pruebas Go aprobadas.
Sin publicación, catálogo ni pines.

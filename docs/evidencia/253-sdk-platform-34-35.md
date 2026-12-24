# §652 — Utilidades declarativas de plataforma API34 y 35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac 17.0.12 y
compilador Go/WASM local. Las fuentes fijadas son las de los tags Android
14 r75 y Android 15 r1 de frameworks/base (hwui), StatsD y SdkExtensions.
Contienen respectivamente las declaraciones ColorMatrix, StatsLog y
SdkExtensions y sus archivos de atribución; hashes y commits en
`tools/androidjar/aosp/{34,35}-platformactual.{fuentes,sha256}`.
El oráculo solo filtra. No se implementan los servicios, se consulta
el sistema ni se registran datos.

| API | Clases/firmas nuevas | Pérdidas | Clases totales | Firmas totales |
| --- | ---: | ---: | ---: | ---: |
| 34 | 3/22 | 0/0 | 5646/5716 | 77230/78216 |
| 35 | 3/22 | 0/0 | 5902/5972 | 79947/81183 |

Las tres clases recuperan todos sus descriptores públicos de inventario.
No implica equivalencia funcional ni genéricos/anotaciones. Las entradas
anteriores del JAR se conservan byte a byte; dos generaciones por API
dan JAR y PROCEDENCIA.md idénticos.

* API34 SHA-256: `ee9da547a0db2fa1dcce70101a995f374a06a40a86509ed60c873b2cecf76cf9`
* API35 SHA-256: `5b70da70c0c767ee4d354ade1a25b0a2d8624f32a060a3616e4286edc69b2845`

## Reproducción

Mantener entradas fijas de §650/§651 (Media y PDF y perfiles anteriores).

```sh
bash tools/androidjar/descarga-platform-actual-aosp.sh "$api" "$p/util$api"
# Añadir -platform-actual-aosp "$p/util$api" y escribir "$p/con-util$api".
jar="$p/con-util$api/android-stub-$api.jar"
"$p/androidjar" -audit-api "$p/util$api/platformactual-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/util-delta$api.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil platformactual "$api" \
  "$base_json" "$p/util-delta$api.json" "$base" "$jar"
go -C tools/androidjar test -count=1 ./...
```

PlatformActualPublicWitness.java solo declara tipos y consulta el getter de
una matriz en código no ejecutado. Cada compilador obtiene 2 positivos y
4 negativos: rechazo del candidato base y de sobrecarga inexistente por API,
sin clases emitidas en esos negativos. 33 pruebas Go aprobadas.

**Obstáculo de compilador descubierto:** con una segunda prueba de retorno
de array primitivo incompatible, javac rechaza en ambos niveles; Go/WASM
acepta y emite una clase. Los descriptores del stub sí coinciden con el
inventario (getter devuelve float[]). Por tanto no se afirma paridad
semántica general del compilador. No se ejecutó el bytecode ni se cambió el
compilador en este perfil SDK.

Sin publicación, catálogo ni pines.

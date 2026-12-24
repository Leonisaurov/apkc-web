# §650 — Perfil declarativo Media API 34/35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac 17.0.12 y
compilador Go/WASM local. Las declaraciones públicas de
`packages/modules/Media/apex/framework/api/current.txt` proceden de los
commits exactos Android 14 r75 (`ebfdc5a096452b96de710c23d234bb1cc4eb3b4a`) y
Android 15 r1 (`579b22cdf08d463034146603014a1eab2a08274a`).
Los metadatos de licencia fijados identifican Android-Apache-2.0 y el
oráculo solo filtra las declaraciones de la fuente. No se ejecutan
servicios Android, reproductores, hardware ni se procesan archivos multimedia.

| API | Clases/firmas nuevas | Pérdidas | Clases totales | Firmas totales |
| --- | ---: | ---: | ---: | ---: |
| 34 | 28/178 | 0/0 | 5643/5716 | 77208/78216 |
| 35 | 28/178 | 0/0 | 5878/5972 | 79738/81183 |

Para el paquete android.media, API34 alcanza 266/268 clases y
3667/3667 firmas; quedan dos tipos de anotación sin miembros declarados
(MediaDrm.HdcpLevel y MediaDrm.SecurityLevel), ausentes en la fuente
pública del módulo. API35 llega a 272/272 clases y 3744/3744 firmas.
No implica equivalencia funcional ni de atributos genéricos/anotaciones.
Todas las entradas previas del JAR se conservaron byte a byte.
Dos generaciones independientes por nivel dan el mismo JAR y PROCEDENCIA.md.

* API34 SHA-256: `584ef2efe54260de41e53120dc55d5ae416b47d5c48332fe293afd376c2ca547`
* API35 SHA-256: `1db245fb0db70733f2d829aea78c3caabf326f994a239fc54c7dbfe9387624a4`

## Reproducción

Mantener las entradas fijas de §649 (NFC y perfiles anteriores). Descargar y
añadir el perfil opcional:

```sh
bash tools/androidjar/descarga-media-actual-aosp.sh "$api" "$p/media$api"
# Añadir -media-actual-aosp "$p/media$api" y escribir "$p/con-media$api".
jar="$p/con-media$api/android-stub-$api.jar"
"$p/androidjar" -audit-api "$p/media$api/mediaactual-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/media-delta$api.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil mediaactual "$api" \
  "$base_json" "$p/media-delta$api.json" "$base" "$jar"
go -C tools/androidjar test -count=1 ./...
```

MediaActualPublicWitness.java compila tipos internos, una excepción y getters
de metadatos (sin ejecutar). Ambos compiladores aceptan ambas APIs, rechazan
el JAR base sin Media y el testigo negativo MediaActualSignatureNegative.java
de la sobrecarga inexistente. Cada compilador obtiene 2 positivos y 4 negativos;
no genera clases para los negativos. Las 31 pruebas Go pasan.
Sin publicación, cambios de catálogo ni pines.

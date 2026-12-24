# §648 — Declaraciones públicas OnDevicePersonalization API 35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac 17.0.12 y
compilador Go/WASM local. El perfil es opcional, hijo de §647, y solo
acepta API35. No altera pines ni catálogo.

`packages/modules/OnDevicePersonalization` commit
`3195f6b6babad2ab7c63bc7b28f9876c58e245ef` (Android 15 r1) suministra
`framework/api/current.txt` y su Android.bp que declara
Android-Apache-2.0. Fuentes, licencia y hashes fijados en
`tools/androidjar/aosp/35-odp.{fuentes,sha256}`. El oráculo se emplea solo
para restringir y verificar las declaraciones, nunca como origen. No hay
implementación, personalización, recolección de datos, tráfico ni
ejecución Android de ningún tipo en esta medición.

| Superficie | Antes | Después | Oráculo |
| --- | ---: | ---: | ---: |
| Clases de android.adservices.ondevicepersonalization | 0 | 53 | 53 |
| Descriptores de ese paquete | 0 | 187 | 187 |
| Clases totales | 5765 | 5818 | 5972 |
| Descriptores totales | 79032 | 79219 | 81183 |

Delta +53 clases/+187 firmas, cero pérdidas. No quedan clases ni
descriptores faltantes de toda la familia android.adservices en API34
(§647) y API35 (§648) respecto del inventario. No acredita igualdad de
genéricos, flags, comportamiento, servicios, ART o SDK íntegro.
Se conservan todas las entradas previas byte a byte; solo se agregan
las clases del ámbito y tres documentos de atribución. Las dos
generaciones dan JAR y PROCEDENCIA.md idénticos. SHA-256 del JAR 35:

`96d0b06ff2b72685437c0b2e85a2e4084133a964d681fc0ba4571241a99b39ac`.

## Reproducción

Mantener el comando y las fuentes exactas de §647 para API35:

```sh
bash tools/androidjar/descarga-odp-aosp35.sh 35 "$p/odp35"
# Añadir -odp-aosp "$p/odp35" al comando anterior y escribir "$p/con-odp35".
jar="$p/con-odp35/android-stub-35.jar"
"$p/androidjar" -audit-api "$p/odp35/odp-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/odp-delta35.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil odp 35 \
  "$base_json" "$p/odp-delta35.json" "$base" "$jar"
go -C tools/androidjar test -count=1 ./...
```

ODP35Witness.java es exclusivamente un testigo de compilación de
declaraciones de dos excepciones y sus miembros; no usa el servicio.
Compila con el candidato 35 y no con el JAR previo de 35 ni el actualizado
de 34; las negativas no producen clases. Javac y Go/WASM bajo Node
obtienen cada uno un positivo y dos negativos. Suite Go del generador:
29 pruebas verdes. El perfil no está en el catálogo.

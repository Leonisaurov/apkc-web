# §642 — Cobertura diferencial de firmas para Android 14 y 15

**Medición:** 2026-12-22 UTC, Linux x86-64 y Go 1.24.0. Los perfiles son del
generador de APKC Web y no se activaron en Studio. Se comparan declaraciones
del JAR compilable, no implementación.

| API | Perfil medido | Clases presentes/oráculo | Descriptores presentes/oráculo | Recuperados sobre base (clases/descriptores) | Pérdidas |
| --- | --- | ---: | ---: | ---: | ---: |
| 34 | ICU + HealthFitness + Connectivity | 5.447/5.716 | 75.837/78.216 | 439/5.907 | 0/0 |
| 35 | ICU + HealthFitness + Wi-Fi | 5.505/5.972 | 77.212/81.183 | 510/6.690 | 0/0 |

Persisten 269 clases y 2.379 descriptores ausentes en 34; en 35 quedan 467
clases y 3.971 descriptores. Ambos comparten la ausencia de 37 clases
`android.location` (561/563 descriptores) y otras 37 `android.provider`
(414/422, incluidas MediaStore y CloudMediaProvider). En
`android.net`, 34 conserva todas las clases esperadas pero faltan 92
descriptores; 35 sin perfil Connectivity pierde 46 clases y 534
descriptores. Son pistas de prioridad para el siguiente perfil, no
pruebas de que un repositorio de origen concreto cubra todas esas firmas.

## Reproducción

Preparar `aosp34` y `aosp35` con las entradas base descritas en los pasos iniciales
de `.github/workflows/android-jar.yml` y los hashes de `tools/androidjar/aosp/{34,35}.sha256`.
En 35 no se incluye Wi-Fi en la base.

```sh
set -eu
p=$(realpath "$LAB")
d="$PWD/tools/androidjar"
go -C "$d" test -count=1 ./...
go -C "$d" build -o "$p/androidjar" .
for api in 34 35; do
  a="$p/aosp$api"
  if [ "$api" = 34 ]; then
    tag=android-14.0.0_r75
    bash "$d/descarga-connectivity-aosp34.sh" "$api" "$p/extra$api"
    flag=-connectivity34-aosp
  else
    tag=android-15.0.0_r1
    bash "$d/descarga-wifi-aosp35.sh" "$api" "$p/extra$api"
    flag=-wifi35-aosp
  fi
  bash "$d/descarga-health-aosp-actual.sh" "$api" "$p/health$api"
  bash "$d/descarga-icu-aosp-actual.sh" "$api" "$p/icu$api"
  # Es el inventario de prebuilts/sdk, fijado por revisión y SHA-256;
  # no se usa para emitir clases ni descriptores.
  oracle="$p/health$api/health-public-oracle.txt"
  "$p/androidjar" -api "$api" -tag "$tag" -in "$a" -out "$p/base$api" \
    -notice "$a/NOTICE-frameworks-base" -license "$a/LICENSE"
  "$p/androidjar" -api "$api" -tag "$tag" -in "$a" -out "$p/conjunto$api" \
    -icu-aosp "$p/icu$api" -health-aosp "$p/health$api" "$flag" "$p/extra$api"
  anterior="$p/base$api/android-stub-$api.jar"
  candidato="$p/conjunto$api/android-stub-$api.jar"
  "$p/androidjar" -audit-api "$oracle" -audit-jar "$candidato" \
    -audit-jar-base "$anterior" -audit-json -audit-detalle > "$p/diferencia$api.json"
  rc=0
  "$p/androidjar" -audit-api "$oracle" -audit-jar "$anterior" \
    -audit-jar-base "$candidato" -audit-json > "$p/inversa$api.json" || rc=$?
  test "$rc" -eq 1
done
```

| Archivo | SHA-256 |
| --- | --- |
| Oráculo 34 | `51320a533d6f1b3d51d8c18c527c9c957d90a034a5178312c78d74ef69fb3da8` |
| Base 34 | `f044037e37b8f87c57b72088f48c30ea85b45256383956d2c6ae070e82d0c810` |
| Conjunto 34 | `784736fa195ed3d3e5dcd1cdd8bec6e3dba715dce27ab122c03b88c77fbe35ca` |
| Oráculo 35 | `87aa5bca5423555317a1e9232f07006b0095676cb64480eed73aa77ccd598282` |
| Base 35 | `b2c8fa770ce2018e727dfa979abd416e74e4e4e2f15a886f30370027e62f9dd4` |
| Conjunto 35 | `631b14224a5856759c0caa0d9c74a11efd512ca7a0050d42a613544e3c5f7af9` |

La auditoría en sentido inverso produjo el conjunto exacto de pérdidas
esperado y terminó con código 1 para ambas APIs. La suite incluye un
intercambio con los mismos totales: se detectan las pérdidas y ganancias
por separado. No certifica modificadores, herencia, genéricos, recursos,
ejecución Android ni el catálogo de Studio.

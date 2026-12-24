# §644 — Perfil de ubicación de las API 34 y 35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0 y javac 17.0.12.
El generador añade exclusivamente declaraciones de
`frameworks/base/location/api/current.txt`. Los commit y los cinco archivos
están fijados en `tools/androidjar/aosp/{34,35}-location.{fuentes,sha256}`.
El inventario público congelado solo limita lo que se admite; no aporta código,
descriptores ni entradas al JAR. Se incluyen `location/Android.bp`, la
definición de `frameworks_base_license` de frameworks/base y su NOTICE.

| API | Clases/descriptores recuperados | Clases/descriptores perdidos | Cobertura declarada total | Pendiente en toda la familia de ubicación |
| --- | ---: | ---: | --- | ---: |
| 34 | 40/479 | 0/0 | 5.524/5.716 clases, 76.428/78.216 descriptores | 0 clases, 113 descriptores |
| 35 | 40/482 | 0/0 | 5.582/5.972 clases, 77.808/81.183 descriptores | 0 clases, 113 descriptores |

Las 37 clases antes ausentes de `android.location` se completan junto con
`AltitudeConverter`, `ProviderProperties` y su `Builder`. En ambas API
se conservan byte a byte las entradas previas y solo entran 40 clases y tres
textos de atribución. La reproducción desde las revisiones fijadas produce
los archivos de entrada originales; dos generaciones locales dan el mismo
JAR y el mismo informe de procedencia.

## Reproducción

Usar el laboratorio de §643. Para cada API, repetir el comando que generó
`con-provider$api` con el mismo SDK y módulos. Antes, obtener las entradas:

```sh
bash tools/androidjar/descarga-location-aosp.sh "$api" "$p/location$api"
```

Añadir `-location-aosp "$p/location$api"` y cambiar la salida a
`"$p/con-location$api"`. Repetir en otro directorio y usar `diff -r`. Comparar:

```sh
base="$p/con-provider$api/android-stub-$api.jar"
jar="$p/con-location$api/android-stub-$api.jar"
oraculo="$p/location$api/location-public-oracle.txt"
"$p/androidjar" -audit-api "$oraculo" -audit-jar "$jar" -audit-jar-base "$base" \
  -audit-json -audit-detalle > "$p/location-delta$api.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil location "$api" \
  "$p/provider-delta$api.json" "$p/location-delta$api.json" "$base" "$jar"
mkdir -p "$p/location-classes$api"
javac --release 8 -proc:none -cp "$jar" -d "$p/location-classes$api" \
  tools/androidjar/pruebas/LocationPublicWitness.java
```

El último comando con el JAR anterior debe fallar sin emitir clases.
`Location35Witness.java`, que usa `GnssNavigationMessage.TYPE_IRN_L1`,
compila con el candidato 35 y falla sin emitir clases con el de 34. El
generador rechazó las entradas de la otra API en ambos sentidos antes de
crear el directorio de salida. Pasó `go -C tools/androidjar test -count=1 ./...`.

| Candidato | SHA-256 |
| --- | --- |
| API 34 | `7bf1fdef37c286578d35db8112a9eb82d16731c2b1d54df96f032d1b9cbcc58f` |
| API 35 | `c0853ff96812efc0c6b196781783e3eeeee165005ef7023fd4ad0a1f46e2b88f` |

Se probó compilación, no geolocalización, GNSS real, permisos, comportamiento
de Android ni paridad de genéricos, flags o recursos. No se cambia Studio,
el catálogo ni los pines de integración.

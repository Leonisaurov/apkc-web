# §643 — Perfil aditivo de MediaProvider público para API 34 y 35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0 y javac 17.0.12.
La fuente es `packages/providers/MediaProvider/apex/framework/api/current.txt`,
con las declaraciones y atribuciones Soong de Android-Apache-2.0.
Cada revisión y cada archivo están fijados en `tools/androidjar/aosp/{34,35}-provider.{fuentes,sha256}`.
El inventario publicado por AOSP solo filtra declaraciones de la fuente del
módulo; no se usa como origen ni se empaqueta.

| API | Clases/miembros añadidos | Pérdidas de firmas | Cobertura declarada total | Firmas de android.provider que siguen ausentes |
| --- | ---: | ---: | --- | ---: |
| 34 | 37/112 | 0 | 5.484/5.716 clases, 75.949/78.216 miembros | 302 |
| 35 | 37/114 | 0 | 5.542/5.972 clases, 77.326/81.183 miembros | 308 |

Se recuperan todas las **clases** antes ausentes de `android.provider` en ambos
niveles, pero no todos sus miembros. Las 40 entradas nuevas comprenden 37
archivos de clase y 3 archivos de atribución; todas las entradas previas,
incluidos recursos, se conservan byte a byte. No hay cambios en Studio ni
pruebas de ejecución Android.

## Repetición

Utilizar el laboratorio de §642, con sus directorios `aosp{34,35}`,
`icu{34,35}`, `health{34,35}`, `extra{34,35}` y `conjunto{34,35}`.
El archivo `diferencia$api.json` es el informe base del perfil combinado antes de MediaProvider.
Desde la raíz de APKC Web:

```sh
set -eu
d="$PWD/tools/androidjar"
p=$(realpath "$LAB")
go -C "$d" test -count=1 ./...
go -C "$d" build -o "$p/androidjar" .
for api in 34 35; do
  if [ "$api" = 34 ]; then
    tag=android-14.0.0_r75; flag=-connectivity34-aosp
  else
    tag=android-15.0.0_r1; flag=-wifi35-aosp
  fi
  bash "$d/descarga-mediaprovider-aosp-actual.sh" "$api" "$p/provider$api"
  "$p/androidjar" -api "$api" -tag "$tag" -in "$p/aosp$api" \
    -icu-aosp "$p/icu$api" -health-aosp "$p/health$api" "$flag" "$p/extra$api" \
    -mediaprovider-actual-aosp "$p/provider$api" -out "$p/con-provider$api"
  anterior="$p/conjunto$api/android-stub-$api.jar"
  candidato="$p/con-provider$api/android-stub-$api.jar"
  oraculo="$p/provider$api/provider-public-oracle.txt"
  "$p/androidjar" -audit-api "$oraculo" -audit-jar "$candidato" -audit-jar-base "$anterior" \
    -audit-detalle -audit-json > "$p/provider-delta$api.json"
  python3 "$d/verifica-modulo-publico.py" --perfil provider "$api" \
    "$p/diferencia$api.json" "$p/provider-delta$api.json" "$anterior" "$candidato"
  mkdir -p "$p/provider-class$api"
  javac --release 8 -proc:none -cp "$candidato" -d "$p/provider-class$api" \
    "$d/pruebas/MediaProviderActualWitness.java"
done
```

Javac compila `MediaProviderActualWitness.java` con ambos candidatos;
rechaza ambos controles sin MediaProvider y no escribe una clase.
`MediaProvider35Witness.java`, que usa `MediaStore.PICK_IMAGES_TAB_ALBUMS`,
solo compila con el candidato de 35.

| Candidato | SHA-256 |
| --- | --- |
| API 34 | `213c5c56727f4cdefabbc0d514282f5402617cd1b77a4a824a78daefd5872830` |
| API 35 | `fc9835f1a9d34fc91c0ada6e33b059f676cdfd08d7d81ab7b560dac6d9122f48` |

## Siguiente origen localizado, no añadido

La fuente de ubicación vive en **`frameworks/base/location/api/current.txt`**,
no en un módulo independiente `packages/modules/Location`. Su
`location/Android.bp` declara `framework-location` y
`frameworks_base_license`. La auditoría de nombres cruzó las declaraciones de
esta fuente con la lista de clases ausentes del inventario congelado. Las **37
de 37** clases de `android.location` ausentes tienen declaración de origen en
ambos niveles; esto no implica que todos los descriptores y modificadores
pasen el futuro filtro ni que ya haya un JAR con ese perfil.

| Etiqueta de frameworks/base | SHA-256 de location/api/current.txt |
| --- | --- |
| android-14.0.0_r75 | `ca541e9202ff8bd25c98cd6f0c1bbf30e336f9a98807f6f8b8d37824fd6f4390` |
| android-15.0.0_r1 | `a0495a8a323846107cbc0e4a45c387bec2b59bdabd01c9cfcc868ed34bee4384` |

Para repetir, descargar de
`https://android.googlesource.com/platform/frameworks/base/+/refs/tags/$tag/location/api/current.txt?format=TEXT`,
decodificar base64, verificar el SHA-256 y ejecutar `androidjar -audit-api
location-current.txt -audit-jar candidato.jar -audit-json -audit-detalle`.
Intersectar las dos listas de `detalle.clases_faltantes` para el paquete
`android/location`; no copiar las firmas del inventario congelado al generador.

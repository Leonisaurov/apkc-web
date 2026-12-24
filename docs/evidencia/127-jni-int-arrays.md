# §526 — JNI comparte `int[]` entre DEX y una DSO ARM64

El 2026-12-03, el guest añadió `NewIntArray`, `GetIntArrayElements` y
`ReleaseIntArrayElements`, las regiones `Get/SetIntArrayRegion` y el paso de `int[]` entre el
intérprete DEX y JNI. `GetPrimitiveArrayCritical` y `ReleasePrimitiveArrayCritical` también aceptan
`int[]`. El heap guest expone `jint` como palabras de 32 bits little-endian; `JNI_ABORT` descarta
los cambios de un buffer fijado y el modo normal los copia de vuelta al arreglo Dalvik.

La prueba directa verifica longitud, `isCopy`, lectura y escritura de elementos fijados, ambas
regiones, rango inválido y acceso crítico. La APK fixture contiene un método nativo que recibe
`int[] values`, obtiene sus elementos, suma 7 al índice 1 y los libera. El DEX imprime el retorno
`17` y vuelve a leer `values[1]`, que también vale `17`.

## Comprobación reproducible

Desde `/workspace/apkc-web`:

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-int-array.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 -v .
go test ./nativearm64 -run '^TestGuestJNIIntArrayElementsRegionsAndCritical$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNIIntArrayElementsRegionsAndCritical$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-jni-int-array.wasm .
```

Go nativo pasa la prueba directa y la APK integrada; WASM/Node pasa ambas. Chromium ejecuta la APK
en el worker Go/WASM y `studio/prueba-pestana.js` termina con **270 comprobaciones bien, 0 mal**,
575 solicitudes del mismo origen y cero WebSockets. La salida completa esperada está en el comando
de Chromium; los dos valores nuevos son `17, 17`, y se valida la carga de
`libnative_int_array_fixture.so`.

Comando de Chromium:

```sh
cd /workspace/apkc-web
source /workspace/.cache/apkc-env/env.sh
PREFIX=/tmp/apkc-jni-int-array-runtime \
APKC_WASM=/tmp/apkc-jni-int-array.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-jni-int-array.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2","1","1","1","2","2","1","2","2","39","39","39","1","2","1","127","-128","17","17"],"biblioteca":"libnative_int_array_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y alcance

- APK fixture: 7.581 bytes; SHA-256 `96a6c26360ad3852682ede090db0cefc251682c2506a1654e3c1460e60db8e7d`.
- `libnative_int_array_fixture.so`: SHA-256
  `918a688786bde29958d78cba27f4cbc7037cbb9e6623b1313fa0bead2fcde980`.
- WASM de producción: 19.981.038 bytes; SHA-256
  `9baf95aa0c0ba92ea46e9622c5432ba388a1fd7d4f5ad60af921145cf9370831`.

La integración DEX↔DSO solo cubre `int[]`. Los accesores JNI tipados para boolean, byte, char,
short, long y double arrays, los métodos de retorno/creación de arrays JNI y las excepciones ART
siguen pendientes. La DSO es sintética ARM64; esto no prueba compatibilidad general con `.so`, ART,
Bionic ni apps completas.

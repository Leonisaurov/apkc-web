# §527 — JNI muta `long[]` sin perder los 64 bits

El guest Go añade `NewLongArray`, `Get/ReleaseLongArrayElements`, `Get/SetLongArrayRegion` y soporte
de `long[]` para `Get/ReleasePrimitiveArrayCritical`. Los valores se copian como palabras little-
endian de 64 bits. `JNI_ABORT` descarta los cambios del buffer; `JNI_COMMIT` y el modo normal los
copian al arreglo. Las longitudes y los índices negativos se interpretan como `jint` con signo.
El puente DEX mantiene la identidad de cada `long[]` y copia de vuelta los cambios hechos por JNI.

La prueba directa cubre bits sobre el límite de 32 bits, valores negativos, longitud, elementos,
regiones, `JNI_ABORT`, `JNI_COMMIT`, acceso crítico, referencias local/global, tipo incorrecto y
rango inválido. La APK fixture contiene una DSO ARM64 que recibe `{4,1099511627786,2}`, suma 7 al
índice 1 mediante instrucciones de 64 bits y devuelve `1099511627793`; DEX imprime ese retorno y
vuelve a leer el mismo valor del arreglo.

## Comprobaciones reproducibles

Desde `/workspace/apkc-web`:

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-long-array-64.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
go test ./nativearm64 -run '^TestGuestJNILongArrayElementsRegionsAndCritical$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNILongArrayElementsRegionsAndCritical$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-jni-long-array.wasm .
```

Las cuatro pruebas focales pasan. El banco `studio/prueba-pestana.js` también corre la APK mediante
el worker Go/WASM en Chromium; la salida contiene `1099511627793` en ambas posiciones finales. La
corrida completa termina **270 comprobaciones bien, 0 mal**, con 588 solicitudes del mismo origen y
cero WebSockets.

```sh
cd /workspace/apkc-web
source /workspace/.cache/apkc-env/env.sh
PREFIX=/tmp/apkc-jni-long-array-64bit-runtime \
APKC_WASM=/tmp/apkc-jni-long-array.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-jni-long-array-64.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2","1","1","1","2","2","1","2","2","39","39","39","1","2","1","127","-128","17","17","1099511627793","1099511627793"],"biblioteca":"libnative_long_array_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y límites

- APK fixture: 8.208 bytes; SHA-256 `1412e24cf0a2ed3f5909c02805abe086ad451005e249b91ef52cb448ae12fb3f`.
- DSO `libnative_long_array_fixture.so`: SHA-256
  `8500b0d9eb1d15968066ca4bd6165ba50f1151f20dfbe06bc33fb4cb070f059b`.
- WASM de producción: 20.026.189 bytes; SHA-256
  `998a3b872c3e35dd25b6366cdb84fde655bb2ecad2794babf6e25c19f6a345c9`.

La integración cubre los argumentos `int[]` y `long[]`; todavía faltan los argumentos JNI
`boolean[]`, `char[]`, `short[]` y `double[]`, además de arrays creados/devueltos por métodos nativos
y las excepciones ART. La DSO ARM64 es sintética y no prueba Bionic completo, otras ABIs ni una app
real completa.

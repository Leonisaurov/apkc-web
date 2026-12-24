# §528 — JNI comparte `boolean[]` y normaliza sus valores

El guest añade los slots `NewBooleanArray`, `Get/ReleaseBooleanArrayElements` y
`Get/SetBooleanArrayRegion`; `Get/ReleasePrimitiveArrayCritical` también sirve para `boolean[]`.
El descriptor `[Z` conserva su identidad y se valida por separado de `[B`, aunque ambos usan el
elemento JNI de un byte. Todo valor distinto de cero que cruza desde JNI se normaliza a
`JNI_TRUE` (`1`); cero queda como `JNI_FALSE` (`0`). El puente DEX copia el resultado normalizado
al arreglo original.

La prueba directa cubre longitud, elementos, `JNI_ABORT`, `JNI_COMMIT`, regiones, normalización,
acceso crítico, referencias local/global, rechazo de `byte[]` como `boolean[]` y viceversa, y
longitud negativa. La fixture APK crea `{false,false,true}`; la DSO ARM64 lee el tercer elemento,
escribe ese `true` en el primero y devuelve `1`. DEX imprime el retorno `1` y confirma que
`booleanValues[0]` también es `true`.

## Comprobaciones reproducibles

Desde `/workspace/apkc-web`:

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-boolean-array.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
go test ./nativearm64 -run '^TestGuestJNIBooleanArrayElementsRegionsAndCritical$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNIBooleanArrayElementsRegionsAndCritical$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-jni-boolean-array.wasm .
```

Las cuatro pruebas focales pasan en Go nativo y WASM/Node. Chromium ejecuta la APK mediante el
worker WASM y `studio/prueba-pestana.js` completa sus 270 comprobaciones bien, 0 mal; registró 602 solicitudes del mismo origen y cero WebSockets.

```sh
cd /workspace/apkc-web
source /workspace/.cache/apkc-env/env.sh
PREFIX=/tmp/apkc-jni-boolean-array-runtime \
APKC_WASM=/tmp/apkc-jni-boolean-array.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-jni-boolean-array.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2","1","1","1","2","2","1","2","2","39","39","39","1","2","1","127","-128","17","17","1099511627793","1099511627793","1","1"],"biblioteca":"libnative_boolean_array_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y límites

- APK fixture: 8.843 bytes; SHA-256 `acd8ec1a83a6cb4039d9f297056489bc6a51911413c692f59dc312029c8ae838`.
- DSO `libnative_boolean_array_fixture.so`: SHA-256
  `a39fab788fc56ea57f7def5ceb01aa1f806af68b6d5ebeadb0a99a4f0174b1f3`.
- WASM de producción: 20.049.778 bytes; SHA-256
  `74b14156d3f79e32444215f68b37980a4576e102e2ff296579bacd8189ff4a04`.

El puente DEX ahora cubre `boolean[]`, `byte[]`, `float[]`, `int[]` y `long[]`. Faltan
`char[]`, `short[]` y `double[]`, además de arrays creados/devueltos por métodos JNI y excepciones
ART. La DSO es sintética ARM64 y no demuestra Bionic completo, otras ABIs ni apps completas.

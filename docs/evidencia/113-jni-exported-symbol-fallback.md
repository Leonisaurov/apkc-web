# §512 — Una APK llama un símbolo JNI exportado sin `JNI_OnLoad`

Fecha: 2026-12-02 (hora de Ciudad de México).

El camino previo solo resolvía `ACC_NATIVE` cuando `JNI_OnLoad` ejecutaba `RegisterNatives`. Este
corte añade el fallback estándar `Java_<clase>_<método>` en Go: primero prueba el símbolo largo con
los descriptores de parámetros para métodos sobrecargados, y después el corto cuando la clase tiene
como máximo un native con ese nombre. El guest indexa los símbolos `Java_*` exportados al cargar la
DSO y cachea resoluciones válidas; cargar otra biblioteca invalida la caché para que una colisión
nueva no quede oculta. Si más de una DSO cargada exporta el mismo candidato, el preview lo rechaza
en vez de escoger por orden accidental. Los métodos registrados por `JNI_OnLoad` conservan prioridad.

La fixture se genera desde Go. Su ELF64 `ET_DYN` AArch64 mide 4.672 bytes y exporta un `FUNC`
`GLOBAL DEFAULT`; no contiene `JNI_OnLoad` ni tablas de relocación. El cuerpo ARM64 es
`mov w0, #42; ret`. La APK añade `classes.dex` compilado por el compilador Go, una actividad que
ejecuta `System.loadLibrary("native_symbol_fixture")` y `NativeBridge.ping()` como `ACC_NATIVE`, y
`lib/arm64-v8a/libnative_symbol_fixture.so`. El DEX imprime `42` al recibir el retorno. Una segunda
fixture llama un método sobrecargado y verifica el símbolo largo `Java_prueba_Nativo_ping__I`.

## Reproducción

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web
sh tools/materializar-emulador.sh
cd apkc
APKC_NATIVE_SYMBOL_FIXTURE_DIR=/tmp/apkc-native-symbol-fixtures \
  go test . -run '^TestNativeDispatchResolvesJavaExportWithoutJNIOnLoad$' -count=1
sha256sum /tmp/apkc-native-symbol-fixtures/short.so /tmp/apkc-native-symbol-fixtures/overload.so
readelf -h -Ws /tmp/apkc-native-symbol-fixtures/short.so
APKC_NATIVE_SYMBOL_APK_FIXTURE_OUT=/tmp/apkc-browser-jni-symbol.apk \
  go test . -run '^TestDexLoadLibraryYDespachaExportJavaSinJNIOnLoad$' -count=1
go run . preview /tmp/apkc-browser-jni-symbol.apk
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -run '^TestDexLoadLibraryYDespachaExportJavaSinJNIOnLoad$' \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-jni-symbol.wasm .
cd ..
sh tools/correr.sh -- env \
  APKC_WASM=/tmp/apkc-jni-symbol.wasm \
  APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
  APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
  APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-symbol.apk \
  APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["42"],"biblioteca":"libnative_symbol_fixture.so"}' \
  KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
  ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
  CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Resultado

`go test` pasa la llamada directa y la APK completa en Go nativo; `go run apkc preview` publica la
actividad `prueba.nativefixture.NativeActivity`, registra la biblioteca como cargada y captura
`println: 42`. El inventario ELF informa `machine=183 (AArch64)` y el único símbolo exportado es
`Java_prueba_nativefixture_NativeBridge_ping`. El test Go/WASM corre la APK fixture bajo Node. El test de Chromium abre esa APK desde OPFS y la
ejecuta en el worker Go/WASM aislado: **270 comprobaciones bien, 0 mal**, incluida la actividad y
el `println: 42` del nativo. El gate mantiene 0 peticiones fuera del origen.

El binario WASM medido pesa 19.515.595 bytes (SHA-256
`631d565f055e7726f998f72d2f7071ff743186f4d12f75ed7db342005676baad`). El service worker entrega
4.860.485 bytes comprimidos. La APK fixture pesa 1.847 bytes y su SHA-256 es
`1950f9769672b034942f5cd5a7955ace7f9554ed89f0480402542857e206990e`. La DSO corta pesa 4.672 bytes,
SHA-256 `7f86c66619ac924af5abe0ca01c26f4259c4d2eeca9f5b320f25f74ce3019e96`; la larga pesa 4.672,
SHA-256 `1d616685867e95b0bd8533c7f9fa7e616321ccdf4d729a515e31f405d919a5e9`.
La búsqueda ya cacheada mide `53.71 ns/op`, `0 B/op` y `0 allocs/op` en Go 1.24, linux/amd64,
AMD EPYC 9V45 (`BenchmarkResolveJavaNativeMethodCached`).

La suite completa `go test ./nativearm64 . -count=1` no cierra en este entorno: seis pruebas del
paquete raíz requieren fixtures que no están preparados (`android-stub-34-full.jar`, APK F-Droid y
`preview-post.json`). El paquete `nativearm64` completo y las pruebas enfocadas de este cambio pasan.

**Alcance:** prueba un ELF fixture sintético y una JNI estática que devuelve un entero; también prueba
la selección de símbolo largo en un overload. No establece ejecución de objetos JNI, llamadas de
instancia, dependencias Bionic transitivas, Godot, Termux, Compose ni compatibilidad general de
`.so`. `JNI_OnLoad`/`RegisterNatives` conserva su ruta independiente, medida en §511.

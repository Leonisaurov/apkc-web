# §514 — Carga de dependencias `DT_NEEDED` entre bibliotecas ARM64

Fecha: 2026-12-02 (hora de Ciudad de México).

El guest Go carga ahora la clausura de dependencias `DT_NEEDED` de una DSO desde
`lib/arm64-v8a/` de la APK. Resuelve cada nombre de forma exacta, rechaza nombres con separadores y
basenames duplicados, detecta ciclos y prepara todas las imágenes antes de mapearlas. Al reubicar
una DSO, busca símbolos exportados solo dentro de su grafo de dependencias o en los stubs Go
explícitos; un símbolo sin proveedor o con varios proveedores se rechaza. Los constructores corren
primero en las dependencias; `JNI_OnLoad` se invoca para la biblioteca solicitada por Java.

La CPU Go también soporta `LDR` literal de 32 y 64 bits, `LDRSW` literal y trata `PRFM` como una
pista sin efecto. Una fixture compila un método `ACC_NATIVE` de DEX que carga una DSO consumidora;
su ELF contiene `DT_NEEDED=libnative_provider_fixture.so` y una relocación
`R_AARCH64_JUMP_SLOT` para `native_provider_answer`. El símbolo exportado llama a código ARM64 de la
DSO proveedora, que devuelve `42`.

## Reproducción

```sh
source /workspace/.cache/apkc-env/env.sh
export HOME=/workspace/.userhome
cd /workspace/apkc-web
sh tools/materializar-emulador.sh
cd apkc

APKC_NATIVE_DEPENDENCY_APK_FIXTURE_OUT=/tmp/apkc-browser-jni-needed.apk \
  go test -run '^(TestDexLoadLibraryResuelveDependenciaDTNeededDeAPK|TestGuestDependencyLoadRejectsMissingLibraryAndSymbol|TestAPKNativeLibraryResolverRejectsDuplicateBasenames)$' -count=1 .
go test ./nativearm64 -count=1

GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -run '^(TestDexLoadLibraryResuelveDependenciaDTNeededDeAPK|TestGuestDependencyLoadRejectsMissingLibraryAndSymbol|TestAPKNativeLibraryResolverRejectsDuplicateBasenames)$' \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 .

APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  go test -run '^TestDexLoadLibraryYDespachaMetodoNativoDeAPK$' -count=1 .
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -run '^TestDexLoadLibraryYDespachaMetodoNativoDeAPK$' \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 .

go run . preview /tmp/apkc-browser-jni-needed.apk
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-needed-final.wasm .

cd ..
APKC_WASM=/tmp/apkc-jni-needed-final.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-needed.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["42"],"biblioteca":"libnative_consumer_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium \
node studio/prueba-pestana.js
```

La suite Go amplia, con las seis pruebas que requieren `APKC_STUB_JAR`, `APK_FDROID` o
`preview-post.json` ausentes excluidas, terminó `ok github.com/ajinasokan/apkc 119.514s`; el
paquete `nativearm64` también pasó. Las pruebas focales de la fixture transitoria pasaron en Go
nativo y Go/WASM/Node. La DSO AndroidX ARM64 existente también pasó ambas rutas y devolvió sus
resultados de conic `2` y `1.6`.

`apkc preview` carga las dos DSO de la APK y captura `42`. La prueba completa de Studio en Chromium
pasó **270 comprobaciones, 0 fallos**: el worker Go/WASM ejecutó la APK fixture con
`crossOriginIsolated=true`, salida `["42"]` y `libnative_consumer_fixture.so` en estado `cargada`.
Se contaron 544 solicitudes, todas del mismo origen, y cero WebSockets. El service worker sirvió
WASM comprimido de 4.883.700 bytes, SHA-256
`f081e4d89b6d0727d5af5aef07ad1851acaeef7ee95c231b52bdc105fa8bea48`.

El WASM mide 19.624.902 bytes, SHA-256
`76b242c7f68d4e8304899061dc9f5df1129228e7dc923931b7c4b86e97e094b4`. La APK fixture mide 2.389
bytes, SHA-256 `daecb3a2220365fbb1edd2fc4ad46e4ab89048bc5c8b1eb31b3f9d6dcaa08879`. La DSO consumidora
mide 5.568 bytes, SHA-256 `201547970ea788d644931555c0844a7804d3433887fc353723358b0d2d2cbe01`; la proveedora
mide 4.928 bytes, SHA-256 `19277521d99040a68678cbd74131d3e1d5fb90a3693031a49616449949fdf040`.

**Límites:** es un linker ARM64 parcial para ELF con `.dynsym`, `.dynstr` y tablas `SHT_RELA` que el
loader actual reconoce. No aplica APS2/RELR, TLS, namespaces ni versiones de símbolos de Bionic;
los nombres de bibliotecas de sistema solo se omiten para una lista explícita y sus imports necesitan
un stub Go. No prueba una app Compose completa, ART, Godot, juegos, Termux ni ABI distintas. Si un
constructor o `JNI_OnLoad` falla después de mapear y ejecutar código nativo, esos efectos no se
pueden deshacer con seguridad.

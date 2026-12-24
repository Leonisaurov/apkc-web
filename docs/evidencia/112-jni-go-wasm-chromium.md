# §511 — La ruta JNI AndroidX ejecuta dentro de Chromium Go/WASM

Fecha: 2026-12-02 (hora de Ciudad de México).

La DSO ARM64 AndroidX que ya se medía bajo Node ahora se ejecuta desde una APK fixture en el
Chromium real que conduce Studio. La APK tiene un `classes.dex` emitido por el compilador Go, un
manifest binary XML, una actividad que llama el método nativo y `lib/arm64-v8a/libandroidx.graphics.path.so`.
La DSO procede de `navigation-fixture.apk` (SHA-256
`fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`); su SHA-256 es
`41e9a793c43a0f4fddb19e33f346bace464f30f888ba7b9eaf96294ea115bfb6`.

El test Go `TestDexLoadLibraryYDespachaMetodoNativoDeAPK` genera opcionalmente
`/tmp/apkc-browser-native.apk` cuando se define `APKC_NATIVE_APK_FIXTURE_OUT`. `studio/prueba-pestana.js`
acepta el parámetro opcional `APK_FIXTURE_NATIVE`, escribe la APK en OPFS y la pasa por
`previsualizarLoCompilado`, que despacha `apkc preview` al worker Go/WASM. El test comprueba actividad,
salida, estado de carga JNI y aislamiento del navegador.

**Medición:** `apkc preview` en Go nativo y el preview Go/WASM bajo Chromium producen los mismos
`println`: `2` y `1.6`. Chromium informa actividad `androidx.graphics.path.ConicActivity`, sin error,
y `intentosNativos` con `libandroidx.graphics.path.so` en estado `cargada`. La ejecución publicada por
el navegador está aislada (`crossOriginIsolated`), lee la APK desde OPFS y corre en el worker que ya
usa la página. El gate completo pasó **270 comprobaciones bien, 0 mal**. El WASM probado mide
19.507.370 bytes, SHA-256
`496b02f118e15116e71a8e4985a5c920acef6b5e489d360eb2f22025e75aeeea`; el service worker sirvió su
forma gzip de 4.857.554 bytes con el hash del manifiesto coincidente.

Comandos de reproducción en el entorno preparado:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web
sh tools/materializar-emulador.sh
cd apkc
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_NATIVE_APK_FIXTURE_OUT=/tmp/apkc-browser-native.apk \
  go test . -run '^TestDexLoadLibraryYDespachaMetodoNativoDeAPK$' -count=1
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  go run . preview /tmp/apkc-browser-native.apk
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-preview-native-final.wasm .
cd ..
sh tools/correr.sh -- env \
  APKC_WASM=/tmp/apkc-preview-native-final.wasm \
  APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
  APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
  APK_FIXTURE_NATIVE=/tmp/apkc-browser-native.apk \
  KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
  ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
  CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

El APK fixture generado mide 6.273 bytes, SHA-256
`23dbe486900e6f2d6d923bdc25d63ad771a29772b42c28ce1eaf10017e807555`. El gate general conserva
además sus plantillas `hola` y `traducido` (§510).

**Alcance:** esto prueba una DSO AndroidX real dentro del navegador, desde APK/DEX hasta JNI y retorno
al intérprete. La actividad y el DEX son de prueba; no es una app AndroidX/Compose completa ni
ejecución ART. Siguen fuera dependencias Bionic transitivas, objetos y strings JNI generales,
`double`, argumentos AAPCS64 en stack, ELF sin section headers, APS2/RELR, otros ABI, Godot y Termux.
Una llamada Chromium no convierte este subconjunto en compatibilidad nativa general.

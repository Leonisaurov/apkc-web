# §515 — `JNI_OnLoad` de Glide WebP ARM64 real en Go/WASM

Fecha: 2026-12-02 (hora de Ciudad de México).

La biblioteca `libglide-webp.so` se extrajo de
`/workspace/.cache/apkc-env/fixtures/watch-base-runtime.apk` (5.356.058 bytes, SHA-256
`cf6840512ff4394d4d58b59cfaad3733c4f802525308e96707bdf1dd83e7db81`). La DSO mide 321.880 bytes,
SHA-256 `5b25b645a55841e9b8193e2a160568235316daee0864ce21d4d44211a72d6cad`; coincide con la
biblioteca ARM64 medida desde el AAB y su split en §498. `readelf -d` confirma seis dependencias de
sistema (`liblog.so`, `libjnigraphics.so`, `libdl.so`, `libc.so`, `libm.so`, `libstdc++.so`) y un
`.init_array` de 32 bytes.

El guest ahora reconoce `libstdc++.so`, implementa las claves `pthread_key_create/delete`,
`pthread_getspecific` y `pthread_setspecific` con un límite de 1.024 claves y reutilización tras
eliminar; ese estado solo representa el único hilo invitado. Referencias JNI globales sobreviven
los frames locales y se liberan con `DeleteGlobalRef`; `GetMethodID` y `GetStaticMethodID` generan
handles estables. La CPU ARM64 Go ejecuta `CSEL`, `CSINC`, `CSINV`, `CSNEG` y el alias `CSET` que
usa esta DSO. Imports conocidos que aún no tienen semántica se enlazan a un trap que falla con el
nombre exacto si el código los llama; imports desconocidos siguen rechazando la carga.

Una prueba genera una APK mínima con manifest y DEX propios, empaqueta la DSO extraída y ejecuta
`System.loadLibrary("glide-webp")`. El guest corre los constructores y `JNI_OnLoad` (versión
`0x00010004`); `RegisterNatives` registra 10 métodos, incluido
`WebpBitmapFactory.nativeDecodeByteArray`. La captura DEX posterior es `JNI_OK`. La APK mide
157.272 bytes y su SHA-256 es
`9af80bfa2f008d780bd22a565fa82c58c9a7ed4129ede6f7f66bd0292bfa877a`.

La prueba focal de esta APK pasa en Go nativo y Go/WASM/Node. La suite Go amplia también pasó en
130.363 s con seis pruebas que requieren `APKC_STUB_JAR`, `APK_FDROID` o `preview-post.json`
ausentes excluidas. Studio en Chromium pasó **270 comprobaciones, 0 fallos**: el worker aislado
cargó la DSO desde OPFS y capturó `JNI_OK`; registró 601 solicitudes locales y cero WebSockets.
El WASM mide 19.661.239 bytes, SHA-256
`22297be9dc18be8c7b05f1fce65d3042fd833ca19fd0bbd6dd85c3e5d653d1d1`. El recurso comprimido
`apkc.wasm.gz` servido por el service worker mide 4.889.623 bytes, SHA-256
`7751b9f92f8c10b08a0dd86a9f01433f7e7e8517a88839090a25ad4d3811eaa5`.

## Reproducción

```sh
source /workspace/.cache/apkc-env/env.sh
export HOME=/workspace/.userhome
cd /workspace/apkc-web
mkdir -p /tmp/apkc-native
unzip -p /workspace/.cache/apkc-env/fixtures/watch-base-runtime.apk \
  lib/arm64-v8a/libglide-webp.so > /workspace/.cache/apkc-web/nativeprobe/libglide-webp.so
unzip -p /workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
  lib/arm64-v8a/libandroidx.graphics.path.so > /workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so
cd apkc
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libglide-webp.so \
APKC_NATIVE_GLIDE_WEBP_APK_OUT=/tmp/apkc-browser-jni-glide.apk \
  go test -run '^TestDexLoadRealGlideWebpRegistersJNIFromAPK$' -count=1 -v .

APKC_NATIVE_GLIDE_WEBP_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libglide-webp.so \
  GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -run '^TestDexLoadRealGlideWebpRegistersJNIFromAPK$' \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 .

unset APK_FDROID APKC_STUB_JAR
APKC_COMPOSE_APK=/workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libglide-webp.so \
go test ./... \
  -skip='^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$' -count=1

GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-glide-jni-final.wasm .
cd ..
APKC_WASM=/tmp/apkc-glide-jni-final.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-glide.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["JNI_OK"],"biblioteca":"libglide-webp.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium \
node studio/prueba-pestana.js
```

## Límite demostrado

La prueba carga e inicializa una DSO extraída de una APK real, pero usa un APK y un DEX de
verificación; no ejecuta la app Watch completa ni invoca la decodificación WebP. `pthread_create`,
`AndroidBitmap_*`, `dl_iterate_phdr`, streams y otros imports conocidos quedan como traps hasta
implementar sus APIs; no hay scheduler concurrente, destrucción de claves por salida de hilo, ART,
Bionic completo, ni dibujo del bitmap decodificado. No es una afirmación de compatibilidad completa
de Glide, Compose, Watch, juegos, Termux ni otras ABI.

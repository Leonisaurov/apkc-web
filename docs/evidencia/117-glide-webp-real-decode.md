# §516 — decodificación WebP con Glide ARM64 real en Go/WASM

Fecha: 2026-12-02 (hora de Ciudad de México).

## Resultado

Se amplió la prueba de §515 para llamar el método JNI registrado
`WebpBitmapFactory.nativeDecodeByteArray([BIILandroid/graphics/BitmapFactory$Options;F[B)Landroid/graphics/Bitmap;`
desde DEX. La entrada es un `byte[]` de 36 bytes con una imagen WebP lossless de 2×2; la DSO
`libglide-webp.so` se extrae de `watch-base-runtime.apk` y mide 321.880 bytes, SHA-256
`5b25b645a55841e9b8193e2a160568235316daee0864ce21d4d44211a72d6cad`. La imagen independiente de
la prueba tiene SHA-256 `c9dc1a52108d95533724a1fd89eb3053c65caa466f37e463d1e3540b873d4a07`.

La llamada ejecuta código de esa DSO dentro del guest Go ARM64. Para esta ruta se añadieron los
opcodes SIMD observados en la ejecución (DUP desde GPR, min/max por lane y reducción, MOVI), `NOP`,
acceso JNI a `byte[]`, los imports libc/pthread que Glide alcanza y las llamadas JNI/NDK usadas para
crear, describir, bloquear y desbloquear el bitmap. El objeto devuelto vuelve al intérprete como una
referencia Dalvik `Bitmap`, conservando el almacenamiento de píxeles invitado. El DEX lee desde ese
objeto `getWidth()`, `getHeight()`, `getRowBytes()` y `getPixel(0,0)` y compara el color con
`0xffff0000`.

Para que el fixture represente código Java compilado, el emisor ahora genera `new byte[]`,
`baload`/`bastore` y su efecto sobre los marcos JVM; el puente JNI interpreta el registro Dalvik
cero como `null` para parámetros de referencia. La actividad de fixture construye los 36 bytes en
Java y llama al mismo método que recibe el array desde Go en la aserción de píxeles.

El test obtuvo una Bitmap de 2×2, stride 8, y comprobó sus 16 bytes exactamente:
`ff0000ffff0000ffff0000ffff0000ff` (cuatro píxeles RGBA `[255,0,0,255]`). Esto valida la
decodificación del contenido y la escritura de píxeles por JNI/AndroidBitmap; no solo `JNI_OnLoad`.
La APK de prueba, que ejecuta la misma llamada desde `NativeActivity.onCreate`, mide 158.037 bytes
y su SHA-256 es `07e1747857488b940518195fba42e143c0b8445dd4f34528b9506c89e40d00dc`.

## Comprobaciones

`TestDexLoadRealGlideWebpDecodesByteArray` pasa en Go nativo y en Go/WASM con Node. Los tests
focales de `nativearm64` pasan también en ambos targets, incluida la lectura/escritura RGBA con
coordenadas acotadas. El ejecutable completo WASM mide 19.759.145 bytes, SHA-256
`dbd2cc6fd99c3c7c4947a1b2792c4e3418a5dbc4f2d0d7b70bcc631da35a98a8`. Studio en Chromium terminó
**270 comprobaciones, 0 fallos** con esta APK: el worker aislado cargó la DSO, decodificó el WebP y
el DEX imprimió `DECODE_OK`; la sesión registró 602 peticiones del origen y cero WebSockets. El
WASM comprimido servido por el worker midió 4.916.275 bytes, SHA-256
`521dacedaa9b9e6ee0fb16c25327ba3db42abd648deae042147de4afc7000e4c`. La suite amplia pasa si
se omiten únicamente seis pruebas que necesitan archivos ausentes; la corrida sin exclusiones
falla por esos mismos archivos.

```sh
source /workspace/.cache/apkc-env/env.sh
export HOME=/workspace/.userhome
cd /workspace/apkc-web
sh tools/materializar-emulador.sh
cd apkc

APKC_NATIVE_GLIDE_WEBP_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libglide-webp.so \
APKC_NATIVE_GLIDE_WEBP_APK_OUT=/tmp/apkc-browser-glide-decode.apk \
  go test -run '^TestDexLoadRealGlideWebpDecodesByteArray$' -count=1 -v .

GOOS=js GOARCH=wasm CGO_ENABLED=0 \
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libglide-webp.so \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexLoadRealGlideWebpDecodesByteArray$' -count=1 -v .

GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-glide-decode.wasm .

cd /workspace/apkc-web
APKC_WASM=/tmp/apkc-glide-decode.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-glide-decode.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["DECODE_OK"],"biblioteca":"libglide-webp.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium \
  node studio/prueba-pestana.js

cd /workspace/apkc-web/apkc
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libglide-webp.so \
  go test ./... -count=1 -skip='^(TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto|TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$'
```

La corrida amplia termina `ok github.com/ajinasokan/apkc 122.490s` y `ok
github.com/ajinasokan/apkc/nativearm64 0.028s`. Las tres pruebas de Compose requieren `APK_FDROID`
y `preview-post.json`; otras tres requieren
`~/.cache/apkc-web/androidjar/android-stub-34-full.jar`.

## Límite

La DSO es real, pero la prueba la invoca desde una APK/Dex de fixture mínima y solo cubre esta
variante de Glide y este WebP. No demuestra que Watch, F-Droid, Compose, Termux, Godot ni otra app
completa ejecute; tampoco cubre formatos arbitrarios, todas las funciones JNI/AndroidBitmap,
Bionic general, concurrencia real, ART ni otras ABI. Chromium prueba este caso de DEX/DSO, no el
arranque de la app Watch completa. La suite sin exclusiones queda
condicionada a los seis archivos que faltan en este entorno (`android-stub-34-full.jar`,
`APK_FDROID` y `fase-d-evidencia/preview-post.json`).

# §517 — Bitmap nativa de Glide conectada al ImageView del preview

Fecha de medición: 2026-12-02. La APK fixture incorpora la `libglide-webp.so` ARM64 extraída de
`watch-base-runtime.apk` y una actividad DEX mínima. En `onCreate`, la actividad infla un layout XML,
obtiene el `ImageView` por id, decodifica por JNI un WebP lossless de 2×2 y llama
`ImageView.setImageBitmap`. El preview conserva el `GuestBitmap` por identidad de vista y publica su
cuadrícula RGBA en `nodoVista.imagen`; el presupuesto de salida queda limitado a 4096 píxeles.

La prueba `TestDexLoadRealGlideWebpDecodesByteArray` verifica el retorno JNI y luego procesa la APK
completa con `modeloVistaDeAPK`. En ambos casos los 16 bytes son cuatro píxeles rojos opacos. El mismo
test pasa en Go nativo y Go/WASM con Node. Chromium ejecuta la APK desde OPFS en el worker WASM y
comprueba actividad, salida `DECODE_OK`, DSO cargada, `idRef=0x7f030000`, dimensiones 2×2 y los cuatro
valores `#ff0000ff`. `pintarModelo` dibuja el `ImageView` cuando también es la raíz del árbol; una
lectura del canvas contó 128.880 píxeles opacos rojos. La prueba completa `studio/prueba-pestana.js`
terminó con 270 comprobaciones correctas y cero fallos, 593 peticiones del mismo origen y cero
WebSockets. La prueba adicional de dimensiones cubre imágenes cuadradas y panorámicas y asegura
que la cuadrícula no supere 4096 muestras.

Artefactos de esta corrida:

- APK fixture: 158.972 bytes, SHA-256 `ecadfbf1adc5f9fd27da797a7ac244b138cf3f567d2b8043f6931e68e1823d46`.
- DSO ARM64: 321.880 bytes, SHA-256 `5b25b645a55841e9b8193e2a160568235316daee0864ce21d4d44211a72d6cad`.
- WebP de entrada: 36 bytes, SHA-256 `c9dc1a52108d95533724a1fd89eb3053c65caa466f37e463d1e3540b873d4a07`.
- WASM de producción: 19.795.303 bytes, SHA-256 `df1487b82c57eee9c758b0c37c690db8c7ef8fa22e58d5cdbaa8f3509a127532`.
- WASM comprimido servido en Chromium: 4.919.089 bytes, SHA-256 `79859bfcd0c11372f0f19ffff4a0755b5ddca76dc0e36ee69dc2da0b5d3332e5`.

## Reproducción

```sh
source /workspace/.cache/apkc-env/env.sh
export HOME=/workspace/.userhome
cd /workspace/apkc-web
sh tools/materializar-emulador.sh
cd apkc

APKC_NATIVE_GLIDE_WEBP_FIXTURE=/tmp/apkc-native/libglide-webp.so \
APKC_NATIVE_GLIDE_WEBP_APK_OUT=/tmp/apkc-browser-glide-imageview.apk \
  go test -run '^(TestDexLoadRealGlideWebpDecodesByteArray|TestDimensionesMuestreoImagenRespetanElPresupuesto)$' -count=1 -v .

GOOS=js GOARCH=wasm CGO_ENABLED=0 \
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/tmp/apkc-native/libglide-webp.so \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^(TestDexLoadRealGlideWebpDecodesByteArray|TestDimensionesMuestreoImagenRespetanElPresupuesto)$' -count=1 -v .

GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -o /tmp/apkc-glide-imageview.wasm .

cd /workspace/apkc-web
APKC_WASM=/tmp/apkc-glide-imageview.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-glide-imageview.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["DECODE_OK"],"biblioteca":"libglide-webp.so","imagen":{"idRef":"0x7f030000","ancho":2,"alto":2,"pixeles":["#ff0000ff","#ff0000ff","#ff0000ff","#ff0000ff"]}}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium \
  node studio/prueba-pestana.js

cd /workspace/apkc-web/apkc
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/tmp/apkc-native/libglide-webp.so \
  go test ./... -count=1 \
  -skip='^(TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto|TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$'
```

Las pruebas focales de Glide y del límite de muestreo pasaron en Go nativo y WASM/Node. La suite Go
amplia terminó `ok github.com/ajinasokan/apkc 125.665s` y `ok github.com/ajinasokan/apkc/nativearm64 0.033s`, con seis
pruebas externas omitidas. Requieren `APK_FDROID`, `.cache/apkc-web/fase-d-evidencia/preview-post.json`
o `.cache/apkc-web/androidjar/android-stub-34-full.jar`.

## Límite

Esto prueba una ruta de Glide, un WebP y un `ImageView` en una APK fixture mínima. No afirma que la
app Watch completa, cualquier drawable, cualquier Bitmap, Compose, Godot, Termux, ART ni Bionic
general funcionen. El guest sigue limitado a ARM64 y a sus imports y APIs modelados.

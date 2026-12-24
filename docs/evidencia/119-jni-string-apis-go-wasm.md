# §518 — funciones JNI para strings en ARM64/Go/WASM

Fecha de medición: 2026-12-02. `nativearm64.Guest` ahora representa strings Java como unidades
UTF-16 detrás de referencias JNI. Implementa `NewString`, `NewStringUTF`, `GetStringLength`,
`GetStringUTFLength`, `GetStringChars`, `ReleaseStringChars`, `GetStringUTFChars` y
`ReleaseStringUTFChars`. El codec acepta el modified UTF-8 de JNI, incluido NUL como `C0 80` y
pares sustitutos codificados por separado; rechaza secuencias mal formadas y codificaciones
overlong. Las vistas de caracteres se copian al heap acotado del guest, reportan `isCopy=JNI_TRUE`
y se liberan contra la misma identidad de string.

El puente DEX convierte `const-string` y objetos `java.lang.String` en referencias guest con
identidad estable durante la llamada nativa. Un `jstring` que retorna del guest vuelve como objeto
String Dalvik. La prueba unitaria incluye `A`, NUL, `é` y `😀`: son cinco unidades UTF-16 y once
bytes modified-UTF-8; prueba ambos constructores, ambas vistas de caracteres, las longitudes y los
rechazos de entrada malformada.

La APK fixture añade un DEX y `lib/arm64-v8a/libnative_string_length.so`. Su método nativo lee la
tabla `JNIEnv` y llama a `GetStringUTFLength` (slot 168); el DEX imprime `7` para `Hola ñ` y `0` para
null. Los tests de puente, el fixture `.so`/DEX y `nativearm64` pasan en Go nativo y
Go/WASM/Node. Chromium ejecuta la APK fixture desde OPFS en el worker WASM, informa la DSO cargada,
la actividad `prueba.nativefixture.NativeActivity` y la salida `7`, `0`. La batería completa de la
pestaña termina con 270 comprobaciones correctas, cero fallos, 573 peticiones del mismo origen y
cero WebSockets.

La suite Go amplia termina `ok github.com/ajinasokan/apkc 127.315s` y
`ok github.com/ajinasokan/apkc/nativearm64 0.030s`, excluyendo seis pruebas que requieren
`APK_FDROID`, `APKC_STUB_JAR` o `preview-post.json`. El WASM de producción mide 19.833.194 bytes.
El archivo comprimido servido al worker mide 4.927.605 bytes y SHA-256
`51d10c4f296da901519c5cecb3c96f4d9d71c75b73eadc9bcf1ed106ff431ac7`.

## Reproducción

```sh
source /workspace/.cache/apkc-env/env.sh
export HOME=/workspace/.userhome
mkdir -p "$HOME/.cache"
cd /workspace/apkc-web
sh tools/materializar-emulador.sh
cd apkc

go test ./nativearm64 -run '^TestGuestJNIStringFunctionsRoundTripModifiedUTF8AndUTF16$' -count=1 -v
go test -run '^(TestTextoDeStringJNIConservaNullYContenidoDalvik|TestDexNativoStringDevuelveElMismoObjetoDalvik|TestDexNativoStringConsultaLongitudUTF8PorTablaJNI)$' -count=1 -v .

APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-browser-jni-string.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 -v .

GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIStringFunctionsRoundTripModifiedUTF8AndUTF16$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^(TestTextoDeStringJNIConservaNullYContenidoDalvik|TestDexNativoStringDevuelveElMismoObjetoDalvik|TestDexNativoStringConsultaLongitudUTF8PorTablaJNI)$' -count=1 -v .

GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-glide-imageview.wasm .
cd /workspace/apkc-web
APKC_WASM=/tmp/apkc-glide-imageview.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-string.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0"],"biblioteca":"libnative_string_length.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium \
  node studio/prueba-pestana.js

cd /workspace/apkc-web/apkc
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libglide-webp.so \
  go test ./... -count=1 \
  -skip='^(TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto|TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$'
```

Hashes de los artefactos de esta corrida:

- APK fixture: 1.895 bytes; SHA-256 `0172849e557f9ea5daaf28a4d88045bd605d54c0ddb4b0f7db051a5cfcb8f25c`.
- `.so` ARM64 fixture: SHA-256 `81c02e568cada5a4d6f3309a9a2a780ed17d1318e7d389ef0bfcf464d4e1f886`.
- WASM de producción: 19.833.194 bytes; SHA-256 `d52203cfc08af4556b137585aa3b8f6a8f316c86f8bf5f65a624e6a855ab4290`.
- WASM comprimido servido en Chromium: 4.927.605 bytes; SHA-256 `51d10c4f296da901519c5cecb3c96f4d9d71c75b73eadc9bcf1ed106ff431ac7`.

## Límite

Esto prueba ocho funciones JNI con strings y una llamada a través de una tabla JNI desde una DSO
ARM64 sintética. No implementa `GetStringCritical`, regiones JNI, campos, callbacks Java, el manejo
completo de excepciones, ART ni Bionic general. `GuestString.String()` reemplaza sustitutos UTF-16
aislados al convertir el retorno a texto Dalvik, y las vistas guest son copias que deben liberarse.
No se afirma soporte general de JNI ni ejecución de una app Android completa.

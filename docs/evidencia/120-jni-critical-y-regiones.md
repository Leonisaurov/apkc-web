# §519 — acceso crítico y regiones JNI de strings

Fecha de medición: 2026-12-02. `nativearm64.Guest` instala las funciones JNI 220/221
`GetStringRegion`/`GetStringUTFRegion` y 224/225 `GetStringCritical`/`ReleaseStringCritical`. El
acceso crítico devuelve una copia UTF-16 en el heap limitado del guest, marca `isCopy=JNI_TRUE` y
libera el buffer solo con la referencia propietaria. Las regiones copian exactamente las unidades
seleccionadas; `GetStringUTFRegion` usa modified UTF-8 sin añadir NUL al final. Inicio o longitud
negativos y rangos que superan el string se rechazan antes de escribir.

`TestGuestJNIStringFunctionsRoundTripModifiedUTF8AndUTF16` lee esas cuatro entradas de la tabla
`JNIEnv`, ejecuta las funciones por sus slots, verifica bytes y `isCopy`, libera el buffer crítico,
y comprueba que la salida queda intacta al rechazar una región fuera de rango. Para `A\0é😀`, la
región que empieza en la unidad UTF-16 1 y mide cuatro unidades ocupa 8 bytes UTF-16 o 10 bytes
modified UTF-8. La prueba pasa con Go nativo y Go/WASM/Node.

Tras añadir estas funciones, la suite Go amplia termina `ok github.com/ajinasokan/apkc 138.154s` y
`ok github.com/ajinasokan/apkc/nativearm64 0.018s`, con seis pruebas de fixtures externos excluidas.
El build Go/WASM mide 19.837.285 bytes. Chromium vuelve a ejecutar la APK fixture JNI de §518 por el
worker: el `.so` ARM64 consulta `GetStringUTFLength`, la actividad termina sin error con salida `7`,
`0`, y `studio/prueba-pestana.js` cierra 270 comprobaciones correctas, cero fallos, 580 peticiones
del mismo origen y cero WebSockets. La APK fixture de Chromium no llama las funciones nuevas de §519;
su ejecución queda probada por la tabla JNI en el test de guest bajo Go nativo y WASM/Node.

## Reproducción

```sh
source /workspace/.cache/apkc-env/env.sh
export HOME=/workspace/.userhome
cd /workspace/apkc-web/apkc

go test ./nativearm64 -run '^TestGuestJNIStringFunctionsRoundTripModifiedUTF8AndUTF16$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIStringFunctionsRoundTripModifiedUTF8AndUTF16$' -count=1 -v

GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-regions.wasm .
cd /workspace/apkc-web
mkdir -p "$HOME/.cache"
APKC_WASM=/tmp/apkc-jni-regions.wasm \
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

- APK fixture JNI: 1.895 bytes; SHA-256 `0172849e557f9ea5daaf28a4d88045bd605d54c0ddb4b0f7db051a5cfcb8f25c`.
- `.so` ARM64 fixture: SHA-256 `81c02e568cada5a4d6f3309a9a2a780ed17d1318e7d389ef0bfcf464d4e1f886`.
- WASM de producción: 19.837.285 bytes; SHA-256 `4b4b93f77b96a707ae5f331454e5ebc438a30b457b0372e945d094e892760b01`.
- WASM comprimido servido en Chromium: 4.928.881 bytes; SHA-256 `0f3ca73a3f85cb7762e2f7508f1c6412c3b6ee62c92bff090ed2b3f1ded397b0`.

## Límite

Las llamadas críticas y por regiones se prueban mediante el ABI de slots JNI del guest, pero no
desde la APK/DSO que corre en Chromium en esta iteración. El error de rango del guest no modela aún
una excepción Java pendiente; tampoco se implementan ART, Bionic general, campos JNI ni las regiones
de todos los tipos de arreglos.

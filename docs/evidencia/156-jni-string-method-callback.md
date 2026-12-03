# §555 — callbacks JNI a métodos modelados de `String`

## Comportamiento implementado

El callback de instancia JNI admite ahora un receptor `jstring` (`GuestString`) cuando el dueño del
`jmethodID` es `java/lang/String`. Lo adapta a la representación de cadena del intérprete y despacha
el nombre y descriptor por los stubs de `String` ya modelados. Los argumentos que son `jstring`
también conservan su contenido al cruzar el puente. Si el stub lanza una excepción Java, el callback
la instala como excepción JNI pendiente y devuelve el valor neutro del descriptor; un método fuera
de los stubs implementados sigue dando un error explícito.

La fixture prueba solamente `String.length()I`; no convierte todos los métodos de `String` ni otras
clases externas en APIs JNI soportadas. La DSO obtiene `jclass` con `GetObjectClass`, solicita
`GetMethodID("length", "()I")` y llama `CallIntMethodA`. Desde DEX compara `"Hola ñ"` y `"A😀"`:
los resultados `6` y `3` verifican unidades UTF-16, incluyendo la pareja sustituta del emoji.

## Pruebas reproducibles

Desde el fork `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_METHOD_APK_OUT=/tmp/apkc-jni-string-method.apk \
  go test -run '^TestDexJNILlamaStringLengthDesdeMetodoJavaExterno$' -v -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-method.wasm .
```

La prueba focal pasa en Go nativo; la suite raíz termina `ok github.com/ajinasokan/apkc
132.734s` y `ok github.com/ajinasokan/apkc/nativearm64 0.115s`, con seis exclusiones por fixtures
externas ausentes: tres requieren `android-stub-34-full.jar` y tres dependen de `APK_FDROID` o
`preview-post.json`. La suite WASM/Node de `nativearm64` termina en 0.613 s y la build de producción
para WASM termina correctamente. Chromium ejecuta la APK fixture con el worker Go/WASM desde
`studio/` mediante:

```sh
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_WASM=/tmp/apkc-jni-string-method.wasm \
APK_FIXTURE_NATIVE=/tmp/apkc-jni-string-method.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libjni_string_method_fixture.so","salida":["6","3"]}' \
node prueba-pestana.js
```

La prueba completa de la pestaña termina **270 comprobaciones bien, 0 mal**, con 570 solicitudes
locales y cero WebSockets. El Service Worker sirvió el WASM comprimido con 4.959.809 bytes y SHA-256
`235ca55c4b493b4f4ed18c5ca611e1d358763fb259ecc2166105e3103896f7be`.

## Artefactos medidos

- APK DEX/DSO: 2.027 bytes, SHA-256 `3ef4a23bdd3b90698783d9f55fd71a18e290cf63cc4458613f4d0e9414c8e73f`.
- DSO ARM64 `libjni_string_method_fixture.so`: 4.928 bytes, SHA-256
  `79dfed3a177d75e6367080e8087742aa760d2fcae02a1946330a56445857022e`.
- WASM de producción: 20.069.625 bytes, SHA-256
  `ae906682483549340e59e5f3392db7e96887ad99a6730b75b09f2fde7d0ac06e`.

La medición cubre una llamada a `String.length()` sobre dos cadenas y el paso JNI de una DSO ARM64
en el worker Chromium/WASM. No demuestra la resolución completa de métodos externos, la cobertura
general de `String`, APIs externas arbitrarias, Android Runtime, Bionic general ni compatibilidad de
apps nativas reales.

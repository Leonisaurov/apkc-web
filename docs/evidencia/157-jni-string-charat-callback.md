# §556 — `String.charAt()` devuelve una unidad UTF-16 por JNI

## Comportamiento comprobado

La ruta JNI de `CallCharMethodA` (slot 45) despacha el `jmethodID` de `java/lang/String.charAt(I)C`
al stub existente. Una DSO ARM64 recibe un `jstring` y un índice, obtiene la clase con
`GetObjectClass`, resuelve el método con `GetMethodID` y pasa el índice en `jvalue.i`. El resultado
`jchar` vuelve a DEX por X0.

La APK usa comparaciones Java para comprobar directamente las unidades: `"Hola ñ".charAt(5)` es
`\u00f1`; `"A😀".charAt(1)` y `charAt(2)` son `\ud83d` y `\ude00`. Las tres comparaciones imprimen
`1`. Esto mide retorno de `char` y el manejo UTF-16 de una letra acentuada y de los dos sustitutos
del emoji. El slice prueba `charAt`; no generaliza callbacks a cualquier API Java externa.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_CHARAT_APK_OUT=/tmp/apkc-jni-string-charat.apk \
  go test -run '^TestDexJNILlamaStringCharAtDesdeMetodoJavaExterno$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  APKC_JNI_STRING_CHARAT_APK_OUT=/tmp/apkc-jni-string-charat-wasm.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaStringCharAtDesdeMetodoJavaExterno$' -v -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-charat.wasm .
```

La focal pasa en Go nativo (0.010 s) y WASM/Node (1.139 s); los APK generados por ambas corridas
son idénticos. La suite Go amplia termina `ok github.com/ajinasokan/apkc 122.545s` y
`ok github.com/ajinasokan/apkc/nativearm64 0.179s`, con seis exclusiones por fixtures externos
ausentes: tres requieren `android-stub-34-full.jar` y tres dependen de `APK_FDROID` o
`preview-post.json`. La build de producción WASM termina bien. `node prueba.js` en `studio/` termina
`prueba: todo en orden`.

Chromium ejecuta la APK de la DSO dentro del worker Go/WASM con `node prueba-pestana.js` desde
`studio/`. Se proporcionaron `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`. La batería final
termina **270 comprobaciones bien, 0 mal**, con 586 solicitudes locales y cero WebSockets. La
comprobación específica reporta `salida:["1","1","1"]`, la DSO cargada y sin error.

## Artefactos medidos

- APK DEX/DSO: 2.110 bytes, SHA-256
  `cf06b3e1856e889cd4b32f4e7cd88a869fb726e0a902992d4312eccfc43d6dd7`.
- DSO ARM64 `libjni_string_charat_fixture.so`: 4.928 bytes, SHA-256
  `66550999b014712ace124c72c11a9cc02fcd6e19d30dae276445b62d2b8a70eb`.
- WASM de producción: 20.069.625 bytes, SHA-256
  `96178f7a4469d7ed74ee22576679a9618463fe322aa09ab1761eb93ba20ffed4`.
- WASM comprimido servido por el Service Worker: 4.959.803 bytes, SHA-256
  `5943526e2b0badc3f6bd9550d17ba885d7d65c7c13e528b38e45bef591f35fdd`.
- `APK_EJEMPLO` para la batería: SHA-256
  `25d11b912753b76a1d1d22b552c2b2bbe03df4aa3536a6fee6a57b0156b11ccb`.
- `APK_FIXTURE_I18N` para la batería: SHA-256
  `1aed0f463c29b626f8e79032e26c70235e23acd8179268435018954ec90321af`.

Este resultado confirma la ruta probada para `CallCharMethodA` y `String.charAt(I)C`. No demuestra
ART, resolución completa de `jmethodID`, otros callbacks externos ni compatibilidad de apps nativas
reales.

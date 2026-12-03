# §557 — `String.equals(Object)` devuelve booleano por JNI

## Comportamiento comprobado

La DSO ARM64 ejecuta `GetObjectClass`, `GetMethodID("equals", "(Ljava/lang/Object;)Z")` y
`CallBooleanMethodA` (slot 39). Pasa el segundo `jstring` dentro de `jvalue.l`; el callback adapta
el `GuestString` al objeto String del intérprete y llama al stub DEX existente.

La APK compara `"Hola ñ"` con una cadena igual, una distinta, `"A😀"` consigo misma y `null`.
DEX imprime `1,0,1,0`. Así se mide la adaptación de argumentos String y null, además del retorno
booleano. El slice no implementa la resolución general de métodos de APIs externas.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_EQUALS_APK_OUT=/tmp/apkc-jni-string-equals.apk \
  go test -run '^TestDexJNILlamaStringEqualsDesdeMetodoJavaExterno$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  APKC_JNI_STRING_EQUALS_APK_OUT=/tmp/apkc-jni-string-equals-wasm.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaStringEqualsDesdeMetodoJavaExterno$' -v -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-equals.wasm .
```

Las dos pruebas focales pasan; la suite Go amplia termina `ok github.com/ajinasokan/apkc 131.787s`
y `ok github.com/ajinasokan/apkc/nativearm64 0.157s`. Se excluyen seis pruebas por insumos
externos ausentes: tres dependen de `android-stub-34-full.jar` y tres de `APK_FDROID` o
`preview-post.json`. La build de producción WASM y `node prueba.js` terminan correctamente.

Chromium prueba la APK generada con `node prueba-pestana.js` en `studio/`, dentro del worker Go/WASM.
Se fijan `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`. Resultado:
**270 comprobaciones bien, 0 mal**, 593 solicitudes del mismo origen, cero WebSockets y salida
`["1","0","1","0"]`; la DSO se registra como `cargada`, sin error. `node prueba.js` también
termina `prueba: todo en orden`.

## Artefactos medidos

- APK DEX/DSO: 2.101 bytes, SHA-256
  `fd1b7c16da9b03e377121202f7de0e96089234ca42949789121351d4ac8b47da`.
- DSO ARM64 `libjni_string_equals_fixture.so`: 4.928 bytes, SHA-256
  `0ab143b783c8eb5f733c3012a869eb64eec3a4336c32dead9b4f0464dd440df4`.
- WASM de producción: 20.069.625 bytes, SHA-256
  `7463578325759114172aa4b5936bfabc75c3b6ea0c852df9365ce263688e11e4`.
- WASM gzip servido por el Service Worker: 4.959.806 bytes, SHA-256
  `c3a882ae957aad1da65ff263689b5e788e5fe506ba79d6f23c9f19330d47d1ed`.

El resultado confirma `CallBooleanMethodA` sobre `String.equals(Object)` para la fixture descrita.
No demuestra equivalencia ART, otros ABI, resolución general de APIs externas ni ejecución completa
de una app nativa real.

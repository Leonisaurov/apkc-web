# §558 — `String.startsWith(String)` por callback JNI

## Comportamiento comprobado

El stub de `String.startsWith(String)Z` compara unidades UTF-16 y lanza `NullPointerException` para
un prefijo null. La DSO ARM64 ejecuta `GetObjectClass`, `GetMethodID("startsWith",
"(Ljava/lang/String;)Z")` y `CallBooleanMethodA` (slot 39). Pasa el prefijo como `jvalue.l`; el
callback lo adapta de `GuestString` al objeto String DEX antes de despachar al stub.

DEX imprime `1,0,1,0`: encuentra `"Hola"` al inicio de `"Hola ñ"`, rechaza `"ola"` en la posición
cero, acepta el prefijo `"A😀"` y rechaza `"😀"` al inicio de `"A😀"`. Una prueba directa del stub
también verifica que el prefijo vacío coincide y que tanto null como la referencia cero producen
`NullPointerException`.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_STARTS_WITH_APK_OUT=/tmp/apkc-jni-string-starts-with.apk \
  go test -run '^TestDexJNILlamaStringStartsWithDesdeMetodoJavaExterno$' -v -count=1 .
go test -run '^TestStringStartsWithComparaPrefijoUTF16YValidaNull$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  APKC_JNI_STRING_STARTS_WITH_APK_OUT=/tmp/apkc-jni-string-starts-with-wasm.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaStringStartsWithDesdeMetodoJavaExterno$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestStringStartsWithComparaPrefijoUTF16YValidaNull$' -v -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-starts-with.wasm .
```

Las focales finales pasan en Go nativo (0.036 s) y WASM/Node (1.600 s). La suite amplia termina
`ok github.com/ajinasokan/apkc 117.628s` y `ok github.com/ajinasokan/apkc/nativearm64 0.081s`, con
seis exclusiones por insumos ausentes: tres requieren `android-stub-34-full.jar` y tres dependen de
`APK_FDROID` o `preview-post.json`. La build de producción WASM termina bien; `node prueba.js` da
`prueba: todo en orden`.

Chromium ejecuta la fixture con `node prueba-pestana.js` desde `studio/`, dentro del worker Go/WASM.
Se suministran `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`. Resultado:
**270 comprobaciones bien, 0 mal**, 587 solicitudes del mismo origen, cero WebSockets, salida
`["1","0","1","0"]` y biblioteca `libjni_string_starts_with_fixture.so` cargada sin error.

## Artefactos medidos

- APK DEX/DSO: 2.127 bytes, SHA-256
  `d0f3778962db0c96659257c1b50dc0c49c63fc3fbfd632ae89b9a8cda9f94f62`.
- DSO ARM64 `libjni_string_starts_with_fixture.so`: 4.928 bytes, SHA-256
  `51aff8fd2673a400675c8fb507c8173fb64e4537a3d8e9fad5e2a488880e53bd`.
- WASM de producción: 20.072.125 bytes, SHA-256
  `2cd0b73bedf6691bba100a00ef56b7c1984006646d8de84c88ef746d0a54ea25`.
- WASM gzip servido por el Service Worker: 4.959.730 bytes, SHA-256
  `8b2c2badd4e39dbb193ffd761142b404b78dc3c7867b04ec87cfaa926820b04d`.

El emulador fuente está fijado en `ea9e43c02f84865d2289b44ed79048db3939b7a6` y Studio en
`39683c6a2dff897455e23da193869e115f49aaa7`. Esto confirma el stub y callback descritos; no prueba
resolución general de APIs externas, ART, otros ABI ni compatibilidad nativa general.

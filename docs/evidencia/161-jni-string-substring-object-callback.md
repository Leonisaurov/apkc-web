# §560 — `String.substring(int)` devuelve un objeto por JNI

## Comportamiento comprobado

Al despachar un método externo de `String`, si el descriptor retorna `java.lang.String`, el
adaptador convierte el objeto String del stub DEX a texto host. `CallObjectMethodA` crea para ese
resultado una referencia JNI `GuestString`; al regresar de la DSO, el motor vuelve a adaptarla a un
objeto String DEX. Esto mide el ciclo completo del retorno de una referencia, no solo el escalar.

La DSO ARM64 ejecuta `GetObjectClass`, `GetMethodID("substring", "(I)Ljava/lang/String;")` y
`CallObjectMethodA` (slot 36), pasando el índice en `jvalue.i`. DEX compara los objetos devueltos con
`String.equals`: `substring(5)` de `"Hola ñ"` da `"ñ"`, `substring(1)` de `"A😀"` conserva el par
UTF-16, y `substring(6)` de `"Hola ñ"` da la cadena vacía. La salida es `1,1,1`.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_SUBSTRING_APK_OUT=/tmp/apkc-jni-string-substring.apk \
  go test -run '^TestDexJNILlamaStringSubstringDevuelveObjetoDesdeMetodoJavaExterno$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  APKC_JNI_STRING_SUBSTRING_APK_OUT=/tmp/apkc-jni-string-substring-wasm.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaStringSubstringDevuelveObjetoDesdeMetodoJavaExterno$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaString(LengthDesdeMetodoJavaExterno|CharAtDesdeMetodoJavaExterno|EqualsDesdeMetodoJavaExterno|StartsWithDesdeMetodoJavaExterno|IndexOfDesdeMetodoJavaExterno|SubstringDevuelveObjetoDesdeMetodoJavaExterno)$' -v -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-substring.wasm .
```

La prueba nativa de la fixture pasa en 0.010 s. El grupo de callbacks String pasa en WASM/Node
(1.595 s). La suite Go amplia termina `ok github.com/ajinasokan/apkc 131.828s` y
`ok github.com/ajinasokan/apkc/nativearm64 0.388s`; seis exclusiones corresponden a insumos
externos ausentes (tres requieren `android-stub-34-full.jar`; tres dependen de `APK_FDROID` o
`preview-post.json`). La build de producción WASM termina correctamente y `node prueba.js` imprime
`prueba: todo en orden`.

Chromium prueba la APK con `node prueba-pestana.js` en `studio/`, dentro del worker Go/WASM. Se
proporcionan `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`. La batería termina
**270 comprobaciones bien, 0 mal**, con 602 solicitudes del mismo origen, cero WebSockets, salida
`["1","1","1"]` y biblioteca `libjni_string_substring_fixture.so` cargada sin error.

## Artefactos medidos

- APK DEX/DSO: 2.143 bytes, SHA-256
  `68efdff4db1067129168d8c4d1afdc942cd24ac4a360c0eee0b705dd035fd1fc`.
- DSO ARM64 `libjni_string_substring_fixture.so`: 4.928 bytes, SHA-256
  `9aedf7ae959ffbac0fb6f4d424108604f006c31e37b67748392f483930926ecc`.
- WASM de producción: 20.073.871 bytes, SHA-256
  `77bd2d207984fb9034f36db30dcbddd8e4554fa819fb28f09557105b1ef5fdd3`.
- WASM gzip servido por el Service Worker: 4.960.284 bytes, SHA-256
  `6cdd6ad10b537ec524105f8b41f8cbbf1679d78ec976c9e116cf08c5e64ef02e`.

El emulador fuente está fijado en `25b45688ddca38dcfa3c96e1ebb8441e3bafce33` y Studio en
`84a40756981ec44126eb4d72446aed4b1a9d3086`. Esto demuestra el retorno objeto de la firma medida;
no demuestra otros retornos objeto, todos los métodos de `String`, ART, otros ABI ni resolución
general de APIs externas.

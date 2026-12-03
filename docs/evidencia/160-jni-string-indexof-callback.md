# §559 — `String.indexOf(String)` devuelve índice UTF-16 por JNI

## Comportamiento comprobado

El stub atiende `String.indexOf(String)I` y conserva la sobrecarga existente
`String.indexOf(String,int)I`. Busca sobre unidades UTF-16, limita el `fromIndex` al intervalo
válido y lanza `NullPointerException` si la aguja es null.

La DSO ARM64 llama `GetObjectClass`, `GetMethodID("indexOf", "(Ljava/lang/String;)I")` y
`CallIntMethodA` (slot 51); pasa la aguja mediante `jvalue.l`. DEX imprime `1,1,1,1` tras validar
`"ñ"` en el índice 5 de `"Hola ñ"`, `"😀"` en el índice UTF-16 1 de `"A😀"`, una búsqueda
ausente (`-1`) y la cadena vacía (índice 0).

La prueba directa del stub también comprueba la segunda coincidencia de un emoji a partir de
`fromIndex=2` (índice UTF-16 4), el `fromIndex` mayor que la cadena con aguja vacía (devuelve la
longitud 6), y null en ambas sobrecargas.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_INDEX_OF_APK_OUT=/tmp/apkc-jni-string-index-of.apk \
  go test -run '^TestDexJNILlamaStringIndexOfDesdeMetodoJavaExterno$' -v -count=1 .
go test -run '^TestStringIndexOfStringCuentaUnidadesUTF16$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  APKC_JNI_STRING_INDEX_OF_APK_OUT=/tmp/apkc-jni-string-index-of-wasm.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaStringIndexOfDesdeMetodoJavaExterno$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestStringIndexOfStringCuentaUnidadesUTF16$' -v -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-index-of.wasm .
```

Las focales terminan en Go nativo (0.040 s) y WASM/Node (1.731 s). La suite amplia termina
`ok github.com/ajinasokan/apkc 130.722s` y `ok github.com/ajinasokan/apkc/nativearm64 0.150s`, con
seis exclusiones por recursos externos ausentes: tres requieren `android-stub-34-full.jar` y tres
dependen de `APK_FDROID` o `preview-post.json`. La build de producción WASM termina bien; `node
prueba.js` da `prueba: todo en orden`.

Chromium prueba la APK con `node prueba-pestana.js` desde `studio/`, dentro del worker Go/WASM. Se
suministran `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`. Resultado:
**270 comprobaciones bien, 0 mal**, 580 solicitudes del mismo origen, cero WebSockets, salida
`["1","1","1","1"]` y DSO `libjni_string_index_of_fixture.so` cargada sin error.

## Artefactos medidos

- APK DEX/DSO: 2.162 bytes, SHA-256
  `e124d44790debc9751d3941437afc761dd3b8d06bbbfec0bc69b8d1213c15363`.
- DSO ARM64 `libjni_string_index_of_fixture.so`: 4.928 bytes, SHA-256
  `8fe388c1587a4c8e4c00dfea4b267afaad700596d74e712dfa9e9b6563c6aad1`.
- WASM de producción: 20.073.051 bytes, SHA-256
  `771aaec76a038d4186affe0d99ee14781397d4ba761e56bc9df485d6c4b56d35`.
- WASM gzip servido por el Service Worker: 4.960.656 bytes, SHA-256
  `336406ebd5150546d2d9a415397f97808eeba948531d5dbbf652ba7129802215`.

El emulador fuente está fijado en `07f41d785f66432b628f740cf8e59525e1c012c9` y Studio en
`228e948d8c66189a0583b1017b2c9c4fc0598376`. Esto confirma las firmas descritas para la fixture;
no demuestra todos los métodos de `String`, resolución general de APIs externas, ART, otros ABI ni
compatibilidad nativa general.

# §561 — `String.concat(String)` con argumento y retorno objeto por JNI

## Comportamiento comprobado

El stub de `String.concat(String)String` une el contenido del receptor y el argumento; un argumento
null lanza `NullPointerException`. La callback convierte el `GuestString` del argumento a objeto
String DEX antes de llamar al stub. El resultado se convierte a texto host, `CallObjectMethodA`
crea una referencia `GuestString` y, al volver de la DSO, el motor la adapta de nuevo a objeto DEX.

La DSO ARM64 llama `GetObjectClass`, `GetMethodID("concat",
"(Ljava/lang/String;)Ljava/lang/String;")` y `CallObjectMethodA` (slot 36). DEX compara los
resultados con `equals`: `"Hola " + "ñ"`, `"A" + "😀"` y `"" + "fin"` imprimen `1,1,1`.

Una prueba directa comprueba los tres contenidos y los dos valores nulos que usa el intérprete
(`nil` y referencia cero) para verificar el NPE.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_CONCAT_APK_OUT=/tmp/apkc-jni-string-concat.apk \
  go test -run '^TestDexJNILlamaStringConcatPorCallbackConArgumentoYRetornoObjeto$' -v -count=1 .
go test -run '^TestStringConcatUneContenidoYRechazaNull$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  APKC_JNI_STRING_CONCAT_APK_OUT=/tmp/apkc-jni-string-concat-wasm.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaStringConcatPorCallbackConArgumentoYRetornoObjeto$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestStringConcatUneContenidoYRechazaNull$' -v -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-concat.wasm .
```

Las focales finales pasan en Go nativo (0.029 s) y el grupo de callbacks String en WASM/Node
(2.088 s). La suite amplia termina `ok github.com/ajinasokan/apkc 129.664s` y
`ok github.com/ajinasokan/apkc/nativearm64 0.081s`, con seis exclusiones por recursos externos
ausentes: tres requieren `android-stub-34-full.jar` y tres dependen de `APK_FDROID` o
`preview-post.json`. La build de producción WASM termina bien; `node prueba.js` imprime
`prueba: todo en orden`.

Chromium ejecuta la APK con `node prueba-pestana.js` desde `studio/`, dentro del worker Go/WASM. Se
proporcionan `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`. Resultado:
**270 comprobaciones bien, 0 mal**, 596 solicitudes del mismo origen, cero WebSockets, salida
`["1","1","1"]` y biblioteca `libjni_string_concat_fixture.so` cargada sin error.

## Artefactos medidos

- APK DEX/DSO: 2.154 bytes, SHA-256
  `8931f46a1720f453fee32fc2bdf5903a4884369610817a2fa4d3c339a7130e78`.
- DSO ARM64 `libjni_string_concat_fixture.so`: 4.928 bytes, SHA-256
  `983439e13db18decd2d82334a70e6e5e7c48569cd117a387dbc7ee699f8ccb0c`.
- WASM de producción: 20.076.370 bytes, SHA-256
  `7ae72f4987d5e798ff78f20de69a57c907526f2059f713580e67225aacd97a7b`.
- WASM gzip servido por el Service Worker: 4.961.153 bytes, SHA-256
  `172ceff25a930c32414acb25587ebe4afdc688174b62423f30d4a21672270748`.

El emulador fuente está fijado en `fbaaaf8b277c7291eb8a7ed76d93c8883272a3b1` y Studio en
`d205476da18a7fb8a43e5163962547641ba01fc9`. Esto confirma la firma probada y el viaje de ida/vuelta
del String; no demuestra todos los métodos de `String`, ART, otros ABI ni resolución general de APIs
externas.

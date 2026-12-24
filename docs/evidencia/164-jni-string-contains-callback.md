# §563 — `String.contains(CharSequence)` por callback JNI

## Comportamiento comprobado

El fallback anterior convertía un argumento null a texto vacío, por lo que `String.contains(null)`
devolvía true en vez de lanzar `NullPointerException`. También buscaba por bytes UTF-8. El stub ahora
valida null, extrae el contenido de String o `StringBuilder` modelado y busca por unidades UTF-16.
La secuencia vacía se encuentra en cualquier String.

Una DSO ARM64 llama `GetMethodID("contains",
"(Ljava/lang/CharSequence;)Z")` y ejecuta `CallBooleanMethodA` (slot 39) con un argumento `jstring`
en `jvalue.l`. Así se prueba un descriptor de interfaz aunque la instancia sea un String. La APK
DEX/DSO valida emoji presente y ausente, vacío y un sufijo (`1,0,1,1`). Una focal directa prueba
también `StringBuilder` como `CharSequence` y ambos nulos del intérprete (`nil` y referencia cero).
La focal de null falló antes del cambio: la ruta anterior devolvió sin excepción; pasa después del
arreglo.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_CONTAINS_APK_OUT=/tmp/apkc-jni-string-contains.apk \
  go test -run '^TestDexJNILlamaStringContainsPorCallbackDesdeDSO$|^TestStringContainsCharSequenceBuscaUnidadesUTF16YValidaNull$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 APKC_JNI_STRING_CONTAINS_APK_OUT=/tmp/apkc-jni-string-contains.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaString(LengthDesdeMetodoJavaExterno|CharAtDesdeMetodoJavaExterno|EqualsDesdeMetodoJavaExterno|StartsWithDesdeMetodoJavaExterno|IndexOfDesdeMetodoJavaExterno|SubstringDevuelveObjetoDesdeMetodoJavaExterno|ConcatPorCallbackConArgumentoYRetornoObjeto|CompareToPorCallbackDesdeDSO|ContainsPorCallbackDesdeDSO)$|^TestString(ConcatUneContenidoYRechazaNull|IndexOfStringCuentaUnidadesUTF16|StartsWithComparaPrefijoUTF16YValidaNull|CompareToComparaUnidadesUTF16|ContainsCharSequenceBuscaUnidadesUTF16YValidaNull)$' -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-contains.wasm .
```

Las focales nativas pasan en 0.043 s y el grupo JNI en WASM/Node en 2.003 s. La suite amplia termina
`ok github.com/ajinasokan/apkc 133.520s` y `ok .../nativearm64 0.135s`, con seis exclusiones
documentadas porque faltan `android-stub-34-full.jar`, `APK_FDROID` o `preview-post.json`. La build
WASM termina bien y `node prueba.js` imprime `prueba: todo en orden`.

`node prueba-pestana.js` ejecuta la APK fixture desde el worker Go/WASM en Chromium, con las variables
`APKC_WASM`, `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`. Resultado:
**270 comprobaciones bien, 0 mal**, 603 solicitudes del mismo origen, cero WebSockets, salida
`["1","0","1","1"]` y `libjni_string_contains_fixture.so` cargada sin error.

## Artefactos medidos

- APK DEX/DSO: 2.114 bytes, SHA-256
  `1144b368224fc5b6300a552252f01e07f7ac2bcfa365ef529573cc9695278e42`.
- DSO ARM64 `libjni_string_contains_fixture.so`: 4.928 bytes, SHA-256
  `0d5f9e40dcfabe90d49c6c6ebb4c3bbd43f331fcf153ebce4f3de480985d40c4`.
- WASM de producción: 20.081.037 bytes, SHA-256
  `0fbc1746dfa56db0f28694f6c1892789dc265548634f6b81550df64cd6c99422`.
- WASM gzip servido por el Service Worker: 4.961.850 bytes, SHA-256
  `05966577cb8c77b2e0fba992d243f76b7ae082b5919b3750fe7489054c91a2ff`.

La APK/DSO comprueba este método, retorno booleano y argumento String usado como CharSequence. No
demuestra ART completo, resolución general de interfaces, otras ABI ni una aplicación de terceros
completa.

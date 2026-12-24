# §562 — `String.compareTo(String)I` por callback JNI desde una DSO

## Comportamiento comprobado

El stub implementa `String.compareTo(String)I` con orden lexicográfico sobre unidades UTF-16 y
devuelve la diferencia de la primera unidad distinta, o de las longitudes si una cadena es prefijo.
El argumento null lanza `NullPointerException`; no se convierte a comparación por puntos de código
Unicode.

Una DSO ARM64 obtiene el método con `GetMethodID` y ejecuta `CallIntMethodA` (slot 51), pasando el
segundo `jstring` por `jvalue.l`. La APK ejecuta llamadas DEX/JNI y valida menor, mayor, igualdad y
orden de sustitutos para `A😀` frente a `A😁`; imprime `1,1,1,1`. Una prueba directa cubre igualdad,
ambos órdenes, cadenas prefijo, diferencia entre pares sustitutos y los dos nulos usados por el
intérprete (`nil` y referencia cero).

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_COMPARE_TO_APK_OUT=/tmp/apkc-jni-string-compare-to.apk \
  go test -run '^TestDexJNILlamaStringCompareToPorCallbackDesdeDSO$|^TestStringCompareToComparaUnidadesUTF16$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 APKC_JNI_STRING_COMPARE_TO_APK_OUT=/tmp/apkc-jni-string-compare-to.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaString(LengthDesdeMetodoJavaExterno|CharAtDesdeMetodoJavaExterno|EqualsDesdeMetodoJavaExterno|StartsWithDesdeMetodoJavaExterno|IndexOfDesdeMetodoJavaExterno|SubstringDevuelveObjetoDesdeMetodoJavaExterno|ConcatPorCallbackConArgumentoYRetornoObjeto|CompareToPorCallbackDesdeDSO)$|^TestString(ConcatUneContenidoYRechazaNull|IndexOfStringCuentaUnidadesUTF16|StartsWithComparaPrefijoUTF16YValidaNull|CompareToComparaUnidadesUTF16)$' -v -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-compare-to.wasm .
```

La focal nativa pasa en 0.032 s; el grupo JNI en WASM/Node pasa en 1.760 s. La suite Go amplia
termina `ok github.com/ajinasokan/apkc 131.149s` y `ok .../nativearm64 0.117s`, con seis exclusiones
documentadas por `android-stub-34-full.jar`, `APK_FDROID` o `preview-post.json` ausentes. El build
WASM termina bien y `node prueba.js` imprime `prueba: todo en orden`.

`node prueba-pestana.js`, con `APKC_WASM`, `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`,
`APK_FIXTURE_NATIVE`, `APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y
`ANDROID_SDK_ROOT`, ejecuta la DSO desde el worker Go/WASM en Chromium. Resultado: **270
comprobaciones bien, 0 mal**, 601 solicitudes del mismo origen, cero WebSockets, salida
`["1","1","1","1"]` y `libjni_string_compare_to_fixture.so` cargada sin error.

## Artefactos medidos

- APK DEX/DSO: 2.145 bytes, SHA-256
  `7fca005ae8130f13e8f16899467f7b49278c8f273d2a9683437d6de0c9858ba8`.
- DSO ARM64 `libjni_string_compare_to_fixture.so`: 4.928 bytes, SHA-256
  `194315b4aeb999e6f33b78e29e0740d8f86115c364f1e547587c3cbf7a3b8427`.
- WASM de producción: 20.078.993 bytes, SHA-256
  `73cdc9dea46ea376423f885cf8e4f4ce0fbd4f88ab146830ca790b2102755214`.
- WASM gzip servido por el Service Worker: 4.961.195 bytes, SHA-256
  `dbd31dd6494e6172ec9914ae6f01537e98c540a483cc0ca55994d5e6dc606acf`.

La prueba confirma este método y esta firma JNI sobre la DSO ARM64 sintética en Go, WASM/Node y
Chromium. No demuestra resolución general de APIs externas, ART completo, Bionic, otros ABI ni una
app de terceros completa.

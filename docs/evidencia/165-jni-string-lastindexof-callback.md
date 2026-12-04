# §564 — `String.lastIndexOf(String)` por callback JNI

## Comportamiento comprobado

Se amplía el stub existente de `String.lastIndexOf(int)` con `lastIndexOf(String)I` y
`lastIndexOf(String,int)I`. La búsqueda compara unidades UTF-16; `fromIndex` limita la posición
inicial máxima y se acota al último inicio posible. Una aguja vacía devuelve la longitud, limitada
por `fromIndex`; un límite negativo devuelve -1 y null lanza `NullPointerException`.

Una DSO ARM64 obtiene `lastIndexOf(Ljava/lang/String;)I` con `GetMethodID` y lo llama por
`CallIntMethodA` (slot 51), pasando la aguja como `jstring`. DEX valida el emoji repetido de
`a😀b😀` en índice UTF-16 4, el punto de `leeme.txt` en 5 (ruta usada al recortar extensiones),
aguja ausente y aguja vacía (`1,1,1,1`). Pruebas directas comprueban ambas sobrecargas, los límites
negativos/sobredimensionados, null y la regresión de `lastIndexOf(int)`.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_LAST_INDEX_APK_OUT=/tmp/apkc-jni-string-last-index.apk \
  go test -run '^TestDexJNILlamaStringLastIndexOfPorCallbackDesdeDSO$|^TestStringLastIndexOfStringCuentaUnidadesUTF16$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 APKC_JNI_STRING_LAST_INDEX_APK_OUT=/tmp/apkc-jni-string-last-index.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaString(LengthDesdeMetodoJavaExterno|CharAtDesdeMetodoJavaExterno|EqualsDesdeMetodoJavaExterno|StartsWithDesdeMetodoJavaExterno|IndexOfDesdeMetodoJavaExterno|SubstringDevuelveObjetoDesdeMetodoJavaExterno|ConcatPorCallbackConArgumentoYRetornoObjeto|CompareToPorCallbackDesdeDSO|ContainsPorCallbackDesdeDSO|LastIndexOfPorCallbackDesdeDSO)$|^TestString(ConcatUneContenidoYRechazaNull|IndexOfStringCuentaUnidadesUTF16|StartsWithComparaPrefijoUTF16YValidaNull|CompareToComparaUnidadesUTF16|ContainsCharSequenceBuscaUnidadesUTF16YValidaNull|LastIndexOfStringCuentaUnidadesUTF16)$' -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-last-index.wasm .
```

Las focales nativas terminan en 0.027 s y el grupo JNI en WASM/Node en 1.653 s. La suite amplia
termina `ok github.com/ajinasokan/apkc 132.281s` y `ok .../nativearm64 0.245s`, con seis
exclusiones porque faltan `android-stub-34-full.jar`, `APK_FDROID` o `preview-post.json`. El build
WASM y `node prueba.js` pasan.

`node prueba-pestana.js` ejecuta la fixture desde el worker Go/WASM en Chromium con las variables
`APKC_WASM`, `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`: **270
comprobaciones bien, 0 mal**, 574 solicitudes del mismo origen, cero WebSockets, salida
`["1","1","1","1"]` y DSO cargada sin error.

## Artefactos medidos

- APK DEX/DSO: 2.159 bytes, SHA-256
  `3c364ca395e1661d61ee6214a4f480cdb00d20736a5e0ea41d29d716362deea0`.
- DSO ARM64 `libjni_string_last_index_fixture.so`: 4.928 bytes, SHA-256
  `3417f9bf24b72a3396311db897f245365924f853d53e40e20700dfdcfdbee238`.
- WASM de producción: 20.084.374 bytes, SHA-256
  `d5204cb194a02ac6590bf8c3a5fb21238b96962cedc1056481d391b6b107fe44`.
- WASM gzip servido por el Service Worker: 4.962.114 bytes, SHA-256
  `173822d2e0121e3509edfecf5cc13bca81855fe0fbd42624168fdd38d5cb2978`.

La prueba cubre `lastIndexOf(String)` mediante JNI y el test directo cubre la sobrecarga con límite.
No demuestra una aplicación externa completa ni la implementación general de ART.

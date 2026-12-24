# §565 — `String.endsWith(String)` por callback JNI

## Comportamiento comprobado

El intérprete implementa `String.endsWith(String)Z` comprobando el sufijo como unidades UTF-16; null
lanza `NullPointerException`, el sufijo vacío siempre coincide y uno más largo que el receptor nunca
coincide. Esto evita cortar pares sustitutos o comparar índices de bytes UTF-8.

Una DSO ARM64 obtiene `endsWith(Ljava/lang/String;)Z` con `GetMethodID` y lo invoca por
`CallBooleanMethodA` (slot 39), pasando el sufijo como `jstring`. DEX valida `A😀` con el emoji,
con otro emoji, con la cadena completa y con un prefijo que no es sufijo; la salida es `1,0,1,0`.
Las pruebas directas añaden `ñ`, sufijo vacío, sufijo más largo y las formas null del intérprete.
La prueba integrada fallaba antes con «String.endsWith(...) is not implemented» y pasa con el stub.

## Pruebas reproducibles

Desde `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
APKC_JNI_STRING_ENDS_WITH_APK_OUT=/tmp/apkc-jni-string-ends-with.apk \
  go test -run '^TestDexJNILlamaStringEndsWithPorCallbackDesdeDSO$|^TestStringEndsWithComparaSufijoUTF16YValidaNull$' -v -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 APKC_JNI_STRING_ENDS_WITH_APK_OUT=/tmp/apkc-jni-string-ends-with.apk \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexJNILlamaString(LengthDesdeMetodoJavaExterno|CharAtDesdeMetodoJavaExterno|EqualsDesdeMetodoJavaExterno|StartsWithDesdeMetodoJavaExterno|IndexOfDesdeMetodoJavaExterno|SubstringDevuelveObjetoDesdeMetodoJavaExterno|ConcatPorCallbackConArgumentoYRetornoObjeto|CompareToPorCallbackDesdeDSO|ContainsPorCallbackDesdeDSO|LastIndexOfPorCallbackDesdeDSO|EndsWithPorCallbackDesdeDSO)$|^TestString(ConcatUneContenidoYRechazaNull|IndexOfStringCuentaUnidadesUTF16|StartsWithComparaPrefijoUTF16YValidaNull|CompareToComparaUnidadesUTF16|ContainsCharSequenceBuscaUnidadesUTF16YValidaNull|LastIndexOfStringCuentaUnidadesUTF16|EndsWithComparaSufijoUTF16YValidaNull)$' -count=1 .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-ends-with.wasm .
```

Las focales nativas terminan en 0.028 s y el grupo JNI en WASM/Node en 1.612 s. La suite amplia
termina `ok github.com/ajinasokan/apkc 132.892s` y `ok .../nativearm64 0.199s`, con seis
exclusiones porque faltan `android-stub-34-full.jar`, `APK_FDROID` o `preview-post.json`. El build
WASM y `node prueba.js` pasan.

`node prueba-pestana.js` ejecuta la fixture desde el worker Go/WASM en Chromium con las variables
`APKC_WASM`, `APK_EJEMPLO`, `KS_EJEMPLO`, `APK_FIXTURE_I18N`, `APK_FIXTURE_NATIVE`,
`APK_FIXTURE_NATIVE_EXPECTED`, `ANDROID_JAR`, `ANDROID_HOME` y `ANDROID_SDK_ROOT`: **270
comprobaciones bien, 0 mal**, 600 solicitudes del mismo origen, cero WebSockets, salida
`["1","0","1","0"]` y DSO cargada sin error.

## Artefactos medidos

- APK DEX/DSO: 2.104 bytes, SHA-256
  `a38996067178f40ff786a36deb906d9e9d23f50b8bbce43f2ad134ab503501f0`.
- DSO ARM64 `libjni_string_ends_with_fixture.so`: 4.928 bytes, SHA-256
  `7b48e9c356c6858b2d2e5d6a4f396c4fb720f64e505b58e3b8e8a60eafc519ca`.
- WASM de producción: 20.086.814 bytes, SHA-256
  `f197a2f2b550ad36c2bf7ec72cb86ba1ebf87a4362ebd26b3304517752259983`.
- WASM gzip servido por el Service Worker: 4.962.950 bytes, SHA-256
  `8918e3f3100baafc2dd63a53fd55d080995f6810bd24bca38067edc4aa0115f3`.

La prueba confirma esta firma y el retorno booleano desde una DSO ARM64 sintética en el worker. No
demuestra ART completo, otros ABI ni una aplicación de terceros completa.

# §566 — callback JNI a `String.equalsIgnoreCase(String)`

**Medido: 2026-12-04.** Se añadió el stub `String.equalsIgnoreCase(String)Z` para callbacks desde
una DSO ARM64. El test inicial basado en `strings.EqualFold` falló frente a Java 17 para `I` y
`ı`; se cambió al algoritmo de mapeo simple de Java (mayúsculas y, si hace falta, minúsculas de la
mayúscula), sin expansiones de varios caracteres. La prueba directa incluye `ß`/`ẞ`, sigma final,
Kelvin, el par suplementario Deseret, igualdad vacía, diferencia, `ß`/`SS` y null. Para el argumento
null, Java devuelve `false`.

La APK de prueba contiene DEX y `libjni_string_equals_ignore_case_fixture.so` ARM64. La DSO obtiene
`equalsIgnoreCase(Ljava/lang/String;)Z` con `GetMethodID` y lo llama mediante `CallBooleanMethodA`.
DEX observa `1,1,1,1,0` para `MixedCase/mIxEdCaSe`, `Σ/ς`, `I/ı`, `K/K` y `Hello/world`. El mismo
resultado se comprobó con Java 17 como oráculo. La ejecución en Chromium registra la biblioteca
como `cargada`, sin error de ejecución.

## Comprobaciones

- Focal Go nativo: `go test -run '^(TestDexJNILlamaStringEqualsIgnoreCasePorCallbackDesdeDSO|TestStringEqualsIgnoreCaseAplicaCaseFoldingJavaYValidaNull)$' -count=1 .` → `ok`, 0.023 s.
- Grupo de callbacks String en WASM/Node, incluyendo `equalsIgnoreCase` y los cinco cortes String recientes: `GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -run '^TestDexJNILlamaString(EqualsIgnoreCasePorCallbackDesdeDSO|CompareToPorCallbackDesdeDSO|ContainsPorCallbackDesdeDSO|LastIndexOfPorCallbackDesdeDSO|EndsWithPorCallbackDesdeDSO)$|^TestString(EqualsIgnoreCaseAplicaCaseFoldingJavaYValidaNull|CompareToJavaSemantica|ContainsUsaUTF16YRechazaNull|LastIndexOfStringUtf16|EndsWithUtf16)$' -count=1 .` → `ok`, 2.567 s.
- Suite Go amplia: `go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...` → `apkc` 137.841 s y `nativearm64` 0.332 s. Son seis exclusiones que dependen de fixtures externos ausentes; no se afirma la corrida sin exclusiones.
- WASM de producción: `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-equals-ignore-case.wasm .` → 20.091.108 bytes, SHA-256 `3afd4a57662490d16e90f4c21c6187283c9fd2dfd9f36cf01e7fc7569f07903a`. `gzip -9 -n` reproducible: 4.947.232 bytes, SHA-256 `987369f311014e947c93dd876374da812bf02c37097261063c3f6d9019f64576`.
- Chromium con `node prueba-pestana.js`: **270 comprobaciones, 0 fallos**. La APK nativa devolvió `1,1,1,1,0`; el gate registró 632 peticiones, todas del mismo origen, y cero WebSockets. El Service Worker sirvió el WASM con 20.091.108 bytes y el SHA del manifiesto; el recurso gzip servido fue de 4.963.749 bytes (`25d82c57e41b9538b8788bdc0227e80bd5c4f4c6f10bdfb0b8e0e607a28b6e10`).
- `node prueba.js` → `prueba: todo en orden`; 41 módulos ESM precacheados de 41.

## Artefactos y alcance

- APK fixture: 2.186 bytes, SHA-256 `9a61e376f5d4d133c813258e8dcc1ab1880b78c9cc7766d5a1026a8e23026259`.
- DSO ARM64: 4.928 bytes, SHA-256 `f60ae50c14c20a2dd75567fd892acc48a5d71096e570f2f13572281c896520d4`.
- Pin del emulador: `b691bdf06f1f6ac22c58c172441b931b19dc3e9c`; commit de Studio con su gitlink:
  `9c61576d16240aadc77740ba84c54edb8e7c7a27`.

Esto demuestra el callback Java→JNI→DSO→JNI→DEX para esta API, la ABI ARM64 y estos casos de
Unicode. No demuestra ART, Bionic general, otra ABI, una app Compose completa, Termux ni Godot. Las
tablas Unicode del proceso Go pueden diferir de las de Java 17 en caracteres incorporados a Unicode
después de esa versión; faltaría fijar o contrastar esos rangos si se exige paridad entre versiones.

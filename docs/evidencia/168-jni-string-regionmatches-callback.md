# §567 — callback JNI a `String.regionMatches`

**Medido: 2026-12-04.** Se añadieron los overloads
`regionMatches(int,String,int,int)Z` y `regionMatches(boolean,int,String,int,int)Z` al stub de
`String`. La primera ejecución de los tests falló: la llamada directa no estaba atendida y la DSO
reportó que el callback externo no tenía implementación. La prueba directa cubre comparación exacta
de slices, índices UTF-16 sobre emoji (incluido iniciar en la unidad baja), offsets inválidos,
región vacía, longitud negativa como la devuelve Java 17 y `NullPointerException` para `other == null`.
El overload `ignoreCase` cubre sigma final, I/dotless-i, Kelvin y un par suplementario Deseret.

La APK sintética contiene DEX y `libjni_string_region_matches_fixture.so` ARM64. La DSO pasa a
`GetMethodID` el descriptor `(ZILjava/lang/String;II)Z`, arma cinco `jvalue` y llama
`CallBooleanMethodA` con `true,0,other,0,2`. DEX observa `1,1,0` para `AΣ/aς`, `Iı/iI` y `ab/ac`.
Java 17 devuelve los mismos resultados; también coincide para el slice `A😀B[1..4]`, el par Deseret
y `length=-1` con offsets válidos. Una prueba intermedia reveló que la fixture ARM64 escribía
registros inmediatos equivocados y hacía cero la longitud; se corrigió y la DSO pasó los tres casos.

## Comprobaciones

- Focal Go nativo: `APKC_JNI_STRING_REGION_MATCHES_APK_OUT=/tmp/apkc-jni-string-region-matches.apk go test -run '^(TestStringRegionMatchesComparaRegionesUTF16YCaseFoldingJava|TestDexJNILlamaStringRegionMatchesPorCallbackDesdeDSO)$' -count=1 .` → `ok`, 0.011 s.
- Grupo de callbacks String WASM/Node (incluye los seis cortes JNI String recientes): `GOOS=js GOARCH=wasm CGO_ENABLED=0 APKC_JNI_STRING_REGION_MATCHES_APK_OUT=/tmp/apkc-jni-string-region-matches.apk go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -run '^TestDexJNILlamaString(RegionMatchesPorCallbackDesdeDSO|EqualsIgnoreCasePorCallbackDesdeDSO|CompareToPorCallbackDesdeDSO|ContainsPorCallbackDesdeDSO|LastIndexOfPorCallbackDesdeDSO|EndsWithPorCallbackDesdeDSO)$|^TestString(RegionMatchesComparaRegionesUTF16YCaseFoldingJava|EqualsIgnoreCaseAplicaCaseFoldingJavaYValidaNull|CompareToJavaSemantica|ContainsUsaUTF16YRechazaNull|LastIndexOfStringUtf16|EndsWithUtf16)$' -count=1 .` → `ok`, 1.835 s.
- Suite Go amplia: `go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...` → `apkc` 138.495 s y `nativearm64` 0.188 s. Son seis exclusiones por fixtures externos ausentes; no se afirma verde sin ellas.
- WASM de producción: `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-string-region-matches.wasm .` → 20.098.238 bytes, SHA-256 `04ff474c4ca143a559430fe9e6413f0a1b3aaf9821d22db0d7532d2169e8bbfe`. `gzip -9 -n` reproducible: 4.949.567 bytes, SHA-256 `00c948702fe3ef49b1d944566a0d860b533923645f8609c41cc90469aaf6aa6d`.
- Chromium con `node prueba-pestana.js`: **270 comprobaciones, 0 fallos**. La APK DEX/DSO mostró `1,1,0` y el registro marcó la DSO como `cargada`. El gate contó 604 peticiones, todas del mismo origen, y cero WebSockets. El Service Worker sirvió WASM de 20.098.238 bytes con SHA del manifiesto; el recurso gzip servido fue de 4.964.920 bytes (`10c36b028bee68e47dc33eb679ce1f0a9569997a5bf9f7552e35a04cb6a86b06`).
- Java de referencia: OpenJDK 17.0.21.1 coincide para los casos indicados. `node prueba.js` → `prueba: todo en orden`, 41 módulos ESM precacheados de 41.

## Artefactos y alcance

- APK fixture: 2.170 bytes, SHA-256 `9fa3441b2983549cf34115f5441134d3c26965908c0249b1d23a7b8c45dce0d1`.
- DSO ARM64: 4.928 bytes, SHA-256 `a3e547b463a91348d53d056c0b64e2ab0f9514c1b12e63c6ec71616237832a75`.
- Pin del emulador: `5a7622ba57fad2de3c9ab722055b90fc9473a5b0`; commit de Studio con el gitlink:
  `1af9e113b43dc26ab4defd3ffa8605c6a88138ed`.

Esto prueba ambos overloads del stub y el overload case-insensitive por callback JNI desde esta DSO
ARM64. No demuestra ART, Bionic general, otras ABIs ni fidelidad Unicode para caracteres cuya tabla
de casing difiere entre Go 1.24 y Java 17. Tampoco demuestra una app Compose o una app real completa.

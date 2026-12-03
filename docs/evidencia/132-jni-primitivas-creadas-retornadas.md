# §531 — JNI crea y devuelve arrays primitivos al DEX

Fecha: 2026-12-03. Los slots `NewBooleanArray` a `NewDoubleArray` ahora registran cada arreglo como
referencia local y respetan el límite de referencias del guest; se añade el slot `NewFloatArray`
(181). `Guest.PrimitiveArray` crea una copia Dalvik conservando descriptor, ancho y signo: `[Z`, `[B`,
`[C`, `[S`, `[I`, `[J`, `[F` o `[D`. Si un método JNI devuelve uno de esos arreglos, el intérprete
comprueba que coincide con el descriptor de retorno, lo transforma en `arregloDalvik` y luego limpia
su referencia local al cerrar el frame nativo.

`TestGuestJNINewPrimitiveArraysSnapshotWithDalvikDescriptors` crea los ocho tipos mediante su slot
JNI real y compara el descriptor y los valores Dalvik; también comprueba que `EndLocalRefFrame` los
libera. La APK integrada añade `NativeBridge.createDoubleArray()`: una DSO llama `NewDoubleArray(2)`,
usa `GetDoubleArrayElements` para escribir `{0.0, 2.0}`, libera el buffer y devuelve el `jarray`.
Dalvik verifica longitud 2 y ambos valores. La APK mantiene además la regresión de §530, donde otra
DSO transforma `4.0` en `2.0` en un arreglo recibido como argumento.

## Verificación

- `go test ./nativearm64 -count=1` → pasa en Go nativo.
- `GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1` → pasa en WASM/Node.
- `go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1` → pasa en Go nativo.
- El mismo test DEX/DSO en WASM/Node → pasa.
- Suite raíz `go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1` → `ok github.com/ajinasokan/apkc 150.133s`; las seis exclusiones requieren fixtures externas ausentes.
- WASM de producción: 19.898.926 bytes, SHA-256 `4625a0cd8b442878f5946bda317b43699fcccf2c20c8899778459a44c3b2c895`.
- APK fixture: 11.368 bytes, SHA-256 `dd7ce906e467e70f5876cda5fb56c4350d5890ffb388729f735f2e8f4060a2b5`. La DSO creadora mide 4.928 bytes, SHA-256 `e2fdaa5faa67d9155e6fca8c897067c4bc1e96e4d6bc1c5e7c4b2093157c3070`.
- `studio/prueba-pestana.js` en Chromium 270/0; 632 solicitudes del mismo origen, cero WebSockets. El worker aislado cargó las DSO, devolvió `error: ""` y DEX observó los tres resultados nuevos `2, 1, 1` (longitud, elemento 0 y elemento 1).

Este slice cubre arrays primitivos creados en JNI y devueltos a DEX. `NewObjectArray`, arrays de
referencias y objetos creados/devueltos desde JNI siguen pendientes; no afirma Bionic/ART completos
ni compatibilidad de cualquier APK.

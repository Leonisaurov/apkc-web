# §530 — JNI `double[]` en guest ARM64, DEX y WASM

Fecha: 2026-12-03. El guest Go implementa `NewDoubleArray`, `Get/ReleaseDoubleArrayElements`,
`Get/SetDoubleArrayRegion` y el acceso por `Get/ReleasePrimitiveArrayCritical`. Los elementos se
transfieren como bits IEEE-754 de 64 bits; conserva los valores especiales y no los convierte por
texto. Referencias locales/globales, descriptor `[D`, longitud, límites, alias y copia de vuelta al
DEX siguen la identidad del arreglo.

La prueba directa `TestGuestJNIDoubleArrayElementsRegionsCriticalAndReferences` cubre abort/commit,
regiones, acceso crítico, alias local/global, actualización de buffer fijado, descriptor de clase y
rechazo de longitud o región inválida. La fixture `TestDexNativoStringConsultaLongitudUTF8PorTablaJNI`
compila una APK temporal con DEX y `libnative_double_array_fixture.so`: el DEX pasa `{1.0, 4.0, 8.0}`;
la DSO ARM64 llama slots JNI 190/198, cambia mediante operaciones enteras los bits de `4.0` a
`2.0`, y el DEX comprueba retorno `1` y que `values[1] == 2.0`.

## Verificación

- `go test ./nativearm64 -count=1` → pasa en Go nativo.
- `GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -run 'TestGuestJNIDoubleArrayElementsRegionsCriticalAndReferences' -count=1` → pasa en WASM/Node.
- `go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1` → pasa en Go nativo.
- El mismo test integrado con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec` → pasa en WASM/Node.
- Suite de raíz `go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1` → `ok github.com/ajinasokan/apkc 146.749s`; se excluyen seis pruebas que requieren artefactos externos ausentes.
- Build de producción `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w'` → 19.880.287 bytes, SHA-256 `8f70a478049080fb12b92cd1494713eb20055020d75ed7809fe04827893f772e`.
- APK reproducible escrita por el test: 10.722 bytes, SHA-256 `cb616645fff972c44798c8e1039a4cc08337a3ed785f77731deb13c1be0c2923`; la DSO mide 4.928 bytes, SHA-256 `d3010b661d2a02fd1fe80c5e327d4662dcefb4a36a7db4a9178d74616f940d07`.
- Chromium ejecutó con éxito el escenario JNI desde la APK en el worker aislado: actividad `prueba.nativefixture.NativeActivity`, error vacío, DEX observó el retorno y arreglo esperados, y `libnative_double_array_fixture.so` aparece cargada. La primera corrida de `prueba-pestana.js` sin `ANDROID_JAR` hizo 91 comprobaciones bien y 1 mal: la comprobación offline de repintado no tenía modelo previo. Al repetir con el `android.jar` SDK 34, `prueba-pestana.js` terminó **270 comprobaciones bien, 0 mal**, 648 solicitudes del mismo origen y cero WebSockets; el build completo creó el modelo previo.

Esto prueba `double[]` con una DSO sintética concreta, no todas las operaciones JNI ni compatibilidad general. Siguen pendientes los argumentos y retornos escalares `double` en métodos JNI, arrays creados/devueltos por JNI, Bionic/ART completos, otras ABI, Termux y Godot.

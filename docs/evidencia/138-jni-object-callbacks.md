# §537 — DSO ARM64 recibe el objeto que devuelve un callback DEX

Fecha: 2026-12-03. El guest conecta `CallObjectMethodA` (slot 36) con el invocador de métodos de
instancia DEX. Valida que la firma retorne referencia, convierte un objeto DEX o una cadena en un
`jobject` local del frame JNI y conserva la identidad del objeto. Los retornos nulos permanecen como
`null`; objetos sin identidad JNI explícita fallan con un error acotado. La referencia creada se
invalida al cerrar su frame local.

La APK fixture compila una segunda DSO ARM64. Esta obtiene `readPayload()Ljava/lang/Object;` mediante
`GetMethodID`, llama con `CallObjectMethodA` y retorna el `jobject` recibido al método nativo DEX.
DEX compara el resultado con la misma instancia creada antes de cruzar el callback e imprime `1`.
El mismo fixture conserva las pruebas previas de arrays, escalares, campos, callbacks `void`/`int` y
`ArrayStoreException`; el sufijo observado es `4.125, 37, 37, 1, ArrayStoreException caught by DEX`.

## Verificación

- `go test ./nativearm64 -run 'TestGuestJNI(ObjectArray|NewObjectArray|ExceptionPending|InstanceMethodA|ObjectMethodA)' -count=1` → pasa en Go nativo.
- El mismo test focal de `nativearm64` pasa con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec`.
- `go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1` → APK DEX/DSO/callback pasa en Go nativo.
- El mismo test integrado pasa en WASM/Node.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc 136.678s`; `nativearm64` termina en 0.053 s.
- WASM de producción: 20.281.274 bytes; SHA-256 `9469e2e4a5168c8d9558a6bb8ee8652310b7cd911a61f68faf4002ac8f3dd23a`.
- Recurso gzip servido por el service worker: 5.012.542 bytes; SHA-256 `a542b60af8417158c4f9e880d662951f5bd9288954383de0699887cd4ec552e8`.
- APK fixture: 15.446 bytes; SHA-256 `c77fa51ba8e5f2f86852ccf684ae93f436b0502ee34d4ecc6a6ff9437f42f14b`.
- `libnative_object_callback_fixture.so`: 4.928 bytes; SHA-256 `9be4ac972e81c500bcf4412a416dbd563bb04beff5b0fa1d6bb65213fd99666a`.
- Chromium: **270 comprobaciones bien, 0 mal**, 595 solicitudes del mismo origen y cero WebSockets. La APK fixture imprime `1` por identidad preservada.

El APK se exporta desde el test integrado con `APKC_NATIVE_STRING_APK_OUT`. Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-object-callback.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-object-callback.wasm .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

La prueba de Chromium usa `APK_FIXTURE_NATIVE=/tmp/apkc-jni-object-callback.apk`,
`APKC_WASM=/tmp/apkc-jni-object-callback.wasm`, SDK 34 y `CHROME_BIN=/usr/bin/chromium`. El runner
valida el sufijo `4.125, 37, 37, 1, ArrayStoreException caught by DEX` y que no haya WebSockets.

Este corte cubre solo `CallObjectMethodA` para callbacks a métodos DEX disponibles, descriptor de
retorno de objeto/array y objetos que implementan el adaptador de identidad JNI (más cadenas Go).
No añade las variantes `V`, otras familias `Call*Method`, callbacks a APIs Java externas, resolución
completa de IDs ni compatibilidad general con JNI/ART.

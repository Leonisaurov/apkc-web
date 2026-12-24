# §536 — DSO ARM64 invoca métodos de instancia DEX mediante `jmethodID`

Fecha: 2026-12-02. El guest conecta `CallVoidMethodA` y `CallIntMethodA` con un invocador que instala
el runtime DEX. La DSO ARM64 obtiene el `jclass` con `GetObjectClass`, solicita dos IDs con
`GetMethodID`, prepara el parámetro `jvalue.i`, modifica el objeto con `CallVoidMethodA` y consulta
el resultado con `CallIntMethodA`. El runtime resuelve virtualmente en la clase concreta del
receptor, ejecuta el cuerpo DEX y conserva el mismo objeto. Una APK fixture imprime `37` como retorno
y `37` al leer el campo DEX que modificó el callback.

La misma APK sigue verificando el manejo de `ArrayStoreException` de §535 y termina con el marcador
`ArrayStoreException caught by DEX`. `studio/prueba-pestana.js` exige el sufijo
`4.125, 37, 37, ArrayStoreException caught by DEX`, así que Chromium comprueba la ejecución de los
dos callbacks y la captura de la excepción desde el worker WASM.

## Verificación

- `go test ./nativearm64 -run 'TestGuestJNI(ObjectArray|NewObjectArray|ExceptionPending|InstanceMethodA)' -count=1` → pasa en Go nativo.
- El mismo test focal de `nativearm64` pasa con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec`.
- `go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1` → APK DEX/DSO y callbacks pasan en Go.
- El mismo test integrado DEX/DSO/callback pasa en WASM/Node.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc 138.477s`; `nativearm64` pasa en 0.060 s.
- WASM materializado: 20.277.138 bytes; SHA-256 `f8a8d555b765be0588bfa22081fe82617566c25075b5b1a99713148c39995509`.
- Recurso gzip servido por service worker: 5.011.802 bytes; SHA-256 `46061ba736c849902a092493dcd78c8dabcc64552b7d15aa4ce955e215301e39`.
- APK fixture: 14.790 bytes; SHA-256 `928017b95cc62faa51dd240be291928ff9f9a706b30a966e3ebfa064cf5355d0`.
- `libnative_instance_callback_fixture.so`: 4.928 bytes; SHA-256 `8f9a143b2163a0d15d0d885dfaf6125ebbf0f284dd514f0dc0adff6542a80059`.
- Chromium termina **270 comprobaciones bien, 0 mal**, con 571 solicitudes del mismo origen y cero WebSockets. El worker valida el sufijo `4.125, 37, 37, ArrayStoreException caught by DEX`.

El APK se exporta desde el propio test integrado usando `APKC_NATIVE_STRING_APK_OUT`. Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-instance-callback.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -o /tmp/apkc-jni-instance-callback.wasm .
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

La prueba Chromium usa `APK_FIXTURE_NATIVE=/tmp/apkc-jni-instance-callback.apk`,
`APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["4.125","37","37","ArrayStoreException caught by DEX"],"biblioteca":"libnative_instance_callback_fixture.so"}'`,
`APKC_WASM=/tmp/apkc-jni-instance-callback.wasm`, SDK 34 y `CHROME_BIN=/usr/bin/chromium`.

Este corte admite solo `CallVoidMethodA` y `CallIntMethodA` con métodos DEX disponibles, un receptor
`objetoDalvik` y los parámetros representables por los tipos JNI implementados. Las demás familias
`Call*Method`, las variantes `V`/variádicas, callbacks a APIs Java externas, las llamadas no virtuales
y la validación completa de `GetMethodID` siguen pendientes. No afirma compatibilidad general JNI,
ART ni de aplicaciones completas.

# §543 — una DSO ARM64 invoca un método estático DEX con retorno `int`

Fecha: 2026-12-03. Se añade `CallStaticIntMethodA` (slot 131) y se conecta `GetStaticMethodID`
(slot 113) con el intérprete DEX. El puente valida el ID estático y la clase propietaria, decodifica
los valores `jvalue[]` por descriptor y ejecuta el método estático sin receptor.

La APK fixture contiene una DSO ARM64 que obtiene `sumStatic(II)I`, pasa `11` y `31` en `jvalue.i`
y llama a `CallStaticIntMethodA`. El método `static` del DEX los suma y la DSO devuelve `42` a la
llamada Java nativa. Un test directo verifica la clase, descriptor, valores de argumento y retorno.

## Verificación

- `go test ./nativearm64 -run '^TestGuestJNIStaticIntMethodAReturnsDEXResult$' -count=1` → pasa.
- El test directo pasa también con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec`.
- `TestDexNativoStringConsultaLongitudUTF8PorTablaJNI` → pasa en Go nativo y WASM/Node; el sufijo
  de salida confirma `3.125, 1.625, -128, 65535, -32768, 42, ArrayStoreException caught by DEX`.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc
  167.264s`; `nativearm64` termina en 0.087 s.
- WASM de producción: 20.311.303 bytes; SHA-256
  `341b249d3f63ff9da37a2dd8a58c3cfb0cf6e48faa98070976a8ee0bff79fce9`.
- Recurso gzip servido por el service worker: 5.017.676 bytes; SHA-256
  `5559d54c963139efd53cbfe6f088ff36432d7fc62ec23081ee343b67da60e166`.
- APK fixture: 20.637 bytes; SHA-256
  `407d11c9b875c4e7e71246d7d2fedd79c9acfff94c4952f27135214c44e56927`.
- `libnative_static_int_callback_fixture.so`: 4.928 bytes; SHA-256
  `3734a3cc703bb35317f4cd0dfc32e5f59530e7a1aac5707a044656b1b4e6c98d`.
- Chromium: **270 comprobaciones bien, 0 mal**, 602 solicitudes del mismo origen y cero WebSockets.
  La APK devuelve `42` desde `sumStatic(11,31)`.

Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-static-int-callback.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-static-int-callback.wasm .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIStaticIntMethodAReturnsDEXResult$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium corrió `studio/prueba-pestana.js` con `APK_FIXTURE_NATIVE` apuntando a esta APK,
`APKC_WASM=/tmp/apkc-jni-static-int-callback.wasm`, SDK 34 y
`CHROME_BIN=/usr/bin/chromium`. El runner exige la salida completa de la APK y no observa WebSockets.
Esto demuestra `CallStaticIntMethodA` y un método estático DEX concreto. Otras familias estáticas,
variantes `V`, callbacks a APIs Java externas, otras ABIs y ART/Bionic general siguen pendientes.

# §540 — una DSO ARM64 recibe un `double` desde un callback DEX

Fecha: 2026-12-03. Se incorpora `CallDoubleMethodA` en el slot JNI 60. La llamada valida que el
método DEX declare retorno `D`, llama al método mediante su `jmethodID` y devuelve el valor en `D0`.
El intérprete guarda algunos retornos DEX `return-wide` como el patrón IEEE-754 en un `int64`; el
puente ahora decodifica esos bits según el descriptor `D` antes de escribir el registro FP.

La APK fixture contiene una DSO ARM64 que resuelve `readCallbackDouble()D` y llama a
`CallDoubleMethodA`. El método DEX devuelve `3.125`; la DSO retorna el mismo `double` en `D0` y la
salida DEX confirma `3.125`. Una prueba directa comprueba los 64 bits exactos del registro y usa la
representación `int64` de `return-wide` para cubrir el cruce real del intérprete.

## Verificación

- `go test ./nativearm64 -run '^TestGuestJNIInstanceDoubleMethodAReturnsInD0$' -count=1` → pasa.
- El test directo pasa también con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec`.
- `TestDexNativoStringConsultaLongitudUTF8PorTablaJNI` → pasa en Go nativo y WASM/Node; la salida
  termina `1099511627793, 3.125, ArrayStoreException caught by DEX`.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc
  150.317s`; `nativearm64` termina en 0.073 s.
- WASM de producción: 20.288.673 bytes; SHA-256
  `016d8616ba1317f479088e9e3b2b007f76d073a62b228dd7e4d5435553d69086`.
- Recurso gzip servido por el service worker: 5.012.192 bytes; SHA-256
  `32181a66948364bc67f1052902fdc54d07f44f85ce469d786c051541250bc7fa`.
- APK fixture: 17.389 bytes; SHA-256
  `9946e254aa29691ff773890477cbbff630b0210380a38d17c2d5071120a5cb69`.
- `libnative_double_callback_fixture.so`: 4.928 bytes; SHA-256
  `43ce93b8d117a4df662c57b53e8d52ea58063a4784504b8cf77b46d8c66d2f70`.
- Chromium: **270 comprobaciones bien, 0 mal**, 583 solicitudes del mismo origen y cero WebSockets.
  La APK devuelve `3.125` desde el callback JNI.

Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-double-callback.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-double-callback.wasm .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIInstanceDoubleMethodAReturnsInD0$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium corrió `studio/prueba-pestana.js` con `APK_FIXTURE_NATIVE` apuntando a esta APK,
`APKC_WASM=/tmp/apkc-jni-double-callback.wasm`, SDK 34 y
`CHROME_BIN=/usr/bin/chromium`. El runner exige la salida completa de la APK y no observa WebSockets.
Esto demuestra una firma DEX `()D` y una DSO ARM64 sintética concreta. Las demás familias JNI,
variantes `V`, callbacks a APIs Java externas, otras ABIs y ART/Bionic general siguen pendientes.

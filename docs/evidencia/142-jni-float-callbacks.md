# §541 — una DSO ARM64 recibe un `float` desde un callback DEX

Fecha: 2026-12-03. Se incorpora `CallFloatMethodA` en el slot JNI 57. La llamada valida el retorno
DEX `F`, interpreta los bits IEEE-754 de 32 bits que salen por `return` y devuelve el `jfloat` en
`S0`. Una prueba directa comprueba los bits de baja palabra del registro FP.

La APK fixture añade una DSO ARM64 que resuelve `readCallbackFloat()F` y llama a
`CallFloatMethodA`. El método DEX devuelve `1.625f`; la DSO conserva el valor en `S0` y la salida DEX
confirma `1.625`. La fixture ejecuta también el callback `double` de §540.

## Verificación

- `go test ./nativearm64 -run '^TestGuestJNIInstanceFloatMethodAReturnsInS0$' -count=1` → pasa.
- El test directo pasa también con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec`.
- `TestDexNativoStringConsultaLongitudUTF8PorTablaJNI` → pasa en Go nativo y WASM/Node; la salida
  termina `1099511627793, 3.125, 1.625, ArrayStoreException caught by DEX`.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc
  155.725s`; `nativearm64` termina en 0.144 s.
- WASM de producción: 20.291.735 bytes; SHA-256
  `24b22b77ffb9752fd5d10aebe0895ba6d1eb046df4d2df14f4caaa192854193e`.
- Recurso gzip servido por el service worker: 5.013.183 bytes; SHA-256
  `ca00093febc6a485075d2ecdc4a82252ae3a26a6d021e07c0614119d8c311638`.
- APK fixture: 18.048 bytes; SHA-256
  `75b2ced68b383fce2607bee84e1c0004fff3af24495f7211aa938c3b417d249f`.
- `libnative_float_callback_fixture.so`: 4.928 bytes; SHA-256
  `9d6614897451d32cbe91cafe0f2e0b9ed180f4ad104294d6d1e799b6682654f1`.
- Chromium: **270 comprobaciones bien, 0 mal**, 610 solicitudes del mismo origen y cero WebSockets.
  La APK devuelve `1.625` desde el callback JNI.

Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-float-callback.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-float-callback.wasm .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIInstanceFloatMethodAReturnsInS0$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium corrió `studio/prueba-pestana.js` con `APK_FIXTURE_NATIVE` apuntando a esta APK,
`APKC_WASM=/tmp/apkc-jni-float-callback.wasm`, SDK 34 y
`CHROME_BIN=/usr/bin/chromium`. El runner exige la salida completa de la APK y no observa WebSockets.
Esto demuestra una firma DEX `()F` y una DSO ARM64 sintética concreta. Las demás familias JNI,
variantes `V`, callbacks a APIs Java externas, otras ABIs y ART/Bionic general siguen pendientes.

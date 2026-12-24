# §542 — una DSO ARM64 recibe `byte`, `char` y `short` desde callbacks DEX

Fecha: 2026-12-03. Se incorporan `CallByteMethodA` (slot 42), `CallCharMethodA` (slot 45) y
`CallShortMethodA` (slot 48). Cada llamada valida el descriptor DEX (`B`, `C` o `S`), lee el
resultado de la máquina Java y aplica la extensión JNI correcta: `byte` y `short` con signo, `char`
sin signo.

La APK fixture contiene tres DSO ARM64 que consultan `readCallbackByte()B`, `readCallbackChar()C` y
`readCallbackShort()S`. DEX retorna los límites `-128`, `65535` y `-32768`; la salida de la APK
confirma que los valores conservan su ancho y signo al volver desde cada DSO. Las pruebas directas
usan patrones que fuerzan truncado de 8/16 bits, además de validar los tres slots.

## Verificación

- `go test ./nativearm64 -run '^TestGuestJNINarrowMethodAReturnsNormalizeWidth$' -count=1` → pasa.
- El test directo pasa también con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec`.
- `TestDexNativoStringConsultaLongitudUTF8PorTablaJNI` → pasa en Go nativo y WASM/Node; el sufijo
  de salida es `3.125, 1.625, -128, 65535, -32768, ArrayStoreException caught by DEX`.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc
  155.133s`; `nativearm64` termina en 0.131 s.
- WASM de producción: 20.296.507 bytes; SHA-256
  `8a2ff2f9f6a83c98858e608a78aaae845b4db20164855e5e72cd2f0cb4694708`.
- Recurso gzip servido por el service worker: 5.013.977 bytes; SHA-256
  `d3e87c47e2ea0696ea3e59657cd895d12602e6e51401ed849b342b4a308e0553`.
- APK fixture: 19.951 bytes; SHA-256
  `5e80bd0cfa75f95c5bce4154ba48f386fa686bd1d57b93b067171a77cd637da5`.
- DSOs ARM64 de la fixture, cada una de 4.928 bytes:
  - `libnative_byte_callback_fixture.so`: SHA-256
    `c68af5fc27b588d32fb9f8985cc3eb7f0294ae05a6e7049a249704a04e53b874`.
  - `libnative_char_callback_fixture.so`: SHA-256
    `c60a16f9aef2b95d94b0a31ca72c5fec00b533789f626a49b83660d5ef5fa0cd`.
  - `libnative_short_callback_fixture.so`: SHA-256
    `c8a73e0982efa80f599cebf60ec318c95353b7f322ddda613617b52d862d8398`.
- Chromium: **270 comprobaciones bien, 0 mal**, 602 solicitudes del mismo origen y cero WebSockets.
  La APK devuelve los tres límites correctamente.

Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-narrow-callback.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-narrow-callback.wasm .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNINarrowMethodAReturnsNormalizeWidth$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium corrió `studio/prueba-pestana.js` con `APK_FIXTURE_NATIVE` apuntando a esta APK,
`APKC_WASM=/tmp/apkc-jni-narrow-callback.wasm`, SDK 34 y
`CHROME_BIN=/usr/bin/chromium`. El runner exige la salida completa de la APK y no observa WebSockets.
Esto demuestra tres retornos DEX y DSOs ARM64 sintéticas concretas. Las demás familias y variantes
JNI, callbacks a APIs Java externas, otras ABIs y ART/Bionic general siguen pendientes.

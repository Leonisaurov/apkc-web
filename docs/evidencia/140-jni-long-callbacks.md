# §539 — DSO ARM64 pasa y recibe valores `long` en callbacks DEX

Fecha: 2026-12-03. El guest conecta `CallLongMethodA` (slot 54) con el invocador de instancia DEX.
Valida el descriptor `J`, lee `jvalue.j` como 64 bits y retorna el `jlong` en X0 sin truncarlo.

La APK fixture añade una DSO ARM64 que resuelve `addSeven(J)J` con `GetMethodID`, guarda el
argumento de 64 bits en `jvalue.j` e invoca `CallLongMethodA`. DEX suma 7 a `1099511627786` y la
salida confirma `1099511627793`, por encima de 32 bits. La fixture mantiene callbacks de objeto y
booleano y termina con `ArrayStoreException caught by DEX`.

## Verificación

- `go test ./nativearm64 -run '^TestGuestJNIInstanceLongMethodAPreserves64Bits$' -count=1` → pasa.
- El mismo test unitario pasa con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec`.
- `TestDexNativoStringConsultaLongitudUTF8PorTablaJNI` → APK DEX/DSO/callback pasa en Go nativo y WASM/Node.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc 142.059s`; `nativearm64` termina en 0.063 s.
- WASM de producción: 20.284.943 bytes; SHA-256 `0c4ea5c9e37cc48c71a53458f9f9a7ac996af1ffd489a10b5bbdb4df2eba4079`.
- Recurso gzip servido por el service worker: 5.011.883 bytes; SHA-256 `a243900466dbc80d186ae755bb386e9c2581293ea4f3984c96a9a68a174616d2`.
- APK fixture: 16.739 bytes; SHA-256 `e6b4ebebdffaa9530f15e0d70fc1d82e5d2cc864cf0d8ac2863539b5930e352d`.
- `libnative_long_callback_fixture.so`: 4.928 bytes; SHA-256 `f36d179cf6b8f5eebbe394313016033e2814735310d87d805430330b17de1c25`.
- Chromium: **270 comprobaciones bien, 0 mal**, 588 solicitudes del mismo origen y cero WebSockets. La APK devuelve `1099511627793`.

El APK se exporta mediante `APKC_NATIVE_STRING_APK_OUT`. Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-long-callback.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-long-callback.wasm .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIInstanceLongMethodAPreserves64Bits$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium usa `APK_FIXTURE_NATIVE=/tmp/apkc-jni-long-callback.apk`,
`APKC_WASM=/tmp/apkc-jni-long-callback.wasm`, SDK 34 y `CHROME_BIN=/usr/bin/chromium`. El runner
valida el sufijo `4.125, 37, 37, 1, 1, 0, 1099511627793, ArrayStoreException caught by DEX` y cero
WebSockets.

Este corte añade solo `CallLongMethodA` y callbacks `A` para métodos DEX presentes. Las variantes
`V`, otras firmas `Call*Method` y callbacks a APIs Java externas siguen pendientes; no representa
compatibilidad completa JNI/ART.

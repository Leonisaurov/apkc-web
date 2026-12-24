# §538 — DSO ARM64 invoca un callback DEX con retorno `boolean`

Fecha: 2026-12-03. El guest conecta `CallBooleanMethodA` (slot 39) con el invocador de métodos de
instancia DEX. Valida el descriptor de retorno `Z`, lee argumentos de `jvalue[]` y normaliza el
resultado a `JNI_TRUE` (1) o `JNI_FALSE` (0), incluso si el host devuelve un entero no canónico.

La APK fixture añade una DSO ARM64 que resuelve `isPositive(I)Z` con `GetMethodID`, pasa el entero en
`jvalue.i` e invoca el método mediante `CallBooleanMethodA`. DEX devuelve verdadero para 5 y falso
para 0; la salida verifica ambos `1, 0`. La APK también mantiene la prueba de identidad del objeto de
§537 y termina con `ArrayStoreException caught by DEX`.

## Verificación

- `go test ./nativearm64 -run '^TestGuestJNIInstanceBooleanMethodANormalizesReturn$' -count=1` → pasa.
- El mismo test unitario pasa con `GOOS=js GOARCH=wasm` y `go_js_wasm_exec`.
- Test integrado `TestDexNativoStringConsultaLongitudUTF8PorTablaJNI` → pasa en Go nativo y WASM/Node.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc 141.420s`; `nativearm64` termina en 0.032 s.
- WASM de producción: 20.283.193 bytes; SHA-256 `0f4044516794e3f30bfb7650e299799bf285f410f900ad3f662e8ec586efbb19`.
- Recurso gzip servido por el service worker: 5.012.711 bytes; SHA-256 `a88d20faca687b2416832d02c0c54aaf9f27beab1f4eb0f5dce2b743edee304d`.
- APK fixture: 16.096 bytes; SHA-256 `86d1b95b6911efb825f7eb8085d403eeb3a1c0f513d030186a3ea51ca6358fce`.
- `libnative_boolean_callback_fixture.so`: 4.928 bytes; SHA-256 `036b3974cc46cc9e298639567970ffdd47b9a7203de2a3beb4a38484be5ecc7a`.
- Chromium: **270 comprobaciones bien, 0 mal**, 603 solicitudes del mismo origen y cero WebSockets. La APK imprime `1, 0` para los retornos booleanos.

El APK se exporta con `APKC_NATIVE_STRING_APK_OUT`. Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-boolean-callback.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-boolean-callback.wasm .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIInstanceBooleanMethodANormalizesReturn$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium usa `APK_FIXTURE_NATIVE=/tmp/apkc-jni-boolean-callback.apk`,
`APKC_WASM=/tmp/apkc-jni-boolean-callback.wasm`, SDK 34 y `CHROME_BIN=/usr/bin/chromium`. El runner
verifica el sufijo `4.125, 37, 37, 1, 1, 0, ArrayStoreException caught by DEX` y cero WebSockets.

Este corte añade únicamente `CallBooleanMethodA`; los callbacks siguen limitados a métodos DEX
disponibles, receptores `objetoDalvik` y las otras formas ya medidas (`CallObjectMethodA`,
`CallIntMethodA`, `CallVoidMethodA`). Otras familias/variantes JNI y callbacks a APIs Java externas
siguen pendientes.

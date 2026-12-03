# §544 — llamadas estáticas JNI `A` con los nueve retornos primitivos

Fecha: 2026-12-03. Se conectan `CallStaticBoolean/Byte/Char/Short/Int/Long/Float/Double/VoidMethodA`
en los slots 119, 122, 125, 128, 131, 134, 137, 140 y 143. `GetStaticMethodID` (slot 113) entrega
un ID que el guest valida junto con la clase propietaria y el descriptor exacto de retorno antes de
ejecutar el método DEX estático.

Los argumentos siguen entrando por `jvalue[]`. El retorno `boolean` se normaliza a 0/1; `byte` y
`short` se extienden con signo y `char` sin signo; `int` y `long` conservan su ancho. `float` se
escribe en S0 y `double` en D0. Para `F` y `D`, el puente decodifica los bits raw que DEX entrega en
los registros de retorno; `void` no intenta leer un valor. Una familia JNI con descriptor distinto
se rechaza antes de llamar al host DEX.

La APK fixture contiene tres DSOs ARM64 generadas por helpers Go. Consultan métodos estáticos DEX
reales: el callback booleano produce `1`, el double produce `2.875` y el callback `void` actualiza
un campo estático que DEX lee como `9`. Una tabla de pruebas directas cubre las nueve familias,
incluye valores estrechos con extensión y valores float/double con bits raw, y confirma el rechazo
de un descriptor incompatible.

## Verificación

- Go nativo: las pruebas focales JNI y `TestDexNativoStringConsultaLongitudUTF8PorTablaJNI` pasan.
- WASM/Node: las mismas pruebas directas e integradas pasan con `go_js_wasm_exec`.
- Suite del módulo: `go test ./...` con seis exclusiones documentadas termina `ok` en 142.058 s;
  `nativearm64` termina en 0.111 s. Las exclusiones corresponden a fixtures externos ausentes.
- Chromium: `prueba-pestana.js` termina **270 comprobaciones bien, 0 mal**, con 602 solicitudes
  locales y cero WebSockets. La APK devuelve `1, 2.875, 9` por los callbacks estáticos.
- WASM de producción: 20.298.253 bytes, SHA-256
  `bb5814514b09fda36bccccdebbde4c5e073c32b4a715ddf1c2ce8a514cd6bb20`.
- Recurso WASM gzip que sirve el service worker: 5.020.561 bytes, SHA-256
  `e1e61d909a6dfb2a83570b0665c77406da554758794507f2f204b6745fc17b0d`.
- APK fixture: 22.610 bytes, SHA-256
  `3d1dcfbd3704cc7613acf52e0287b7861ce20cb0fb93f5e94ab0aa034219088b`.
- DSOs, 4.928 bytes cada una:
  - `libnative_static_boolean_callback_fixture.so`: SHA-256
    `2fb93d3cf6f95866088a2796ca71d48b437cd0e5de177f74d3bb47a4404b30e6`.
  - `libnative_static_double_callback_fixture.so`: SHA-256
    `2210b4c7f9cba5a9cab53ef5f43ec2bc4f2eeafb03058ac4e8228217259319da`.
  - `libnative_static_void_callback_fixture.so`: SHA-256
    `58fa446a8a753b5174883796ef37eb771e695b6975f01f435860ad5ca71d00c5`.

Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-static-primitives.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-jni-static-primitives.wasm .
go test ./nativearm64 -run '^TestGuestJNIStatic(PrimitiveMethodAResults|IntMethodAReturnsDEXResult|MethodARejectsMismatchedReturnType)$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIStatic(PrimitiveMethodAResults|IntMethodAReturnsDEXResult|MethodARejectsMismatchedReturnType)$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium se ejecutó con `studio/prueba-pestana.js`, `CHROME_BIN=/usr/bin/chromium`, el WASM y la APK
fixture anteriores, una APK de idiomas (`APK_FIXTURE_I18N`) para mantener completo el runner y el
keystore de pruebas. `APK_FIXTURE_NATIVE_EXPECTED` verificó la actividad
`prueba.nativefixture.NativeActivity`, el sufijo `1, 2.875, 9, ArrayStoreException caught by DEX` y
una DSO cargada. Esta prueba cubre estos métodos estáticos DEX concretos; llamadas estáticas de
objeto, variantes `V`, APIs Java externas, ART/Bionic general y otras ABIs siguen pendientes.

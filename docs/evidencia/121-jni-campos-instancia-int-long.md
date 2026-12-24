# §520 — IDs JNI y campos de instancia `int`/`long`

El 2026-12-02, el guest ARM64 dejó de devolver un `jfieldID` fijo para cada consulta. `GetFieldID`
ahora normaliza la clase a descriptor, lee nombre y firma desde memoria invitada y cachea un ID por
tripleta clase/nombre/firma. Los slots JNI 100/109 (`GetIntField`/`SetIntField`) y 101/110
(`GetLongField`/`SetLongField`) validan que el ID corresponda al tipo esperado, resuelven el
`jobject` y comparten lectura/escritura con el mapa `campos` del objeto Dalvik. `long` conserva los
64 bits, incluido el signo.

La prueba directa usa los punteros de la tabla `JNIEnv`, verifica estabilidad del ID, IDs distintos
para campos distintos, lectura y escritura de `int` y `long`, y rechazo de IDs con firma incorrecta.
También valida que el adaptador del objeto Dalvik lea el campo que modificó JNI. La fixture de
integración empaqueta una APK con DEX, una DSO ARM64 de longitud de string y dos DSO ARM64 pequeñas:
una hace `GetFieldID` + `GetIntField` + `SetIntField`, la otra hace `GetFieldID` + `GetLongField` +
`SetLongField`. Cada método incrementa el campo y lo lee de nuevo; dos llamadas consecutivas producen
`1, 2` para cada tipo. La actividad imprime `7, 0, 1, 2, 1, 2` (`Hola ñ`/null, `int` y `long`).

## Comprobación reproducible

Desde `/workspace/apkc-web`, con el entorno Go del Cloud:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-browser-jni-field.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 -v .
```

Ese comando se corre desde el módulo `apkc/`. La prueba focal pasa en Go nativo. La prueba directa
de IDs y los accesos a los slots pasan también en Go nativo:

```sh
go test ./nativearm64 -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 -v
```

Las mismas dos pruebas pasan bajo WASM/Node:

```sh
cd /workspace/apkc-web/apkc
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-jni-fields.wasm .
```

La batería amplia termina `ok` en 139.427 s con los seis tests que dependen de fixtures locales
ausentes excluidos explícitamente:

```sh
cd /workspace/apkc-web/apkc
go test -skip '^(TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto|TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$' -count=1 ./...
```

Sin `-skip`, tres pruebas fallan porque faltan `APK_FDROID` y
`~/.cache/apkc-web/fase-d-evidencia/preview-post.json`. Con `studio/prueba-pestana.js`, Chromium
ejecuta la APK fixture en el worker Go/WASM aislado: **270 comprobaciones bien, 0 mal**, seis líneas
esperadas, 595 peticiones del mismo origen y cero WebSockets. Los intentos JNI registran como
cargadas las tres bibliotecas de la fixture.

```sh
cd /workspace/apkc-web
PREFIX=/tmp/apkc-jni-fields-runtime \
APKC_WASM=/tmp/apkc-jni-fields.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-field.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2"],"biblioteca":"libnative_long_field_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y límites

- APK fixture: 3.069 bytes, SHA-256 `40e3487734e85e94b01a2af1429bb455dc91d1ad852c0117aae7e689903d9ae6`.
- `libnative_int_field_fixture.so`: SHA-256 `2065db2c12a1479a356b178a0de37bc2e6642f03e001e69e8d0c45c591cf260f`.
- `libnative_long_field_fixture.so`: SHA-256 `f7c3f629e64a0b1749614e1cd4909a76fe08aa3d296310a73a0d9cd9355f0a81`.
- WASM de producción: 19.839.584 bytes, SHA-256
  `4a1cde931881fcd7640357279c56c18986dd6d6c1458d6d87192985c05d5efc3`; Chromium sirvió su gzip
  de 4.932.382 bytes, SHA-256 `447ffd031576de5e123b52166d5c5b3defaccd1273a116d144b5a5d86dea1699`.

Esto cubre solo campos de instancia `int` y `long` de objetos DEX entregados al guest. No hay campos
estáticos, otros tipos de campo, creación JNI general de objetos, verificación de existencia o
accesibilidad como ART, ni excepciones JNI completas. Las dos bibliotecas de campos son fixtures
ARM64 sintéticas; el resultado demuestra su ejecución por el CPU Go/WASM, no compatibilidad con
liberías reales arbitrarias. Go/WASM/Chromium no se convierte por esto en ART, Bionic ni una app
Android completa.

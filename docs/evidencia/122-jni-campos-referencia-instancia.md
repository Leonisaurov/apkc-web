# §521 — campos JNI de referencia conservan identidad Dalvik

El 2026-12-02, el guest ARM64 implementa `GetObjectField` y `SetObjectField` en los slots JNI 95 y
104. Ambos usan el `jfieldID` cacheado por clase/nombre/firma de §520 y exigen que la firma del
campo sea una referencia de clase `L...;`. `GetObjectField` crea un handle local para el objeto que
expone el adaptador; `SetObjectField` escribe en el mismo mapa de campos Dalvik y admite `null`.
`IsSameObject` confirma que las referencias JNI nuevas señalan a la misma identidad host, y el
adaptador normaliza strings y bitmaps de JNI sin copiar su identidad.

La prueba de slots cubre lectura de la referencia inicial, escritura, lectura de vuelta, comparación
de identidad y escritura de `null`. Una APK fixture integra cuatro DSO ARM64 y un DEX. La cuarta
DSO consulta `payload` con `GetFieldID`, ejecuta `SetObjectField`/`GetObjectField` y devuelve el
resultado de `IsSameObject`; después, el propio DEX verifica que `bridge.payload` y `payload` sean
la misma referencia. La salida completa es `7, 0, 1, 2, 1, 2, 1, 1`.

## Comprobación reproducible

Desde el repositorio, con el entorno Go del Cloud:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-browser-jni-object-field.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 -v .
go test ./nativearm64 -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-jni-object-fields.wasm .
```

Las pruebas focales pasan en Go nativo y Go/WASM/Node. La suite Go amplia terminó `ok` en 138.013 s
con seis pruebas que requieren fixtures locales ausentes excluidas explícitamente:

```sh
go test -skip '^(TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto|TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$' -count=1 ./...
```

La batería `studio/prueba-pestana.js` terminó con **270 comprobaciones bien y 0 mal**, 595
solicitudes del mismo origen y cero WebSockets. Chromium ejecutó la APK fixture en el worker
Go/WASM aislado y observó la salida de ocho valores. La variable `APK_FIXTURE_NATIVE_EXPECTED`
comprueba actividad, salida y carga de `libnative_object_field_fixture.so`:

```sh
cd /workspace/apkc-web
source /workspace/.cache/apkc-env/env.sh
PREFIX=/tmp/apkc-jni-object-fields-runtime \
APKC_WASM=/tmp/apkc-jni-object-fields.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-object-field.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2","1","1"],"biblioteca":"libnative_object_field_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y límites

- APK fixture: 3.720 bytes, SHA-256 `3f26f0e698007f0e439f18026a72bc63394c88f448247da019079e0aac35d13e`.
- `libnative_object_field_fixture.so`: SHA-256
  `93628c64311d428b6852906e6881dc4772d656e8ad0dfbd11cfcbe5fe9a30d4d`.
- WASM de producción: 19.858.792 bytes, SHA-256
  `b74d2beb440fe8c5d7d5eac263b0c9d5906a8e7ae6ad14b0da366c2daf19cca4`.

La cobertura solo incluye campos de instancia con descriptor `L...;`, referencias locales de una
sola ejecución y los adaptadores Dalvik actuales. No valida asignabilidad de clases, visibilidad,
excepciones JNI de ART ni campos estáticos. Los descriptores de arreglo `[...` siguen sin admitirse
en estos slots. La fixture de objeto es una DSO ARM64 sintética; no prueba una biblioteca arbitraria,
Bionic general ni ejecución Android completa.

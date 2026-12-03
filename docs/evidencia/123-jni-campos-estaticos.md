# §522 — campos estáticos JNI comparten estado con DEX

El 2026-12-02, el guest ARM64 añade `GetStaticFieldID` (slot 144), lectura estática de objeto/int/long
(145/150/151) y escritura de objeto/int/long (154/159/160). Los field IDs distinguen y cachean por
separado los campos estáticos y los de instancia, aunque coincidan clase, nombre y firma. El nuevo
adaptador `JNIStaticFieldAccess` conecta esos slots con `claseDalvik.estaticos`; el emulador lo
conecta antes de cargar la biblioteca y antes de invocar un método nativo.

La prueba de slots pasa por IDs estáticos estables, separación frente a IDs de instancia,
`Get/SetStaticIntField`, `Get/SetStaticLongField` con valores de 64 bits con signo, y
`Get/SetStaticObjectField` con identidad de referencia y `null`. La APK de integración declara
`staticCount` y `staticTicks` en DEX. Dos DSO ARM64 sintéticas incrementan cada campo dos veces; el
código DEX lee después los estáticos y comprueba que JNI y `sget`/`sget-wide` ven el mismo valor.
La salida de catorce líneas es `7, 0, 1, 2, 1, 2, 1, 1, 1, 2, 2, 1, 2, 2`.

## Comprobación reproducible

Desde el repositorio, con el entorno Go del Cloud:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-browser-jni-static-fields.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 -v .
go test ./nativearm64 -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-jni-static-fields.wasm .
```

Las pruebas focales y la APK pasan en Go nativo y Go/WASM/Node. La suite Go amplia terminó `ok` en
144.239 s; seis pruebas que dependen de fixtures externos locales ausentes se excluyeron con este
comando:

```sh
go test -skip '^(TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto|TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$' -count=1 ./...
```

La batería Chromium terminó con **270 comprobaciones bien y 0 mal**, 600 solicitudes del mismo
origen y cero WebSockets. La APK corre en el worker Go/WASM aislado; la expectativa valida la
actividad, las catorce líneas y que `libnative_static_long_field_fixture.so` se cargó:

```sh
cd /workspace/apkc-web
source /workspace/.cache/apkc-env/env.sh
PREFIX=/tmp/apkc-jni-static-fields-runtime \
APKC_WASM=/tmp/apkc-jni-static-fields.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-static-fields.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2","1","1","1","2","2","1","2","2"],"biblioteca":"libnative_static_long_field_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y límites

- APK fixture: 4.916 bytes, SHA-256 `a7da268ea9ba48d1a53009094e5025f33856fbe29b5f12192db66e7b9c9a347b`.
- `libnative_static_int_field_fixture.so`: SHA-256
  `4deb6d3a12dcd11df334fbed25a5a450529008d16e2337e31613f37ce4cbf054`.
- `libnative_static_long_field_fixture.so`: SHA-256
  `029235db9006629f65c716fe0bd9d1c57c96b65a2f6d7c85c427b6d13ad23d5e`.
- WASM de producción: 19.886.047 bytes, SHA-256
  `2d327041eebc249c164f62f880029522dcf5daf53f4f43453b70091dfbe51f5d`.

El APK de integración ejecuta campos estáticos `int` y `long` desde DSO; `object` y `null` pasan
por las pruebas de slots, pero todavía no por una APK en Chromium. La implementación de campo
estático cubre `I`, `J` y referencias `L...;`; no cubre arrays ni los tipos primitivos restantes.
JNI consulta el estado ya presente en el mapa estático DEX: la consulta nativa no ejecuta por sí
sola `<clinit>` ni reproduce la inicialización, verificación de asignabilidad, acceso o excepciones
de ART. Las DSO de campos son ARM64 sintéticas y no prueban compatibilidad general de `.so`.

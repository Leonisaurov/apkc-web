# §524 — acceso JNI a campos estáticos inicializa la clase DEX

El 2026-12-03, el guest Go añade el hook opcional `JNIStaticFieldInitializer`. Lo consulta al
resolver `GetStaticFieldID` y antes de leer o escribir un campo estático. `maquinaDalvik` lo conecta
con el estado DEX de `<clinit>` y con el inicializador por jerarquía que ya usa `ServiceLoader`;
conserva los estados «en curso», «ejecutado» y «fallido», y respeta valores estáticos restaurados
que ya difieren de los valores iniciales.

La APK fixture contiene una clase `StaticFields` cuyo `initialized` se calcula con un método DEX y
cuyo `runs` cuenta las ejecuciones. Una DSO ARM64 sintética usa `FindClass`, `GetStaticFieldID` y
`GetStaticIntField`; el DEX llama a la función nativa dos veces y después lee ambos estáticos. La
salida añade `39, 39, 39, 1`: JNI ve el valor que dejó `<clinit>`, DEX lee el mismo valor y el
inicializador corrió una sola vez.

## Comprobación reproducible

Desde el repositorio, con el entorno Go del Cloud:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-browser-jni-clinit.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 -v .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
go test ./nativearm64 -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-jni-clinit.wasm .
go test -skip '^(TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto|TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$' -count=1 ./...
```

La APK focal pasa en Go nativo (`0.016s`) y WASM/Node (`2.103s`). La prueba directa de slots pasa
en Go nativo (`0.005s`) y WASM/Node (`0.187s`). La suite amplia terminó `ok` con las seis pruebas
que dependen de fixtures externas ausentes excluidas (`apkc 146.922s`, `nativearm64 0.038s`).
Chromium pasó **270 comprobaciones bien y 0 mal**, 602 solicitudes del mismo origen y cero
WebSockets. El worker Go/WASM ejecutó la APK aislada, mostró las veinte líneas esperadas y cargó
`libnative_static_field_init_fixture.so`.

Comando Chromium:

```sh
cd /workspace/apkc-web
source /workspace/.cache/apkc-env/env.sh
PREFIX=/tmp/apkc-jni-clinit-runtime \
APKC_WASM=/tmp/apkc-jni-clinit.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-clinit.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2","1","1","1","2","2","1","2","2","39","39","39","1","2","1"],"biblioteca":"libnative_static_field_init_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y límites

- APK fixture: 6.362 bytes, SHA-256 `d98609b67ca6ba09c585d1139d2a8fa41a61d32a0484e3be1d71e8e164ae97f8`.
- `libnative_static_field_init_fixture.so`: SHA-256
  `fe0ac4bb4d2b65cfd46d9262ab5eb5a1ed4c6b87478ddce3bde0ed3842537b58`.
- WASM de producción: 19.915.024 bytes, SHA-256
  `f3212a6ec38c39c41b725db0d1a6a2f617f56d394076591aa69b4e182894a97f`.

La medición cubre una clase DEX y un inicializador que el intérprete puede ejecutar. No resuelve
inicializadores que llaman APIs sin modelo, verificación/acceso de ART, la cadena completa de
errores (`ExceptionInInitializerError` y `NoClassDefFoundError`) ni el orden frente a carga
concurrente de clases. El hook es opcional: otros adaptadores JNI deben implementarlo para obtener
esta semántica. La DSO es sintética ARM64; la prueba no equivale a ejecutar la app en ART/Bionic ni
a compatibilidad general de `.so`.

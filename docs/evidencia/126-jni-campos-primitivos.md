# §525 — accesores JNI para todos los tipos primitivos de campo

El 2026-12-03, el guest ARM64 añadió los slots de campo JNI para `boolean`, `byte`, `char`, `short`,
`float` y `double`, tanto de instancia como estáticos. Los accesores enteros truncan a 8/16 bits y
restauran el signo de `byte`/`short`; `char` conserva su rango sin signo y `boolean` se normaliza a
`JNI_TRUE`/`JNI_FALSE`. Los accesores de coma flotante leen y escriben `s0`/`d0` según AAPCS64 y
almacenan `float32`/`float64` en el DEX.

La prueba directa lee los slots instalados de `JNIEnv` y verifica lectura y escritura de los seis
tipos en campos de instancia y estáticos, incluidos valores negativos, truncado y bits IEEE-754.
Además, una APK con DEX y una DSO ARM64 sintética llama de verdad a `GetByteField` y
`SetByteField`: el DEX inicia `small` en 126; dos llamadas nativas producen `127` y `-128`, y el
campo comparte el mismo valor entre DEX y JNI.

## Comprobación reproducible

Desde `/workspace/apkc-web`:

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-primitives.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 -v .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
go test ./nativearm64 -run '^TestGuestJNIPrimitiveFieldConversionsAndSlots$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNIPrimitiveFieldConversionsAndSlots$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-jni-primitives.wasm .
```

Las pruebas directas y de integración pasan en Go nativo y WASM/Node. Chromium ejecutó la APK desde
el worker Go/WASM y `studio/prueba-pestana.js` terminó con **270 comprobaciones bien, 0 mal**, 632
solicitudes del mismo origen y cero WebSockets. La salida de la APK fue
`7, 0, 1, 2, 1, 2, 1, 1, 1, 2, 2, 1, 2, 2, 39, 39, 39, 1, 2, 1, 127, -128`; el fixture confirma
que se cargó `libnative_byte_field_fixture.so`.

Comando de Chromium:

```sh
cd /workspace/apkc-web
source /workspace/.cache/apkc-env/env.sh
PREFIX=/tmp/apkc-jni-primitives-runtime \
APKC_WASM=/tmp/apkc-jni-primitives.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-jni-primitives.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2","1","1","1","2","2","1","2","2","39","39","39","1","2","1","127","-128"],"biblioteca":"libnative_byte_field_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y alcance

- APK fixture: 6.964 bytes; SHA-256 `0ce6dbcb0ec15f736617bb44d4a52573fda5b3683e58b0606719446c830d8f23`.
- `libnative_byte_field_fixture.so`: SHA-256
  `72da84d51c785f1437edfd1fc2cb5d491a2c83550e2925b29b6d9e9e47faa39c`.
- WASM de producción: 19.939.644 bytes; SHA-256
  `93b3fcf180f7957e222eacf48349b3adb0719969c589e66858abf5daac693f9e`.

Esto completa los accesores de campos primitivos, no la implementación completa de JNI. La APK
integra únicamente el campo `byte` de instancia; los demás pares de slots se miden en el test
directo. Siguen pendientes arrays primitivos JNI distintos de los ya implementados, excepciones y
asignabilidad ART, llamadas Java generales, y semántica completa de clases concurrentes. Las DSO de
la fixture son sintéticas y ARM64; esta prueba no implica compatibilidad general con `.so`, ART,
Bionic, Termux, Godot ni cualquier APK.

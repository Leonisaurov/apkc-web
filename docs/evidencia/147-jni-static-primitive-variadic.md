# §546 — las llamadas estáticas JNI primitivas cubren `Method`, `MethodV` y `MethodA`

Fecha: 2026-12-03. El guest Go implementa las 27 entradas JNI de retornos primitivos: las nueve
familias `Boolean`, `Byte`, `Char`, `Short`, `Int`, `Long`, `Float`, `Double` y `Void`, cada una en
`CallStatic*Method`, `CallStatic*MethodV` y `CallStatic*MethodA` (slots 117–143). Se valida el tipo de
retorno contra el descriptor DEX. `Method` lee los bancos ARM64 separados `x3–x7` y `v0–v7`, y pasa
los argumentos desbordados por la pila; los `float` variádicos se convierten desde la promoción C a
`double`. `MethodV` lee la estructura AArch64 `va_list`, incluidas sus áreas de guardado general y
vectorial. `MethodA` mantiene los bits de `jvalue[]` sin promoción.

Las pruebas directas contrastan argumentos mezclados `(FDI)D` desde registros y `va_list`, el
`float` de `jvalue.f`, el desbordamiento de ambos bancos hacia la pila y el mapeo de las 27 entradas
en los slots JNI correspondientes. La APK de prueba añade dos DSOs ARM64: una llama a
`sumStatic(II)I` por slot 129 (`CallStaticIntMethod`) y otra por slot 130 (`CallStaticIntMethodV`).
Ambas recuperan `42` desde DEX. Chromium ejecuta la APK dentro del worker Go/WASM y confirma el
sufijo `42, 42, 42, 1, 1, 2.875, 9, ArrayStoreException caught by DEX`.

## Verificación

- Go nativo: pruebas directas de variantes/ABI y APK DEX/DSO pasan.
- WASM/Node: esas mismas pruebas directas y la APK DEX/DSO pasan con `go_js_wasm_exec`.
- Chromium: **270 comprobaciones bien, 0 mal**, 610 solicitudes del mismo origen y cero WebSockets.
- Suite raíz del módulo con seis exclusiones de fixtures externos: `ok github.com/ajinasokan/apkc`
  en 152.690 s; `nativearm64` pasa en 0.123 s.
- WASM de producción: 20.024.106 bytes, SHA-256
  `c79312763cb81c8c2a9fdd4c824e8ba443082809b89200521c13d6b6521ec93e`.
- Recurso WASM gzip del service worker: 4.951.385 bytes, SHA-256
  `eb2809a72c7b05f7a87bf325a4b3fe3028ae137ae593015563b5359d21d37442`.
- APK fixture: 24.594 bytes, SHA-256
  `f07575a3ca917add8e8ec689446fdbc81985b6a69302006e839d243c176d3659`.
- DSO `CallStaticIntMethod`: 4.928 bytes, SHA-256
  `0fc1a95cccb79f493553ed9964bbd55196de5d88a2c64ebf0c6453815d6763ef`.
- DSO `CallStaticIntMethodV`: 4.928 bytes, SHA-256
  `79878d99d734622e7347ec46f335fa11739fc8bef48b6fd48f37e6a1dbcd4845`.

Desde `apkc/`:

```sh
go test ./nativearm64 -run 'TestGuestJNIStatic(PrimitiveMethodVariantsUseABICallForms|PrimitiveVariantsOccupyJNITriplets|VariadicArgumentsSpillEachRegisterBankToStack)' -count=1
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-static-variadic.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 \
  -run 'TestGuestJNIStatic(PrimitiveMethodVariantsUseABICallForms|PrimitiveVariantsOccupyJNITriplets|VariadicArgumentsSpillEachRegisterBankToStack)' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" . \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-static-variadic.wasm .
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

La prueba de Chromium usa `studio/prueba-pestana.js` con esa build WASM y la APK anterior:

```sh
cd ../studio
source /workspace/.cache/apkc-env/env.sh
export HOME=/tmp/apkc-onboarding/home XDG_CACHE_HOME=/tmp/apkc-onboarding/cache
export TMPDIR=/tmp/apkc-onboarding/tmp PREFIX=/tmp/apkc-onboarding
export ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export ANDROID_HOME=/workspace/.cache/apkc-env/android-sdk CHROME_BIN=/usr/bin/chromium
export APKC_WASM=/tmp/apkc-jni-static-variadic.wasm
export APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-icono/build/app.apk
export APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk
export APK_FIXTURE_NATIVE=/tmp/apkc-jni-static-variadic.apk
export APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_static_int_callback_fixture.so","salida":["42","42","42","1","1","2.875","9","ArrayStoreException caught by DEX"]}'
export KS_EJEMPLO=/tmp/apkc-web-debug.keystore
node prueba-pestana.js
```

Esta evidencia cubre únicamente las llamadas estáticas primitivas bajo ARM64/AAPCS64; no demuestra
otras ABI, la implementación general de Bionic, métodos estáticos de objeto por `V` ni las variantes
variádicas de las llamadas JNI de instancia.

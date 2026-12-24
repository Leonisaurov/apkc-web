# §547 — los callbacks estáticos DEX de objeto cubren `Method`, `MethodV` y `MethodA`

Fecha: 2026-12-03. `CallStaticObjectMethod` (slot 114), `CallStaticObjectMethodV` (115) y
`CallStaticObjectMethodA` (116) pueden llamar métodos estáticos DEX con retorno de objeto. Las tres
rutas validan owner y descriptor, conservan la identidad JNI del resultado y devuelven cero para
null o cuando el host deja una excepción pendiente. `Method` lee argumentos de los bancos ARM64;
`MethodV` decodifica `va_list` AArch64 y `MethodA` conserva `jvalue[]`. El tratamiento especializado
de `Bitmap.createBitmap` sigue creando el mismo `GuestBitmap` en sus rutas existentes.

La prueba directa pasa un objeto como argumento por las tres variantes y comprueba que el host DEX
y el resultado mantienen la misma identidad; cubre también null y el Bitmap 3×2. La APK fixture
añade dos DSOs ARM64: una llama a `readStaticCallbackObject()Ljava/lang/Object;` por el slot 114 y
otra por el 115. Ambas regresan el mismo objeto estático; DEX confirma `==` para las variantes base,
`V` y `A`. Chromium ejecuta esta APK en el worker Go/WASM y confirma el sufijo
`42, 42, 42, 1, 1, 1, 1, 2.875, 9, ArrayStoreException caught by DEX`.

## Verificación

- Go nativo: prueba directa de callbacks de objeto, Bitmap y APK DEX/DSO pasan.
- WASM/Node: esas mismas pruebas pasan con `go_js_wasm_exec`.
- Chromium: **270 comprobaciones bien, 0 mal**, 581 solicitudes del mismo origen y cero WebSockets.
- Suite raíz del módulo con seis exclusiones de fixtures externos: `ok github.com/ajinasokan/apkc`
  en **148.075 s**; `nativearm64` en **0.167 s**.
- WASM de producción: 20.025.648 bytes, SHA-256
  `7708c63d2bad99527401c8eaab4324cd08f5952b9e2570f854c7767c0b4bcd06`.
- Recurso WASM gzip del service worker: 4.951.646 bytes, SHA-256
  `6775c485eee02cb9e92de2514911d1cc66cfd8e56720a263566e1d0e8006e4fa`.
- APK fixture: 25.953 bytes, SHA-256
  `867a7181a9b94b23f4340526e3da9af9d411202423df58fc1653f13ac4d56166`.
- DSO `CallStaticObjectMethod`: 4.928 bytes, SHA-256
  `0452357572ce93bdb89ff2d4965d5d4d63debec0d67cf9bbad994b5e58993d72`.
- DSO `CallStaticObjectMethodV`: 4.928 bytes, SHA-256
  `a218b6b912e358d0d256bf4f6f1f15a1844db0b0370ede04053e7804df5c0bfb`.

Desde `apkc/`:

```sh
go test ./nativearm64 -run '^TestGuestJNIStaticObjectMethodAUsesDEXHostAndPreservesIdentity$|^TestGuestJNIStaticBitmapCreateBitmapStillUsesNativeBitmapModel$' -count=1
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-static-object-variadic.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 \
  -run '^TestGuestJNIStaticObjectMethodAUsesDEXHostAndPreservesIdentity$|^TestGuestJNIStaticBitmapCreateBitmapStillUsesNativeBitmapModel$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" . \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-static-object-variadic.wasm .
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium usa `studio/prueba-pestana.js` con el WASM y la APK fixture anteriores:

```sh
cd ../studio
source /workspace/.cache/apkc-env/env.sh
export HOME=/tmp/apkc-onboarding/home XDG_CACHE_HOME=/tmp/apkc-onboarding/cache
export TMPDIR=/tmp/apkc-onboarding/tmp PREFIX=/tmp/apkc-onboarding
export ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export ANDROID_HOME=/workspace/.cache/apkc-env/android-sdk CHROME_BIN=/usr/bin/chromium
export APKC_WASM=/tmp/apkc-jni-static-object-variadic.wasm
export APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-icono/build/app.apk
export APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk
export APK_FIXTURE_NATIVE=/tmp/apkc-jni-static-object-variadic.apk
export APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_static_int_callback_fixture.so","salida":["42","42","42","1","1","1","1","2.875","9","ArrayStoreException caught by DEX"]}'
export KS_EJEMPLO=/tmp/apkc-web-debug.keystore
node prueba-pestana.js
```

Esto cubre retornos de objeto en callbacks estáticos DEX bajo ARM64; no demuestra otras ABI, ART,
Bionic general, callbacks de objeto de instancia por `V` ni métodos Java externos.

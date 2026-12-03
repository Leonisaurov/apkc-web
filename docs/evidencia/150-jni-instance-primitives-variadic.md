# §549 — las llamadas JNI primitivas de instancia cubren `Method`, `MethodV` y `MethodA`

Fecha: 2026-12-03. Las nueve familias de retorno `Boolean`, `Byte`, `Char`, `Short`, `Int`, `Long`,
`Float`, `Double` y `Void` invocan métodos DEX de instancia por las tres convenciones JNI. La forma
base separa registros generales y vectoriales ARM64 y admite spills; `MethodV` lee la estructura
AArch64 `va_list`, incluidas promociones C de `float`; `MethodA` conserva los bits de `jvalue[]`.
Cada ruta valida el `jmethodID` de instancia y el descriptor de retorno. Se normalizan `boolean`,
`byte`, `char` y `short`; los resultados `long`, `float`, `double` y `void` usan X0, S0, D0 y cero.

Las pruebas directas cubren los 27 slots y validan `1`, -128, 65535, -32767, 73, un valor `long`
de 64 bits, `1.625f`, `3.125` y `void`. Una prueba adicional pasa `(FDI)` por las tres convenciones,
incluida la promoción de `float` a `double` y el retorno `10.75` en D0. La APK añade dos DSOs ARM64:
`CallIntMethod` y `CallIntMethodV` llaman `readNativeValue()I`; después de que la llamada `A`
anterior deja el campo en 37, las tres variantes devuelven `37` a DEX.

## Verificación

- Go nativo: los tests directos y la APK DEX/DSO pasan.
- WASM/Node: los tests directos y el APK DEX/DSO pasan (`nativearm64` en 0.417 s; módulo raíz en
  2.868 s).
- Suite raíz con seis exclusiones de fixtures externos: `ok github.com/ajinasokan/apkc` en
  **142.062 s**; `nativearm64` en **0.122 s**.
- Chromium: **270 comprobaciones bien, 0 mal**, 575 solicitudes del mismo origen y cero WebSockets.
- WASM de producción: 20.017.144 bytes, SHA-256
  `38c6e47bb39bc26e098b41f6f7e9485c4afbceae204ba9094b3b5d58fd9dbaaa`.
- Recurso WASM gzip del service worker: 4.950.919 bytes, SHA-256
  `6a4aa164efd12f3d9cbfbd73cfddc23b54522680f35b611485f351297b980881`.
- APK fixture: 28.501 bytes, SHA-256
  `26d73bb37e35cf3d5b60734e246adda1b20aa28ee98d5c7fd04f546a45605cad`.
- DSO `CallIntMethod`: 4.928 bytes, SHA-256
  `1d44f35e02602461bcad8fd64a842dfd8c61f3ffe70810aa25f4610757c0f9fa`.
- DSO `CallIntMethodV`: 4.928 bytes, SHA-256
  `8472979075a8f50d02dcf5a7c8cfd6c0aee62d808c52de707284d1dca2ab33be`.

Desde `apkc/`:

```sh
go test ./nativearm64 -run 'TestGuestJNIInstance(PrimitiveMethodVariantsReturnDEXValues|DoubleMethodVariantsDecodeArguments|BooleanMethodANormalizesReturn|LongMethodAPreserves64Bits|DoubleMethodAReturnsInD0|FloatMethodAReturnsInS0)|TestGuestJNINarrowMethodAReturnsNormalizeWidth' -count=1
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-instance-primitive-variadic.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 . \
  -run 'TestGuestJNIInstance(PrimitiveMethodVariantsReturnDEXValues|DoubleMethodVariantsDecodeArguments|BooleanMethodANormalizesReturn|LongMethodAPreserves64Bits|DoubleMethodAReturnsInD0|FloatMethodAReturnsInS0)|TestGuestJNINarrowMethodAReturnsNormalizeWidth|TestGuestJNIObjectMethodAReturnsHostIdentity|TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-instance-primitive-variadic.wasm .
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium usa `studio/prueba-pestana.js`, el WASM y la APK anteriores. La expectativa JNI usa
`libnative_int_valist_callback_fixture.so` como DSO visible dentro del límite de 24 intentos
registrados por el preview:

```json
{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_int_valist_callback_fixture.so","salida":["42","42","42","1","1","1","1","2.875","9","ArrayStoreException caught by DEX"]}
```

```sh
cd /workspace/apkc-web/studio
source /workspace/.cache/apkc-env/env.sh
export HOME=/tmp/apkc-onboarding/home XDG_CACHE_HOME=/tmp/apkc-onboarding/cache
export TMPDIR=/tmp/apkc-onboarding/tmp PREFIX=/tmp/apkc-onboarding
export ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export ANDROID_HOME=/workspace/.cache/apkc-env/android-sdk CHROME_BIN=/usr/bin/chromium
export APKC_WASM=/tmp/apkc-jni-instance-primitive-variadic.wasm
export APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-icono/build/app.apk
export APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk
export APK_FIXTURE_NATIVE=/tmp/apkc-jni-instance-primitive-variadic.apk
export APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_int_valist_callback_fixture.so","salida":["42","42","42","1","1","1","1","2.875","9","ArrayStoreException caught by DEX"]}'
export KS_EJEMPLO=/tmp/apkc-web-debug.keystore
node prueba-pestana.js
```

Esto valida callbacks primitivos DEX en ARM64/WASM con fixtures sintéticos; no implica ART, otras
ABI ni callbacks a APIs Java externas. Los métodos primitivos de instancia ya cubren las tres
formas JNI, mientras los callbacks externos y la semántica general de excepciones JNI siguen fuera.

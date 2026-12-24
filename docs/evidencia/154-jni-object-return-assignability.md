# §553 — asignabilidad de retornos de objeto JNI

El `CallObjectMethod*` de instancia y `CallStaticObjectMethod*` verifican el objeto que devuelve el
host contra el descriptor de retorno guardado en el `jmethodID`. La comparación usa la misma jerarquía
DEX que los arrays JNI: acepta un subtipo, devuelve `null` como JNI `null`, y falla explícitamente si
la clase no es asignable o si la jerarquía no permite decidir. Si el resultado falla, el guest elimina
la referencia local provisional.

`TestGuestJNIObjectCallbackReturnMustBeAssignableToDescriptor` cubre callbacks estáticos y de
instancia para subtipo válido, clase incompatible, jerarquía desconocida, `null` y fuga de handles.
La APK fixture compila `CovariantBase` y `CovariantChild`, y empaca dos DSOs ARM64. Una llama a
`readCovariantPayload()CovariantBase`; la otra, a `readStaticCovariantPayload()CovariantBase`. Ambos
métodos devuelven `CovariantChild`. DEX lee el campo heredado `91` y el despacho virtual llama la
implementación `Child.marker()`, que devuelve `2`.

## Comprobaciones

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
go test ./nativearm64 -run 'TestGuestJNIObjectCallbackReturnMustBeAssignableToDescriptor|TestGuestJNIObjectMethodAReturnsHostIdentity|TestGuestJNIStaticObjectMethodAUsesDEXHostAndPreservesIdentity|TestGuestJNIStaticBitmapCreateBitmapStillUsesNativeBitmapModel' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -run 'TestGuestJNIObjectCallbackReturnMustBeAssignableToDescriptor|TestGuestJNIObjectMethodAReturnsHostIdentity|TestGuestJNIStaticObjectMethodAUsesDEXHostAndPreservesIdentity|TestGuestJNIStaticBitmapCreateBitmapStillUsesNativeBitmapModel' -count=1
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-covariant-return.apk go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-covariant-return.wasm .
cd ../studio
export HOME=/tmp/apkc-onboarding/home XDG_CACHE_HOME=/tmp/apkc-onboarding/cache
export TMPDIR=/tmp/apkc-onboarding/tmp PREFIX=/tmp/apkc-onboarding
export ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export ANDROID_HOME=/workspace/.cache/apkc-env/android-sdk CHROME_BIN=/usr/bin/chromium
export APKC_WASM=/tmp/apkc-jni-covariant-return.wasm
export APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-icono/build/app.apk
export APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk
export APK_FIXTURE_NATIVE=/tmp/apkc-jni-covariant-return.apk
export APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_new_object_fixture.so","salida":["91","2","91","2","ArrayStoreException caught by DEX"]}'
export KS_EJEMPLO=/tmp/apkc-web-debug.keystore
node prueba-pestana.js
```

Resultados medidos el 2026-12-03:

- Pruebas focales Go nativo: `nativearm64 0.016 s`; WASM/Node: `0.502 s`.
- APK/DSO: `0.030 s`. La suite amplia con seis exclusiones termina en `apkc 130.769 s` y
  `nativearm64 0.097 s`.
- WASM de producción: 20.052.841 bytes, SHA-256
  `fe15299b71ccdc061e4af84d14ece962d619b580d144e9c8e93b341b0474901a`.
- APK: 31.961 bytes, SHA-256
  `3f146d32be21e6903ee53515f7fbe53953bd3b151316e9ecc7f211481147875a`.
- Chromium: **270 comprobaciones bien, 0 mal**, 583 solicitudes del mismo origen y cero WebSockets.
  El worker carga las DSOs y la consola DEX termina con `91, 2, 91, 2` antes de la regresión de
  `ArrayStoreException`.
- El Service Worker sirve WASM gzip de 4.956.004 bytes, SHA-256
  `ec07d8b0e26077d4fcd0efba70baa487caf539be44ce53ed67314201f14408d1`.

Esto valida asignabilidad según las clases disponibles en DEX. Si falta una clase necesaria, el guest
falla cerrado; no representa resolución completa de ART ni de jerarquías externas.

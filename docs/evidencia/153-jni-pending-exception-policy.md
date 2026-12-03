# §552 — política de llamadas JNI con excepción pendiente

El guest ahora rechaza imports `JNIEnv` ordinarios mientras mantiene una excepción pendiente. La
puerta permite solo las operaciones de recuperación que tienen semántica implementada: consulta,
observación y limpieza de excepción; borrado de referencias locales/globales; y liberación de
buffers de strings y arrays. Un fallo por llamada prohibida informa la función JNI y la clase de la
excepción sin reemplazarla.

La prueba directa `TestGuestJNIPendingExceptionAllowsOnlyRecoveryCalls` comprueba la lista permitida,
que `GetVersion` falla con `IllegalStateException` pendiente, que `ExceptionCheck` informa el estado,
que `ExceptionOccurred` devuelve una referencia local que se puede borrar, que una referencia global
se puede liberar y que `GetVersion` vuelve a funcionar tras `ExceptionClear`.

La APK fixture ya contiene una DSO ARM64 que intenta almacenar un objeto de clase incompatible en un
`Object[]`. JNI deja `ArrayStoreException` pendiente; la DSO usa `ExceptionCheck` y `ExceptionClear`,
y DEX captura el error y emite `ArrayStoreException caught by DEX`. Esto prueba la ruta permitida en
el runtime integrado. La llamada prohibida se prueba directamente en Go, no se provoca desde una DSO
porque el guest aborta esa ejecución por contrato.

## Comprobaciones

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
go test ./nativearm64 -run 'TestGuestJNIPendingExceptionAllowsOnlyRecoveryCalls|TestGuestJNIExceptionPendingCanBeObservedClearedAndThrown' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -run 'TestGuestJNIPendingExceptionAllowsOnlyRecoveryCalls|TestGuestJNIExceptionPendingCanBeObservedClearedAndThrown' -count=1
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-pending-policy.apk go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-pending-policy.wasm .
cd ../studio
export HOME=/tmp/apkc-onboarding/home XDG_CACHE_HOME=/tmp/apkc-onboarding/cache
export TMPDIR=/tmp/apkc-onboarding/tmp PREFIX=/tmp/apkc-onboarding
export ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export ANDROID_HOME=/workspace/.cache/apkc-env/android-sdk CHROME_BIN=/usr/bin/chromium
export APKC_WASM=/tmp/apkc-jni-pending-policy.wasm
export APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-icono/build/app.apk
export APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk
export APK_FIXTURE_NATIVE=/tmp/apkc-jni-pending-policy.apk
export APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_new_object_fixture.so","salida":["42","42","42","1","1","1","1","2.875","9","ArrayStoreException caught by DEX"]}'
export KS_EJEMPLO=/tmp/apkc-web-debug.keystore
node prueba-pestana.js
```

Resultados medidos el 2026-12-03:

- Pruebas focales: Go nativo `0.004 s`, WASM/Node `0.366 s`; APK/DSO `0.032 s`.
- Suite raíz con seis exclusiones por fixtures externos ausentes: `apkc 135.721 s`,
  `nativearm64 0.104 s`.
- WASM de producción: 20.046.591 bytes, SHA-256
  `7b17a2ceeeed1ff1c3072eb8b3eb08d617dd9105fc80410caa5af5179af05c32`.
- APK: 30.432 bytes, SHA-256
  `01762a03f9e69cbdaabc3446a7097c9d5eccd2abc79f1117f674346dbaee64ea`.
- Chromium: **270 comprobaciones bien, 0 mal**, 596 solicitudes del mismo origen y cero WebSockets.
  El worker ejecuta la DSO ARM64 y DEX confirma la captura de `ArrayStoreException`.
- El Service Worker sirve el WASM gzip de 4.955.381 bytes, SHA-256
  `6f3a5be5d90c8e7466841ceba6b364a1aa52600c400139a26672b4f9a94d0143`.

La lista cubre solo los recovery slots implementados; no afirma la política completa de ART, ni
ejecución general de JNI o Bionic.

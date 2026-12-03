# §551 — las tres formas `NewObject*` crean instancias DEX

Los slots 28 y 29 agregan `JNIEnv.NewObject` y `JNIEnv.NewObjectV` al puente de constructores del
slot 30 `NewObjectA` (§550). La forma base decodifica argumentos de los registros variádicos ARM64
y aplica las promociones C; la forma `V` lee la estructura AArch64 `va_list`; `A` conserva los
valores del arreglo `jvalue[]`. Las tres rutas comparten validación de clase, ID de método `<init>`,
retorno `V`, decodificación tipada, creación DEX, ejecución del constructor y referencia local.

La prueba directa `TestGuestJNINewObjectVariadicFormsDecodeConstructorArguments` verifica que cada
forma reciba `int32(73)`, devuelva la identidad de la instancia y retire su handle al cerrar el marco.
La APK fixture contiene tres DSOs independientes. Cada una llama `FindClass` y `GetMethodID`; una
usa slot 28, otra prepara una `va_list` ARM64 cuyo primer argumento está en el banco GP salvado como
x3 y llama slot 29, y la tercera pasa `jvalue[]` al slot 30. DEX confirma `73` después de cada
construcción.

## Comprobaciones

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
go test ./nativearm64 -run 'TestGuestJNINewObject(A|Variadic)' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -run 'TestGuestJNINewObject(A|Variadic)' -count=1
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-new-object-all.apk go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-new-object-all.wasm .
cd ../studio
# Preparar APKC_WASM, APK_FIXTURE_NATIVE y APK_FIXTURE_NATIVE_EXPECTED como se detalla abajo.
node prueba-pestana.js
```

Resultados medidos el 2026-12-03:

- Pruebas focales Go nativo: `nativearm64` pasa en 0.006 s; la APK/DSO pasa en 0.032 s. La última
  suite amplia termina `ok github.com/ajinasokan/apkc 134.879s` y `nativearm64 0.137s`, con seis
  exclusiones por fixtures externos ausentes.
- WASM/Node focal: `nativearm64` pasa en 0.514 s. WASM de producción: 20.041.963 bytes, SHA-256
  `7b194c8f8ca88791e2bb605180c64ca789a8c59506ca48ea2be1d42c24a64930`.
- La APK mide 30.432 bytes, SHA-256
  `01762a03f9e69cbdaabc3446a7097c9d5eccd2abc79f1117f674346dbaee64ea`. Cada DSO mide 4.928 bytes:
  `libnative_new_object_fixture.so` (`NewObjectA`) SHA-256
  `6b79ae20e43f10fe9a50cad24f59ab6308ffacaf312a2b09bc19bb14e0fada55`,
  `libnative_new_object_variadic_fixture.so` (`NewObject`) SHA-256
  `e5f713f83fcbd450361eab6ec25c9373c70923f09397ca019e869213e5aeeedc`,
  `libnative_new_object_valist_fixture.so` (`NewObjectV`) SHA-256
  `9c05456174bd04d031ec26abc141e86ce3ffa0976058437055a518a755a6b489`.
- El Service Worker sirve el WASM comprimido de 4.953.378 bytes, SHA-256
  `02c0bfbf2619fae609d2a5a79178b5f4b2d693f26830cd96d9c859dd80c1d648`. Chromium termina
  **270 comprobaciones bien y 0 mal**, con 582 solicitudes del mismo origen y cero WebSockets. El
  worker carga la DSO de `NewObjectA` esperada y la salida DEX incluye `73, 73, 73` para las tres
  convenciones, seguida del sufijo de regresión previo.

Comando Chromium (después de generar los artefactos):

```sh
cd /workspace/apkc-web/studio
source /workspace/.cache/apkc-env/env.sh
export HOME=/tmp/apkc-onboarding/home XDG_CACHE_HOME=/tmp/apkc-onboarding/cache
export TMPDIR=/tmp/apkc-onboarding/tmp PREFIX=/tmp/apkc-onboarding
export ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export ANDROID_HOME=/workspace/.cache/apkc-env/android-sdk CHROME_BIN=/usr/bin/chromium
export APKC_WASM=/tmp/apkc-jni-new-object-all.wasm
export APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-icono/build/app.apk
export APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk
export APK_FIXTURE_NATIVE=/tmp/apkc-jni-new-object-all.apk
export APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_new_object_fixture.so","salida":["42","42","42","1","1","1","1","2.875","9","ArrayStoreException caught by DEX"]}'
export KS_EJEMPLO=/tmp/apkc-web-debug.keystore
node prueba-pestana.js
```

Esto comprueba tres DSOs y una clase DEX fixture en el runtime WASM del navegador. No certifica ART,
la biblioteca Bionic completa, firmas arbitrarias de constructores ni ejecución general de apps JNI.

# §550 — `NewObjectA` construye un objeto DEX desde JNI

El guest ARM64 Go instala `JNIEnv.NewObjectA` en el slot 30. Comprueba que el `jclass` coincide
con el dueño del `jmethodID`, exige un método de instancia `<init>` con retorno `V`, decodifica los
parámetros de `jvalue[]` y pide al puente DEX que cree el objeto y ejecute el constructor. La
referencia devuelta es local a la llamada nativa. El puente inicializa la jerarquía DEX y transforma
una excepción del constructor en excepción JNI pendiente. Esta entrega cubrió solo el slot `A`;
§551 amplía la ruta a los slots base y `V`.

`TestGuestJNINewObjectACallsDEXConstructorAndUsesLocalReference` comprueba el argumento `int32(73)`,
la identidad del objeto devuelto y el fin del ámbito local; rechaza IDs estáticos y clases distintas
del dueño, y cubre una excepción pendiente. La prueba integrada compila una APK DEX con
`NativePayload(int)`, empaqueta una DSO ARM64 sintética y hace que esta llame `FindClass`,
`GetMethodID` y `NewObjectA`. El DEX lee el campo que el constructor inicializó e imprime `73`.

## Comprobaciones

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
go test ./nativearm64 -run 'TestGuestJNINewObjectACallsDEXConstructorAndUsesLocalReference|TestGuestJNIObjectImportsUseTheInstalledTable' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -run 'TestGuestJNINewObjectACallsDEXConstructorAndUsesLocalReference|TestGuestJNIObjectImportsUseTheInstalledTable' -count=1
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-new-object-a.apk go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-new-object-a.wasm .
cd ../studio
# Preparar APKC_WASM, APK_FIXTURE_NATIVE y APK_FIXTURE_NATIVE_EXPECTED como se detalla abajo.
node prueba-pestana.js
```

Resultados medidos el 2026-12-03:

- Las pruebas focales `nativearm64` pasan en Go nativo (0.004 s) y WASM/Node (0.185 s).
- La prueba de APK/DSO pasa en 0.029 s. La APK mide 29.170 bytes, SHA-256
  `6e6a7f03647aecaf4cf70a2e3c5b65a34b122f034237483ed71fb263c420596b`; la DSO mide 4.928 bytes,
  SHA-256 `6b79ae20e43f10fe9a50cad24f59ab6308ffacaf312a2b09bc19bb14e0fada55`.
- La suite Go amplia termina `ok github.com/ajinasokan/apkc 145.862s` y
  `ok github.com/ajinasokan/apkc/nativearm64 0.139s`, con seis exclusiones por fixtures externos
  que no están disponibles en este entorno.
- El WASM de producción mide 20.037.875 bytes, SHA-256
  `227ca9338817ebaf1a8f638a913cd7ef5fe39654704644b0785f57ecbab3146a`. En Chromium, el recurso
  comprimido del Service Worker mide 4.953.181 bytes, SHA-256
  `fc4e47cb85766288339bf8108e53c38bcd1512e14125122975eba74ff1fbe64a`.
- `studio/prueba-pestana.js` termina con **270 comprobaciones bien y 0 mal**, 602 solicitudes locales
  y cero WebSockets. La expectativa JNI apunta a
  `libnative_new_object_fixture.so`; la salida de la APK en el worker incluye `7, 73, 0, 1, 2, …`
  y conserva el sufijo anterior `42, 42, 42, 1, 1, 1, 1, 2.875, 9, ArrayStoreException caught by DEX`.

Comando Chromium (después de compilar el WASM y generar la APK con el test indicado):

```sh
cd /workspace/apkc-web/studio
source /workspace/.cache/apkc-env/env.sh
export HOME=/tmp/apkc-onboarding/home XDG_CACHE_HOME=/tmp/apkc-onboarding/cache
export TMPDIR=/tmp/apkc-onboarding/tmp PREFIX=/tmp/apkc-onboarding
export ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export ANDROID_HOME=/workspace/.cache/apkc-env/android-sdk CHROME_BIN=/usr/bin/chromium
export APKC_WASM=/tmp/apkc-jni-new-object-a.wasm
export APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-icono/build/app.apk
export APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk
export APK_FIXTURE_NATIVE=/tmp/apkc-jni-new-object-a.apk
export APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_new_object_fixture.so","salida":["42","42","42","1","1","1","1","2.875","9","ArrayStoreException caught by DEX"]}'
export KS_EJEMPLO=/tmp/apkc-web-debug.keystore
node prueba-pestana.js
```

Esta prueba demuestra una firma JNI concreta y una clase generada para el fixture. No demuestra
`NewObject`/`NewObjectV`, el comportamiento de ART, constructores de cualquier clase Android,
callbacks a APIs Java externas, ni ejecución general de apps JNI, Godot o juegos.

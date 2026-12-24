# §548 — las llamadas JNI de objeto de instancia cubren `Method`, `MethodV` y `MethodA`

Fecha: 2026-12-03. El guest despacha `CallObjectMethod` (slot 34), `CallObjectMethodV` (35) y
`CallObjectMethodA` (36) a métodos DEX de instancia. Valida que el `jmethodID` sea de instancia y que
el descriptor termine en una referencia; valida también el receptor y conserva el host DEX,
argumentos e identidad del objeto devuelto. La forma base lee registros variádicos ARM64; `V`
decodifica la estructura AArch64 `va_list`; `A` mantiene `jvalue[]`. Las referencias nuevas respetan
el ámbito local y desaparecen al cerrar su frame.

La prueba directa usa `echoPayload(Object):Payload`, revisa owner, descriptor, receptor y argumento,
y llama las tres variantes. DEX devuelve el mismo objeto que recibió. La APK fixture reutiliza el DSO
de `CallObjectMethodA` y añade dos DSOs ARM64 para los slots 34 y 35; la DEX compara cada retorno
con `payload` y confirma identidad. Chromium ejecuta la APK en el worker Go/WASM. El sufijo de la
ejecución conserva `42, 42, 42, 1, 1, 1, 1, 2.875, 9, ArrayStoreException caught by DEX`; antes de
él, las tres llamadas de instancia imprimen `1` y la comprobación booleana termina `1, 0`.

## Verificación

- Go nativo: prueba directa de identidad y APK DEX/DSO pasan.
- WASM/Node: la prueba directa y el APK DEX/DSO pasan (`nativearm64` en 0.116 s; módulo raíz en
  2.927 s).
- Suite raíz con seis exclusiones de fixtures externos: `ok github.com/ajinasokan/apkc` en
  **146.081 s**; `nativearm64` en **0.390 s**.
- Chromium: **270 comprobaciones bien, 0 mal**, 592 solicitudes del mismo origen y cero WebSockets.
- WASM de producción: 20.024.654 bytes, SHA-256
  `19b787f080251af1655cabfe98a6fd72275b1e385fff6f6c52efc462f92bb936`.
- Recurso WASM gzip del service worker: 4.951.769 bytes, SHA-256
  `4ad9c36af5323605ce082df52af4b2ce1c00d2fe7e9167825d1bafcbc910096c`.
- APK fixture: 27.251 bytes, SHA-256
  `8d8c39550e453a144ae4cb4cd03001e048d532b390bdccfd3757a24b2bad1947`.
- DSO `CallObjectMethodA`: 4.928 bytes, SHA-256
  `9be4ac972e81c500bcf4412a416dbd563bb04beff5b0fa1d6bb65213fd99666a`.
- DSO `CallObjectMethod`: 4.928 bytes, SHA-256
  `d6b62dc985db30472f7e5e25155f4de44866039e39b9e24aefbd217e04b297f1`.
- DSO `CallObjectMethodV`: 4.928 bytes, SHA-256
  `1bc61ae1868ef2c6243702ccaba17939f0bedcc29a07572dc8a9ca970b00ce95`.

Desde `apkc/`:

```sh
go test ./nativearm64 -run '^TestGuestJNIObjectMethodAReturnsHostIdentity$' -count=1
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-instance-object-variadic.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 . \
  -run '^TestGuestJNIObjectMethodAReturnsHostIdentity$|^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-instance-object-variadic.wasm .
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium usa `studio/prueba-pestana.js`, el WASM y la APK anteriores. Su expectativa JNI es:

```json
{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_object_valist_callback_fixture.so","salida":["42","42","42","1","1","1","1","2.875","9","ArrayStoreException caught by DEX"]}
```

```sh
cd /workspace/apkc-web/studio
source /workspace/.cache/apkc-env/env.sh
export HOME=/tmp/apkc-onboarding/home XDG_CACHE_HOME=/tmp/apkc-onboarding/cache
export TMPDIR=/tmp/apkc-onboarding/tmp PREFIX=/tmp/apkc-onboarding
export ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export ANDROID_HOME=/workspace/.cache/apkc-env/android-sdk CHROME_BIN=/usr/bin/chromium
export APKC_WASM=/tmp/apkc-jni-instance-object-variadic.wasm
export APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-icono/build/app.apk
export APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk
export APK_FIXTURE_NATIVE=/tmp/apkc-jni-instance-object-variadic.apk
export APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","biblioteca":"libnative_object_valist_callback_fixture.so","salida":["42","42","42","1","1","1","1","2.875","9","ArrayStoreException caught by DEX"]}'
export KS_EJEMPLO=/tmp/apkc-web-debug.keystore
node prueba-pestana.js
```

La matriz reutiliza las rutas Go/WASM verificadas por §§514-547 y ejecuta además las tres formas de
retorno de objeto de instancia. El registro de cargas nativas del preview está limitado a 24
entradas; por eso el gate confirma una de las DSOs nuevas que aparece dentro de ese límite. Esto no
altera la ejecución JNI ni el resultado DEX.

La cobertura sigue siendo un subconjunto ARM64/DEX; callbacks primitivos de instancia base y `V`,
otras ABI, ART/Bionic general y callbacks a APIs Java externas continúan pendientes.

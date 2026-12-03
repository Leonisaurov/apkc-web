# §513 — Métodos JNI de instancia y referencias locales con identidad

Fecha: 2026-12-02 (hora de Ciudad de México).

El puente DEX→guest ahora distingue métodos JNI estáticos y de instancia: estos últimos reciben
`JNIEnv*`, el `jobject` receptor y después los argumentos explícitos. El guest mantiene identidad
Java independiente del valor del handle; implementa `IsSameObject`, `NewLocalRef`, `GetObjectClass`
y `DeleteLocalRef`, con frames locales anidados y un límite de 4096 handles vivos creados por
`NewObjectRef`/`NewLocalRef`. Los handles no se reciclan al cerrar un frame. `GetObjectClass` devuelve
un `jclass` internado y estable, que no cuenta en esa cuota; tampoco cuentan los handles raíz de los
`float[]` que administra el puente. `float[]` acepta alias locales que comparten identidad, contenido
y buffer invitado; borrar un alias no invalida el arreglo original ni rompe el copyback del host.

La APK sintética compila `NativeBridge.same(NativeBridge)` y `NativeBridge.echo()` como
`ACC_NATIVE`. Su DSO `libnative_instance_fixture.so`, sin `JNI_OnLoad`, llama desde ARM64 a la tabla
JNI para consultar la clase, crear/borrar un alias y comparar identidad. La DEX comprueba el mismo
objeto, dos objetos distintos y el objeto devuelto por `echo()`: imprime `[1, 0, 1]`. El cuerpo de la
fixture preserva `x19`–`x22` y mantiene `sp` alineado según AAPCS64. La segunda DSO contiene el
retorno de `echo()`; no hay `DT_NEEDED` entre ellas.

## Reproducción

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web
sh tools/materializar-emulador.sh
cd apkc
APKC_NATIVE_INSTANCE_APK_FIXTURE_OUT=/tmp/apkc-browser-jni-instance.apk \
  go test . -run '^TestDexLoadLibraryYDespachaNativoDeInstanciaConJobject$' -count=1
go test ./nativearm64 -count=1
go test . -run 'Test(PuenteJNICubreNulosYRechazaRetornosAntesDeEjecutar|NativeDispatchResolvesJavaExportWithoutJNIOnLoad|PreviewDispatchesACCNativeIntoGoARM64Guest|DexLoadLibraryYDespachaMetodoNativoDeAPK|DexLoadLibraryYDespachaExportJavaSinJNIOnLoad|DexLoadLibraryYDespachaNativoDeInstanciaConJobject)$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -run '^TestDexLoadLibraryYDespachaNativoDeInstanciaConJobject$' \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 .
go run . preview /tmp/apkc-browser-jni-instance.apk
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-jni-instance.wasm .
go test ./nativearm64 -run '^$' -bench '^BenchmarkGuestIsSameObject$' -benchmem -count=1
unzip -p /tmp/apkc-browser-jni-instance.apk lib/arm64-v8a/libnative_instance_fixture.so \
  > /tmp/libnative_instance_fixture.so
unzip -p /tmp/apkc-browser-jni-instance.apk lib/arm64-v8a/libnative_echo_fixture.so \
  > /tmp/libnative_echo_fixture.so
sha256sum /tmp/apkc-jni-instance.wasm /tmp/apkc-browser-jni-instance.apk \
  /tmp/libnative_instance_fixture.so /tmp/libnative_echo_fixture.so
cd ..
sh tools/correr.sh -- env \
  APKC_WASM=/tmp/apkc-jni-instance.wasm \
  APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
  APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
  APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-instance.apk \
  APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["1","0","1"],"biblioteca":"libnative_instance_fixture.so"}' \
  KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
  ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
  CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Resultado

`go test ./nativearm64 -count=1`, las pruebas focales del paquete raíz y la prueba de APK bajo
Go/WASM/Node pasan. `go run . preview` informa la actividad sintética, dos bibliotecas cargadas y
las capturas `[1,0,1]`. La suite final de `studio/prueba-pestana.js` en Chromium pasa **270
comprobaciones, 0 fallos**; ejecuta la APK dentro del worker Go/WASM aislado, con 602 solicitudes
locales y 0 WebSockets. El service worker entrega el WASM comprimido en 4.874.071 bytes. Para evitar
leer el estado anterior del editor durante el debounce, las comprobaciones del linter esperan ahora
el idioma y el texto concreto del diagnóstico nuevo.

El WASM mide 19.590.198 bytes, SHA-256
`337a6c075c05615e1b0ecfa5ce34d8aac976d384e33d4fa091bacbd2915e08c5`. La APK mide 2.450 bytes,
SHA-256 `96b800e7c326a274205a95459bad7d3865ebcf95e08820a114d0b6874bd42b18`. La DSO de instancia
mide 4.928 bytes, SHA-256 `d0898693102e90db801a451c32c36d67f38ab202e24cc17575a4a84ca92c401`; la DSO de
retorno mide 4.928 bytes, SHA-256
`e81adb9b2df478860029f563ff8328d569ddca0b2ff979a797c26c4415f3cc12`. `BenchmarkGuestIsSameObject`
mide `8.723 ns/op`, `0 B/op` y `0 allocs/op` en Go 1.24, linux/amd64, AMD EPYC 9V45.

**Alcance:** son dos DSO fixture sin dependencias entre ellas y una actividad Java sintética sin
layout; no es una app Android ni prueba ART/Bionic. JNI aún no crea objetos, administra referencias
globales, accede a campos ni implementa strings, `double` u otros arreglos primitivos. El guest
todavía no carga dependencias `DT_NEEDED` empaquetadas; ese es el siguiente corte.

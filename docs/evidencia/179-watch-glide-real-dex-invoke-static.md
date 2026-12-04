# §578 — Inicialización estática y JNI con el DEX real de Glide del AAB Watch

Medido: 2026-12-04. El AAB `watch-face-from-tool.aab` tiene SHA-256
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`.

La auditoría encontró dos fallos del intérprete. Primero, `check-cast` conserva la clase de ejecución
en `claseConcreta`, pero varios reportes y callbacks de Activity seguían usando el tipo del cast. El
Watch declaraba `EditorActivity`, pero el resultado podía salir como `androidx.lifecycle.s`. Ahora el
ciclo, callbacks, navegación, diagnósticos y resultado consultan la clase de ejecución de la Activity.
Segundo, una llamada DEX `invoke-static` no inicializaba la clase que declara el método. El despacho
ahora ejecuta la inicialización de la clase y su jerarquía antes del cuerpo estático, incluidas las
excepciones de `<clinit>`.

La prueba `TestAABConversionRuntimeConBibliotecasNativasReales` convierte el AAB a SDK 32, selecciona
la feature Samsung `com.samsung.android.watch.watchface.config.vi.launching` y comprueba que la
actividad ejecutada siga siendo `com.samsung.android.wearable.watchfacestudio.editor.EditorActivity`.
El preview termina sin error a 6.502 pasos, muestra `res/layout/config_activity_main.xml` con cuatro
nodos y publica once diagnósticos. Esta Activity real todavía no registra un intento JNI.

`TestAABWatchGlideRealDexCargaYDecodificaPorInvokeStatic` y
`TestAABWatchGlideRealDexDecodificaEnActividad` usan `WebpBitmapFactory` y
`nativeDecodeByteArray` del DEX original del AAB, junto con `libglide-webp.so` ARM64 original. El
caller de prueba invoca el método nativo declarado en ese DEX; `<clinit>` carga la biblioteca,
`JNI_OnLoad` registra diez métodos y el preview decodifica un WebP 2×2 en un `ImageView` con cuatro
píxeles rojos.

La suite real Compose Navigation también quedó recuperada. Su `<clinit>` de
`LocalLifecycleOwnerKt` carga por nombre `AndroidCompositionLocals_androidKt`, busca
`getLocalLifecycleOwner` con `Class.getMethod`, inspecciona anotaciones e invoca el método. El modelo
Go ahora resuelve `ClassLoader.loadClass` solo dentro de los tipos DEX y soporta ese handle público
de método con su invocación estática. `TestComposeNavigationFixtureReal` vuelve a publicar la
composición, pulsa `Incrementar estado` y navega a `Detalle 7`/`Volver`; el resultado `error` queda
vacío.

La misma APK de integración pasó por el worker Go/WASM en Chromium: actividad
`prueba.watchjni.NativeActivity`, error vacío, salida `WATCH_REAL_DEX_JNI_OK`, biblioteca
`libglide-webp.so` en estado `cargada`, bitmap 2×2 y 128.880 píxeles rojos en el canvas. La prueba de
pestaña completa terminó **270 comprobaciones bien, 0 mal**, con OPFS y `crossOriginIsolated`.
El WASM probado mide 20.992.484 bytes, SHA-256
`81c582a98e8ec95b097f692eebf22899da9558cf43b860cccb956c6b369a0dc8`; el service worker sirvió
5.175.972 bytes gzip, SHA-256
`7fbcac010d7efce05a1c5ca66407462349b57f79e26cb65c5bede2ef8701c336`.

La suite Go amplia terminó en verde: `apkc` 138.220 s y `nativearm64` 0.246 s. Se usó el `android.jar`
SDK para las pruebas de compilación y se excluyeron con `-skip` solo
`TestSAMDelStubSinSignatureCoincideConJavac17` y `TestFalsificacionDelStubRestauraElBloqueo`, que
requieren el `android-stub-34-full.jar` personalizado no presente en este entorno. Las pruebas de
F-Droid y `preview-post.json` se omiten explícitamente solo cuando no está el artefacto; con él
montado, las mismas aserciones se ejecutan. `TestComposeNavigationFixtureReal` sí corrió con la APK
Compose medida y pasó.

Comandos principales:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
APKC_AAB_RUNTIME_NATIVE_APK_OUT=/tmp/apkc-watch-glide-actual-dex.apk \
  go test -run '^(TestAABConversionRuntimeConBibliotecasNativasReales|TestAABWatchGlideRealDexCargaYDecodificaPorInvokeStatic|TestAABWatchGlideRealDexDecodificaEnActividad)$' -count=1 -v .
APKC_COMPOSE_APK=/workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
  go test -run '^TestComposeNavigationFixtureReal$' -count=1 -v .
APKC_STUB_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  go test -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo)$' ./... -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-watch-glide-actual-dex.wasm .
cd ../studio
PREFIX=/tmp/apkc-watch-chromium STUDIO_SERVIDOR_PORT=8891 STUDIO_PORT=9445 \
  APKC_WASM=/tmp/apkc-watch-glide-actual-dex.wasm \
  APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.apk \
  APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
  KS_EJEMPLO=/tmp/apkc-watch-debug.jks \
  ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
  APK_FIXTURE_NATIVE=/tmp/apkc-watch-glide-actual-dex.apk \
  APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.watchjni.NativeActivity","biblioteca":"libglide-webp.so","salida":["WATCH_REAL_DEX_JNI_OK"],"imagen":{"idRef":"0x7f030000","ancho":2,"alto":2,"pixeles":["#ff0000ff","#ff0000ff","#ff0000ff","#ff0000ff"]}}' \
  CHROME_BIN=/usr/bin/chromium node prueba-pestana.js
```

**Límite:** la APK Watch real ya no falla en `onCreate`, pero su Activity no solicita Glide durante
este recorrido. Chromium prueba una Activity mínima de integración que llama el método `native` del
DEX real; esto prueba el enlace DEX/JNI y la DSO real, no el servicio Watch Face, sus callbacks ni la
pantalla completa del editor. El preview Compose sigue siendo un modelo aproximado, no el renderer
AndroidX. El siguiente trabajo debe seguir `bindService`/el servicio
`WatchFaceStudioRuntime` hasta la ruta de Glide real de la app. Bionic general, ART, otras ABI y
compatibilidad general siguen abiertos.

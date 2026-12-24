## §482. Diagnósticos tipados para metadatos JVM aproximados

Medido el 2026-12-01 con el emulador `e90d15e81d2a41c0c61b122795ecff6f50d11611` y Studio
`2b7d0d2fa211557fcaea85552c89361670ea3cb3`. Las aproximaciones de `Throwable.getStackTrace`,
`Class.getInterfaces` y `Class.getDeclaredMethods` conservan su resultado y mensaje legible, y ahora
añaden `ejecucion.diagnosticos` con categoría `api-aproximada`, código, firma destino, actividad,
caller y texto idéntico al aviso legacy. Registro distingue la nueva categoría de APIs sin stub y
rechazos explícitos.

La pila sigue siendo sintética y los arreglos de reflexión siguen vacíos. No se implementa la pila
de ART ni reflexión general. Otras aproximaciones del intérprete permanecen como avisos libres.

### Go y Studio

Desde la raíz:

```sh
sh tools/materializar-emulador.sh
cd apkc
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp /workspace/.toolchains/go1.27.4/bin/go test -count=1 -run '^(TestClasesReflexionDevuelvenArregloVacio|TestStackTraceGetStackTraceYGetters)$' .
```

Salida: `ok github.com/ajinasokan/apkc 0.005s`. Los casos verifican también tipo, código, destino,
actividad y caller; los arreglos siguen vacíos no nulos y la traza conserva la casilla sintética.

Desde `studio/`:

```sh
node --check previa-panel.js
node --check prueba.js
node --check prueba-pestana.js
node prueba.js
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.27.4/bin/go build -o /tmp/apkc-onboarding/tmp/apkc-web-current.wasm .
env HOME=/workspace/.userhome XDG_CACHE_HOME=/tmp/apkc-onboarding/tmp/cache PREFIX=/tmp/apkc-onboarding GOROOT=/workspace/.toolchains/go1.27.4 APKC_WASM=/tmp/apkc-onboarding/tmp/apkc-web-current.wasm APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.apk APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk KS_EJEMPLO=/workspace/.userhome/.android/debug.keystore ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar CHROME_BIN=/usr/bin/chromium node prueba-pestana.js
```

`node prueba.js` terminó con `prueba: todo en orden`. La prueba de Chromium verifica la etiqueta de
aproximación y su destino/caller en Registro. Una primera corrida reportó `264 comprobaciones bien,
3 mal`; sin cambios en código ni WASM, dos corridas posteriores dieron `267 comprobaciones bien,
0 mal`. Los tres fallos iniciales no se reprodujeron y su detalle no quedó guardado; esta
intermitencia del harness queda pendiente de investigar.

Sin gate general, `e2e.sh`, publicación ni push.

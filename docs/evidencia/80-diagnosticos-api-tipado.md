## §479. APIs sin stub con origen estructurado

Medido el 2026-12-01 con el emulador `a28d627b0d7ce47ce888bd55a7ef0fa2411eefc7`
y Studio `bce502242c6d5ccf490c5d34ee0ef1ecc129c849`. El resultado añade
`ejecucion.diagnosticos` para el fallback de API ausente: categoría
`api-no-soportada`, código `stub-no-encontrado`, firma destino, actividad, método llamador y el
mismo mensaje que conserva `ejecucion.avisos`. Si dos métodos llaman a la misma API, el aviso
legacy permanece deduplicado y el campo tipado conserva ambos contextos. Registro agrupa los
contextos bajo una sola fila y no los confunde con la consola de la app.

El diagnóstico se elimina si Compose reemplaza la plaza del aviso al llegar al tope. Los cortes y
diagnósticos sobreviven a captura/restauración de máquina; las sesiones vivas publican los campos
de la pantalla activa y también estructuran el tope de navegación circular. No se categorizaron
todavía las aproximaciones ni los rechazos explícitos, y no se afirma ejecución de la API.

### Pruebas Go focales

Desde la raíz del repo:

```sh
sh tools/materializar-emulador.sh
cd apkc
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp /workspace/.toolchains/go1.27.4/bin/go test -count=1 -run '^(TestAvisoTipadoConservaTextoYPublicaOrigen|TestAvisoComposeRetiraDiagnosticoDeLaPlazaQueReemplaza|TestElEstadoConservaCortesYDiagnosticosTipados|TestLaSesionPublicaCortesYDiagnosticosDeLaMaquinaActiva|TestLaSesionRegistraCorteAlLlegarAlTopeDePantallas|TestInertesMarcaAvisosRecortados|TestInertesCuentaUnaVezAvisosRecortadosRepetidos|TestElRelojNoMienteAlAgotarPasos|TestElLimiteDePasosPublicaElMetodoYNoCuentaElIntentoExtra|TestElPreviewTopeDeNavegacionCircular)$' .
```

Salida: `ok github.com/ajinasokan/apkc 0.005s`. El test de callers comprueba un aviso legacy para dos
métodos, cada uno con su firma; los otros fijan tope, reemplazo Compose, serialización, rehidratación
y publicación de cortes en la sesión.

### JavaScript y Chromium

Desde `studio/`:

```sh
node --check previa-panel.js
node --check prueba.js
node --check prueba-pestana.js
node prueba.js
env HOME=/workspace/.userhome XDG_CACHE_HOME=/tmp/apkc-onboarding/tmp/cache PREFIX=/tmp/apkc-onboarding GOROOT=/workspace/.toolchains/go1.27.4 APKC_WASM=/tmp/apkc-onboarding/tmp/apkc-web-current.wasm APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.apk APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk KS_EJEMPLO=/workspace/.userhome/.android/debug.keystore ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar CHROME_BIN=/usr/bin/chromium node prueba-pestana.js
```

`node prueba.js` terminó con `prueba: todo en orden`. La prueba de pestaña recorrió build APK,
preview, clics, Registro, consola, editor, AAB y modo offline: `265 comprobaciones bien, 0 mal`.
Una primera corrida encontró una aserción que confundía el paquete `com.hola...` del contexto con
salida de consola; se afinó para comprobar la presencia de `println` y la corrida completa se repitió
en verde. El WASM se reconstruyó desde `apkc/` con `GOOS=js GOARCH=wasm CGO_ENABLED=0`.

Sin gate general, `e2e.sh`, publicación ni push.

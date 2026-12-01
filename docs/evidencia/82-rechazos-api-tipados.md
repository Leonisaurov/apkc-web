## §481. Rechazos explícitos de API tipados

Medido el 2026-12-01 con el emulador `80fa08218c272bb2ac60beb7096ac3dc71a8f5fe` y Studio
`b3ef018b5066fe88dafc1bd26062868cbcfd0554`. Las llamadas
explícitamente fuera del subconjunto que pasan por `rechaza` conservan su aviso legible y ahora
publican `ejecucion.diagnosticos` con categoría `api-rechazada`, código
`fuera-del-subconjunto`, destino, actividad, caller y el mismo texto del aviso legacy. Registro
presenta la categoría por separado de `api-no-soportada` (fallback sin stub) y de la consola de la
app. La prueba cubre `Activity.startActivityForResult` y los demás rechazos de la función.

Esto tipa solo los rechazos que usan `rechaza`; las aproximaciones y otros avisos de texto libre
siguen pendientes. Devolver el valor cero o dejar que la app continúe sigue siendo el
comportamiento anterior: el diagnóstico explica el límite y no afirma que la API haya corrido.

### Pruebas Go focales

Desde la raíz del repo:

```sh
sh tools/materializar-emulador.sh
cd apkc
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp /workspace/.toolchains/go1.27.4/bin/go test -count=1 -run '^(TestElInterpreteRechazaPorNombreLoQueNoEmula|TestAvisoTipadoConservaTextoYPublicaOrigen)$' .
```

Salida: `ok github.com/ajinasokan/apkc 0.005s`. El primer test verifica que cada rechazo conserva su
aviso y añade categoría, código, método destino y caller.

### JavaScript, WASM y Chromium

Desde `studio/`:

```sh
node --check previa-panel.js
node --check prueba.js
node --check prueba-pestana.js
node prueba.js
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.27.4/bin/go build -o /tmp/apkc-onboarding/tmp/apkc-web-current.wasm .
env HOME=/workspace/.userhome XDG_CACHE_HOME=/tmp/apkc-onboarding/tmp/cache PREFIX=/tmp/apkc-onboarding GOROOT=/workspace/.toolchains/go1.27.4 APKC_WASM=/tmp/apkc-onboarding/tmp/apkc-web-current.wasm APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.apk APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk KS_EJEMPLO=/workspace/.userhome/.android/debug.keystore ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar CHROME_BIN=/usr/bin/chromium node prueba-pestana.js
```

`node prueba.js` terminó con `prueba: todo en orden`; Chromium pasó `266 comprobaciones bien, 0
mal`. La prueba verifica que Registro conserva el texto `no está en el subconjunto` y muestra la
categoría, el caller y `android.app.Activity.startActivityForResult`. Una corrida previa solo falló
por una frase distinta en la aserción; al corregirla se repitió toda la corrida en verde.

Sin gate general, `e2e.sh`, publicación ni push.

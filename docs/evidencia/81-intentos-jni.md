## §480. Intentos `System.load*` relacionados con bibliotecas del APK

Medido el 2026-12-01 con el emulador `f2d366f3e851ddd208de1e9921add2e2439fcfd1` y Studio `94dfab7f19c09057111bbf45e8b577fd56824e6a`. El intérprete publica
`ejecucion.intentosNativos` cuando la app llama a `System.loadLibrary(String)` o `System.load(String)`.
Cada entrada conserva función, argumento, nombre `.so` identificable, actividad, caller y estado
`no_cargada`. La ruta `loadLibrary("motor")` se relaciona con `libmotor.so`; `load` usa el nombre
final de su ruta. Registro cruza ese nombre con las rutas y ABI del inventario ZIP y muestra las
coincidencias o que no figura en el APK inspeccionado.

El cruce usa solo ruta, ABI y tamaño declarados en el directorio central del ZIP; no abre ni hashea
la biblioteca. Una coincidencia no valida el ELF, no selecciona una ABI de dispositivo y no ejecuta
JNI. Los avisos legacy de `nativo-inerte` se conservan. El dato estructurado se mantiene en
instantáneas y en sesiones vivas aunque se cierre la actividad que hizo la llamada.

### Pruebas Go focales

Desde la raíz del repo:

```sh
sh tools/materializar-emulador.sh
cd apkc
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp /workspace/.toolchains/go1.27.4/bin/go test -count=1 -run '^(TestInertesLoadLibraryNoCargaNada|TestElInterpretePublicaIntentoLoadLibraryConCaller|TestElEstadoConservaCortesYDiagnosticosTipados|TestLaSesionPublicaCortesYDiagnosticosDeLaMaquinaActiva|TestLaSesionConservaIntentosNativosDeActividadCerrada)$' .
```

Salida: `ok github.com/ajinasokan/apkc 0.071s`. Incluye ejecución de un `main()` compilado a DEX,
ambas variantes de llamada, serialización/restauración y persistencia en una sesión al cerrar una
actividad.

### Studio, WASM y Chromium

Desde `studio/`:

```sh
node --check previa-panel.js
node --check prueba.js
node --check prueba-pestana.js
node prueba.js
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.27.4/bin/go build -o /tmp/apkc-onboarding/tmp/apkc-web-current.wasm .
env HOME=/workspace/.userhome XDG_CACHE_HOME=/tmp/apkc-onboarding/tmp/cache PREFIX=/tmp/apkc-onboarding GOROOT=/workspace/.toolchains/go1.27.4 APKC_WASM=/tmp/apkc-onboarding/tmp/apkc-web-current.wasm APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.apk APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk KS_EJEMPLO=/workspace/.userhome/.android/debug.keystore ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar CHROME_BIN=/usr/bin/chromium node prueba-pestana.js
```

Resultado: `node prueba.js` terminó con `prueba: todo en orden`; Chromium pasó `265 comprobaciones
bien, 0 mal`. La comprobación del Registro cubre un nombre y ABI presentes. Sin gate general,
`e2e.sh`, publicación ni push.

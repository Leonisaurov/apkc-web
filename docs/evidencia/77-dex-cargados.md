## §476. DEX cargados publicados en la vista de Registro

Medido el 2026-12-01 con los commits del emulador `6c1e1acd6a9f98297da5a6dcb6b1b79ee117a0bc`
y de Studio `1f8b7910a0d3c3e600f32bf7707bf6296e6690cc`. `modeloVista` añade `dexCargados` con
los nombres de las entradas que `dexDelApkConNombres` abrió y validó, ordenadas numéricamente; un
DEX parseado no implica que todas sus instrucciones se hayan ejecutado. Studio muestra la cantidad
en el resumen y las rutas en el registro. No cambia `ejecucion`, la navegación ni el render. Sin
gate general, `e2e.sh`, publicación ni push.

### Orden numérico del lector

Desde la raíz del repo, materializa las fuentes canónicas y ejecuta la prueba desde `apkc/`:

```sh
sh tools/materializar-emulador.sh
cd apkc
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp /workspace/.toolchains/go1.27.4/bin/go test -count=1 -run '^TestMultidexDescubreTodosLosDexEnOrdenNumerico$' .
```

La fixture arma un APK en memoria con `classes.dex`, `classes2.dex` y `classes10.dex`. Salida:

```text
materializados 35 ficheros preview*.go
ok github.com/ajinasokan/apkc 0.004s
```

### Contrato del panel

```sh
cd studio
node --check previa-panel.js
node --check prueba.js
node --check prueba-pestana.js
node prueba.js
```

Resultado: `prueba: todo en orden`. La prueba Chromium inyecta dos nombres para comprobar que el
resumen dice `2 DEX`, que el registro lista `classes.dex, classes2.dex` y que las capturas, avisos y
consola siguen en su sección.

### Build WASM y recorrido Chromium

```sh
cd apkc
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.27.4/bin/go build -o /tmp/apkc-onboarding/tmp/apkc-web-current.wasm .
```

Luego, desde `studio/`, con APK y keystore de las fixtures del entorno:

```sh
cd studio
env HOME=/workspace/.userhome XDG_CACHE_HOME=/tmp/apkc-onboarding/tmp/cache PREFIX=/tmp/apkc-onboarding GOROOT=/workspace/.toolchains/go1.27.4 APKC_WASM=/tmp/apkc-onboarding/tmp/apkc-web-current.wasm APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.apk APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk KS_EJEMPLO=/workspace/.userhome/.android/debug.keystore ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar CHROME_BIN=/usr/bin/chromium node prueba-pestana.js
```

Salida final: `264 comprobaciones bien, 0 mal`. Chromium confirma que la APK de la plantilla muestra
`1 DEX`; el caso sintético del Contador verifica el orden y la lista exacta de dos DEX. El recorrido
también ejecutó las comprobaciones existentes de compilación APK/AAB, preview, navegación, edición
XML y secciones del emulador. Esto prueba el contrato de Studio, no paridad con ART.

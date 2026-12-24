## §483. Diagnósticos tipados para aproximaciones de Lifecycle y SavedState

Medido el 2026-12-01 con el emulador `93f2588c5ae0064be6dce8246d5201980b4d4f27` y Studio
`bf195d585fa524a2f25ec3419b77b5a206a92399`. Las aproximaciones de AndroidX para
`SavedStateRegistryController.create`, `SavedStateRegistryOwner.getSavedStateRegistry`,
`LifecycleOwner.getLifecycle` y `Lifecycling.getObserverConstructorType` ahora publican
`api-aproximada` con firma destino, código, actividad y caller. Los códigos separan los objetos
construidos por el DEX de los respaldos sintéticos del intérprete y distinguen la decisión de
adaptador generada de la ruta de reflexión modelada. Registro ya muestra la categoría.

Las llamadas mantienen el comportamiento medido: se reutilizan el `LifecycleRegistry` y el
`SavedStateRegistry` que el DEX construyó; si faltan, los getters siguen sin inventar objetos. La
decisión del observador sigue siendo un modelo de preview, no ejecución de AndroidX. La salida de
los avisos no cambia.

### Go focal

Desde la raíz:

```sh
sh tools/materializar-emulador.sh
cd apkc
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp /workspace/.toolchains/go1.27.4/bin/go test -count=1 -run '^(TestLifecycle.*|TestGetLifecycle.*|TestGetSavedStateRegistry.*|TestFragmentSavedState.*)$' .
```

Salida: `ok github.com/ajinasokan/apkc 0.005s`. Se cubren firma, caller y actividad en los caminos
de Companion, owner, FragmentActivity, claves del DEX y respaldo del receptor; el test de
`getObserverConstructorType` conserva las dos salidas y ambos avisos.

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

`node prueba.js` terminó con `prueba: todo en orden`. Chromium verificó el Registro con
`267 comprobaciones bien, 0 mal`, incluida la presentación de `api-aproximada`. Sin gate general,
`e2e.sh`, publicación ni push.

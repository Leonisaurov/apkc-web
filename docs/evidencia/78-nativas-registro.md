## §477. Inventario de bibliotecas nativas visible en Registro

Medido el 2026-12-01 con `studio` `3914ef110e559ff742e5684f6de69021bc463f38` y el emulador
anidado `6c1e1acd6a9f98297da5a6dcb6b1b79ee117a0bc`. El JSON ya entregaba ruta, ABI y tamaño
descomprimido tomado del directorio central ZIP (§473); este cambio hace visible cada entrada en
Registro como `nativa no ejecutada`, con su ruta, ABI y tamaño explícitamente atribuido a metadatos
ZIP. El encabezado resume el total de bibliotecas. No se abre, hashea ni ejecuta ningún `.so`.

### Prueba local del panel

Desde `studio/`:

```sh
node --check previa-panel.js
node --check prueba.js
node --check prueba-pestana.js
node prueba.js
```

Resultado: `prueba: todo en orden`. La prueba unitaria cubre la normalización de tamaños y descarta
entradas que no sean `lib/<abi>/*.so`.

### Chromium

Desde `studio/`, con el WASM actual y las fixtures Java e i18n disponibles en el entorno:

```sh
env HOME=/workspace/.userhome XDG_CACHE_HOME=/tmp/apkc-onboarding/tmp/cache PREFIX=/tmp/apkc-onboarding GOROOT=/workspace/.toolchains/go1.27.4 APKC_WASM=/tmp/apkc-onboarding/tmp/apkc-web-current.wasm APK_EJEMPLO=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.apk APK_FIXTURE_I18N=/tmp/apkc-onboarding/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk KS_EJEMPLO=/workspace/.userhome/.android/debug.keystore ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar CHROME_BIN=/usr/bin/chromium node prueba-pestana.js
```

Salida: `264 comprobaciones bien, 0 mal`. El caso sintético muestra `1 .so sin ejecutar` y la línea
`nativa no ejecutada: lib/arm64-v8a/libmotor.so · ABI arm64-v8a · 4096 bytes (metadatos ZIP)`.
Esta corrida valida el contrato visual con un modelo sintético; no vuelve a medir un APK real con
bibliotecas nativas. El flujo APK/AAB, preview, navegación, editor XML y secciones del emulador
pasaron dentro de la misma suite. Sin gate general, `e2e.sh`, publicación ni push.

# §574 — selector de perfil y módulos AAB en Studio

**Medido: 2026-12-04.** El diálogo de importación AAB en Studio permite elegir la API del perfil,
solicitar features on-demand y revisar los módulos install-time seleccionados. Los asset packs
aparecen deshabilitados con la causa del rechazo. La conversión sigue siendo Go/WASM; JavaScript
solo alimenta el diálogo y pasa los argumentos al comando Go.

## AAB base y bundle multi-módulo

Chromium importó el AAB base generado por el proyecto (`app.aab`, SHA-256
`8b4634ae2aa0e3c40f43da2e3173587e8c27de38b552a13a5ae2473c1c4765e0`). El perfil SDK 35 se mostró,
la conversión llegó al preview y el modelo publicó paquete `com.hola.apkcstudio`, actividad
`.MainActivity` y `res/layout/main.xml`.

El segundo caso usó el bundle público `install-time-permanent-modules.aab`, SHA-256
`83d7d10b6036da2f94ad34483a5c3d5a32891b08e4fd1a658165c55258bdaff2`. Studio seleccionó el SDK 35,
dejó `initialInstall` como install-time y permitió activar la feature `java` on-demand. El preview
resultante es del paquete `com.google.android.samples.dynamicfeatures.ondemand`, y el ZIP de salida
contiene `res/layout/activity_feature_java.xml`. El asset pack `assets` se mostró sin opción de
selección, de acuerdo con el límite de conversión vigente.

El test de navegador terminó `navegador: todo en orden`; `node prueba.js` terminó
`prueba: todo en orden`. El Go/WASM de producción usado en ambas pruebas mide 20.950.483 bytes,
SHA-256 `62235e454e2b31a840d2497b19c967ee274470d83e83db051d1b2d4190898630`. Comandos reproducibles:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-watch-coroutines.wasm .

cd /workspace/apkc-web/studio
APKC_REPO=/workspace/apkc-web/apkc node prueba.js
STUDIO_TEST_TMP=/tmp/apkc-studio-chromium CHROME_BIN=/usr/bin/chromium \
APKC_WASM=/tmp/apkc-watch-coroutines.wasm \
AAB_IMPORT_FIXTURE=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.aab \
AAB_MULTI_IMPORT_FIXTURE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab \
node prueba-navegador.js
```

El selector cubre perfiles SDK y módulos que el conversor puede fusionar. Asset packs, condiciones
de hardware/país, firma/verificación desde este diálogo e instalación ART siguen fuera.

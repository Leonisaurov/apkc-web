# §577 — perfil de features del dispositivo y pantalla Watch

**Medido: 2026-12-04.** `apkc preview --caracteristica NOMBRE` permite repetir la bandera para
construir el conjunto de funciones que responde `PackageManager.hasSystemFeature`. El modelo publica
la lista en `configuracion.caracteristicas`; el perfil vacío no anuncia hardware. Go/WASM conserva la
misma semántica.

Studio agrega un campo de nombres separados por comas en las dos barras del emulador. Cambiar la
lista reinicia `onCreate`, conserva la selección al abrir otra APK y envía cada nombre como bandera
al comando Go. La prueba de Chromium cambió el perfil después de importar el AAB base y comprobó que
el modelo Go/WASM publicó `android.hardware.type.watch`.

## AAB Watch real

El AAB público `watch-face-from-tool.aab` (SHA-256
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`) pide la feature Samsung
`com.samsung.android.watch.watchface.config.vi.launching`. Sin ella, el preview termina `onCreate`
a 5.847 pasos y muestra el marco sin layout. Al habilitarla, termina a 5.872 pasos y muestra
`res/layout/config_activity_main.xml` con cuatro nodos. Las dos rutas tienen tres DEX y cinco ABI
inspeccionadas. Ninguna pide `System.loadLibrary`; esta medición llega a una pantalla real del AAB,
pero no ejecuta Glide dentro de la app.

El recorrido detectó además APIs estándar que devolvían cero o aviso genérico: `Boolean.parseBoolean`,
`System.getProperty` con fallback, `Logger.getLogger`, `Activity.registerActivityLifecycleCallbacks`,
`Activity.postponeEnterTransition`, `View.setTag(id, value)` y `View.getTag(id)`. Los registros de
callbacks y transiciones se aceptan con aproximación explícita; no se despachan eventos Android.

## Comprobaciones

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
go run . preview --caracteristica \
  com.samsung.android.watch.watchface.config.vi.launching /tmp/apkc-watch-sdk32.apk

APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  go test -run '^(TestAABConversionRuntimeConBibliotecasNativasReales|TestJavaPropertiesLoggingAndLifecycleCallbacksHaveExplicitFallbacks)$' -count=1 -v .

cd /workspace/apkc-web/studio
APKC_REPO=/workspace/apkc-web/apkc node prueba.js
STUDIO_TEST_TMP=/tmp/apkc-studio-chromium CHROME_BIN=/usr/bin/chromium \
APKC_WASM=/tmp/apkc-watch-coroutines.wasm \
AAB_IMPORT_FIXTURE=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.aab \
AAB_MULTI_IMPORT_FIXTURE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab \
  node prueba-navegador.js
```

Comprobaciones terminadas:

- Suite Go amplia: `apkc` 126.254 s y `nativearm64` 0.133 s, con las seis exclusiones por fixtures
  externas ausentes del comando reproducible de §576.
- Go/WASM de producción: 20.969.739 bytes, SHA-256
  `7a747c02644d8afee3eee4a31bb86cf14a86883ebd0f4b43ca05cb462386452c`.
- Las dos pruebas Glide reales pasan en WASM/Node. `JNI_OnLoad` registra diez métodos y la prueba
  de decodificación recibe el bitmap 2×2 RGBA rojo.
- `node prueba.js` termina `prueba: todo en orden`; Chromium importa el AAB base y el multi-módulo,
  pasa `android.hardware.type.watch` por el control del editor a Go/WASM y termina
  `navegador: todo en orden`.

La API de features no finge cámara, sensores ni características de una imagen Android concreta. El
usuario debe seleccionarlas; las sobrecargas de `hasSystemFeature` que incluyen versión y la
configuración de forma/densidad/SDK del sistema siguen pendientes.

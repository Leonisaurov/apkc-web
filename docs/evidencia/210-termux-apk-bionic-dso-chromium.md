# §609 — La APK real de Termux carga su DSO en Chromium Go/WASM

Fecha: 2026-12-05. Esta prueba lleva al navegador la APK oficial Termux 0.118.3 ARM64 y el perfil
ZIP API 26 del §608. Studio importa primero el perfil a OPFS y después abre la APK con «Abrir
APK/AAB»; no se llama al emulador desde un script alterno.

## Resultado

En Chromium, la vista muestra `com.termux.app.TermuxActivity`, `configuracion.nivelApi=26` y ningún
error. El modelo registra la llamada real
`System.loadLibrary("termux-bootstrap")` desde
`com.termux.app.TermuxInstaller.loadZipBytes()[B` con estado `cargada`. La DSO ARM64
`lib/arm64-v8a/libtermux-bootstrap.so` de 29.392.992 bytes se carga dentro del worker Go/WASM. El
registro de terminales queda vacío: esta prueba aún no crea el shell de Termux ni ejecuta un PIE
desde su interfaz.

La corrida completa de `studio/prueba-pestana.js` terminó **97 comprobaciones bien, 0 mal**. Incluyó
el import del ZIP API 26 de 421.602 bytes en OPFS, el preview Go/WASM de API 26, Termux ARM64 y la
fixture AndroidX JNI real (`2`, `1.6`). El gate de red vio 390 solicitudes, todas del mismo origen,
y cero WebSockets. No se configuró `ANDROID_JAR`, así que la prueba omitió el build completo dentro
de la pestaña.

## Reproducción

Desde `studio/`, con fixtures fuera del repositorio:

```sh
source /workspace/.cache/apkc-env/env.sh
CHROME_BIN=/usr/bin/chromium \
APKC_WASM=/workspace/.cache/apkc-web/artifacts/apkc-system-profile-preview.wasm \
APK_EJEMPLO=/workspace/.cache/apkc-web/tmp/pestana-apk/pestanera.apk \
KS_EJEMPLO=/workspace/.cache/apkc-web/termux-test-keystore.jks \
APK_FIXTURE_I18N=/workspace/.cache/apkc-web/fixtures/studio/traducido.apk \
APK_FIXTURE_NATIVE=/workspace/.cache/apkc-web/fixtures/androidx-path/native-jni.apk \
APK_FIXTURE_SYSTEM_PROFILE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip \
APK_FIXTURE_TERMUX=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
node prueba-pestana.js
```

La APK y el perfil son fixtures de caché; no se versionan. La prueba opcional
`APK_FIXTURE_TERMUX` se ejecuta si también está definida `APK_FIXTURE_SYSTEM_PROFILE`.

La fixture APK mide 35.106.607 bytes, SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`.

El alcance medido es una actividad real y una DSO real. No demuestra una instalación, el bootstrap
del prefijo, creación de la PTY, stdin/salida del ELF, compatibilidad ART ni soporte general de
Termux. Siguiente: hacer que el servicio de la Activity cree `createSubprocess` en la sesión Go del
navegador y conducir el shell visible por esa PTY. Perfil completo y bibliotecas de sistema siguen
pendientes.

# §608 — Perfil Android ZIP entregado al preview Go/WASM

Fecha: 2026-12-05. Esta entrega cierra el transporte del perfil de sistema hasta el preview
Go/WASM. No incorpora bibliotecas Android al sitio: el usuario selecciona un ZIP compatible.

## Contrato del archivo

El ZIP contiene `profile.json` en la raíz y una entrada `lib/<SONAME>` por cada biblioteca:

```json
{
  "version": 1,
  "apiLevel": 26,
  "abi": "arm64-v8a",
  "libraries": ["libc.so"]
}
```

El loader Go rechaza campos desconocidos, rutas inseguras o duplicadas, entradas faltantes o no
declaradas, perfiles con ABI/API inválidos y bibliotecas que no sean ELF ARM64 `ET_DYN` con el
SONAME declarado. Limita el ZIP a 257 MiB, cada biblioteca a 128 MiB y el total a 256 MiB. La API
es `NewAndroidGuestSystemProfileFromArchive(data []byte)` en
`apkc/nativearm64/android_system_profile.go`.

## Ruta de Studio

Las dos barras del preview ofrecen «Perfil Android». Studio lee el ZIP con límite, lo escribe en
OPFS como `/sdk/android-system-profile.zip` y conserva la selección en `localStorage`. El preview
clásico y `preview --sesion` reciben `--perfil-sistema`; al retirar el perfil se vuelve al modelo
predeterminado. La carga no hace peticiones de red.

El preview valida el perfil antes de abrirlo y conserva API/ABI al recrear la máquina. El nivel API
seleccionado llega a `configuracion.nivelApi`, `Build.VERSION.SDK_INT`,
`Build.VERSION.RELEASE` y `ro.build.version.sdk`. Se verificó API 26 (Android 8.0).

## Verificaciones

- `go test ./nativearm64 -count=1`: loader ZIP y test del PIE real de Termux; el ELF devuelve 0,
  ejecuta 39.634 instrucciones y produce 2.429 bytes. El perfil API 26 resuelve Bionic antes que
  la libc señuelo de la ROM privada.
- La prueba focal del preview pasa en Go nativo y en Go/WASM bajo Node: carga el archivo dado por
  `--perfil-sistema`, informa API 26, `Build.VERSION.SDK_INT=26`, `RELEASE=8.0`, la propiedad del
  sistema y mantiene el perfil al recrear la máquina.
- `node studio/prueba.js`: `prueba: todo en orden`; `node --check previa-panel.js` y
  `node --check prueba-pestana.js`: pasan.
- `studio/prueba-pestana.js` en Chromium, con `APK_FIXTURE_SYSTEM_PROFILE`: **95 comprobaciones,
  0 fallos**. La prueba importa el ZIP por el selector, comprueba sus 421.602 bytes en OPFS y que el
  worker Go/WASM informa API 26. En la misma corrida, la fixture AndroidX JNI devuelve `2` y `1.6`.
- El test de Chromium siembra primero la APK de ejemplo y carga su modelo antes de la prueba offline;
  así la comprobación de repintado offline observa una vista cargada y no depende del estado inicial
  vacío.

El WASM de producción reconstruido mide 22.900.292 bytes (SHA-256
`0f966a9dfe557f2fce26878959780369e13b103aed38109e99e52d99b75dfc59`); gzip `-n -9` mide
5.585.225 bytes (SHA-256
`e4c99ac0ea32c3c97a0497b6669143fdccf4cec65fb13d9106c33a16901acc77`). El ZIP de prueba mide
421.602 bytes (SHA-256
`2c49a81a552c42d89b668ff0af8031755dca722a4bd58a3bca9a70e8462c033a`); son artefactos de caché,
no se versionan.

## Límites y reproducción

El fixture contiene una sola biblioteca, `libc.so`, API 26. No es un perfil completo, no se descarga
ni se incluye en el sitio y no demuestra Termux desde Chromium ni el arranque de `TermuxActivity`.
ART, `libdl` completa, el resto de Bionic y los recorridos de F-Droid, ApkShare, explorador, Compose,
AAB y Godot siguen abiertos. La prueba de PIE corre en Go/WASM bajo Node; Chromium demuestra el
transporte del ZIP y la configuración API del preview.

Para repetir la prueba de pestaña se prepara la fixture API 26 fuera del repo y se ejecuta:

```sh
APKC_CACHE="$HOME/.cache/apkc-web" \
APK_FIXTURE_SYSTEM_PROFILE="$APKC_CACHE/artifacts/android-api26-arm64-v8a.zip" \
APKC_WASM="$APKC_CACHE/artifacts/apkc-system-profile-preview.wasm" \
APK_EJEMPLO="$APKC_CACHE/tmp/pestana-apk/pestanera.apk" \
KS_EJEMPLO="$APKC_CACHE/termux-test-keystore.jks" \
APK_FIXTURE_I18N="$APKC_CACHE/fixtures/studio/traducido.apk" \
APK_FIXTURE_NATIVE="$APKC_CACHE/fixtures/androidx-path/native-jni.apk" \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

La siguiente brecha es adquirir o generar un perfil completo desde una fuente reproducible,
versionada por API/ABI, y ejecutar el PIE Termux por la sesión del navegador con stdin y salida
intercalada. El tamaño y la distribución del perfil deben medirse antes de elegir su empaquetado.

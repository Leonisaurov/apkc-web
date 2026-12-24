# §636 — El guest JNI carga la DSO oficial de Termux con el perfil Bionic

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## APK y bibliotecas

- Termux v0.118.3 ARM64: 35.106.607 bytes; SHA-256
  `72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`.
- `classes14.dex`: 138.264 bytes; SHA-256
  `cd4716e0271bb464bb75b0d4a9e7f4b8a0cda0f4f1d10e0472a1b213a751a4fd`.
- `lib/arm64-v8a/libtermux.so`: 9.008 bytes; SHA-256
  `41fad4b73caa033dc4b3de113f743efbd0039af6889ae7dd40ecb739fef17242`.
- libc Bionic ARM64/API 26 del SDK: 1.135.488 bytes; SHA-256
  `dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`.

El test asigna el perfil API 26/arm64 tanto al guest JNI como al runner de procesos antes de que
Termux ejecute su inicializador nativo. La libc queda fuera de la ROM privada de la APK. El DEX
real carga `libtermux.so`, abre una PTY y usa sus métodos JNI para dimensiones, escritura, cierre
y espera; desde la PTY se ejecutan `update-alternatives --help` y `--install`.

## Resultado

- La prueba focal pasa en Go nativo y WASM/Node. En ambas salidas confirma que el guest JNI usa
  `android-api26-arm64-v8a`, que la ruta privada `/data/data/com.termux/files/usr/lib/libc.so` no
  existe y que la DEX/DSO oficiales pasan por el guest.
- `update-alternatives --help` devuelve 2.459 bytes por la PTY.
- `update-alternatives --install` conserva 94 bytes de estado, 274 bytes de log y el enlace
  simbólico `etc/alternatives/editor` dentro de la ROM.
- El test termina con la shell viva, tamaño PTY 97×31, `waitFor` devuelve 7 y el cierre libera la
  PTY mediante los métodos nativos de Termux.
- Toda la suite `nativearm64` y `go vet . ./nativearm64` pasan en Go nativo/WASM.
- El WASM de producción mide 24.056.653 bytes; SHA-256
  `e52d61839403d510125f675b849831eb53ce36206882f167f4c2510887ed83f4`.

Comando desde `apkc/`:

```sh
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 -v \
  -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' .

APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go test \
  -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 -v \
  -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' .
```

Esto ejecuta el DEX, `libtermux.so`, PTY y comandos ELF acotados de Termux; no arranca
`TermuxActivity` completa en Chromium ni mide su interfaz visual. El perfil solo contiene libc.so
API 26/arm64. No se cargó libdl.so/libm.so Bionic real; sus imports disponibles siguen la política
de stubs Go. Faltan APIs y bibliotecas del sistema adicionales, otros niveles API/ABI y apps
externas que importen `dlopen` desde su JNI. Evidencia anterior: [§635](236-jni-libdl-bionic-profile.md).

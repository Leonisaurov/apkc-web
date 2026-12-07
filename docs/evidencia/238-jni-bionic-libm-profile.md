# §637 — DEX/JNI ejecuta `sqrtf` de Bionic `libm.so`

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## Binarios

- Bionic `libc.so` arm64 del SDK / perfil API 26: 1.135.488 bytes; SHA-256
  `dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`.
- Bionic `libm.so` arm64 del mismo SDK: 265.496 bytes; SHA-256
  `06058af55fc85804d8a5a07b9b38ef726e22953e0a79b3b59cbcfad490872da85`.
  Declara `DT_NEEDED: libc.so`, SONAME `libm.so` y exporta `sqrtf`.
- Termux v0.118.3 arm64: 35.106.607 bytes; SHA-256
  `72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`.

## Ejecución y resultado

Una DEX fixture carga una DSO AArch64 fixture. Esa DSO importa `sqrtf` desde su dependencia
`libm.so`, pasa el float 4.0 en `s0` y llama el código Bionic real; DEX comprueba el resultado
2.0. La libc y libm se cargan desde `AndroidGuestSystemProfile`, fuera de la APK y de su ROM.
`TestDexNativeJNIImportsRealBionicSqrtfFromSystemProfile` pasa en Go nativo y WASM/Node.

La prueba oficial de Termux ahora recibe el mismo perfil con `libc.so` y `libm.so`; su DEX real
`classes14.dex` y `libtermux.so` siguen creando la PTY y ejecutando `update-alternatives
--help/--install`. Pasa en Go nativo y WASM/Node: el comando de ayuda entrega 2.459 bytes,
`--install` conserva 94 bytes de estado, 274 de log y el enlace `editor`, y `waitFor` devuelve 7.
El perfil informa `[libc.so libm.so]`; `/data/data/com.termux/files/usr/lib/libc.so` no aparece
en la ROM privada.

La suite completa `nativearm64`, `go vet . ./nativearm64` y el build de producción WASM pasan
con Go 1.24.0. El WASM mantiene 24.056.653 bytes y SHA-256
`e52d61839403d510125f675b849831eb53ce36206882f167f4c2510887ed83f4`.

Comandos focales desde `apkc/`:

```sh
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_ANDROID_BIONIC_LIBM_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libm.so \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 \
  -run '^TestDexNativeJNIImportsRealBionicSqrtfFromSystemProfile$' .

APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_ANDROID_BIONIC_LIBM_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libm.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go test \
  -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 \
  -run '^TestDexNativeJNIImportsRealBionicSqrtfFromSystemProfile$' .

APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_ANDROID_BIONIC_LIBM_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libm.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 -v \
  -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' .

APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_ANDROID_BIONIC_LIBM_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libm.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go test \
  -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 -v \
  -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' .
```

Los consumidores ARM64 son fixtures; la DEX/DSO de Termux y los dos objetos Bionic de perfil son
reales. Esto no ejecuta `libdl.so` real, no arranca `TermuxActivity` en Chromium y solo mide API
26/arm64. Símbolos ausentes, otras API/ABI y el conjunto general de imports Android siguen
pendientes.

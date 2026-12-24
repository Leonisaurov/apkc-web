# §635 — JNI abre libc Bionic desde el perfil y ejecuta un símbolo obtenido con dlsym

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## Cambio medido

La ruta JNI ya ejercita las operaciones dinámicas contra el perfil Android del sistema. Una APK
fixture contiene DEX y dos DSOs ARM64 sintéticas sin DT_NEEDED: la primera importa la implementación
Go de dlopen y abre libc.so del perfil; la segunda importa la implementación Go de dlsym, resuelve
strnlen usando el handle de libc y llama la función Bionic real. La DEX imprime 9 para bionic-ok.
La carga dinámica mapea libc.so desde el perfil fuera del ZIP de la APK y pasa por la inicialización
Bionic API 26 del guest.

## Verificación

- TestDexNativeJNIDlopenAndDlsymResolveBionicSystemProfile pasa en Go nativo y WASM/Node.
- La prueba de import directo de strnlen de §634 también pasa en ambos targets.
- Toda la suite nativearm64 y go vet . ./nativearm64 pasan en Go nativo y WASM/Node.
- El build de producción Go/WASM conserva 24.056.653 bytes y SHA-256
  e52d61839403d510125f675b849831eb53ce36206882f167f4c2510887ed83f4.

Comandos focales desde apkc/:

```sh
APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 \
  -run '^TestDexNativeJNIDlopenAndDlsymResolveBionicSystemProfile$' .

APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go test \
  -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 \
  -run '^TestDexNativeJNIDlopenAndDlsymResolveBionicSystemProfile$' .
```

Las DSOs consumidoras y el DEX son fixtures. dlopen/dlsym entran por los stubs Go del guest; el
objeto cargado y llamado, libc.so/strnlen, es el binario Bionic real del SDK. No se incluyó ni probó
libdl.so Bionic, una APK externa o Chromium. El perfil sigue limitado a API 26/arm64 y libc.so;
faltan otras bibliotecas, APIs y ABI, más pruebas con APKs externas.

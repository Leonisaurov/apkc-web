# §614 — El stack guard de Bionic usa `AT_RANDOM`

**Fecha:** 2026-12-05. **ABI:** AArch64 Bionic API 26.

## Cambio medido

La inspección de Bionic API 26 (`bionic_tls.h` y `__libc_init_main_thread.cpp`) mostró que TLS slot
1 apunta a `pthread_internal_t`, mientras TLS slot 5 (`TLS+40`) contiene `TLS_SLOT_STACK_GUARD`.
El runtime anterior había escrito el puntero del hilo en ambos slots. Ahora genera los 16 bytes
`AT_RANDOM` requeridos por Linux, copia la primera palabra a `TLS+40` después de construir la pila y
conserva el puntero del estado del hilo en `TLS+8`. El test verifica que el canario guest coincide
con los bytes aleatorios del vector auxv; otro test comprueba que el estado TLS deja slot 5 libre
hasta que existe la pila.

El ELF real Termux con Bionic API 26 vuelve a ejecutar las tres entradas de `DT_INIT_ARRAY` y la
prueba directa conserva la frontera observada: `malloc/free` pasa hasta 65.536 bytes y liberar
1 MiB llega a `libc.so+0x88654` (`arena_run_heap_remove+0x24`) con `x10=0`. La prueba real de la APK
Termux también se repitió en Go nativo (2,48 s) y WASM/Node (8,68 s): Activity, servicio, bootstrap
y prompt siguen presentes; Bash aborta con estado 134 después de que la PTY hace eco de la entrada,
con `Invalid address 0x72c27800 passed to free`. El guard incorrecto era un fallo de ABI real, pero
no basta para corregir el allocator ni hacer funcionar la orden interactiva.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
```

La prueba de Activity, bootstrap y prompt se repite así (una vez con Go nativo y otra con las
variables `GOOS=js GOARCH=wasm CGO_ENABLED=0` y `-exec` de la orden anterior):

```sh
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
```

Las dos suites `nativearm64` pasan. El WASM de producción mide 24.088.946 bytes, SHA-256
`20b1476bc53a0b79a6e904f0e8913345dbf5d85e7fea919067f0c623c6cc1004`, y gzip `-9 -n` 5.862.866
bytes. El siguiente paso es inicializar el hilo principal y ejecutar constructores desde
`RunLinkedProcess` con semántica real de `libdl`; después continuar con trazas de `mmap` y del
allocator para corregir el abort de Bash.

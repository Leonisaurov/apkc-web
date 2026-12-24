# §615 — TLS API 26 comparte memoria con `pthread_internal_t`

**Fecha:** 2026-12-05. **ABI:** Android Bionic API 26, AArch64.

## Cambio medido

La fuente de AOSP (`pthread_internal.h` y `pthread_create.cpp`) define `pthread_internal_t.tls[]`
en el desplazamiento `0xa8`; `__init_tls` fija el slot 0 a esa misma dirección y el slot 1 al
`pthread_internal_t`. El runner mantenía la tabla TLS en una asignación aparte, aunque los offsets
coincidían, y dejaba sin inicializar `tid` y `cached_pid`. Ahora `processTLSBase` apunta a
`processThreadBase+0xa8`; la tabla vive dentro del bloque de hilo, el slot 0 es autorreferente, el
slot 1 apunta al hilo, `tid`/`cached_pid` contienen el PID invitado y `bionic_tls` está en
`pthread_internal_t+0xb00`. El slot 5 sigue recibiendo el guard de `AT_RANDOM`. Al duplicar el
espacio con `clone(SIGCHLD)`, el runner actualiza `tid` y `cached_pid` solo en la copia del hijo;
una prueba confirma que el padre conserva su PID. Además, `LinkDynamicProcess` construye el bloque
`KernelArgumentBlock` de 40 bytes desde `argc`, `argv`, `envp` y `auxv` de la pila Linux y publica
su dirección en `TLS_SLOT_BIONIC_PREINIT` (`TLS+24`). La prueba de `DT_INIT_ARRAY` de libc ya no
inyecta el bloque a mano: consume el creado por el linker Go y verifica todos sus campos.

La prueba llama el `pthread_self()` exportado por el `libc.so` ARM64 real; devuelve
`0x71100000`, la dirección del bloque de hilo. Las pruebas completas de `nativearm64` pasan en Go
nativo (0,604 s) y WASM/Node (1,108 s). La prueba de las tres entradas reales de `DT_INIT_ARRAY` de
libc continúa pasando. Esto modela el bloque inicial de un hilo único; no ejecuta
`__libc_init_main_thread`, `__set_tid_address`, `__pthread_internal_add`, la pila de señales
alternativa ni TLS dinámico general. La syscall `set_tid_address` ya devuelve el TID invitado y limpia la palabra registrada al terminar por `exit` o señal; `__libc_init_main_thread` aún no la llama.

La APK Termux real se repitió en Go nativo (2,635 s) y WASM/Node (8,309 s). Activity, servicio,
bootstrap y prompt `$` siguen pasando. Bash recibe y hace eco de `printf APKC_PTY_RESUMED`, pero
Bionic todavía rechaza `free(0x72c27800)` y aborta con estado 134; el comando no se ejecuta. Este
cambio corrige una estructura ABI constatada por `pthread_self`, no el error del allocator.

El build WASM de producción mide 24.099.429 bytes, SHA-256
`488f6f2a2d02398c6ef870b7673a5092d39acbcbb8eb09d13750b56b7203aae7`, y gzip `-9 -n` mide
5.864.487 bytes.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
```

Para la APK Termux:

```sh
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
```

Build de producción, desde `apkc/`:

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -buildvcs=false -o "$HOME/.cache/apkc-web/apkc-bionic-615.wasm" .
gzip -9 -n -c "$HOME/.cache/apkc-web/apkc-bionic-615.wasm" > "$HOME/.cache/apkc-web/apkc-bionic-615.wasm.gz"
```

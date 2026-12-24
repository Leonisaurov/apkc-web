# §613 — Bionic `malloc/free` y el arranque ELF siguen incompletos

**Fecha:** 2026-12-05. **Fixtures:** Termux `update-alternatives` ARM64 y Bionic libc API 26,
los mismos artefactos de §612.

## Cambio medido

La pila inicial de procesos ahora publica `AT_RANDOM` (16 bytes aleatorios dentro de la pila), como
espera el ABI Linux. `TestBuildInitialProcessStackHasArgvEnvpAndAuxv` comprueba que el puntero cae
dentro de la pila y que sus 16 bytes existen y no son todos cero.

La prueba `TestBionicMallocFreeAfterLibcInitArrayOnLinkedProcessMemory` enlaza el ELF Termux con
la libc real, construye su `KernelArgumentBlock` a partir de la pila Linux y ejecuta las tres
entradas reales del `DT_INIT_ARRAY` de Bionic. La fixture no incluye `libnetd_client.so`; solo en
esta prueba, el import `dlopen("libnetd_client.so", RTLD_NOW)` devuelve `NULL`, como corresponde a
una DSO opcional ausente. El syscall `FUTEX_WAKE_PRIVATE` devuelve cero porque el runner modela un
solo hilo y no tiene waiters; para `FUTEX_WAIT_PRIVATE`, el valor distinto da `EAGAIN` y un wait real
queda como `ENOSYS` hasta que haya scheduler. Estas limitaciones también tienen tests sintéticos.

Tras inicializar el `DT_INIT_ARRAY`, `malloc/free` completa tamaños de 1, 16, 128, 1.024, 4.096 y
65.536 bytes; el test toca el último byte de cada bloque. Para 1 MiB, `malloc` devuelve memoria
guest escribible, pero `free` falla dentro de `libc.so+0x88654` (`arena_run_heap_remove+0x24`), con
`x10=0` y un acceso a `0x8`. Este fallo de estado interno no es un error de cobertura del rango
guest. La prueba parcial de init arrays no representa todavía el contrato completo del linker ni
del hilo principal Bionic; `RunLinkedProcess` sigue iniciando el ELF directamente.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
GOFLAGS=-buildvcs=false go test -count=1 -run '^(TestBuildInitialProcessStackHasArgvEnvpAndAuxv|TestBionicMallocFreeAfterLibcInitArrayOnLinkedProcessMemory|TestProcessSyscallFutexModelsSingleThreadWakeAndWaitErrors)$' -v ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run '^(TestBuildInitialProcessStackHasArgvEnvpAndAuxv|TestBionicMallocFreeAfterLibcInitArrayOnLinkedProcessMemory|TestProcessSyscallFutexModelsSingleThreadWakeAndWaitErrors)$' -v ./nativearm64
GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
```

Las pruebas focales y el paquete `nativearm64` pasan en Go nativo y WASM/Node con las fixtures
configuradas. `TestTermuxAPKIniciaYEnlazaSuServicio` también pasa en Go nativo (2,85 s) y WASM/Node
(8,65 s) porque exige y registra el estado de fallo conocido; ambos reproducen `Invalid address
0x72c27800 passed to free` y estado 134 después del eco PTY. La orden `printf` continúa pendiente
(`§612`). Siguiente paso: implementar en `RunLinkedProcess` el arranque Bionic del hilo y el
orden de inicialización ELF real, con `dlopen` que resuelva DSOs disponibles y reporte ausentes;
después reducir el `free` inválido de Bash y el caso de 1 MiB con trazas de allocator/memoria.

El WASM de producción de esta revisión mide 24.080.228 bytes, SHA-256
`8bc53e8e241d9c13160946f83a291661ab078cefbbee54b13945777169a746cf`, y gzip `-9 -n` 5.860.747
bytes.

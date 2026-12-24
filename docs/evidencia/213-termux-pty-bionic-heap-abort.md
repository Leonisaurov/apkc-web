# §612 — La PTY entrega entrada a Termux; Bionic aborta al liberar memoria

**Fecha:** 2026-12-05. **Fixtures:** APK Termux 0.118.3 ARM64, libc Bionic API 26 y perfil Go/WASM
API 26. APK SHA-256 `72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`;
`libc.so` SHA-256 `dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`.

## Cambio medido

`pselect6` conserva el mismo proceso cuando la Bash interactiva espera stdin desde la PTY. También
valida los campos de `timespec`, suspende las esperas finitas por stdin en vez de contarlas como
expiradas y mantiene el poll de timeout cero inmediato. `LinkedProcessExecution.Resume` reevalúa la
PTY, pone los bytes en stdin y continúa el CPU existente. Pruebas focales cubren espera/reanudación,
timeout cero, `gettid`, `tgkill(SIGABRT)` y sockets Unix acotados en Go nativo y Go/WASM/Node.

El proceso implementa `socket`/`connect` para crear descriptores AF_UNIX guest sin abrir sockets del
host. En este perfil `/dev/socket/logdw` no tiene servicio y `connect` devuelve `ECONNREFUSED`; las
familias IP, datagramas con cola, accept y transporte entre procesos quedan pendientes. `gettid`
refleja el PID del modelo de un solo hilo. `tgkill` valida el PID/TID, termina señales fatales
comunes (incluido SIGABRT) con `128 + señal` y rechaza la entrega de manejadores personalizados.

La prueba de la APK real inicia Activity, servicio, TerminalSession FD 64/PID 1000 y Bash viva con
el prompt `$` en Go nativo y Go/WASM/Node. Envía `printf APKC_PTY_RESUMED\r`; la PTY acepta todos
los bytes y el eco contiene el comando. Después Bash termina con estado 134. Bionic escribe:

```text
Invalid address 0x72c27800 passed to free: value not allocated
libc: Invalid address 0x72c27800 passed to free: value not allocated
```

Los símbolos de la libc API 26 sitúan la terminación dentro de `ifree` (`0x99198`) y `je_free`
(`0x96d8`), seguidos por `abort`/`tgkill`. La entrada `exit\r` reproduce el mismo fallo, con el
puntero desplazado a `0x72c27878`: el fallo ocurre al procesar/liberar el búfer de línea, antes de
que una orden pueda considerarse ejecutada. La prueba exige este estado y lo registra como una
frontera abierta; no cuenta el eco de la terminal como ejecución correcta.

Se probó temporalmente alinear a 2 MiB los `mmap` anónimos grandes. Solo desplazó la dirección
inválida a `0x72827800`, conservando el mismo error, así que se retiró el cambio. El runtime aún no
aplica permisos de página en `mprotect`; hace falta reducir este caso con trazas de memoria y un
fixture Bionic más pequeño antes de cambiar la semántica de `mmap` o del allocator.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
GOFLAGS=-buildvcs=false go test -count=1 -run '^(TestProcessSyscallGettidUsesSingleGuestThreadID|TestProcessSyscallTgkillTerminatesGuestOnDefaultAbort|TestProcessSocketModelsBoundedUnixSocketWithoutHostNetworking|TestLinkedProcessExecutionResumesPselect6AfterPTYInput|TestProcessPselect6ZeroTimeoutPollDoesNotSuspendPTY)$' ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run '^(TestProcessSyscallGettidUsesSingleGuestThreadID|TestProcessSyscallTgkillTerminatesGuestOnDefaultAbort|TestProcessSocketModelsBoundedUnixSocketWithoutHostNetworking|TestLinkedProcessExecutionResumesPselect6AfterPTYInput|TestProcessPselect6ZeroTimeoutPollDoesNotSuspendPTY)$' ./nativearm64
```

La misma prueba de Activity y el input real de PTY corre en los dos entornos:

```sh
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
```

Resultados: los cinco focos pasan en ambos runtimes; la prueba de Activity pasa en 2,807 s nativa y
8,892 s WASM/Node y observa el mismo status 134 y mensaje Bionic. El segundo stage del bootstrap
sigue pasando (`update-alternatives`, `nano.postinst`, `termux-exec` y copia del DSO preload), con
222.875 pasos de shell y 131.701 instrucciones del ELF `nano` en la corrida nativa.

El WASM de producción se compiló con `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build`: 24.078.439
bytes, SHA-256 `6be0f66742661ecbf7ad24eda59eecece4f037591186dae48fcc257afbe6711d`, gzip `-9 -n` de
5.860.109 bytes. No se volvió a ejecutar la suite Go completa; §611 conserva su resultado con seis
exclusiones por fixtures ausentes.

## Pendiente

1. Aislar el estado que entrega a `free` una dirección no asignada. Medir primero `mmap`, `munmap`,
   `mprotect`, `madvise`, punteros y operaciones de memoria del CPU con la libc Bionic y Bash reales;
   corregir solo la diferencia que se reproduzca y exigir `printf` con salida verificable y Bash viva.
2. Con Bash estable, conectar bytes de entrada, salida, resize/`SIGWINCH` y disciplina PTY al worker
   WASM y al terminal de Studio/Chromium.
3. Completar endpoints AF_UNIX y luego las APIs Bionic observadas por el siguiente corpus de APKs.

No se demuestra todavía la ejecución de comandos interactivos, red Termux, shell general, el DSO
`LD_PRELOAD`, un sistema Android completo, Compose completo, AAB, Godot ni juegos. Esta prueba no
prueba el transporte de stdin desde el DOM.

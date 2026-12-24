# §618 — Termux supera `statfs` y alcanza `TerminalSession`

**Fecha:** 2026-12-06. **ABI:** Android Linux AArch64. **Fixtures:** APK Termux 0.118.3 ARM64,
Bionic libc API 26 y perfil API 26 de §612.

## Cambio medido

El runner Go implementa `statfs(43)` y `fstatfs(44)` con la estructura AArch64 de 120 bytes,
validación de rutas contra la VFS invitada y tipos de montaje Android deterministas para rootfs,
ext4, procfs, sysfs y tmpfs. Las capacidades reportadas son límites virtuales fijos; el syscall no
consulta el filesystem del host. `TestProcessSyscallsStatFSUseGuestNamespace` comprueba el tipo
ext4 de una ruta existente, el tamaño de bloque, `f_namelen`, `ENOENT` y `EBADF` para un descriptor
inválido.

El proceso ya atendía `connect(2)`, pero Termux Bash también consulta el peer de stdin. Se añaden
`getsockname(204)` para una dirección AF_UNIX local sin nombre y `getpeername(205)`, con los errores
Linux `EBADF`, `ENOTSOCK` y `ENOTCONN`. La prueba de sockets verifica la familia y longitud devueltas,
y esos tres estados de descriptor.

La prueba real `TestTermuxAPKIniciaYEnlazaSuServicio` en Go nativo y WASM/Node ya completa el
bootstrap, carga `TerminalView` y crea `TerminalSession` (FD 64, PID 1000). La sesión no queda
interactiva: Bionic aborta `login` con código 134 y escribe `Invalid address 0x72c27870 passed to
free: value not allocated`. Bash antes intenta resolver `=oreutils` y termina un proceso secundario
con 127. El fallo ocurre antes de que esta prueba envíe bytes por la PTY; no se cuenta como ejecución
de comandos. La dirección vuelve a caer en la frontera de allocator de 1 MiB registrada en §613.

Las suites completas `nativearm64` pasan en Go nativo y WASM/Node. El test de Activity falla en ambos
targets por la aserción de proceso vivo, después de demostrar la creación de la sesión. El WASM de
producción mide 24.185.498 bytes, SHA-256
`6c0a4967baff6c2032ccc65dbe221fc45df78b3423f8de6118a4544a3eadd85e`, y gzip `-9 -n` 5.883.429
bytes.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOOS=js GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-buildvcs=false go build -buildvcs=false -o /tmp/apkc-process-startup-618.wasm .
```

## Pendiente

1. Trazar Bionic `malloc/free` para encontrar por qué Bash libera una dirección que el allocator no
   reconoce; hacer que la prueba entregue una orden por PTY, observe su salida y mantenga Bash viva.
2. Investigar la ruta de Bash que busca `=oreutils` y el `newfstatat` relativo correspondiente.
3. Completar el transporte PTY desde Studio/Chromium y ampliar el namespace Android (incluidos
   `/proc`, `/sys`, `/dev/pts` y sus metadatos reales). Las capacidades de `statfs` son por ahora
   sintéticas y el perfil de sistema continúa teniendo solo `libc.so`.

Esto no demuestra red Termux, carga arbitraria de DSOs, linker64, ART, compatibilidad general con
aplicaciones, Compose, AAB, Godot ni juegos.

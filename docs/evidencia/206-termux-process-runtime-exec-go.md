# §605 — `Runtime.exec` enlaza el PIE Termux y modifica la ROM invitada

El puente de Studio ahora entrega los comandos `Runtime.exec` y `ProcessBuilder.start` al mismo
runner ARM64 Go cuando el archivo invitado es ELF. Los comandos externos encontrados por PATH en
Bash usan esa ruta también. `NewGuestProcessLinkOptions` busca dependencias solo mediante la VFS
guest, siguiendo `DT_RUNPATH`/`DT_RPATH` y después el directorio del ejecutable y el de trabajo; los
archivos conservan el tope de proceso de 128 MiB. El enlace Go proporciona los símbolos de `libdl`
necesarios para reubicar Bionic, pero las llamadas a `dlopen`, `dlsym`, `dlclose`, `dlerror` y
`android_get_application_target_sdk_version` fallan explícitamente porque aún no hay linker dinámico
completo, constructores ni estado de handles.

La prueba Studio invoca el `Runtime.exec` Java real del intérprete con `update-alternatives --help`
y luego `--install`; además usa `ProcessBuilder.start` para volver a ejecutar `--help`. Se enlaza el
PIE ARM64 Termux 0.118.3 real (42.480 bytes; SHA-256
`48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`) y la `libc.so` Bionic ARM64/API
26 del SDK (1.135.488 bytes; SHA-256
`dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`). La fixture coloca esa libc
en la ruta guest `<usr>/lib/libc.so` declarada por el RUNPATH. `--help` devuelve los 2.429 bytes de
uso; `--install` ejecuta 142.910 instrucciones, sale 0 y deja el estado de 94 bytes, el log de 290
bytes y los dos symlinks dentro de `m.rom`. El test separado pasa también el ELF por una línea de
Bash con PATH guest.

Comprobaciones (Go 1.27.4, fixtures montadas en este workspace):

```sh
source /workspace/.cache/apkc-env/env.sh
export GOROOT=/workspace/.toolchains/go1.27.4
export PATH=/workspace/.toolchains/go1.27.4/bin:$PATH
export TMPDIR=/workspace/.cache/apkc-web/go-tmp
export GOTMPDIR=/workspace/.cache/apkc-web/go-tmp
export GOFLAGS=-buildvcs=false
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
sh tools/materializar-emulador.sh
go test -C apkc ./nativearm64 -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -C apkc ./nativearm64 -count=1 -exec=/workspace/.toolchains/go1.27.4/lib/wasm/go_js_wasm_exec
go test -C apkc . -run '^(TestRuntimeExecEjecutaELFTermuxConLibcInvitadoReal|TestRuntimeExecUsaProcesoVirtualYConservaStreamsYPID|TestFilesystemVirtualDalvikWritesProcessFilesOnlyInsidePrivateROM|TestFilesystemVirtualDalvikRenamesOnlyPackagePrivateROMPaths)$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -C apkc . -run '^TestRuntimeExecEjecutaELFTermuxConLibcInvitadoReal$' -count=1 -exec=/workspace/.toolchains/go1.27.4/lib/wasm/go_js_wasm_exec
GOOS=js GOARCH=wasm CGO_ENABLED=0 go -C apkc build -buildvcs=false -trimpath -ldflags='-s -w' -o /workspace/.cache/apkc-web/artifacts/apkc-termux-runtime-exec.wasm .
gzip -n -9 -c /workspace/.cache/apkc-web/artifacts/apkc-termux-runtime-exec.wasm > /workspace/.cache/apkc-web/artifacts/apkc-termux-runtime-exec.wasm.gz
```

Las suites completas `nativearm64` pasan en Go nativo y WASM/Node; la prueba Java de `Runtime.exec`
y `ProcessBuilder.start` pasa en ambos. El build de producción WASM mide 22.832.813 bytes,
SHA-256 `72e5164b438b6fdb7ecf18babfdf7ce1b9bd08df36de05e9b243b1b1fa4410a5`; gzip `-n -9` mide
5.569.570 bytes, SHA-256 `00a9d36129843b59129f384ef7135f25235306d956ac3e983a689585ca1f9be0`.

La fixture es una ROM temporal de test: Termux no instala su bootstrap ni trae esta Bionic en su
directorio de app en Android normal. El perfil aún debe proporcionar bibliotecas del sistema como
`libc.so`; el resolver automático no lee `/system` del host. La salida del ELF vuelve por los streams
virtuales de Java, pero no se conecta a la PTY interactiva de Studio. Tampoco se ejecuta el
`linker64` real, la inicialización de DSO ni procesos hijos. El resultado prueba este camino
concreto en Node/WASM; no prueba una instalación Termux completa, Chromium/ART, Godot ni juegos.

**Actualización posterior (§606):** la prueba ahora ejecuta `update-alternatives --help` y
`--install` desde el PTY creado por `createSubprocess` DEX/JNI real; la salida y el código de salida
cruzan la PTY, y la ROM conserva estado, log y enlace. La libc sigue inyectada en la ROM privada de
prueba. Detalle: [`207-termux-process-pty-elf-go.md`](207-termux-process-pty-elf-go.md).

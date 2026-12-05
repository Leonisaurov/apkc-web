# §604 — `update-alternatives --install` real modifica la VFS del proceso ARM64

El runner Go ya ejecuta la rama real de instalación del PIE Termux 0.118.3. La fixture de
`bin/update-alternatives` mide 42.480 bytes y su SHA-256 es
`48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`. Se enlaza con la
`libc.so` ARM64/API 26 real del SDK (1.135.488 bytes,
`dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`) y el proveedor Go de
`libdl.so`. La prueba verifica `argc` y los seis `argv` en la pila antes de ejecutar.

La prueba completa `--install <usr>/bin/editor editor <usr>/bin/nano 20`: ejecuta 142.910
instrucciones ARM64, sale con código 0, no escribe en stderr y produce el mensaje de selección
esperado. En la VFS guest quedan el archivo de estado de dpkg (94 bytes), el log (290 bytes),
`/etc/alternatives/editor -> <usr>/bin/nano` y `/bin/editor -> <usr>/etc/alternatives/editor`.
La VFS parte de una fixture acotada con los directorios y el ejecutable `nano`; no es una ROM Termux
instalada.

El fixture real reveló dos causas que impedían completar el recorrido: `CCMP` de forma registro se
interpretaba como inmediato y hacía que el análisis de argumentos confundiera `--install` con
`--help`; más adelante, el asignador Bionic usa una dirección interna con el bit 55 marcado. La
memoria guest resuelve ese alias solo si, al retirar el bit, el rango completo ya pertenece a una
región mapeada. Se añadieron además las instrucciones SIMD `LD1`, `CMEQ` y `ADDP` observadas en la
ejecución. El binario usa `getdents64`, `getrandom`, `unlinkat`, `symlinkat`, `renameat`, `openat`,
`write` y metadata de enlaces; la implementación mantiene límites explícitos de memoria, entradas,
bytes y rutas.

Comprobaciones reproducibles en este workspace (Go 1.27.4, Termux y libc del SDK montados):

```sh
source /workspace/.cache/apkc-env/env.sh
export GOROOT=/workspace/.toolchains/go1.27.4
export PATH=/workspace/.toolchains/go1.27.4/bin:$PATH
export TMPDIR=/workspace/.cache/apkc-web/go-tmp
export GOTMPDIR=/workspace/.cache/apkc-web/go-tmp
export GOFLAGS=-buildvcs=false
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
go test -C apkc ./nativearm64 -run '^(TestGuestMemoryResolvesBionicHeapLookupAliasOnlyForMappedMemory|TestRunRealTermuxUpdateAlternativesInstallPersistsGuestState)$' -count=1 -v
go test -C apkc ./nativearm64 -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -C apkc ./nativearm64 -count=1 -exec=/workspace/.toolchains/go1.27.4/lib/wasm/go_js_wasm_exec
sh tools/materializar-emulador.sh
go test -C apkc . -run '^(TestFilesystemVirtualDalvikWritesProcessFilesOnlyInsidePrivateROM|TestFilesystemVirtualDalvikRenamesOnlyPackagePrivateROMPaths)$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -C apkc -trimpath -ldflags='-s -w' -o /workspace/.cache/apkc-web/artifacts/apkc-termux-process-install.wasm .
```

Los dos tests `nativearm64` completos pasan en Go nativo y Go/WASM/Node. Los dos focos del adaptador
Studio pasan. El WASM de producción mide 24.869.357 bytes, SHA-256
`e17384a676155e86f4c9f8d5f5b1a029cf0d6e19c8e2ab36cd08fc0d246ec73a`; gzip `-n -9` mide 6.134.473
bytes, SHA-256 `a3a75cfe5c4e34f002a3e2b0c0e963dd8678f111aec4b4150126d4dbf235e6fc`.

Esto demuestra el PIE real y sus mutaciones sobre una VFS de prueba. No demuestra el bootstrap
completo de la APK Termux, su servicio Android, una ROM persistida, una llamada desde
`Runtime.exec`, una terminal interactiva ni Bionic general. Los intentos de abrir
`/proc/sys/vm/overcommit_memory` y `/sys/devices/system/cpu/online` devuelven `ENOENT`; los demás
`ENOENT` corresponden a comprobar si ya existían el estado y los enlaces antes de crearlos. Sigue
pendiente conectar el runner ARM64 a la ruta normal de procesos y PTY de Studio.

**Actualización posterior (§605):** el runner ya está conectado a `Runtime.exec`,
`ProcessBuilder.start` y comandos ELF hallados por Bash. `Runtime.exec --install` escribe estado,
log y enlaces en la ROM de prueba. Esa prueba aún no instala la APK Termux ni conecta el output del
PIE con la PTY; §606 extiende el mismo `--install` al `createSubprocess` DEX/JNI real y está en
[`207-termux-process-pty-elf-go.md`](207-termux-process-pty-elf-go.md).

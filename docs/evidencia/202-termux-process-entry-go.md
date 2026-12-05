# §601 — El linker Go inicia un ejecutable Termux real hasta su ayuda

`LinkDynamicProcess` resuelve recursivamente `DT_NEEDED`, mapea el PIE y `libc.so` Android ARM64
API 26, aplica sus relocaciones y enlaza imports por SONAME, versión, tipo y binding. `libdl.so` es
un proveedor Go con cinco exports versionados; sus callbacks todavía fallan si el guest los invoca.
El arranque asigna `argc/argv/envp/auxv` y un TLS mínimo de un solo hilo con almacenamiento pthread
invitado. No ejecuta `/system/bin/linker64`, constructores ELF ni callbacks de inicialización.

La prueba ejecuta el `bin/update-alternatives` real de Termux 0.118.3 con `--help`: 39.628
instrucciones ARM64, salida de uso de 2.429 bytes y código de salida 0, sin stderr. La fixture del
ejecutable mide 42.480 bytes y tiene SHA-256
`48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`; libc mide 1.135.488 bytes,
SHA-256 `dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`. El proceso usa una
namespace de archivos vacía: las lecturas ausentes devuelven `ENOENT` y las aperturas de escritura
`EROFS`. Este comando de ayuda no prueba instalación ni mutaciones del postinst.

El código Bionic real encontró errores del intérprete: `UMULH` se confundía con la mitad baja de
`MADD`, faltaban `SHL`/`ADD`/`AND`/`ORR`/`EOR` SIMD, `UMOV` y `RBIT`. Se añadieron con cobertura de
anchos y lanes. El accounting de `mmap` ahora descuenta `munmap` y rangos reemplazados por
`MAP_FIXED`; `MAP_FIXED_NOREPLACE` también se registra para el límite de memoria.

Comando de la prueba real:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  go test -C apkc ./nativearm64 -run '^TestRunRealTermuxUpdateAlternativesHelp$' -count=1 -v
```

Las suites `nativearm64` completas pasan en Go nativo y WASM/Node, con AndroidX, Termux, el PIE y
libc reales. El WASM de producción mide 22.922.675 bytes, SHA-256
`69ae204631a1e2c483eef075ff80b67bea578dc484e25ce56dae3e6dadf47e59`; gzip `-n -9`: 5.590.097
bytes. `go test -C apkc ./... -count=1` se ejecutó con temporales en el workspace: `nativearm64`
pasó, pero el paquete raíz tuvo cuatro fallos de entorno. Tres pruebas no encuentran
`android-stub-34-full.jar`, que no está instalado; `TestElBinarioDexa` falló al heredar una consulta
VCS del worktree (`error obtaining VCS status`, exit 128). La prueba focal sí pasa al desactivar
VCS stamping: `GOFLAGS=-buildvcs=false go test -C apkc . -run '^TestElBinarioDexa$' -count=1`.

El resultado solo demuestra `update-alternatives --help` con una libc/versiones concretas. No se
ejecuta `linker64`, no hay `libdl` funcional, constructores, VFS, escritura, `fork`/`waitpid`/`execvp`,
hilos reales ni integración con `Runtime.exec`/PTY de Studio. Las syscalls y el TLS siguen siendo un
subconjunto explícito.

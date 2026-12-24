# §602 — El runner ARM64 lee y consulta archivos de la ROM invitada

`ProcessLinkOptions` ahora acepta `Filesystem` y `WorkingDirectory`, que conserva el `LinkedProcess`
y entrega al dispatcher de syscalls. `openat` resuelve rutas absolutas y relativas a `AT_FDCWD` dentro
de esa VFS; solo admite aperturas de lectura. `read`, `lseek`, `close`, `fstat` y `newfstatat` operan
con descriptores propiedad del proceso. `newfstatat` obtiene tipo, tamaño y permisos mediante
`VirtualStatFileSystem`; sus consultas siguen enlaces finales. `AT_SYMLINK_NOFOLLOW` y descriptores de
directorio devuelven error explícito.

La VFS del ROM implementa `ReadProcessFile` con un presupuesto de hasta 128 MiB por archivo. Las
lecturas del shell conservan su límite de 1 MiB. El proceso limita el caché agregado de descriptores a
128 MiB y a 256 archivos abiertos; `read` devuelve hasta 64 KiB por syscall. Las rutas siguen
confinadas por `filesystemVirtualDalvik` al ROM privado de la app y a pseudoarchivos declarados.

Prueba de ejecución: un PIE dinámico ARM64 sintético, enlazado y arrancado por `LinkDynamicProcess`,
abre `/data/app/files/notes.txt`, lee `hello guest`, lo escribe a stdout, cierra el descriptor y sale
con código 0. Las pruebas syscall verifican `fstat`, `newfstatat`, `lseek`, EOF, `close`, lectura
después del cierre y modo/tamaño reportados por stat. La prueba del adaptador confirma que el mismo
archivo de 1 MiB + 1 byte se rechaza como fuente shell y se lee por la ruta limitada del proceso.

El binario real Termux 0.118.3 `update-alternatives --help` también se ejecuta tras este cambio: 39.628
instrucciones ARM64, 2.429 bytes de ayuda, código 0 y stderr vacío. Esa ayuda no abre archivos, así que
la evidencia de `openat`/lectura en proceso es la fixture dinámica sintética; aún no es una lectura de
configuración desde Termux real.

Comandos reproducibles en este entorno:

```sh
source /workspace/.cache/apkc-env/env.sh
export TMPDIR=/workspace/.cache/apkc-web/go-tmp
export GOTMPDIR=/workspace/.cache/apkc-web/go-tmp
export APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so
export APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
go test -C apkc ./nativearm64 -count=1
GOFLAGS=-buildvcs=false go test -C apkc . -run 'TestFilesystemVirtualDalvik(ResuelveEnlacesSoloEnLaROM|RejectsOversizedShellSourcesBeforeCopy)$' -count=1
GOOS=js GOARCH=wasm go test -C apkc -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -C apkc -o /workspace/.cache/apkc-web/artifacts/apkc-termux-vfs.wasm .
```

Las suites completas `nativearm64` pasan en Go nativo y WASM/Node. El build WASM de producción mide
22.925.157 bytes, SHA-256
`75773d87d921e5e9f4128c5ed215e47da99fe39135d51640b35242fbe6c2e690`; gzip `-n -9` mide 5.590.604
bytes. La suite amplia `GOFLAGS=-buildvcs=false go test -C apkc ./... -count=1` terminó en 127.434 s;
solo fallan `TestSAMDelStubSinSignatureCoincideConJavac17`, `TestFalsificacionDelStubRestauraElBloqueo`
y `TestInterfazConDosAbstractosSeSigueRechazando`, las tres por falta de
`/home/agent/.cache/apkc-web/androidjar/android-stub-34-full.jar`. El log completo está en
`/workspace/.cache/apkc-web/artifacts/apkc-termux-vfs-root-suite.log`.

Esto no implementa apertura de escritura (`EROFS`), `write` de archivos, `mmap` file-backed,
`getdents64`, enlaces sin seguimiento, `fstat` de objetos de kernel reales, `libdl` funcional,
constructores ELF, `fork`/`waitpid`/`execvp` ni la conexión del runner a `Runtime.exec` y la PTY del
preview. El VFS no crea una raíz Android general y no consulta rutas del host.

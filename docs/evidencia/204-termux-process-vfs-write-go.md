# §603 — El runner ARM64 modifica archivos de la ROM invitada

`VirtualProcessWriteFileSystem` añade escritura opcional al contrato de archivos del proceso. Si un
filesystem solo implementa lectura, `openat` de escritura conserva `EROFS`. El runner acepta
`O_WRONLY`/`O_RDWR`, `O_CREAT`, `O_EXCL`, `O_TRUNC` y `O_APPEND`; aplica el `umask` al modo de
creación, conserva el modo de un archivo existente, devuelve `EISDIR` para directorios y rechaza
lecturas desde descriptores abiertos solo para escritura. `write` persiste el archivo completo tras
cada syscall y actualiza el offset únicamente si la escritura tuvo éxito. Los descriptores abiertos
al mismo archivo ven los cambios de escritura y truncado; `O_APPEND` resuelve EOF en cada llamada.

Los límites siguen siendo explícitos: 64 KiB por `write`, 128 MiB por archivo y 128 MiB en total
entre archivos abiertos por el proceso; hay como máximo 256 descriptores de archivo guest. Las
escrituras dispersas rellenan con cero los huecos y `O_APPEND` calcula el final actual en cada
syscall. El adaptador Studio crea o reemplaza nodos binarios en la ROM privada activa, copia los
bytes, marca la ROM modificada y preserva permisos existentes. Sigue enlaces finales solo si el
destino permanece dentro del paquete; no crea directorios padres. Sin capability de escritura la
VFS permanece de solo lectura.

La prueba más directa crea y escribe un archivo desde un PIE ARM64 dinámico sintético que el linker
Go preparó con `argv`, `envp`, relocaciones y TLS. El programa hace
`openat(O_WRONLY|O_CREAT|O_TRUNC, 0600)`, escribe `hello write`, cierra el descriptor y sale 0; la
VFS queda con exactamente esos once bytes y modo `0600`. Las pruebas syscall adicionales cubren
truncado, append, acceso `O_RDWR`, `O_EXCL`, `umask`, `EBADF`, `EISDIR` y el fallback `EROFS`. La
prueba del adaptador confirma escritura/lectura posterior, modo preservado, symlink privado, rechazo
de escapes y directorios padres inexistentes.

La fixture real `update-alternatives` de Termux 0.118.3 ejecuta `--help` (§601), pero el intento de
`--install` aún no llega al código de instalación: con seis argumentos verificados en el stack y una
VFS de prueba conectada, el ELF termina tras 39.615 instrucciones con salida 0 y texto `Usage`, sin
mutar siquiera el archivo `nano` sembrado. Consulta `/proc/sys/vm/overcommit_memory` y
`/sys/devices/system/cpu/online`, que faltan en esa VFS. La prueba deja fijada esta frontera; no
demuestra una instalación, la ROM privada completa, la segunda etapa del bootstrap ni una sesión
interactiva. El runner tampoco está conectado todavía a `Runtime.exec`/PTY del preview; la
modificación se queda en la ROM en memoria de la corrida y el guardado/importación de esa ROM en
Studio no se mide aquí.

Esta es una medición histórica de la frontera antes de corregir `CCMP`, incorporar las syscalls que
pedía el ELF y resolver el alias de memoria observado en Bionic. La prueba focal actual completa la
operación; el resultado nuevo está en [§604](205-termux-process-install-go.md).

Comprobaciones reproducibles en este workspace (Go 1.27.4, SDK/JDK cargados y temporales bajo
`.cache`):

```sh
source /workspace/.cache/apkc-env/env.sh
export GOROOT=/workspace/.toolchains/go1.27.4 TMPDIR=/workspace/.cache/apkc-web/go-tmp GOTMPDIR=/workspace/.cache/apkc-web/go-tmp GOFLAGS=-buildvcs=false
export PATH=/workspace/.toolchains/go1.27.4/bin:$PATH
export APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so
export APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
go test -C apkc ./nativearm64 -count=1
go test -C apkc ./nativearm64 -run '^TestRunRealTermuxUpdateAlternativesInstallPersistsGuestState$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -C apkc ./nativearm64 -count=1 -exec=/workspace/.toolchains/go1.27.4/lib/wasm/go_js_wasm_exec
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -C apkc ./nativearm64 -run '^TestRunRealTermuxUpdateAlternativesInstallPersistsGuestState$' -count=1 -exec=/workspace/.toolchains/go1.27.4/lib/wasm/go_js_wasm_exec -v
go test -C apkc . -run 'TestFilesystemVirtualDalvikWritesProcessFilesOnlyInsidePrivateROM|TestFilesystemVirtualDalvikRejectsOversizedShellSourcesBeforeCopy' -count=1
go test -C apkc ./... -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -C apkc -trimpath -ldflags='-s -w' -o /workspace/.cache/apkc-web/artifacts/apkc-termux-process-write.wasm .
gzip -n -9 -c /workspace/.cache/apkc-web/artifacts/apkc-termux-process-write.wasm > /workspace/.cache/apkc-web/artifacts/apkc-termux-process-write.wasm.gz
```

Las suites completas `nativearm64` pasan en Go nativo y WASM/Node con fixtures AndroidX, Termux,
`update-alternatives` y libc Bionic API 26. Los focos del adaptador Studio también pasan. La build
Go/WASM de producción mide 24.859.320 bytes, SHA-256
`bfeadc5f32e1e23b8870887c53f8a887116fd523201d932b60b084b49bcd7f44`; gzip `-n -9` mide 6.132.942
bytes, SHA-256 `31a4142e7abc78368438b79522d93863079b0090ab1180efa45a80d6be115231`. La suite amplia
`go test -C apkc ./... -count=1`, con el SDK/JDK local y temporales dentro de `.cache`, termina en
118.674 s. `nativearm64` pasa; las únicas tres pruebas fallidas son
`TestSAMDelStubSinSignatureCoincideConJavac17`, `TestFalsificacionDelStubRestauraElBloqueo` y
`TestInterfazConDosAbstractosSeSigueRechazando`, porque no está el fixture
`/home/agent/.cache/apkc-web/androidjar/android-stub-34-full.jar`. No se atribuyen esos fallos a
esta entrega. La prueba frontera `--install` pasa en Go nativo y WASM/Node, y confirma el retorno
actual a `Usage` sin mutaciones.

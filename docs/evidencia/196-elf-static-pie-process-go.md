# §595 — PIE sintético entra al proceso Go con `argv` y syscalls acotadas

El loader ahora acepta un ELF estático `ET_DYN` sin `PT_DYNAMIC`, `.dynsym` ni relocaciones: una
imagen PIE así no es una biblioteca JNI, pero sí puede tener punto de entrada. `InspectExecutable`
valida identidad ARM64, entry dentro de un `PT_LOAD` ejecutable, tabla de program headers y
`PT_INTERP`. `RunStaticPIE` mapea la imagen en memoria Go, construye una pila inicial alineada con
`argc`, punteros `argv`, `envp`, terminadores y `auxv` (`AT_PHDR`, `AT_PHENT`, `AT_PHNUM`,
`AT_PAGESZ`, `AT_BASE`, `AT_ENTRY`, UID/GID y `AT_EXECFN`).

La CPU entrega `SVC #0` a un dispatcher Go. Esta primera lista permite solo `write` a stdout/stderr,
`exit` y `exit_group`; los buffers tienen un tope de 1 MiB, una escritura de 64 KiB y ningún syscall
se reenvía al host. Un programa AArch64 sintético de ocho instrucciones escribe `guest\n` y termina
con estado 7. Las pruebas leen los vectores de la pila, verifican alineación y terminadores, y
confirman el rechazo explícito de `ET_EXEC`, syscall/SVC fuera del subconjunto y
`PT_INTERP=/system/bin/linker64`.

La fixture `bin/update-alternatives` de §594 también pasa `InspectExecutable`: el parser Go confirma
`ET_DYN`, AArch64, entry `0x5b50`, linker64, `libc.so`, `PT_DYNAMIC` y la tabla de program headers.
La misma inspección conserva `PT_INTERP` y `DT_NEEDED=libc.so` tras quitar todos los section headers.
El runner lo rechaza antes de ejecutar porque requiere ese linker. El test no altera el resultado de
la segunda etapa Termux; el PIE real no se carga ni se ejecuta.

Comandos, desde la raíz de `termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
go test -C apkc ./nativearm64 -count=1
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
go test -C apkc -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
go -C apkc build -buildvcs=false -o /tmp/apkc-static-pie-runner.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" shim/wasm_exec.js
node shim/navegador-sim.js \
  --montar /workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk:/termux.apk \
  /tmp/apkc-static-pie-runner.wasm preview --sin-ejecutar /termux.apk
```

Las suites `nativearm64` nativa y WASM/Node pasan con AndroidX, `libtermux.so` y el ELF real de
`update-alternatives` inyectados. La compilación WASM termina en 22.822.014 bytes, gzip `-n -9`
5.571.290 bytes, SHA-256
`f7539333cbef7b473a7ca1f6043c7f8a8ffa55cd912785896d39f7adce26deb1`. El host Node devuelve el
contrato v2 de la APK Termux, sus 13 nodos y metadatos de las dos `.so`, explícitamente
`--sin-ejecutar`. No se ejecutó Chromium, ART, `linker64`, Bionic ni el ELF real. El runner todavía
no está conectado al shell de Termux ni al ciclo APK `Runtime.exec`; no implementa filesystem de
proceso, `read`, señales, `fork`, `waitpid`, `execve/execvp`, TLS ni concurrencia.

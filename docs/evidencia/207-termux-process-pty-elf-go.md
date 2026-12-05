# §606 — Termux lanza un ELF ARM64 real desde su PTY

**Nota histórica:** esta medición puso la libc API 26 en la ROM temporal. §607 cambió la ruta de
prueba para resolverla desde un perfil Android Go separado y verificar que no aparece en la ROM.
El comando y los resultados actuales están en [§607](208-android-system-profile-go.md).

## Recorrido

La ruta JNI real de Termux `createSubprocess` entrega ahora la VFS privada y el resolvedor ELF al
shell Go. Cuando la PTY tiene metadatos de archivos, las órdenes interactivas usan el mismo evaluador
Go que el shell de una sola ejecución: resuelve el PATH del guest, enlaza y corre ELFs ARM64, aplica
sus syscalls sobre la ROM y devuelve stdout/stderr a la cola de salida de la PTY. El `exit N` también
actualiza el estado del hijo que consulta `waitFor` por JNI. Los applets Go acotados de `mkdir`, `rm`,
`cp` y `update-alternatives` se conservan cuando su ELF no se puede enlazar con el perfil actual; el
trazo de despacho identifica ese fallback.

La prueba usa Termux 0.118.3 ARM64: APK SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`, `classes14.dex` y su DSO JNI
`libtermux.so` SHA-256 `41fad4b73caa033dc4b3de113f743efbd0039af6889ae7dd40ecb739fef17242`. El hijo
`sh -l` se crea desde el método DEX/DSO real; se le envía `update-alternatives --help` por la PTY, y
la salida de uso del PIE Termux real vuelve por la misma PTY. Después `--install` ejecuta el PIE ARM64
real (42.480 bytes, SHA-256
`48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`) con la libc Bionic ARM64/API
26 del SDK (1.135.488 bytes, SHA-256
`dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`) depositada en la VFS guest.
El PTY recibe el mensaje de éxito; la misma ROM conserva los 94 bytes de estado, los 290 bytes del
log y `etc/alternatives/editor -> bin/nano`. Al final, `exit 7` cierra la sesión y el método JNI real
`waitFor(1000)` devuelve 7.

Esto ejercita DEX → JNI ARM64 → PTY → shell Go → PATH/VFS guest → linker y CPU ARM64 → syscalls Go →
ROM privada → salida PTY. La ejecución del ELF es síncrona: stdout se concatena antes que stderr en
la PTY una vez que termina el comando.

## Verificación

La prueba E2E focal pasa en Go nativo y Go/WASM/Node con las fixtures anteriores:

```sh
source /workspace/.cache/apkc-env/env.sh
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
go test -count=1 -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -count=1 -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' .
```

Las suites `nativearm64` pasan completas en Go nativo y WASM/Node. La prueba de la APK Termux
`TestTermuxAPKIniciaYEnlazaSuServicio` también pasa en Go nativo y confirma que el fallback Go mantiene
el bootstrap medido cuando faltan dependencias guest. La suite Go amplia pasa con tres pruebas
omitidas porque falta `android-stub-34-full.jar`; `GOFLAGS=-buildvcs=false` evita que el subtest que
compila `apkc` dependa del estado VCS de los submódulos. Resultado: `apkc` 129,747 s y `nativearm64`
0,371 s. Los tres omitidos son `TestSAMDelStubSinSignatureCoincideConJavac17`,
`TestFalsificacionDelStubRestauraElBloqueo` y `TestInterfazConDosAbstractosSeSigueRechazando`.

El build de producción Go/WASM mide 22.837.814 bytes, SHA-256
`2601cd4d9fee877faae4f1359ed0891204b7cdc37e232b7e1b6e6c9c91424571`; gzip `-n -9` mide 5.570.526
bytes, SHA-256 `089c002819d470b6da114f4fb895516b9180eee8b813076909567521675247b5`.

Reproducción amplia desde la raíz del fork `apkc/`:

```sh
source /workspace/.cache/apkc-env/env.sh
export GOFLAGS=-buildvcs=false
export APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so
export APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' \
  -o /workspace/.cache/apkc-web/artifacts/apkc-termux-pty-elf.wasm .
gzip -n -9 -c /workspace/.cache/apkc-web/artifacts/apkc-termux-pty-elf.wasm \
  > /workspace/.cache/apkc-web/artifacts/apkc-termux-pty-elf.wasm.gz
```

## Límite

El test crea una ROM privada mínima y llama el método JNI de Termux de forma directa; no arranca
`TermuxActivity` ni prueba una instalación APK completa. Esta libc API 26 se inyecta desde la fixture:
el perfil Android todavía no provee automáticamente las bibliotecas del sistema a una ROM Termux
normal. La PTY no entrega stdin al proceso ELF ni preserva el orden intercalado de stdout/stderr; no
hay scheduler de procesos, `execve`/hijos ni linker64. El shell Go sigue siendo un subconjunto del
lenguaje Bash, y fallback solo existe para los cuatro applets Go medidos. Esto no mide Chromium, ART,
Compose, Godot ni compatibilidad general de ELFs.

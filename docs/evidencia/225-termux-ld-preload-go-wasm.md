# §624 — Termux carga `LD_PRELOAD` desde el filesystem invitado

**Fecha:** 2026-12-06. **ABI:** Android Bionic API 26, AArch64. **Fixture:** APK oficial Termux
0.118.3 ARM64 y `libtermux-exec-ld-preload.so` copiados por su bootstrap.

## Cambio

El linker de procesos ARM64 procesa `LD_PRELOAD` del entorno invitado. Separa entradas con `:` o
espacios, expande `$ORIGIN` y `${ORIGIN}`, resuelve rutas relativas al directorio de trabajo y
absolutas solo mediante el filesystem/perfil invitado. Limita la cadena a 64 KiB y el número de
objetos a 16. Cada archivo debe ser un ELF dinámico `ET_DYN` con `PT_DYNAMIC`; el DSO y sus
dependencias entran en el grafo normal del proceso.

Los símbolos exportados por los preloads se buscan antes de las dependencias y de los builtins Go.
Un interposer sin versión también puede satisfacer una importación Bionic versionada, como
`execve@LIBC`. Los constructores de los preloads se incorporan al orden de inicialización ELF.
No se accede al filesystem del host.

## Verificación

Un ELF sintético carga un DSO invitado que redefine un builtin: el proceso devuelve 7 desde el
interposer y el builtin no se llama. También se cubren rutas de guest, `$ORIGIN`, separadores,
límite de 16 bibliotecas e interposición sin versión de una importación versionada.

La integración con la APK real pasa en Go nativo y Go/WASM/Node. El bootstrap carga el DSO real de
Termux (53.432 bytes, SHA-256
`d5b6b3c481f3a818487ed18d6ae2defaade2b1164b699f023a0a54eb9a717353`); `login` lanza Bash y la PTY
ejecuta `printf`, publica la salida y conserva Bash vivo. El probe secundario de `login` para
`coreutils --coreutils-prog=true` todavía sale 127 al buscar `./=oreutils`; el script lo trata como
opcional y continúa sin `LD_PRELOAD`. Por tanto, esta ejecución prueba la carga/enlace del DSO y la
sesión PTY, pero **no** que la interposición `execve` complete ese probe real.

Comprobaciones ejecutadas desde `apkc/`:

    GOFLAGS=-buildvcs=false go test -count=1 -run '^(TestProcessPreloadRequestsUseGuestPathsAndOrigin|TestRunDynamicallyLinkedPIEPreloadsGuestSymbolInterposer|TestResolvePreloadedUnversionedSymbolForVersionedBionicImport)$' ./nativearm64
    GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
    GOOS=js GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-buildvcs=false go test -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 ./nativearm64
    GOFLAGS=-buildvcs=false go test -v -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' .
    GOOS=js GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-buildvcs=false go test -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -v -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' .
    GOOS=js GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-buildvcs=false go build -o /tmp/apkc-ld-preload.wasm .

Las pruebas focales, suites, integraciones y el build pasan; `git diff --check` también. El WASM de producción mide
24.215.958 bytes, SHA-256
`d8eb8ef51c3bf18d852ad0c8f10569efef105b6fe89fb66a1ee195c719494fec`.

**Límites vigentes:** el probe `=oreutils` sigue sin resolverse; la PTY todavía no está conectada a
Studio/Chromium. Esto no implementa el linker dinámico Android completo, `dlopen` de objetos nuevos,
`dlclose`, `linker64`, `mmap` file-backed ni señales/`termios` completos. Evidencia precedente:
[§623](224-termux-bionic-mneg-run-pointer.md).

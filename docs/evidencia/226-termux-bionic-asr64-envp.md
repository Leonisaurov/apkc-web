# §625 — Bash recibe `argv` como `envp` por `ASR` de 64 bits

**Fecha:** 2026-12-06. **ABI:** Android Bionic API 26, AArch64. **Fixture:** APK oficial Termux
0.118.3 ARM64 y su bootstrap ARM64.

## Causa y corrección

Bionic calcula `envp` en `__libc_init` con la secuencia `LSL X8, X21, #32` y
`ADD X8, X20, X8, ASR #29`. El intérprete aplicaba `ASR` como `int32` incluso a instrucciones
de 64 bits. Con `argc=4`, `0x400000000 ASR 29` daba cero en vez de 32; Bash recibía `argv[1]` como
entorno. Durante `initialize_shell_variables`, Bash encontraba el `=` de `--coreutils-prog=true`,
lo escribía temporalmente sobre el primer byte del argumento y lo restauraba como `=`, dejando
`=oreutils` y rompiendo también las asignaciones de shell.

El intérprete ahora hace el desplazamiento aritmético sobre el registro completo en instrucciones
de 64 bits y mantiene la extensión con signo de 32 bits para instrucciones `W`. Una regresión
reproduce la instrucción Bionic exacta y comprueba que `envp` quede en `argv + argc + 1`.

## Verificación

- `GOFLAGS=-buildvcs=false go test -run '^TestCPUAddRegisterArithmeticShiftUsesFull64BitOperand$' -count=1 ./nativearm64` → pasa.
- `GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64` → pasa.
- La suite completa `nativearm64` en Go/WASM/Node → pasa.
- La APK Termux real en Go nativo y Go/WASM/Node inicia `login`, ejecuta
  `coreutils --coreutils-prog=true` con salida 0, inicia Bash interactivo y mantiene la PTY después
  de ejecutar `printf`.
- Build de producción Go/WASM: 23.858.420 bytes, SHA-256
  `1c299446ddd03099cece53608a7023fab0f0d24ef9294cb5ce9344bb9310fa1b`.
- `git diff --check` → pasa.

La integración de APK/Activity/PTY se ejecutó con el harness local
`apkc/previewvisual_test.go`, que `.gitignore` excluye con `apkc/preview*.go`; la regresión de CPU
que conserva este arreglo sí queda en el árbol versionado, en `apkc/nativearm64/cpu_test.go`.

## Límites vigentes

Esto arregla el arranque de Bash que antes corrompía `argv` y permite que el probe de Termux
`coreutils --coreutils-prog=true` termine. No completa la PTY de Studio/Chromium ni el linker
Android, `dlopen`/`dlclose`, `mmap` file-backed, señales/`termios`, instalación AAB/splits ni otras
ABI. La evidencia anterior de carga de `LD_PRELOAD` es [§624](225-termux-ld-preload-go-wasm.md).

# §629 — El resize llega al proceso ARM64 suspendido por `TIOCGWINSZ`

**Medición:** 2026-12-06. Go 1.24.0, APK oficial Termux 0.118.3 ARM64 y Chromium con perfil
Android API 26.

## Defecto y corrección

El resize actualizaba la `winsize` de la PTY virtual, pero el proceso ELF interactivo guardaba otra
copia de filas y columnas al iniciar. Su `ioctl(TIOCGWINSZ)` seguía leyendo la medida vieja después
de cambiar el panel.

`Guest.SetVirtualPTYWindowSize` ahora propaga filas y columnas a la sesión Go, al `ProcessResult` de
la ejecución ARM64 suspendida y a las opciones del proceso enlazado. Así el proceso vivo ve la nueva
medida en su siguiente `TIOCGWINSZ`, y los `exec` posteriores heredan la misma dimensión.

## Verificación

- `TestHostPTYResizeUpdatesSuspendedLinkedProcessWinsize` prepara una ejecución enlazada suspendida,
  cambia el PTY de `37×113` a `31×97` y lee las nuevas dimensiones desde el handler Go de
  `TIOCGWINSZ`; también comprueba el estado para futuros `exec`.
- `TestBionicPTYWindowSizeIoctlsUseGuestMemory` y `go test -count=1 ./nativearm64` pasan.
- `TestTermuxRealAPKLoadsItsNativeLibraryThroughDex` pasa con la APK real, `libtermux.so`,
  `update-alternatives` y `libc.so` API 26. La sesión DEX mantiene fd 64/PID 1000 y la ruta de
  resize del JNI actualiza el PTY.
- `node prueba-pestana.js` con la APK Termux, el perfil API 26 y la APK traducida pasa
  **279 comprobaciones, cero fallos**. El panel cambia el modelo Go/WASM a **59 columnas × 11 filas**
  (`432×202 px`); teclado y comando siguen funcionando.
- El WASM de producción usado en Chromium mide **23.865.572 bytes**, SHA-256
  `6a7cbdf95694ad3d6c6b0ad844182ee9b6b869a54955b381b15572cb17bc42aa`.

La comprobación `TIOCGWINSZ` sobre una ejecución enlazada suspendida es una prueba Go directa; la
prueba Chromium confirma la sesión Termux real, el resize y la entrada después del cambio, pero no
afirma que Bash haya llamado a `ioctl` en esa corrida. El PTY todavía no entrega `SIGWINCH`; faltan
la entrega de señales POSIX, parser VT/ANSI y `termios` completo.

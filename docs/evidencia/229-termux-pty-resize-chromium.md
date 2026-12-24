# §628 — Studio redimensiona la PTY Go de Termux desde Chromium

**Medición:** 2026-12-06. La APK oficial Termux 0.118.3 ARM64
(`72fdb596…`) corre con el perfil Android API 26. §627 probó entrada por teclado; este corte conecta
el tamaño visible del terminal con el `winsize` de la PTY invitada.

## Cambio

`nativearm64.Guest.SetVirtualPTYWindowSize` cambia filas, columnas y píxeles en el mismo estado
virtual que usa `ioctl(TIOCSWINSZ)`. La nueva orden `preview --sesion … --pty-redimensionar`
transporta `FD:PID:filas:columnas:píxelesX:píxelesY`. Go valida dimensiones, identifica que el fd y
el PID aún pertenecen a la sesión y actualiza el estado antes de publicar el siguiente modelo. Una
llamada invitada posterior a `ioctl(TIOCGWINSZ)` lee esas mismas dimensiones.

Studio observa cada panel Terminal con `ResizeObserver`, calcula filas y columnas usando el ancho
de carácter y alto de línea computados, y manda el tamaño en píxeles ajustado por `devicePixelRatio`.
Agrupa cambios durante 100 ms, ignora duplicados y serializa resize con entrada de teclado. Cada
orden conserva el fd, PID y sesión de origen para descartar actualizaciones obsoletas.

## Verificación

- `TestBionicPTYWindowSizeIoctlsUseGuestMemory` pasó: después del cambio desde el host, el guest
  obtuvo `31×97` y `776×496 px` mediante `TIOCGWINSZ`; un descriptor cerrado se rechazó.
- `TestExtraeOrdenesPTYParsesResizeAndRejectsInvalidDimensions` pasó con dimensiones válidas,
  orden combinada escritura/resize y falsificaciones para cero, overflow y campos inválidos.
- `TestTermuxRealAPKLoadsItsNativeLibraryThroughDex` pasó con la APK oficial; la PTY del proceso
  Termux cambió desde JNI a `31×97`, luego recibió el evento de resize del panel y publicó
  `31×97` (`776×496 px`) en la sesión Go.
- `node --check` para los tres módulos modificados, `node prueba.js` y `git diff --check` pasaron.
- El build Go/WASM pasó: **24.223.100 bytes**, SHA-256
  `64a461a46887d5e4193c2f123e92c850f9742c5964a8b01f5bf04f669f310785`.
- Chromium con la APK Termux y el perfil API 26 pasó **279 comprobaciones, cero fallos**. CDP
  agrandó el área Terminal; el modelo de la PTY real reportó exactamente **59 columnas × 11 filas**
  (`432×202 px` en el winsize). Después, el campo conservó el foco y Bash ejecutó
  `echo APKC_TERMUX_BROWSER_PTY_OK`; fd 64/PID 1000 siguió conectado y activo.

## Límite medido

La PTY guarda y devuelve el nuevo `winsize`, pero aún no entrega `SIGWINCH` al proceso invitado.
Todavía faltan parser VT/ANSI, cursor/selección, señales generales y `termios` completo. Esto prueba
el resize del shell real dentro del perfil acotado de Termux; no convierte el preview en Android,
ART o un linker Bionic general.

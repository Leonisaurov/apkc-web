# §582 — DSO JNI real de Termux y PTY virtual Bionic

La APK oficial `termux/termux-app` v0.118.3 para ARM64 se descargó desde la publicación de GitHub:

```text
https://github.com/termux/termux-app/releases/download/v0.118.3/termux-app_v0.118.3%2Bgithub-debug_arm64-v8a.apk
APK SHA-256: 72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e
```

La APK mide 35.106.607 bytes y contiene dos bibliotecas ARM64. `libtermux-bootstrap.so` mide
29.392.992 bytes (SHA-256
`ad4564384a3d7fe8ec89a77bd5666715fa8f3737ea41db9cb7f9b9b9eb438d1b`); la inspección de la
vista previa omite su análisis dinámico por el límite de 1 MiB. `libtermux.so` mide 9.008 bytes
(SHA-256 `41fad4b73caa033dc4b3de113f743efbd0039af6889ae7dd40ecb739fef17242`) y declara
`libc.so`, `libm.so`, `libstdc++.so` y `libdl.so`. Sus tablas RELA contienen 3 `RELATIVE`, 1
`GLOB_DAT` para `stderr` y 32 `JUMP_SLOT`. Exporta cinco métodos `Java_com_termux_terminal_JNI_*`:
`close`, `createSubprocess`, `setPtyUTF8Mode`, `setPtyWindowSize` y `waitFor`.

El guest ARM64 Go ahora reserva celdas de datos en su memoria para `stdin`, `stdout` y `stderr`, con
tokens `FILE` opacos propios del invitado. No pasa estructuras `FILE` ni punteros a libc anfitrión.
Los descriptores virtuales viven en una tabla Go acotada; `close` solo retira una entrada de esa
tabla y un descriptor inválido devuelve `-1`/`EBADF` por `__errno` en el TLS invitado. La PTY
virtual conserva las dimensiones que reciben `ioctl(TIOCSWINSZ)` y las devuelve por `TIOCGWINSZ`;
una solicitud de ioctl no modelada devuelve `ENOTTY`. Punteros de ioctl no válidos devuelven
`EFAULT`. No se abren ni cierran descriptores del anfitrión. Los imports de proceso, señales,
archivos y demás operaciones Bionic siguen como trampas fail-closed. Para `TCGETS`/`TCSETS`, el
guest conserva solo `c_iflag`; no modela el resto de `termios` ni las disciplinas de línea.

Con la DSO extraída de la APK, `Guest.LoadLibrary("libtermux.so", ...)` carga y reubica la
biblioteca en Go nativo y Go/WASM/Node. La prueba valida el SHA del archivo, los recuentos de
relocaciones, el destino de la celda `stderr` y los cinco símbolos JNI. Después invoca el método JNI
`close` real con el descriptor invitado 64: la CPU ejecuta 6 instrucciones ARM64 y lo cierra en la
tabla virtual Go. Después invoca `setPtyWindowSize(IIIII)V` con una PTY virtual; la DSO ARM64 ejecuta
`ioctl(TIOCSWINSZ)` y el guest registra 37 filas, 113 columnas y 51076×10952 píxeles (Termux
multiplica los 452×296 píxeles por celda por columnas/filas). Otra prueba lee el `winsize` con
`TIOCGWINSZ`. La DSO también ejecuta `setPtyUTF8Mode(I)V`: lee `c_iflag` por `TCGETS`, pone el bit
`IUTF8` (`0x4000`) y lo guarda con `TCSETS`. Cerrar fd 64 por segunda vez devuelve `EBADF` vía
`__errno`. Esto no crea un proceso, no transmite `SIGWINCH` ni implementa I/O de terminal o una
shell.

La APK completa también se pasó a `apkc preview --pulsar id/new_session_button`: paquete
`com.termux`, versión `0.118.3`, `TermuxActivity`, 13 nodos y 8.075 pasos. El clic no abre otra
pantalla ni carga la JNI; `nativos` solo inventaría las dos `.so` (la de 29.392.992 bytes se omite
por tamaño y la de 9.008 bytes se inspecciona, pero ninguna se ejecuta). La interfaz visible no
demuestra una shell funcional. APK, DSO y JSON se conservan fuera del repositorio bajo
`/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/`; el JSON de este recorrido mide 50.110
bytes y tiene SHA-256 `12f1ccbbbd48a14f628a4c3a71f5383b9584ff05cbac4a3aa384281bc07a2e0e`.

```sh
go run . preview --pulsar id/new_session_button \
  /workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  > /workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/preview-after-pty.json
```

Comandos focales, desde `apkc/` después de descargar y extraer la DSO:

```sh
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
  go test ./nativearm64 -run '^(TestBionicStandardStreamsAreOpaqueGuestDataCells|TestBionicCloseUsesOnlyGuestFileDescriptors|TestBionicPTYWindowSizeIoctlsUseGuestMemory|TestRealTermuxARM64JNILibraryLoads)$' -count=1 -v

go_js_wasm_exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec"
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
  GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$go_js_wasm_exec" \
  ./nativearm64 -run '^(TestBionicStandardStreamsAreOpaqueGuestDataCells|TestBionicCloseUsesOnlyGuestFileDescriptors|TestBionicPTYWindowSizeIoctlsUseGuestMemory|TestRealTermuxARM64JNILibraryLoads|TestLoadRealAndroidXARM64ImageWithoutSectionHeaders|TestGoARM64RuntimeExecutesAndroidXImageWithoutSectionHeaders)$' -count=1 -v

# Suite amplia y build de producción, desde apkc/ con las fixtures disponibles.
APKC_STUB_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_AAB_RUNTIME_NATIVE=/workspace/.cache/apkc-web/fixtures/watch-face/watch-face-from-tool.aab \
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
  go test ./... -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo)$' -count=1

GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /workspace/.cache/apkc-web/apkc-termux-pty.wasm .
```

Con ambas fixtures apuntando a sus copias persistentes, seis pruebas AndroidX/Termux Go/WASM/Node
pasan en 0,506 s, incluidas las dos llamadas JNI de PTY. La suite Go amplia pasa en
`apkc` 128,969 s y `nativearm64` 0,106 s; se excluyen dos pruebas del stub Lambda porque esta
sesión no contiene el `android-stub-34-full.jar` defectuoso que ellas fijan como oráculo. La prueba
focal ejecutada con el `android.jar` del SDK 34 falla correctamente al detectar que `Consumer` sí
tiene `Signature`; además, `javac` 17 no está instalado. Tres pruebas adicionales omiten
internamente sus aserciones si faltan `APK_FDROID` o `preview-post.json`.

El gate `studio/prueba-pestana.js` pasa 284/0 con 607 solicitudes del mismo origen y cero
WebSockets. La sección JNI ejecuta la DSO AndroidX desde el worker Go/WASM de Chromium y devuelve
`2` y `1.6`; no carga la DSO Termux en el recorrido de la APK. El WASM de producción mide
21.214.036 bytes, SHA-256 `458bfecddfea1ca14fd78540c438ae4d3fb9a4ea740b259dd62c93d05b06f24c`.

No se encontró APS2/RELR en las 50 bibliotecas nativas de APK/AAB disponibles en el entorno; las
DSO Termux observadas también usan RELA. Sigue pendiente obtener una fixture Android real con una
de esas tablas. Los resultados de esta entrega no afirman que Termux, su shell o su PTY funcionen.

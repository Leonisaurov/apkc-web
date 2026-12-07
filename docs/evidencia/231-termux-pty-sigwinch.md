# §630 — El resize de la PTY entrega `SIGWINCH` al proceso ARM64

**Medición:** 2026-12-07. Go 1.24.0, Go/WASM en Node y Chromium, APK oficial Termux 0.118.3
ARM64 y perfil Android API 26.

## Cambio

El resize desde Studio actualizaba el `winsize`, pero la ejecución ELF suspendida no recibía
`SIGWINCH`. Ahora `Guest.SetVirtualPTYWindowSize` encola la señal al proceso enlazado que espera en
la PTY. `TIOCSWINSZ` por el stub Bionic comparte esa ruta. Si el proceso tiene un manejador
instalado y la máscara efectiva permite la señal, el dispatcher interrumpe `pselect6` con `-EINTR`,
construye un `rt_sigframe` AArch64 con contexto general y SIMD, y continúa por el manejador. El
trampoline invitado vuelve mediante el syscall `rt_sigreturn` (139). Se respetan la máscara temporal
de `pselect6`, `SA_NODEFER`, `SA_RESETHAND` y `SA_ONSTACK` en esta ruta.

## Verificación

- `TestHostPTYResizeDeliversSIGWINCHAndRestoresGuestContext` llama `TIOCSWINSZ` por el stub Bionic
  Go. Su manejador ARM64 ejecuta instrucciones invitadas reales, comprueba `siginfo`/`ucontext`,
  clobbera `v0`, usa `ret` y vuelve por el trampoline ARM64 y `rt_sigreturn`. La prueba verifica la
  restauración de registros, `NZCV`, SIMD, máscara, pila alternativa y continuación tras `-EINTR`.
- `TestPselect6DeliversPendingSignalUsingTemporaryMask` comprueba una señal pendiente al
  desenmascararla temporalmente en `pselect6`; el frame conserva la máscara previa.
  `TestAArch64RTSignalFrameUsesLinuxKernelOffsets` fija los offsets UAPI del frame; un
  `rt_sigreturn` sin frame termina con `SIGSEGV` (139).
- `TestHostPTYResizeUpdatesSuspendedLinkedProcessWinsize` y `go test -count=1 ./nativearm64`
  pasan. Los tests focales de señales/PTY también pasan como Go/WASM bajo Node con
  `GOOS=js GOARCH=wasm`.
- `TestTermuxRealAPKLoadsItsNativeLibraryThroughDex` pasa con la APK Termux real, su DSO ARM64,
  `update-alternatives` y libc del perfil API 26. La sesión de PTY continúa hasta `waitFor`/`close`.
- `node prueba-pestana.js` con Termux y perfil API 26 pasa **279 comprobaciones, cero fallos** en
  Chromium. Studio cambia la PTY a **59×11** (`432×202 px`) y Bash acepta una orden después del
  resize. Esta corrida confirma la ruta real del panel y la DSO de Termux; la ejecución del
  manejador y el retorno de señal se afirman por la prueba ARM64 focal.
- El WASM de producción usado en Chromium mide **23.898.034 bytes**, SHA-256
  `0acceeb10276cda51222dd68eae4c8f35c81995216170e99aa96152ef03d9db1`.

Comandos relevantes, desde `apkc/`:

```sh
source /workspace/.cache/apkc-env/env.sh
go test -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 \
  -run '^(TestAArch64RTSignalFrameUsesLinuxKernelOffsets|TestRtSigreturnWithoutSignalFrameTerminatesGuest|TestHostPTYResizeDeliversSIGWINCHAndRestoresGuestContext|TestPselect6DeliversPendingSignalUsingTemporaryMask|TestHostPTYResizeUpdatesSuspendedLinkedProcessWinsize|TestLinkedProcessExecutionResumesPselect6AfterPTYInput)$' \
  ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags='-s -w' -o /tmp/apkc-termux-sigwinch-final.wasm .
sha256sum /tmp/apkc-termux-sigwinch-final.wasm
wc -c < /tmp/apkc-termux-sigwinch-final.wasm
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  go test -count=1 -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' -v .
```

El comando de Chromium corre desde `studio/` y usa el mismo `/tmp/apkc-termux-sigwinch-final.wasm`
de la prueba:

```sh
source /workspace/.cache/apkc-env/env.sh
CHROME_BIN=/usr/bin/chromium \
APKC_WASM=/tmp/apkc-termux-sigwinch-final.wasm \
APK_EJEMPLO=/workspace/.cache/apkc-web/pty-resize-gate/tmp/studio-e2e-contador/com.hola.contador/build/app.apk \
APK_FIXTURE_I18N=/workspace/.cache/apkc-web/pty-resize-gate/tmp/studio-e2e-traducido/com.hola.traducido/build/app.apk \
APK_FIXTURE_SYSTEM_PROFILE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip \
APK_FIXTURE_TERMUX=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
KS_EJEMPLO=/workspace/.cache/apkc-web/pty-resize-gate/tmp/android-debug.p12 \
ANDROID_JAR="$APKC_ANDROID_JAR" node prueba-pestana.js
```

## Frontera

La entrega de señales externas ocurre cuando el proceso enlazado está suspendido en su espera de
PTY. El runtime sigue siendo cooperativo y no interrumpe código invitado que esté ejecutándose en
ese instante; señales POSIX completas, procesos/grupos múltiples, concurrencia y scheduler siguen
pendientes. El terminal todavía no interpreta VT/ANSI ni implementa `termios` completo.

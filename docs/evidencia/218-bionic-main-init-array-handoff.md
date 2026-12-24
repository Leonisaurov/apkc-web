# §617 — Bionic entrega el array del ejecutable a su CRT

**Fecha:** 2026-12-05. **ABI:** Android Bionic API 26, AArch64. **Implementación:** Go.

## Cambio medido

El entrypoint ARM64 de un proceso Android llama `__libc_init` y le pasa la entrada del ejecutable.
Bionic ejecuta el `DT_INIT_ARRAY` principal desde ese CRT. `RunLinkedProcess` antes ejecutaba ese
mismo array antes del entrypoint, lo que podía invocar dos veces constructores de la app. El runner
ahora corre el preinit del ejecutable, los constructores de sus dependencias y el `DT_INIT` principal;
deja el `DT_INIT_ARRAY` del ejecutable al CRT de Bionic. La metadata conserva la marca `Main` para
distinguir ese caso del array de cada DSO.

Una prueba sintética hace que el entrypoint simule la llamada del CRT y verifica que el array principal
se ejecuta una sola vez después del preinit, los constructores de dependencia y el `DT_INIT` principal.
Otra prueba lee por `PT_DYNAMIC` el `DT_INIT_ARRAY` real de `libc.so` API 26 (24 bytes) y confirma que
el plan lo marca como perteneciente al ejecutable principal. El PIE real de Termux
`update-alternatives --help` y `--install` continúa terminando con código 0 en Go nativo y WASM/Node;
las suites completas `nativearm64` pasan en ambos targets.

La prueba de la APK Termux `TestTermuxAPKIniciaYEnlazaSuServicio` sigue fallando en ambos targets
antes de crear `TerminalSession`; por eso este cambio no prueba ni afirma que ya se corrigió el aborto
de Bash en `free`. El WASM de producción mide 24.171.779 bytes, SHA-256
`e1e15ee85bf26fd749dc35456fc8205543128eaecca0c063993d450ab032fafc`, gzip `-9 -n` 5.881.259 bytes.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
GOFLAGS=-buildvcs=false go test -count=1 -run '^(TestRunLinkedProcessExecutesELFInitializersBeforeEntryInDependencyOrder|TestProcessELFInitializerPlanMarksMainArrayForBionicCRTHandoff|TestLinkRealTermuxPIEThroughBionicDependencyGraph|TestRunRealTermuxUpdateAlternativesHelp|TestRunRealTermuxUpdateAlternativesInstallPersistsGuestState)$' -v ./nativearm64
GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-buildvcs=false go build -buildvcs=false -o /tmp/apkc-process-startup-617.wasm .
wc -c /tmp/apkc-process-startup-617.wasm
sha256sum /tmp/apkc-process-startup-617.wasm
gzip -9 -n -c /tmp/apkc-process-startup-617.wasm | wc -c
```

La prueba superior de Activity se repite desde `apkc/` con las fixtures anteriores y
`APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk`,
`APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip`:

```sh
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
```

Los dos comandos de Activity terminan con `Termux infló TerminalView pero no creó TerminalSession`.

## Pendiente

El guest todavía no reproduce un recorrido de Bash con una APK que alcance el allocator; la prueba de
Activity corta antes de crear la sesión y el PIE `update-alternatives` no tiene ese init array. Hace
falta restaurar el arranque de `TerminalSession` y repetir el input PTY para comprobar si retirar la
doble inicialización afecta al `free` inválido. La ruta también carece de `__libc_init_main_thread`
completo y de carga dinámica de DSOs no precargados. No se demuestra compatibilidad general con
Termux, otras APK, AAB, Compose, `.so` de terceros o Godot.

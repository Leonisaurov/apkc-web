# §611 — Termux: procesos ELF reanudables y espera PTY en Go

**Fecha:** 2026-12-05. **Fixtures:** `update-alternatives` ARM64 PIE de Termux 0.118.3 y
`libc.so` Bionic ARM64/API 26 del SDK. El test integrado construye una ROM mínima en memoria; no
arranca la Activity Termux.

## Cambio medido

El runner ELF implementa un subconjunto explícito de `clone`/`wait4` y `execve`. El hijo de
`clone(SIGCHLD)` ejecuta cooperativamente hasta salir, conserva la memoria y los descriptores
copiados y puede ser recogido con `wait4`. Se rechazan las variantes de hilos, memoria compartida y
pila personalizada; el árbol de hijos está limitado a 64 procesos y profundidad 8.

`pselect6` reconoce la PTY virtual. Cuando no hay entrada y la espera no tiene timeout, el proceso
cede sin destruir su estado. `LinkedProcessExecution.Resume` inyecta stdin y continúa el mismo CPU,
registros, memoria y descriptores abiertos. El test directo prueba pausa, entrada y reanudación. No
conduce todavía la PTY de `TermuxActivity` desde Studio o Chromium.

Al crear el perfil Go del proceso se enlazan overrides acotados de Bionic `time`, `localtime_r` y
`strftime`; el resto de `libc.so` continúa siendo la biblioteca ARM64 real. `TZ` admite zonas IANA
incluidas en Go, el default es UTC y el reloj invitado es determinista. El formateador implementa
directivas comunes de `strftime`, no toda la semántica de libc, locales y flags.

La ejecución real por `Runtime.exec` y `ProcessBuilder.start` del PIE Termux con Bionic API 26 pasa
en Go nativo y Go/WASM/Node. `--help` produce 2.429 bytes; `--install` ejecuta 130.031
instrucciones ARM64 y deja estado, log determinista y dos enlaces en la ROM. El test prueba el
linker, syscalls y filesystem de ese binario; no afirma que el binario entre en `pselect6`.

También se corrigió el preview sin DEX: no desreferencia `modelo.Ejecucion` cuando la ejecución se
omite; la prueba XML de la dependencia pasa. La fuente del emulador permanece en el submódulo Studio
y las copias Go se regeneran con `tools/materializar-emulador.sh`.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
GOFLAGS=-buildvcs=false go test -count=1 -run '^(TestProcessForkCloneAndWait4RunExitedChild|TestProcessWait4RejectsInvalidStatusPointerAndUnsupportedCloneMode|TestLinkedProcessExecutionResumesPselect6AfterPTYInput|TestGuestStrftimeFormatsAndroidARM64TMFields|TestGuestLocaltimeRUsesGuestTimezoneAndStaticZoneName)$' ./nativearm64
```

El test con el ELF y Bionic reales:

```sh
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestRuntimeExecEjecutaELFTermuxConLibcInvitadoReal$' -v .
```

El test focal anterior también pasó en Go/WASM/Node con
`GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec"`.
La misma orden y fixtures ejecutaron `TestRuntimeExecEjecutaELFTermuxConLibcInvitadoReal` en
WASM/Node: `--help` 2.429 bytes y `--install` 130.031 instrucciones, estado persistido.
`TestPreviewVeElDrawableXmlDeLaDependencia` pasó para el arreglo de nil.

La suite de los módulos Go terminó en verde con seis exclusiones por fixtures externos ausentes:
`TestSAMDelStubSinSignatureCoincideConJavac17`,
`TestFalsificacionDelStubRestauraElBloqueo`,
`TestInterfazConDosAbstractosSeSigueRechazando`,
`TestLaPrimeraOrdenConservaLaPortadaDeCompose`, `TestLaEvidenciaDelCuartoApk` y
`TestComposeSetContentPublicaTexto`. Requieren `android-stub-34-full.jar`, `APK_FDROID` o
`preview-post.json`, que no están disponibles en este entorno. El WASM de producción se construyó
con `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -buildvcs=false -o
/workspace/.cache/apkc-web/artifacts/apkc-termux-final.wasm .`: 24.076.240 bytes, SHA-256
`6c72aae353a573f8a6d3c6669c63c5203ef75731d342a0837dbda933b8482a59`; gzip `-9 -n`: 5.861.050
bytes.

## Límites

- `pselect6` solo modela sets acotados de FD hasta 1024. Una espera PTY sin timeout puede ceder;
  timeout finito se trata como ya vencido. No hay scheduler general, signals completos ni `termios`
  completo.
- `clone`/`wait4` es una simulación cooperativa y limitada a procesos; no implementa hilos Linux,
  concurrencia ni todos los flags y estados de hijos. `execve` no prueba un shell de login completo.
- La integración real invoca `update-alternatives` con `Runtime.exec`/`ProcessBuilder`; no inicia
  `TermuxActivity`, no valida la PTY desde el DOM y no carga el DSO preload copiado.
- `strftime` no cubre todas las directivas, extensiones, locales ni reglas de Bionic. El perfil
  contiene solo `libc.so`; `libdl`, linker Android, `mmap` file-backed, TLS general y otras ABI
  permanecen parciales.
- Esto no prueba compatibilidad general de Termux, otras APK, Compose, AAB, Godot, juegos ni ART.

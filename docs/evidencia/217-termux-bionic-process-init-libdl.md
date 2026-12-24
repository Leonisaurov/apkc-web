# §616 — El runner ELF ejecuta constructores y resuelve `libdl` precargado

**Fecha:** 2026-12-05. **ABI:** Android Bionic API 26, AArch64. **Implementación:** Go; probado en Go nativo y Go/WASM/Node.

## Cambio medido

`LinkDynamicProcess` ahora lee `DT_PREINIT_ARRAY`, `DT_INIT` y `DT_INIT_ARRAY` desde `PT_DYNAMIC`, también cuando el ELF no conserva section headers. Recorre el grafo ya enlazado en postorden: primero las dependencias, después el objeto que las solicita; dentro de cada objeto invoca `DT_INIT` antes de las entradas del array. El preinit del ejecutable corre primero. `RunLinkedProcess` ejecuta estas funciones con el SP de la pila Linux y comparte el límite de instrucciones con la entrada principal.

El `libdl.so` Go de proceso tiene una implementación acotada para la lista ya enlazada: `dlopen` devuelve handles de objetos precargados (y el handle principal para nombre nulo), `dlsym` resuelve un handle, `RTLD_DEFAULT` o `RTLD_NEXT`, `dlclose` conserva cargados los objetos del proceso, y `dlerror` devuelve y limpia el último error. Los DSOs ausentes devuelven NULL y dejan un error consultable. `android_get_application_target_sdk_version` lee el valor explícito de `ProcessLinkOptions`; la ruta actual no lo deriva automáticamente del manifiesto.

Una prueba del runner verifica el orden `preinit → dependencia DT_INIT → dependencia DT_INIT_ARRAY → ejecutable DT_INIT → ejecutable DT_INIT_ARRAY`. La prueba de enlace carga el `libc.so` API 26 sin section headers y confirma sus tres constructores desde las tablas dinámicas. Con el `libc.so` real, la APK Termux 0.118.3 ejecuta `update-alternatives --help` con salida 0 (41.276 instrucciones, 2.429 bytes) y `--install` con salida 0 (145.866 instrucciones, 94 bytes de estado, 288 de log y dos enlaces). Ambas rutas pasan con Go nativo y WASM/Node. Las suites completas `nativearm64` pasan en ambos targets.

La comprobación superior `TestTermuxAPKIniciaYEnlazaSuServicio` no pasa en este árbol: en Go nativo y WASM/Node falla antes de crear `TerminalSession`. Un diagnóstico puntual registra `error=""`, advertencias de APIs DEX incompletas de ExtraKeys y `ViewPager.infoForPosition` sobre una lista nula, y `VirtualSubprocessExecutions()=[]`. Por tanto, esta prueba no llega al runner ELF ni demuestra una regresión de sus constructores; sí deja pendiente el recorrido de Activity/TerminalSession de la APK.

El WASM de producción mide 24.171.622 bytes, SHA-256 `cd1991e82b4287a99b8808acd37d2f1a6250cc29ce601b8354d361a678a6eb43`; gzip `-9 -n` mide 5.882.101 bytes.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
sh tools/materializar-emulador.sh
cd apkc
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
GOFLAGS=-buildvcs=false go test -count=1 -run '^(TestRunLinkedProcessExecutesELFInitializersBeforeEntryInDependencyOrder|TestGuestProcessLibdlResolvesPreloadedObjectsAndTracksErrors|TestLinkRealTermuxPIEThroughBionicDependencyGraph|TestRunRealTermuxUpdateAlternativesHelp|TestRunRealTermuxUpdateAlternativesInstallPersistsGuestState)$' -v ./nativearm64
GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -buildvcs=false -o "$HOME/.cache/apkc-web/apkc-process-startup-616.wasm" .
gzip -9 -n -c "$HOME/.cache/apkc-web/apkc-process-startup-616.wasm" > "$HOME/.cache/apkc-web/apkc-process-startup-616.wasm.gz"
```

La APK de Activity se repite desde `apkc/`:

```sh
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
```

Ambos comandos terminan con la aserción `Termux infló TerminalView pero no creó TerminalSession`; la prueba no es verde.

## Límites

`dlopen` no incorpora un ELF que no estuviera en `DT_NEEDED`; tampoco se implementan el linker ELF de Android, contadores de referencias, descarga de objetos, `DT_FINI` ni el ciclo completo de inicialización Bionic. El valor de target SDK debe llegar configurado por el llamador. El TLS de proceso continúa siendo de un hilo y no sustituye a `__libc_init_main_thread`. Aunque el runner ya ejecuta los constructores del grafo, Bash todavía aborta al liberar su búfer en la ruta PTY de §612; no se ejecutó el comando interactivo. La prueba de Activity completa también sigue fallando antes de crear sesión. Esto no demuestra compatibilidad general de Termux ni de otros APK, AAB, ABI, Compose o Godot.

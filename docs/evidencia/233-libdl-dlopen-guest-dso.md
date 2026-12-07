# §632 — `dlopen` incorpora un grafo ELF ARM64 al proceso invitado

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## Cambio

`dlopen` ya puede pedir una biblioteca nueva al `OpenLibrary` invitado o al perfil Android. El
loader comprueba que cada ELF sea ARM64 `ET_DYN` con `PT_DYNAMIC`, recorre sus `DT_NEEDED` una
sola vez (incluidos ciclos), valida SONAME, asigna direcciones dentro de los límites del proceso,
reloca antes de mapear y añade los handlers Go que requiera el grupo. Las relocaciones usan el
resolutor versionado existente, preloads, overrides, el ámbito global y el grupo de carga actual.
El scope de handles para `dlsym` incluye el objeto y sus dependencias; `RTLD_LOCAL` no entra en
`RTLD_DEFAULT`, mientras que `RTLD_GLOBAL` también promueve la clausura de dependencias.

Se ejecutan `DT_INIT` y `DT_INIT_ARRAY` con un presupuesto compartido de instrucciones y se
restaura el estado de registros del caller. Los errores de búsqueda, ELF, dependencias o
relocaciones devuelven `NULL` y quedan en `dlerror`; un fallo al ejecutar un constructor aborta la
llamada invitada. `RTLD_NOLOAD` puede recuperar y promover una biblioteca ya cargada. `dlclose`
acepta los handles conocidos, pero mantiene mapeados los objetos.

## Verificación

- `TestGuestProcessLibdlLoadsNewDSOAndRunsConstructors` genera dos ELF sintéticos sectionless
  ARM64: el principal declara una dependencia, un símbolo exportado, `DT_INIT` y
  `R_AARCH64_RELATIVE`. Verifica que ambos inicializadores escriben en memoria, que
  `dlsym(handle, ...)` alcanza un símbolo de la dependencia y que ese código ARM64 devuelve `7`.
- `TestGuestProcessLibdlLoadsRealAndroidXDSO` carga la `.so` ARM64 real de AndroidX PathIterator
  (`libandroidx.graphics.path.so`) y su `libm.so` Bionic real; `libc.so` ya pertenece al PIE
  Termux enlazado y `libdl.so` usa los exports Go. La `.so` aplica sus **48 `R_AARCH64_RELATIVE`
  y 7 `R_AARCH64_JUMP_SLOT`** y `dlsym` resuelve `JNI_OnLoad` en `0x5010d6c8`. Se mide en Go
  nativo y WASM/Node. El cuerpo de `JNI_OnLoad` no se ejecuta en esta prueba.
- La misma prueba cubre `RTLD_LOCAL`, la promoción `RTLD_NOLOAD | RTLD_GLOBAL`, dependencias
  ausentes sin conservar un grafo parcial, ciclos sin reabrir el primer objeto y el mapeo fijado
  después de `dlclose`.
- Toda `nativearm64` pasa con Go 1.24.0. Los tests focales de libdl, incluidos los dos nuevos
  loaders, pasan bajo WASM/Node con los fixtures reales de AndroidX/Termux/Bionic.
- El PIE ARM64 real `update-alternatives` de Termux enlaza con la libc Bionic del SDK; su
  `--help` termina con código 0 tras 36.161 instrucciones y produce 2.429 bytes. Esa prueba no
  llama a `dlopen`; es una comprobación de no regresión del enlazador y la CPU del proceso.
- La suite de `apkc` completa pasa en 94,433 s con Go 1.24.0, `android.jar` y `javac` 17,
  excluyendo con `-skip` las tres pruebas que exigen el artefacto ausente `android-stub-34-full.jar`:
  `TestSAMDelStubSinSignatureCoincideConJavac17`, `TestFalsificacionDelStubRestauraElBloqueo`
  y `TestInterfazConDosAbstractosSeSigueRechazando`.
- El build de producción GOOS=js/GOARCH=wasm mide **24.001.549 bytes**, SHA-256
  `e88763ed9776bfba7c0e456e83d1b35eb895818683d58c06de961de88816fb9a`.

Desde `apkc/`:

```sh
APKC_LIBDL_REAL_DSO_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_LIBDL_TERMUX_PROCESS_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_LIBDL_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 ./nativearm64
APKC_LIBDL_REAL_DSO_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_LIBDL_TERMUX_PROCESS_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_LIBDL_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go test \
  -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 \
  -run '^(TestGuestProcessLibdlResolvesPreloadedObjectsAndTracksErrors|TestGuestProcessLibdlUsesPreloadScopeAndAllBuiltinLibraries|TestGuestProcessLibdlLoadsNewDSOAndRunsConstructors|TestGuestProcessLibdlLoadsRealAndroidXDSO)$' \
  ./nativearm64
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 \
  -run '^(TestLinkRealTermuxPIEThroughBionicDependencyGraph|TestRunRealTermuxUpdateAlternativesHelp)$' -v ./nativearm64
PATH=/workspace/.toolchains/go1.24.0/bin:/workspace/.cache/apkc-env/jdk17/bin:$PATH \
GOFLAGS=-buildvcs=false \
APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
JAVAC17=/workspace/.cache/apkc-env/jdk17/bin/javac \
APKC_LIBDL_REAL_DSO_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_LIBDL_TERMUX_PROCESS_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_LIBDL_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 \
  -skip='^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go build \
  -trimpath -buildvcs=false -ldflags='-s -w' -o /tmp/apkc-termux-dlopen-go1240.wasm .
```

La carga se demuestra con ELFs sintéticos y una `.so` real; no se afirma que una APK llame a este
`dlopen`. Sigue pendiente ejecutar una app real que cargue DSOs en tiempo de ejecución, importar
todo el perfil Bionic/linker64, soportar todas las variantes de relocación y namespace, descargar mediante
refcounts/`DT_FINI`, cubrir TLS y concurrencia, y probar `dlopen` desde Studio/Chromium. La
implementación reutiliza deliberadamente el subconjunto de relocaciones y símbolos que acepta el
loader Go actual.

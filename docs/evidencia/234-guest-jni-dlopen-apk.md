# §633 — `dlopen` desde una `.so` JNI abre otra biblioteca de la APK

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## Cambio

El guest JNI ahora enlaza `dlopen`, `dlsym`, `dlclose` y `dlerror` a implementaciones Go. El
resolver de APK que se instala al cargar la primera biblioteca se conserva para aperturas
posteriores. `dlopen` obtiene la `.so` por basename desde `lib/arm64-v8a/`, prepara su grafo
`DT_NEEDED`, mapea los ELFs y ejecuta sus constructores en orden de dependencia. `dlerror` reutiliza
un búfer invitado acotado en vez de asignar memoria en cada consulta. Los constructores
llamados desde una ejecución ARM64 usan una pila invitada separada y comparten el límite de
instrucciones del llamador; no corrompen sus registros ni su stack. `dlopen` no llama
`JNI_OnLoad`; ese callback sigue vinculado a `System.loadLibrary`.

La prueba descubrió que el loader JNI leía `DT_NEEDED`, `DT_INIT` y `DT_INIT_ARRAY` a través de las
tablas de secciones. Android no las exige en una `.so`; ahora esas entradas salen de `PT_DYNAMIC` y
las cadenas de `DT_STRTAB` se validan como rangos file-backed. El test anterior de Bionic también
esperaba que `free(1 MiB)` fallara; con el fixture actual la liberación funciona y quedó
caracterizada como éxito.

## Verificación

- `TestDexNativeDlopenAbrePluginDeLaAPK` construye una APK en memoria con un DEX, un consumidor JNI
  ARM64 que importa `dlopen` desde `libdl.so` y un plugin ARM64. El DEX ejecuta
  `System.loadLibrary`, llama al método `native`, abre el plugin desde el ZIP y observa el handle
  que corresponde a la imagen cargada. Pasa en Go nativo y Go/WASM/Node.
- `TestGuestLibdlLoadsAPKGraphRunsConstructorsAndResolvesHandles` genera ELFs sin section headers.
  Comprueba la dependencia `DT_NEEDED`, los dos `DT_INIT`, `dlsym` del objeto y su dependencia,
  ejecución del símbolo, `RTLD_LOCAL`, promoción `RTLD_NOLOAD | RTLD_GLOBAL`, errores de búsqueda,
  `dlerror` de un solo uso y que `dlclose` mantiene el mapeo.
- `go test -count=1 ./nativearm64` pasa en Go nativo y WASM/Node con fixtures ARM64 reales de
  AndroidX y Termux y libc Bionic API 26. La suite vuelve a ejecutar AndroidX sin section headers,
  la `.so` real de AndroidX, el PIE real `update-alternatives` y `free(1 MiB)` tras inicializar
  libc. `go vet ./nativearm64` pasa.
- Build de producción Go/WASM: 24.033.956 bytes, SHA-256
  `3096806979b76f582f9ae5475996361aaa14a27da5d0a97a429f9f8b7c905b1d`.

Desde `apkc/`:

```sh
/workspace/.toolchains/go1.24.0/bin/go test -count=1 -run '^TestDexNativeDlopenAbrePluginDeLaAPK$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go test \
  -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 \
  -run '^TestDexNativeDlopenAbrePluginDeLaAPK$' .
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_LIBDL_REAL_DSO_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_LIBDL_TERMUX_PROCESS_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_LIBDL_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 ./nativearm64
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_LIBDL_REAL_DSO_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
APKC_LIBDL_TERMUX_PROCESS_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_LIBDL_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go test \
  -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go build \
  -trimpath -buildvcs=false -ldflags='-s -w' -o /workspace/.cache/apkc-web/tmp/apkc-guest-dlopen.wasm .
```

La ruta demuestra el contrato Go DEX/JNI y una APK fixture, no una APK externa que ya use
`dlopen`. Los ELFs son sintéticos; AndroidX y Termux reales pasan como pruebas de no regresión, pero
no importan `dlopen` en las bibliotecas inspeccionadas. Este guest aún no mapea libc/libdl Bionic:
los símbolos del sistema usan stubs Go y abrir directamente una biblioteca del sistema falla con
`dlerror`. `RTLD_LAZY` sigue reubicando con el loader eager actual, `RTLD_DEFAULT` solo busca el
grupo que se promovió a global y `dlclose` mantiene mapeos; no corren `DT_FINI` ni el unload real.
Quedan versionado de símbolos, namespaces, TLS de varios hilos, la mayoría de Bionic, pruebas en
Chromium y una app externa real que use `dlopen`.

# §631 — Orden de búsqueda de `dlsym` para preloads y builtins

**Medición:** 2026-12-07. Go 1.24.0, Go nativo y Go/WASM en Node; integración de Termux 0.118.3.

## Cambio

El linker inicial ya deja las bibliotecas `LD_PRELOAD` al principio del grafo para resolver
relocaciones, pero el runtime `dlsym(RTLD_DEFAULT, ...)` empezaba por el ejecutable principal.
Ahora guarda los SONAME precargados y aplica el mismo orden global: preloads, ejecutable,
dependencias y bibliotecas Go integradas. `RTLD_NEXT` localiza el objeto del caller y continúa
después de él. Los handles de las bibliotecas Go exponen sus exports a `dlsym(handle, ...)`.

## Verificación

- `TestGuestProcessLibdlUsesPreloadScopeAndAllBuiltinLibraries` crea una definición repetida en
  preload, ejecutable, dependencia y libc; comprueba que `RTLD_DEFAULT` elige el preload y que
  `RTLD_NEXT` desde ese objeto devuelve el símbolo del ejecutable. También resuelve por handle un
  símbolo exportado por un builtin `libandroid.so`.
- `TestGuestProcessLibdlResolvesPreloadedObjectsAndTracksErrors`,
  `TestRunDynamicallyLinkedPIEPreloadsGuestSymbolInterposer` y toda la suite `nativearm64` pasan en
  Go nativo. Las pruebas de libdl y preload pasan como WASM bajo Node.
- `TestTermuxRealAPKLoadsItsNativeLibraryThroughDex` pasa con la APK oficial, `libtermux.so`,
  `update-alternatives` y libc Bionic API 26. Esa ruta no llama a `dlsym`; se registra como
  comprobación de no regresión, no como prueba de esta búsqueda.
- El WASM de producción mide **23.907.118 bytes**, SHA-256
  `4d8b222cadc8bcd5b3d6aa650626f91e3d1b75b595fa71476bc2c809dca69f0c`.

Comandos, desde `apkc/`:

```sh
source /workspace/.cache/apkc-env/env.sh
go test -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 \
  -run '^(TestGuestProcessLibdlResolvesPreloadedObjectsAndTracksErrors|TestGuestProcessLibdlUsesPreloadScopeAndAllBuiltinLibraries|TestRunDynamicallyLinkedPIEPreloadsGuestSymbolInterposer)$' \
  ./nativearm64
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  go test -count=1 -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags='-s -w' -o /tmp/apkc-termux-libdl-scope.wasm .
sha256sum /tmp/apkc-termux-libdl-scope.wasm
wc -c < /tmp/apkc-termux-libdl-scope.wasm
```

La búsqueda de símbolos se mide con imágenes sintéticas. `dlopen` todavía no incorpora un DSO
nuevo al proceso y `dlclose` no descarga objetos.

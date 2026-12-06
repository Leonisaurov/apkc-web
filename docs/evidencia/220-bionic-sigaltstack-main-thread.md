# §619 — Bionic configura la pila alternativa del hilo principal

**Fecha:** 2026-12-06. **ABI:** Android Linux AArch64. **Fuentes:** Bionic API 26,
`android-8.0.0_r1`, commit `f711b078b9656f7dbb52a046a7f992a450e8fa13`. **Fixtures:** APK Termux
0.118.3 ARM64, SHA-256 `72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`; libc del
SDK, SHA-256 `dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`.

## Cambio

En Bionic API 26, `pthread_internal_t.alternate_signal_stack` ocupa `+0x78`. El arranque reserva
20 KiB: la primera página de 4 KiB es guardia y los 16 KiB restantes son la pila; `sigaltstack`
recibe ese rango. El runner Go inicializa el puntero del hilo y deja sin mapear la guardia.
`RunLinkedProcess` registra `&main_thread.tid` como dirección de limpieza inicial, y la limpia en
`exit`/`exit_group`, igual que el `set_tid_address` que hace Bionic antes de cargar la app. También
expone la pila al syscall Linux AArch64 `sigaltstack(132)`.

El syscall lee y escribe el `stack_t` AArch64 de 24 bytes, permite consultar, reemplazar y desactivar
la pila, aplica `MINSIGSTKSZ=5120`, conserva el estado por proceso y lo hereda al clonar. Los tamaños
menores dan `ENOMEM`; direcciones fuera del espacio invitado y punteros inválidos dan `EFAULT`;
flags no admitidos y `SS_ONSTACK` al instalar dan `EINVAL`. No se implementa entrega de señales ni
`SS_AUTODISARM`.

Las pruebas comprueban el puntero en el hilo Bionic, que la guardia queda fuera del mapa, consulta,
reemplazo, desactivación, herencia por `fork`, limpieza del TID inicial al salir y errores de flags,
tamaño, rango y punteros. La suite `nativearm64` completa pasa en Go nativo y Go/WASM bajo Node.

## APK real y límite actual

La APK Termux vuelve a crear `TerminalView` de 354×639 y `TerminalSession` FD 64/PID 1000 en ambos
targets. El test real continúa rojo al exigir que `login` viva: Bionic aborta con 134 al liberar
`0x72c27870` (`Invalid address ... passed to free`). Bash además intenta resolver `=oreutils` y el
proceso secundario termina con 127. No se envió una orden por PTY ni se afirma que el cambio arregle
el allocator.

El WASM de producción mide 24.190.993 bytes, SHA-256
`ed321facf8e1b56edb3fa28713938c71a198a9f3842d33cecf026e88c483faa6`; gzip `-9 -n` mide 5.884.426
bytes.

## Reproducción

Desde la raíz del checkout:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -buildvcs=false -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOOS=js GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-buildvcs=false go build -buildvcs=false -o /workspace/.cache/apkc-env/tmp/apkc-process-startup-619.wasm .
sha256sum /workspace/.cache/apkc-env/tmp/apkc-process-startup-619.wasm
wc -c < /workspace/.cache/apkc-env/tmp/apkc-process-startup-619.wasm
gzip -9 -n -c /workspace/.cache/apkc-env/tmp/apkc-process-startup-619.wasm | wc -c
```

Los dos comandos de `TestTermuxAPKIniciaYEnlazaSuServicio` terminan con fallo esperado por la
aserción de `login` vivo y reportan el mismo `free` inválido. El siguiente paso es corregir y probar
el allocator Bionic y la búsqueda secundaria de `=oreutils`; esta pila alternativa es solo una pieza
del estado del hilo principal. La traza de jemalloc de §620 comprobó que `malloc(6)` devuelve el
puntero cuya entrada de página sigue en cero al entrar en `free`; todavía falta hallar por qué el
allocator no marca esa página.

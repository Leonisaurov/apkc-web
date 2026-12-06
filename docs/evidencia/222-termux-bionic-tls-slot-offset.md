# §621 — Corregir el inicio de TLS de Bionic API 26

**Fecha:** 2026-12-06. **ABI:** Android Bionic API 26, AArch64. **Fixture:** `libc.so` del perfil
API 26, SHA-256 `dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`.

## Hallazgo

El enlace de procesos ARM64 fijaba TPIDR_EL0 en `pthread_internal_t + 0xa8`. La cabecera de Bionic
`android-8.0.0_r1` sitúa `pthread_internal_t.tls` en `+0x98`: antes están `pthread_attr_t` de 56
bytes y `Lock` de 8 bytes. El arreglo tiene nueve slots, así que termina en `+0xe0`, donde empieza
`pthread_key_data_t`.

La propia `libc.so` confirma el límite: `pthread_getspecific` (símbolo en `libc.so+0x7d7a4`) carga
la secuencia de `pthread_key_data_t` en `thread + key*16 + 224` y sus datos en `+232`. El código
anterior dejaba TPIDR_EL0 desplazado 16 bytes, por lo que los slots de TLS no coincidían con el ABI
de Bionic, aunque `pthread_self()` y las comprobaciones autoconsistentes del enlazador funcionaran.

Se cambió `processThreadTLSOffset` a `0x98` y se añadió una aserción que verifica que los nueve
slots terminen exactamente donde comienza `key_data`. La fuente fijada se puede consultar en:

- `https://android.googlesource.com/platform/bionic/+/refs/tags/android-8.0.0_r1/libc/private/bionic_tls.h`
- `https://android.googlesource.com/platform/bionic/+/refs/tags/android-8.0.0_r1/libc/bionic/pthread_internal.h`
- `https://android.googlesource.com/platform/bionic/+/refs/tags/android-8.0.0_r1/libc/private/bionic_lock.h`
- `https://android.googlesource.com/platform/bionic/+/refs/tags/android-8.0.0_r1/libc/bionic/pthread_key.cpp`

## Verificación y límite

`GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64` pasa después del cambio. La suite también
pasa como WASM/Node con:

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-buildvcs=false go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64
```

La reproducción real de
`TestTermuxAPKIniciaYEnlazaSuServicio` sigue roja tanto en Go nativo como en WASM/Node: Bash aborta
con 134 en `free(0x72c27870)` y el Bash secundario termina con 127 al buscar `=oreutils`. Por tanto,
el offset TLS era un defecto de ABI real y ya está corregido, pero **no se demostró que causara la
entrada jemalloc en cero** descrita en §620. El siguiente diagnóstico debe inspeccionar el
`tcache_bin_t` del tamaño 8 que entrega ese puntero y la ruta que llena su run.

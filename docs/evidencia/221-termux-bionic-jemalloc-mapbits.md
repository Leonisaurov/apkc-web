# §620 — Termux devuelve un bloque que Bionic marca como libre

**Fecha:** 2026-12-06. **ABI:** Android Bionic API 26, AArch64. **Fixtures:** APK Termux 0.118.3
ARM64, SHA-256 `72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`; `libc.so` del
perfil API 26, SHA-256 `dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`.

## Medición

La reproducción de `TestTermuxAPKIniciaYEnlazaSuServicio` confirma que Bash llama `malloc(6)` y
recibe `0x72c27870`. El puntero está cubierto por la región invitada `0x72c10000+0x1f0000`. Más
tarde, el mismo proceso Bash entrega esa dirección a `free` desde el retorno `0x40062700`; Bionic
aborta con código 134 antes de recibir entrada PTY. La llamada corresponde a un campo del objeto
`0x72c0de40`.

Con los globales de jemalloc de esa misma libc (`map_bias=13`, `chunk_npages=512`, `chunksize=2 MiB`),
la entrada consultada para la página `0x27` está en `0x72c00148`. Su valor es cero tanto justo al
volver de `malloc` como al entrar a `free`; por eso `arena_dalloc` observa el bloque como no
asignado. La traza tampoco vio una escritura invitada a esa entrada durante la vida observada del
proceso. Las inicializaciones visibles solo tocaron las primeras entradas de mapa del chunk. Esto
localiza el fallo en el estado del allocator o del hilo que consume, pero **no demuestra por qué**
jemalloc no marcó la página. §621 encuentra y corrige un desplazamiento real de 16 bytes en
TPIDR_EL0; aún no se demostró que explique este mapbit cero.

El test sigue rojo con `Invalid address 0x72c27870 passed to free: value not allocated`. El Bash
secundario también busca `=oreutils` y termina con 127. Crear `TerminalSession` no equivale a tener
una shell interactiva; no se ejecutó una orden por PTY.

## Contraste con la fuente de jemalloc

Como contraste de código fuente para la rama AOSP API 26, se leyó
`platform/external/jemalloc`, tag `android-8.0.0_r1` (no se comprobó que el `libc.so` del fixture
sea byte por byte un build de ese tag):
`arena_bitselm_get_mutable` indexa `map_bits[pageind-map_bias]`; `arena_run_split_small` recorre
cada página del run y `arena_mapbits_small_set` escribe `CHUNK_MAP_ALLOCATED`. Por tanto, para una
asignación pequeña situada en la página `0x27`, que jemalloc vea cero en la entrada consultada no es
el estado esperado de un run asignado. La revisión confirma la interpretación del mapbit, pero no
explica por qué falta la escritura; no justifica aún un cambio de TLS ni de la CPU.

La fuente fijada se puede consultar en:

- `https://android.googlesource.com/platform/external/jemalloc/+/refs/tags/android-8.0.0_r1/include/jemalloc/internal/arena.h`
- `https://android.googlesource.com/platform/external/jemalloc/+/refs/tags/android-8.0.0_r1/src/arena.c`

La repetición limpia de la prueba de integración en este checkout vuelve a dar 134 en el mismo
`free`; `go test ./nativearm64` pasa. El siguiente diagnóstico debe registrar la dirección y el PC
de las escrituras invitadas a la tabla del chunk durante `je_malloc` y compararlas con el bucle de
`arena_run_split_small`.

## Reproducción

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
GOFLAGS=-buildvcs=false go test -count=1 ./nativearm64
```

La lectura directa del mapa se obtuvo con instrumentación temporal de `Memory.Write`/`WriteUint` y
de las entradas/salidas de `malloc`/`free`; esa instrumentación se retiró y no forma parte del
runtime ni añade trabajo por instrucción. El caso sigue pendiente junto con el estado completo de
`__libc_init_main_thread`, la semántica del heap y la búsqueda de `=oreutils`.

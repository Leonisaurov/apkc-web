# §622 — El puntero inválido salió del tcache de jemalloc

**Fecha:** 2026-12-06. **ABI:** Android Bionic API 26, AArch64. **Fixture:** Termux 0.118.3 ARM64
y `libc.so` del perfil API 26. El SHA-256 de ambos está registrado en [§620](221-termux-bionic-jemalloc-mapbits.md).

## Medición

Una traza temporal del proceso Bash de la APK real siguió el estado Bionic desde la clave pthread
hasta el bin jemalloc. `pthread_key_data_t` en `pthread_internal_t+0xe0` contiene secuencia `1` y
apunta a `0x7320d000`. En el wrapper TSD, el estado nominal está en `0x7320d008` y el campo
`tsd.tcache` en `0x7320d010` apunta a `0x7260d000`.

La estructura AOSP `tcache_t` coloca el primer `tcache_bin_t` en `root+0x28`. Para el bin de 8 bytes,
la traza lee `ncached=4` en `0x7260d038` y `avail=0x7260d608` en `0x7260d040`. El refill escribe
`0x72c27870` en `avail - 4*8 = 0x7260d5e8`; `malloc(6)` lo lee del mismo slot y decrementa el
contador de 4 a 3. Esto confirma que la llamada obtuvo el objeto desde el tcache de 8 bytes, cuya
lista acababa de rellenar jemalloc.

En ese mismo `Memory` de Bash, la consulta de `free()` a la entrada de mapbits `0x72c00148` lee cero,
igual que en §620. La traza del encabezado de chunk no observó una escritura a esa entrada. Por tanto,
el hallazgo acota la investigación: el puntero no se originó en una lectura accidental de la pila ni
en un retorno directo del run durante esa llamada; llegó por el tcache después de un refill. Una
segunda traza guardó el PC, opcode y palabra de la instrucción local de `CPU.step`, en vez de leer el
PC mutable al escribir. El orden de carga sitúa `libc.so` en `0x50018000` (después de
`libandroid-support.so` en `0x50000000`), así que el PC `0x50099958` corresponde al offset ELF
`0x81958`, no `0x99958`. `readelf -sW` lo identifica como `je_arena_tcache_fill_small+0x104`; la
instrucción `STR X23, [X8, X26, LSL #3]` almacena `X23=0x72c27870` en el slot `0x7260d5e8`. El
`BL` de fallback en `0x8193c` apunta a `arena_bin_malloc_hard`, pero esa llamada no aparece en la
traza dinámica: el refill salta esa ruta, ejecuta la búsqueda `RBIT`/`CLZ` sobre el bitmap del run
y llega al `STR` desde ese ciclo. Por tanto, no hay evidencia de que `arena_bin_malloc_hard` haya
entregado este objeto. La captura ampliada es
`/workspace/.cache/apkc-env/tmp/termux-arena-hard-window-fixed-20261206.log`; contiene el PC del
fallback dentro de su ventana y no registra `0x5009993c` ni `0x50099940`.

La captura abarcó las escrituras invitadas a la entrada de mapbits `0x72c00148` durante esa vida de
Bash y no encontró ninguna. Esto confirma dónde se añade el puntero al tcache y descarta que, en
esta ejecución, el origen sea el fallback `arena_bin_malloc_hard`. El defecto sigue abierto entre
la selección/estado del run y la ejecución ARM64 que procesa su bitmap; tampoco explica todavía por
qué `free()` consulta cero en mapbits.

Una traza temporal sincronizada con los stores mostró la discrepancia en el chunk `0x72c00000`. En
una operación previa, `arena_bin_malloc_hard+0x700` (PC `0x5009a2c8`) escribe mapbits en
`0x72c00078`, `0x72c00080` y `0x72c00088`, pero no en `0x72c00148`. Con `map_bias=13`, esas tres
primeras entradas corresponden a páginas 13–15; el refill posterior calcula la dirección
`0x72c27870` con
índice de página `0x27` (página 39): la instrucción `0x50099a04` calcula ese índice y
`0x50099a08` lo desplaza 12 bits para formar el puntero. La captura completa está en
`/workspace/.cache/apkc-env/tmp/termux-mapbits-insn-20261206.log`. El siguiente paso es rastrear
de dónde obtiene ese camino el índice/página 39 y enlazarlo con el mapa del chunk, para averiguar
por qué se usa sin esa entrada.

La integración se repitió con la APK real. `TestTermuxAPKIniciaYEnlazaSuServicio` continúa fallando:
`login` termina con 134 en `free(0x72c27870)` antes de recibir input PTY y el Bash secundario termina
127 al buscar `=oreutils`. La ejecución sigue sin ser interactiva.

La instrumentación de `Memory.Read`/`Memory.Write` y el PC por instrucción fueron temporales y se
retiraron; no forman parte del runtime ni añaden coste. La captura con PC/opcode fue
`/workspace/.cache/apkc-env/tmp/termux-cpu-store-libs-20261206.log`; la captura anterior del tcache
está en `termux-tcache-root-20261206.log`.

## Reproducción de la integración

Desde la raíz del repositorio:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
GOFLAGS=-buildvcs=false go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
```

Contexto: [§620](221-termux-bionic-jemalloc-mapbits.md) para el mapbit y
[§621](222-termux-bionic-tls-slot-offset.md) para la corrección TLS independiente.

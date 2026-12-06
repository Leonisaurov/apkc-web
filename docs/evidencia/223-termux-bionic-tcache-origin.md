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
en un retorno directo del run durante esa llamada; llegó por el tcache después de un refill. **Aún no
se conoce por qué el refill produjo un puntero cuyo mapbit está libre.** La traza no registra el PC
de forma fiable porque varios contextos CPU comparten `Memory`; no se atribuye el defecto a una
instrucción concreta.

La integración se repitió con la APK real. `TestTermuxAPKIniciaYEnlazaSuServicio` continúa fallando:
`login` termina con 134 en `free(0x72c27870)` antes de recibir input PTY y el Bash secundario termina
127 al buscar `=oreutils`. La ejecución sigue sin ser interactiva.

La instrumentación de `Memory.Read`/`Memory.Write` fue temporal y se retiró; no forma parte de Go ni
añade coste al runtime. El registro local que contiene los accesos fue
`termux-tcache-root-20261206.log`, junto con la captura amplia del encabezado del chunk.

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

La siguiente medición debe seguir la creación del run dentro de `arena_tcache_fill_small` y comprobar
qué direcciones modifica `arena_run_split_small` antes de que la asignación entre al bin. Véanse
[§620](221-termux-bionic-jemalloc-mapbits.md) para el mapbit y [§621](222-termux-bionic-tls-slot-offset.md)
para la corrección TLS independiente.

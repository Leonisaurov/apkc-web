# §623 — MNEG desplazaba el run de jemalloc

**Fecha:** 2026-12-06. **ABI:** Android Bionic API 26, AArch64. **Fixtures:** Termux 0.118.3
ARM64 y libc.so API 26 registrados en [§620](221-termux-bionic-jemalloc-mapbits.md).

## Causa

La traza de §622 mostraba que arena_dalloc_bin_locked_impl liberaba 0x72c0e1d0 en el chunk
0x72c00000, leía mapbits 0x2061 para la página 14 y después escribía el contador/bitmap del run
en 0x72c019ec/0x72c01a10. El campo run empezaba en 0x72c019e8, que corresponde a la metadata
de la página 39, no a la página 13.

En jemalloc API 26, el mapbit 0x2061 da runind=1; por tanto rpages_ind=14-1=13. La libc fija
map_bias=13, map_misc_offset=0x1010 y sizeof(arena_chunk_map_misc_t)=0x60. La dirección correcta
de arena_miscelm_get_mutable(chunk, 13) es
0x72c00000+0x1010+(13-13)*0x60 = 0x72c01010.

El código ARM64 de arena_dalloc_bin_locked_impl usa MNEG X11,X9,X12 en PC 0x5009ba90
(offset ELF 0x83a90) para restar 13*0x60. El intérprete Go reconocía el patrón de multiplicación,
pero cuando el acumulador codificado era XZR omitía la resta y devolvía +0x4e0 en vez de -0x4e0.
La suma siguiente convertía la dirección correcta 0x72c01010 en 0x72c019d0; el run resultante
era 0x72c019e8. Así, jemalloc asociaba el puntero de la página 14 con metadata de la página 39
y el refill posterior entregaba 0x72c27870, que free() rechazaba.

Se corrigió el alias MNEG en apkc/nativearm64/cpu.go: con el bit subtract activo y acumulador
XZR/WZR, el resultado ahora es 0 - (left * right) con el ancho de 32 o 64 bits. Se añadieron
casos ARM64 MNEG W y MNEG X a TestAArch64MultiplyAccumulateAndMulAlias.

## Verificación

Pasan en Go nativo y Go/WASM/Node tanto el test de instrucción como la prueba de integración de la
APK Termux. La prueba de Termux verifica que Bash recibe printf por la PTY, publica su resultado
y permanece vivo tras el comando. El Bash secundario aún registra salida 127 al buscar =oreutils;
ese problema es independiente de la asociación de metadata corregida. Chromium/Studio todavía no
conecta esta PTY a la interfaz.

Comandos ejecutados en ambos targets desde apkc/:

    GOFLAGS=-buildvcs=false go test -count=1 -run '^(TestAArch64MultiplyAccumulateAndMulAlias|TestTermuxAPKIniciaYEnlazaSuServicio)$' ./nativearm64 .
    GOOS=js GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-buildvcs=false go test -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 -run '^(TestAArch64MultiplyAccumulateAndMulAlias|TestTermuxAPKIniciaYEnlazaSuServicio)$' ./nativearm64 .

La suite completa de apkc/nativearm64 pasa en Go nativo y WASM/Node. El build de producción
GOOS=js/GOARCH=wasm también pasa: 24.190.991 bytes, SHA-256
7dfa689163e3e239c822194773391e0d4d5b47839cd506de9ad89ba38fe8fc5d.

La fuente AOSP usada para contrastar el cálculo es platform/external/jemalloc, tag
android-8.0.0_r1: arena_dalloc_bin_locked_impl, arena_miscelm_get_mutable y las constantes
map_bias/map_misc_offset. La prueba real confirma la ruta del fallo en este fixture; no prueba
la ejecución de cualquier APK ARM64 ni el soporte general de señales, termios, linker64 o UI.

Contexto: [§620](221-termux-bionic-jemalloc-mapbits.md), [§621](222-termux-bionic-tls-slot-offset.md)
y [§622](223-termux-bionic-tcache-origin.md).

# §598 — El CPU Go ejecuta funciones reales de Bionic desde un `.so`

Se incorporó una fixture local de Android SDK Build Tools 34:
`renderscript/lib/intermediates/arm64-v8a/libc.so`, un ELF64/AArch64 `ET_DYN` de Android API 26,
1.135.488 bytes, SHA-256
`dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`. No se añade al repositorio.
El loader Go aplica sus 1.848 relocaciones (`1313 RELATIVE`, `37 GLOB_DAT`, `479 JUMP_SLOT` y
`19 ABS64`), conserva 1.313 exports dinámicos y valida la versión por defecto `strlen@@LIBC`.
Los cinco imports versionados de `libdl.so` reciben direcciones guest inertes; no se ejecuta código
de esos imports.

Con el `.so` cargado en memoria guest, el CPU ARM64 Go ejecuta sus funciones reales:

- `strlen("bionic-go")` devuelve `9` en 20 instrucciones.
- `strcmp` devuelve `0` para cadenas iguales y `-16` para el par de cadenas distinto medido.
- `strcpy` copia los 10 bytes de `bionic-go\0` y devuelve la dirección guest de destino.

La traza encontró dos defectos del CPU durante la prueba: faltaban `REV`/`REV16`/`REV32` y `CLZ`,
y `ANDS`/`BICS` usaba `~Rn & Operand` en vez de `Rn & Operand`. Se añadieron instrucciones y
regresiones específicas; el resultado se comprobó contra estas funciones Bionic reales, no solo con
fixtures ARM64 sintéticas.

La suite completa `nativearm64` pasa en Go nativo y WASM/Node con estas cuatro fixtures externas:
AndroidX `libandroidx.graphics.path.so`, Termux `libtermux.so`, Termux `bin/update-alternatives` y
este `libc.so`. Comandos:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
go test -C apkc ./nativearm64 -count=1
```

La misma suite bajo Go/WASM/Node pasó con idénticas variables y:
`GOOS=js GOARCH=wasm go test -C apkc -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1`.
WASM de producción, compilado desde `apkc/`: 22.890.601 bytes, SHA-256
`26193b4cdd793be201849fc5735426a82df192e92366665d68b233c51eea60b8`, gzip `-n -9` 5.583.344
bytes.

Esto ejecuta tres rutinas autocontenidas de una libc Android ARM64. El runner de procesos todavía
rechaza `PT_INTERP`; no inicia `/system/bin/linker64`, no carga el grafo real `DT_NEEDED`, no llama
syscalls del sistema y no inicializa TLS, constructores ni estado de proceso. No equivale a ejecutar
`update-alternatives`, una app Android o todas las funciones de Bionic. Siguiente: integrar la carga
de `linker64`/`libc.so` en el proceso guest y avanzar por imports Bionic y syscalls reales.

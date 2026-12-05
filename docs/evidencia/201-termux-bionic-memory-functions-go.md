# §600 — La CPU Go ejecuta primitivas de memoria Bionic ARM64 reales

Se reutiliza la `libc.so` Android ARM64/API 26 de Build Tools 34 medida en §598: 1.135.488 bytes,
SHA-256 `dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`. `LoadAtVersioned`
la mapea a memoria guest, aplica sus 1.848 relocaciones y conserva 1.313 exports versionados. La
prueba ejecuta desde esa imagen real `strlen`, `strcmp`, `strcpy`, `memcpy`, `memmove`, `memset` y
`memcmp`; los buffers de entrada/salida viven en memoria guest Go. Se comprueba la copia de 34 bytes,
un movimiento solapado hacia delante, 16 bytes con patrón `0xa5` y comparaciones iguales/distintas.
El `memcmp` desigual devuelve `-64`; la ABI solo exige signo negativo.

La primera ejecución reveló que `PRFM [Xn, #imm]` caía en el decodificador de cargas y se interpretaba
como una carga sign-extending inválida. Ahora todos los addressing modes de `PRFM` se consumen como
hints sin efecto sobre la memoria, conforme a la ISA. No se añade una ruta rápida Go para las
funciones: el CPU ejecuta los bytes AArch64 de Bionic.

Comprobación dirigida:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  go test -C apkc ./nativearm64 -run '^TestLoadRealAndroidBionicLibcVersions$' -count=1 -v
```

También pasan las suites `nativearm64` completas, nativa y `GOOS=js GOARCH=wasm` bajo Node, con las
fixtures reales AndroidX, `libtermux.so`, `update-alternatives` y la libc del SDK. El build de
producción WASM mide 22.901.072 bytes, SHA-256
`c78ac081423bae11393936d20e70acfa58d34c93d82c9cb237d0d0ccc6f84d25`; gzip `-n -9`: 5.586.611 bytes.

Esto amplía la ejecución de funciones Bionic autocontenidas, no la ejecución de procesos Android.
El PIE `update-alternatives` aún no arranca: siguen pendientes el grafo `DT_NEEDED`, `PT_INTERP`,
`libdl` con semántica real, TLS/constructores, syscall ABI más amplia, `fork`/`waitpid`/`execvp` y la
integración con el `Runtime.exec` y la PTY de Termux. Android 26 del SDK tampoco representa todas las
versiones Bionic del dispositivo. Siguiente: linker de proceso Go que cargue y resuelva proveedores
reales por SONAME/versión y produzca un diagnóstico exacto para cada dependencia no disponible.

# §594 — El ejecutable real de Termux es un PIE AArch64 con linker Android

La prueba extrae `bin/update-alternatives` desde el ZIP que devuelve el JNI `getZip()` de
`libtermux-bootstrap.so` ARM64 dentro de la APK Termux 0.118.3. El test lo compara con la fixture
fijada de 42.480 bytes y SHA-256
`48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`; para inspección se puede
exportar con `APKC_TERMUX_UPDATE_ALTERNATIVES_OUT`.

`readelf` identifica ELF64 little-endian, `EM_AARCH64`, `ET_DYN` (PIE) y entry `0x5b50`; los 11
program headers incluyen `PT_INTERP=/system/bin/linker64`. El PIE ocupa segmentos `PT_LOAD` entre
`0x0` y `0xd678`. `PT_DYNAMIC` pide solo `libc.so`, `RUNPATH=/data/data/com.termux/files/usr/lib`
y `BIND_NOW`. `.rela.dyn` tiene 24 relocaciones, incluidas 20 `R_AARCH64_RELATIVE` y cuatro
`R_AARCH64_GLOB_DAT`; `.rela.plt` tiene 60 `R_AARCH64_JUMP_SLOT`. La tabla es RELA, no RELR ni
APS2. Entre sus imports libc están `stdout`, `stderr`, `printf`, `fork`, `waitpid` y `execvp`.

Comandos, desde la raíz de `termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_UPDATE_ALTERNATIVES_OUT=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
go test -C apkc . -run '^TestTermuxBootstrapDSOExportaSuZIPPorJNI$' -count=1 -v
sha256sum /workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
readelf -h -l -d -r /workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
```

La extracción por DEX → JNI → ARM64 → Go devuelve el ZIP original de 29.388.903 bytes con 3.490
entradas. El test focal pasó y `readelf` informó las propiedades anteriores. Esta medición cambia
el siguiente objetivo: el ejecutable real es un PIE `ET_DYN` que requiere el linker64 invitado;
probar un `ET_EXEC` estático no ejercitaría la ruta que bloquea Termux. En §595 se añadió el primer
runner para un PIE estático autocontenido, con `argv/envp/auxv` y syscalls Go `write`/`exit`; este
ELF real sigue rechazado por su `PT_INTERP`. Ejecutarlo aún requiere el linker invitado y suficiente
Bionic. Las funciones `fork`, `waitpid` y `execvp` muestran además que el postinst completo dependerá
de procesos hijos, fuera de ese fixture acotado.

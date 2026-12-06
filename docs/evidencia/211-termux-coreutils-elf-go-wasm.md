# §610 — Termux completa el segundo stage ejecutando coreutils ARM64 en Go/WASM

**Fecha:** 2026-12-05. **Artefacto:** APK oficial Termux v0.118.3 ARM64, SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`. **Perfil:** Android
API 26 arm64-v8a con una sola biblioteca, `libc.so`; no es una imagen de sistema completa.

## Resultado

La prueba `TestTermuxAPKIniciaYEnlazaSuServicio` abre la APK, enlaza `TermuxService` con la
Activity y ahora encuentra una `TerminalSession` (FD 64, PID invitado 1000). El bootstrap de
segunda etapa termina con código 0 después de ejecutar `update-alternatives --install`, `mkdir`,
`rm` y `cp` como ELFs ARM64 invitados enlazados con la libc Bionic real del perfil. La salida
registra `The termux bootstrap second stage completed successfully`.

El PIE `update-alternatives` ejecuta 142.768 instrucciones; `mkdir`, 5.146; `rm`, 42.886; y
`cp`, 39.329. `cp -a` copia a la ROM privada el DSO real `libtermux-exec-direct-ld-preload.so`:
53.432 bytes, modo `0644`, SHA-256 `d5b6b3c481f3a818487ed18d6ae2defaade2b1164b699f023a0a54eb9a717353`.
La prueba anterior exigía que `cp` fuera el applet Go; se actualizó para verificar que el ELF
invitado complete la misma operación y deje los mismos bytes y modo.

La ejecución real del asignador Bionic pidió una reserva anónima de 4 GiB. `Memory.Reserve`
modela esa dirección virtual sin reservar 4 GiB del hospedador: materializa páginas de 4 KiB al
escribir, limita la memoria residente sparse a 256 MiB por proceso, admite rangos de usuario
AArch64 de 48 bits y libera páginas al hacer `munmap`. La prueba lee cero antes de escribir en el
último page, verifica una escritura en esa dirección y confirma que `munmap` libera la página.

Los ELFs observados también motivaron soporte acotado para `O_PATH`, `O_LARGEFILE`, rutas relativas
a `dirfd`, `fchdir`, `ioctl(TCGETS)` con `ENOTTY` en streams no terminales, identidad UID/GID
consistente con `auxv`, `gettimeofday`, `fadvise64`, `rt_sigprocmask`, `fchmod` y la forma de
descriptor de `utimensat`. El emulador admite las conversiones ARM64 de punto flotante usadas por
`cp` y los alias de puntero de heap que consulta Bionic. `fchmod` cambia metadata de la ROM privada;
`utimensat(fd, NULL, ...)` conserva tiempos durante el proceso, pero la ROM todavía no persiste
tiempos entre procesos.

Una corrida completa de `go test ./nativearm64` pasó después de corregir una regresión detectada en
`GetObjectArrayElement`: si un array conoce la clase runtime de su elemento, esa clase prevalece
sobre la clase genérica informada por el objeto host.

## Reproducción y comprobaciones

Desde `/workspace/.cache/apkc-web/worktrees/termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
cd apkc
go test -count=1 ./nativearm64
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip \
go test -count=1 -run '^TestTermuxAPKIniciaYEnlazaSuServicio$' -v .
```

En Go/WASM con Node, pasó el mismo test de APK y los focos de memoria sparse, `mmap`, `fchmod`,
`utimensat` y asignabilidad JNI. La corrida del test de APK tomó 7,3 s; nativa tomó 1,9 s. Se
ejecutaron como `GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec"`
con las mismas variables de fixture. La VFS y el test compartido de Activity se materializan desde
`studio/apkc-emulador/` hacia `apkc/`.

## Límites medidos

- El `TerminalSession` existe, pero el proceso `login` de la shell termina en 127: la shell AST Go
  todavía carece de redirecciones y de los builtins `test`, `break`, `command` y `exec` que usa el
  script de login. La segunda etapa del bootstrap sí termina.
- Esto no conecta el DOM/Chromium a la PTY de la Activity, no ejecuta `execve` ni procesos hijos y
  no prueba la carga directa del DSO `libtermux-exec` copiado.
- `mmap` file-backed, `dlopen`/`dlsym`, el linker Android, constructores generales, TLS amplio,
  señales, `termios` completo, otras ABI, una imagen Android completa y ART siguen pendientes.
- El resultado solo cubre la APK fijada, ARM64 y el perfil API 26 con una libc. No acredita
  compatibilidad general de Termux, otras aplicaciones, Godot ni Compose.

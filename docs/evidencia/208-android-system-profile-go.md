# §607 — Perfil Android Go separado de la ROM privada

`nativearm64` incorpora `AndroidGuestSystemProfile`, un proveedor Go inmutable de bibliotecas ELF
seleccionadas por nivel API y ABI. Valida API 21..100, la ABI `arm64-v8a`, el tipo `ET_DYN`, la
identidad ELF AArch64, el `SONAME` y los límites de cantidad/tamaño; copia las entradas y devuelve
copias al abrirlas. El linker consulta el perfil antes de los caminos de la app para los SONAME de
sistema y falla con la identidad del perfil cuando falta una biblioteca. Los `DT_NEEDED` de la app
siguen viniendo de su VFS. Si el perfil trae `libdl.so`, tiene prioridad sobre la implementación Go
acotada; sin ella se conserva ese provider.

La máquina Dalvik conserva un perfil opcional y sus rutas `Runtime.exec`/`ProcessBuilder.start` y
`Termux JNI.createSubprocess` lo pasan a las opciones del linker cuando se configura. Así los bytes
del sistema no se escriben en la ROM privada de la app.

La verificación usa Termux 0.118.3 y el PIE ARM64 real `update-alternatives` (SHA-256
`48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`), con `libc.so` Bionic del SDK
Build Tools 34 (Android API 26, SHA-256
`dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`). El shell Go enlaza la libc
desde el perfil en memoria, ejecuta 39.634 instrucciones ARM64 y devuelve los 2.429 bytes de ayuda
con salida 0. La VFS de prueba contiene una libc falsa en el RUNPATH de Termux: el linker la ignora y
no la muta. La misma prueba DEX/JNI/PTy de §606 ejecuta `--help` y `--install` con este perfil;
comprueba 94 bytes de estado, 290 de log, el enlace `editor` y `waitFor=7`, y verifica que
`<usr>/lib/libc.so` no existe en la ROM privada.

## Verificación

Go nativo, desde la raíz del fork `apkc/`:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/.cache/apkc-web/worktrees/termux-final/apkc
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
go test ./nativearm64 -count=1
GOFLAGS=-buildvcs=false go test -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' -count=1 .
```

Go/WASM/Node:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/.cache/apkc-web/worktrees/termux-final/apkc
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1
GOFLAGS=-buildvcs=false GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' -count=1 .
```

Build de producción Go/WASM:

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o /workspace/.cache/apkc-web/artifacts/apkc-termux-system-profile.wasm .
gzip -n -9 -c /workspace/.cache/apkc-web/artifacts/apkc-termux-system-profile.wasm > /workspace/.cache/apkc-web/artifacts/apkc-termux-system-profile.wasm.gz
```

Las dos pruebas focales pasan en las cuatro combinaciones anteriores. También pasa en Go nativo
`TestTermuxAPKIniciaYEnlazaSuServicio` con el perfil sin configurar: el fallback Go conserva el
bootstrap medido. El build de producción Go/WASM mide 22.848.100 bytes, SHA-256
`3dd781ed6e12d488b6198555b13cf8af58894bbbc1df7f20fe34a4316e089613`; gzip `-n -9` mide 5.574.193
bytes, SHA-256 `1f79194a6a8b6b58b84ff8ccff68a2ab12102318f1b662145abcff3d13143277`.

## Límite

El test carga el perfil desde la fixture SDK del hospedador y lo entrega en memoria Go; el linker no
lee el filesystem del host ni copia `libc.so` a la ROM. Todavía no hay un paquete de perfil
seleccionado ni provisión automática de sus bytes al cliente WASM. La fixture de Bionic es API 26,
mientras el preview Java anuncia API 35; esta prueba mide solo el PIE y los símbolos que usa, no la
compatibilidad general de una imagen API 26 con API 35. El perfil no incorpora `libm` ni las demás
DSO del sistema, y `libdl` sigue con funciones Go que fallan cerradas cuando se invocan. No se
ejecuta linker64, `TermuxActivity`, constructores generales ni una instalación completa del
bootstrap. Continúan pendientes stdin del ELF, orden intercalado de stdout/stderr, procesos hijos,
`mmap` file-backed, señales y `termios`.

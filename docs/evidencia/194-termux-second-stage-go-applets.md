# §593 — Termux completa la segunda etapa con applets Go acotados

La prueba procesa la APK ARM64 oficial Termux 0.118.3 (35.106.607 bytes, SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`). El DEX real supera
HiddenApiBypass, inicia y enlaza `TermuxService`, entrega el binder a `TermuxActivity` y el backend
Go ejecuta el script bootstrap de segunda etapa extraído por JNI de `libtermux-bootstrap.so` a la
ROM invitada. Ese ZIP contiene 3.490 entradas/29.388.903 bytes; el script bootstrap tiene 17.225
bytes, 230 sentencias y 1.540 nodos.

El script ejecuta `id -u`, el enlace simbólico, la tubería `dpkg --version | head | sed`, el glob
ROM, `chmod u+x` y los scripts postinst reales de `nano` y `termux-exec`. `nano.postinst` invoca el
ELF ARM64 real `bin/update-alternatives` con:

```text
--install /data/data/com.termux/files/usr/bin/editor editor /data/data/com.termux/files/usr/bin/nano 20
```

La ROM implementa esta única operación con Go: crea `usr/bin/editor` →
`usr/etc/alternatives/editor` → `usr/bin/nano` y la ficha `usr/var/lib/dpkg/alternatives/editor`.
El postinst de `termux-exec` también llega a `mkdir -p`, `rm -f` y `cp -a`; Go modela esas
operaciones dentro de la ROM del paquete. La copia conserva exactamente el modo `0644` y los
53.432 bytes del DSO `libtermux-exec-direct-ld-preload.so`: SHA-256
`d5b6b3c481f3a818487ed18d6ae2defaade2b1164b699f023a0a54eb9a717353`. El DSO queda en la ROM; no se
carga ni se ejecuta.

La salida estándar contiene `The termux bootstrap second stage completed successfully`, el estado
es 0, el directorio `usr` permanece y `usr-staging` ya no existe. El `getprop` modelado devuelve API
35; el único pseudoarchivo `/proc/self/attr/current` devuelve explícitamente el contexto SELinux
vacío. Por eso Termux informa `se_process_context_available: false` y
`system_linker_exec_enabled: false`. Completar este script no demuestra que Termux quede listo como
terminal: no se ejecuta el ELF `update-alternatives`, no se ejecuta el preload DSO, no hay runner
ELF general y la PTY no está conectada al DOM.

Comandos, desde la raíz de `termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
go test -C apkc ./nativearm64 -count=1
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
go test -C apkc -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1
sh tools/materializar-emulador.sh "$PWD" "$PWD/studio/apkc-emulador"
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
go test -C apkc . -run 'TestTermuxAPKIniciaYEnlazaSuServicio|TestTermuxBootstrapDSOExportaSuZIPPorJNI|TestFilesystemVirtualDalvik(MkdirRemoveCopy|InstalaAlternativa|AlternativeValidationAndLimits)' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go -C apkc build -buildvcs=false -o /tmp/apkc-termux-second-stage.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" shim/wasm_exec.js
node shim/navegador-sim.js \
  --montar /workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk:/termux.apk \
  /tmp/apkc-termux-second-stage.wasm preview --sin-ejecutar /termux.apk
```

Resultado: suite `nativearm64` Go nativo con las DSO AndroidX/Termux inyectadas, `nativearm64`
Go/WASM/Node y los tests focales Go del paquete `apkc` pasan. El segundo stage se comprueba con la
APK real en Go nativo. No se ejecutó Chromium ni una instalación Android/ART; la vista de
`TermuxActivity` sigue siendo un modelo de 13 nodos. Los comandos Go cubren exactamente las
operaciones medidas, no Bash ni `update-alternatives` completos. El build de producción WASM mide
22.820.052 bytes (gzip `-n -9`: 5.570.856), SHA-256
`5db7db1f39fc2f16102692d3bc28885702d6a7eaa9038a8ed57c2948b4fbe236`. En este Cloud, el sello VCS
por defecto de Go intenta `git status --porcelain` desde `/workspace`, que no es el checkout; por
eso el build reproducible usa `-buildvcs=false`. Este flag solo omite metadatos Git del binario.

El mismo binario de producción también se ejecutó en `shim/navegador-sim.js`, montando la APK
oficial en el sistema de archivos simulado:

```sh
node shim/navegador-sim.js \
  --montar /workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk:/termux.apk \
  /tmp/apkc-termux-final.wasm preview --sin-ejecutar /termux.apk
```

La salida JSON devolvió `contractVersion: 2`, `com.termux` 0.118.3, `activity_termux.xml`, 13 nodos
y el inventario de `libtermux-bootstrap.so` (29.392.992 bytes) y `libtermux.so` (9.008 bytes), con
cabecera/ABI y dependencias/símbolos JNI visibles. Esta prueba de navegador no interpreta el DEX ni
ejecuta las `.so`; su respuesta incluye el aviso `nativos-no-ejecutados`.

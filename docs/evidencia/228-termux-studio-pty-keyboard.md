# §627 — Termux recibe teclado desde la terminal flotante de Studio

**Medición:** 2026-12-06. La APK oficial Termux 0.118.3 ARM64 (`72fdb596…`) arranca con el perfil
Android API 26 en Go/WASM dentro de Chromium. Esta medición extiende §626, que solo enviaba líneas
desde el formulario.

## Correcciones

`java.io.File` se consulta durante `onCreate`, incluso desde actividades auxiliares que todavía no
inflaron un layout. Antes de esta corrección, `apkPackage` aún estaba vacío y `baseDatosPrivados()`
usaba el primer descriptor DEX como paquete. Para Termux eso clasificaba
`/data/data/com.termux/files/home/.termux/termux.properties` como almacenamiento externo y el panel
ofrecía un helper falso para `READ_EXTERNAL_STORAGE`. El contexto de la APK ahora fija el paquete del
manifiesto antes de `onCreate` y lo conserva al navegar, recrear actividades y avanzar en la sesión.
La regresión `TestTermuxPrivateFilesDoNotRaiseStorageHelper` abre la APK real y exige que esos
ficheros privados no creen el helper.

El campo Terminal ahora transmite entrada de teclado a la PTY: texto UTF-8, IME y pegado; Enter,
Backspace, Tab, Escape, flechas, Home/End, Delete, PageUp/PageDown y F1–F12; Ctrl+A–Z y Alt+tecla.
La cola agrupa bytes durante 20 ms, serializa llamadas Go/WASM, admite hasta 64 KiB pendientes y
restaura el foco cuando la respuesta repinta la vista. Al iniciar otra APK/build se descarta la
entrada pendiente, y las respuestas de una sesión anterior no repintan el emulador nuevo. El
formulario **Enviar línea** sigue disponible. En el inspector flotante, solo la pestaña Terminal y
sus controles recuperan los clics; el resto sigue dejando pulsar el canvas que queda debajo.

## Verificación

- La prueba Go focal sobre la APK Termux oficial pasó: `TestTermuxPrivateFilesDoNotRaiseStorageHelper`
  (`go test -run '^TestTermuxPrivateFilesDoNotRaiseStorageHelper$' -count=1 .`, 2,044 s).
- `sh tools/materializar-emulador.sh` sincronizó los 50 ficheros `preview*.go` y confirmó cada copia
  con `cmp`. El build de producción Go/WASM pasó: `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build
  -buildvcs=false`; 24.216.513 bytes, SHA-256
  `ca8bbf4abe3baba37ca1d20b7e805a408c7a77bece5687b810b2ef4c885e774d`.
- `node --check previa-panel.js`, `node --check prueba-pestana.js`, `node --check permisos.js` y
  `node prueba.js` pasaron (`prueba: todo en orden`).
- `node prueba-pestana.js` con Chromium, el perfil API 26 y la APK Termux oficial pasó **278
  comprobaciones, cero fallos**. La ejecución reportó `solicitudesPermisos=[]`, cargó
  `libtermux-bootstrap.so` (29.392.992 bytes) e inició una PTY conectada fd 64/pid 1000 con Bash
  activo, 42 filas × 49 columnas. CDP hizo clic en el campo visible del inspector flotante, insertó
  `echo APKC_TERMUX_BROWSER_PTY_OK` y pulsó Enter; Bash devolvió el marcador, la PTY siguió viva y
  el foco permaneció en el campo después del repintado.

## Frontera

Esto prueba la ruta real de entrada al proceso Bash de Termux en Chromium, no un terminal completo.
La salida sigue siendo texto, sin parser VT/ANSI ni selección/cursor; faltan edición de línea
completa, resize con `SIGWINCH`, señales y `termios` general. El perfil API 26 solo trae `libc.so`;
el linker, otras ABI, apps Godot y `.so` arbitrarias siguen siendo trabajo pendiente.

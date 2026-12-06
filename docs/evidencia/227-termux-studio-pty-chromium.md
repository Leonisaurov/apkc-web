# §626 — Studio inicia Termux real en una sesión Go/WASM y escribe por PTY desde Chromium

**Fecha:** 2026-12-06. **APK:** Termux oficial 0.118.3 ARM64, SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`. **Perfil:** Android API 26
con `libc.so`. **Entorno:** Chromium headless, Go/WASM, OPFS aislado.

## Hueco y cambio

La vista previa inicial corría en una instancia Go/WASM de una sola orden y la cerraba al publicar el
modelo. Por eso la ficha Termux podía cargar `libtermux-bootstrap.so`, pero el panel Terminal recibía
`terminales=[]`: no había un proceso vivo al que enviar bytes.

Studio ofrece ahora **Iniciar sesión interactiva** en las dos superficies Terminal. El botón manda
`preview --sesion <id>`; el hospedador crea la instancia persistente Go/WASM desde el APK, ROM y perfil
Android del preview vigente. La sesión Go ejecuta el ciclo de Termux, conserva la PTY y publica fd,
pid, tamaño y salida. El formulario existente manda bytes UTF-8 con retorno de carro a esa PTY.

Termux emite controles C1 junto con texto UTF-8. Go conserva el transcript íntegro en Base64 cuando
encuentra bytes inválidos; Studio ahora decodifica como UTF-8 con reemplazo para que los caracteres
válidos y el prompt sigan legibles. El DOM usa `textContent`.

## Verificación

- `node prueba.js` → pasa; valida los argumentos de activación, ids de UI y decodificación de una
  salida que contiene un byte C1.
- `node prueba-navegador.js` → `navegador: todo en orden`.
- `node prueba-pestana.js` con `APK_FIXTURE_SYSTEM_PROFILE` y `APK_FIXTURE_TERMUX` → **276
  comprobaciones bien, 0 mal**. Chromium carga el ZIP API 26 y la APK real; el botón crea una PTY
  viva fd `64`, pid `1000`, con tamaño positivo. La prueba manda
  `printf 'APKC_TERMUX_BROWSER_PTY_OK\n'` por el formulario DOM, ve el eco y la salida en la terminal
  y confirma que Bash sigue activo. La sesión se ejecutó en una instancia WASM persistente.

La prueba de Chromium crea un APK de navegador/keystore para el resto de su suite; la fixture real de
Termux y el ZIP de sistema son entradas opcionales por variables de entorno. No requiere ni llama
`adb`, `exec.Command` del host ni un Android instalado.

## Límites

Esto conecta el inicio de la sesión y el envío de una orden por PTY en Chromium; **no** proporciona
todavía un terminal VT/ANSI completo, entrada por cada tecla, edición de línea, `SIGWINCH`, señales,
`termios` completo ni redimensionamiento real de la PTY. La salida C1 se decodifica con reemplazo, no
se interpreta como secuencias de control de terminal. El perfil sigue limitado a Bionic API 26 y
`libc.so`; el linker Android, ART, las demás ABI y el recorrido de otras apps siguen parciales.

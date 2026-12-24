# §590 — Studio presenta sesiones PTY y permite enviar entrada por línea

El panel del editor y la vista Pantalla muestran una pestaña Terminal. La superficie consume las
sesiones PTY que ya publicó `preview --sesion`, conserva salida UTF-8 o Base64 y muestra hasta
131.072 unidades de texto. El formulario codifica el texto introducido como UTF-8, añade retorno de
carro y lo envía con el FD/PID de la sesión seleccionada. La UI limita cada envío a 64 KiB; el helper
de protocolo admite hasta 1 MiB. Solo se puede enviar a una PTY conectada con proceso activo.

`node prueba.js` valida normalización del modelo, codificación, identidad FD/PID, el límite de 1 MiB
del helper y estructura de ambas superficies. `CHROME_BIN=/usr/bin/chromium node prueba-navegador.js` pasa la prueba de
navegador que alterna las cuatro pestañas sin volver a ejecutar `preview`. En este entorno el comando
de Chromium se ejecutó por `tools/entorno.sh` para cargar PATH y variables del repo; resultado:
`navegador: todo en orden`.

El límite de 64 KiB de la UI está en el manejador de envío, pero la prueba no conduce ese formulario.
La UI envía texto por líneas y actualiza la respuesta de la orden; no es entrada de teclado byte a
byte ni salida en streaming. Estas pruebas no montan la APK Termux en el navegador ni envían entrada
desde el DOM a una PTY real. §587 mide la escritura de PTY en la sesión Go por CLI y §589 mide que el
instalador Termux todavía falla en `2>&1` y limpia el prefijo. Studio presenta controles para PTY
publicadas, pero Termux aún no queda instalado ni se declara terminal funcional.

Comandos:

```sh
cd studio && node prueba.js

HOME=/workspace HOME_APKC_WEB=/workspace \
APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
PREFIX=/workspace/.cache/apkc-web/runtime ANDROID_HOME=/workspace/.android-sdk \
  tools/entorno.sh -- sh -c 'cd /workspace/apkc-web/studio && CHROME_BIN=/usr/bin/chromium node prueba-navegador.js'
```

## §478. Causas estructuradas de corte del intérprete

Medido el 2026-12-01 con el emulador `ffb1638b6c802fae9d363ffb536ff238aa9bfd1f` y Studio
`41917a7d933e7c540258af8b4f2ee91b32001ee0`. `ejecucion.cortes` añade un contrato estructurado
sin reemplazar los textos preexistentes de `ejecucion.error` y `ejecucion.avisos`:

- `limite_pasos` publica actividad, método, instrucciones ejecutadas y tope. El método de un bucle
  deja `256000/256000`; el contador ya no suma el intento rechazado 256001.
- `limite_tareas` publica actividad, tarea pendiente, tareas ejecutadas/tope y relojes solicitado y
  alcanzado. Con 100001 segundos pedidos se ejecutan 100000 tareas y el reloj queda en 100000000 ms.
- `limite_pantallas` publica actividad actual, actividad destino y pantallas ejecutadas/tope cuando
  se corta una navegación circular.

Studio muestra el tipo de salvaguarda y su contexto en Registro. El aviso de cola o el error de
pasos no aparecen duplicados como texto legado. Una ejecución sin cortes conserva el JSON anterior
por `omitempty`. Los avisos generales todavía no tienen categorías tipadas; siguen siendo el
siguiente pendiente de F0. Sin gate general, `e2e.sh`, publicación ni push.

### Pruebas Go focales

Desde la raíz del repo:

```sh
sh tools/materializar-emulador.sh
cd apkc
env HOME=/workspace/.userhome GOPATH=/workspace/.userhome/go GOROOT=/workspace/.toolchains/go1.27.4 GOCACHE=/tmp/apkc-onboarding/tmp/gocache GOTMPDIR=/tmp/apkc-onboarding/tmp/gotmp /workspace/.toolchains/go1.27.4/bin/go test -count=1 -run 'TestElRelojNoMienteAlAgotarPasos|TestElLimiteDePasosPublicaElMetodoYNoCuentaElIntentoExtra|TestElPreviewTopeDeNavegacionCircular' .
```

Salida: `ok github.com/ajinasokan/apkc 0.056s`. Las fixtures ejercitan el tope de tareas con una
solicitud de 100001000 ms, un `onCreate` que entra en un bucle y dos actividades con navegación
circular. Los avisos/textos previos se conservan.

### Contrato JavaScript

Desde `studio/`:

```sh
node --check previa-panel.js
node --check prueba.js
node --check prueba-pestana.js
node prueba.js
```

Resultado: `prueba: todo en orden`. `prueba-pestana.js` comprueba que Registro muestra la
salvaguarda, actividad, método y `256000/256000` sin mezclarlo con la consola de la app.

### WASM y Chromium

Se recompiló `apkc.wasm` y se recorrió la suite Chromium completa con el comando fijado en
`docs/evidencia/78-nativas-registro.md`, actualizado a `APKC_WASM=/tmp/apkc-onboarding/tmp/apkc-web-current.wasm`.

Salida final: `265 comprobaciones bien, 0 mal`. La prueba incluye el flujo de AAB, build APK,
preview, interacción, Registro, consola de app, diseñador XML, editor y modo offline.

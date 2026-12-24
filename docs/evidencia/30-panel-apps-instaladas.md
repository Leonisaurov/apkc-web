## 402. Panel de apps instaladas junto al teléfono con persistencia real (2026-11-27)

Integrado en el checkout principal en `6b493e6` y enrutado en `docs/evidencia.md:417`. El índice vigente es `§1` al `§407`: 377 entradas numéricas, 378 filas con cabecera; `AGENTS.md:11` registra 377 mediciones.

### Oráculo

Ids: `#lado-apps`, `#lado-apps-lista`, `#lado-apps-vacias`, `#lado-apps-estado`, `#lado-apps-borrar-todas`, `#lado-apps-abrir-N`.
Persistencia: `localStorage["apkc-studio/instaladas/sesion"]="v2:compartido"` y OPFS `/sdk/instaladas/compartido/`.
Migración SHA-verificada desde `VENTANA`.
Borrados bajo `navigator.locks` exclusivo con `borradoDelDisco === true`.

### Salidas medidas

- `persistencia: la recarga conserva la ficha y el sha`
- `borrar una: bytes y ficha ausentes`
- `borrar todas: manifiesto apps=[]`
- `interleaved: manifiesto y bytes coherentes`
- `launcher: modelos iguales (paquete, actividad, layout, pantalla, aproximado, nodos, raiz, ejecucion)`
- `visiblesEnCuatro: true`
- `canvasEnViewportEnCuatro: true`
- `sinSolapeEnCuatro: true`
- `peticiones: 44`
- `fueraDeOrigen: 0`
- móvil 844×390 (viewport citado en `studio/style.css:3010`; media query en `studio/style.css:3015`; la sonda CDP solo registra 1280×813 en los cuatro estados): `cerradoPorDefecto: true`, `paddingLeft` 8px→163.8px.

### Salida literal de `prueba-launcher.js`

Comando (rc 0): `env CHROME_BIN=/usr/bin/chromium LD_LIBRARY_PATH=/home/leonisauro/.cache/apkc-web-gate-final/shimlib APKC_WASM=/home/leonisauro/.cache/apkc-web/cond402/apkc-wasm.wasm APK_EJEMPLO=/home/leonisauro/.cache/apkc-web/e2e-final/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.apk GOROOT=/home/leonisauro/sdk/go1.24.0 PREFIX=/home/leonisauro/.cache/apkc-web/cond402 node studio/prueba-launcher.js`, con el wasm construido en `apkc/` con Go 1.24.0 tras `sh tools/materializar-emulador.sh`. Salida literal, persistida también en `~/.cache/apkc-web/cond402/prueba-launcher-salida.txt`:

```text
  ok   la página carga aislada con el panel y el launcher montados — {"listo":true,"excepciones":[]}
  ok   sin fichas se muestra #apps-vacias — {"vacias":true,"filas":0}
  ok   el arrastre directo entrega un modelo crudo — {"bytes":10320}
  ok   la vista Aplicaciones lista la apk registrada — {"vista":"apps","estado":"Aplicaciones","filas":1,"paquete":"com.hola.apkcstudio","sha":"9409a50e4e65572d2e377946f7b1f535617d395284e187da294126da086ad969","texto":"com.hola.apkcstudiocom.hola.apkcstudio · .MainActivity · 10320 bytes · sha256 9409a50e4e65","vacias":true,"sesion":"Registro de la sesión compartido · registro compartido de este origen: compartido (OPFS y localStorage).","idSesion":"compartido"}
  ok   el launcher abre en Pantalla y en modo Emulador — {"vista":"vista","emulador":"true"}
  ok   ninguno de los dos modelos comparados trae los campos excluidos — excluidos: fecha, ruta, idSesion, contadores de instancias, marcas de tiempo
  ok   ninguna petición sale del origen de la página — peticiones: 1
  ok   hash distinto bloquea la fila sin reescribir el manifiesto — {"motivo":"com.hola.apkcstudio · com.hola.apkcstudiono disponible: hash distinto","manifiestoIgual":true,"filas":1}
  ok   se restauran los bytes y se recarga la página
  ok   persistencia: la recarga conserva la ficha y el sha — {"sha":"9409a50e4e65572d2e377946f7b1f535617d395284e187da294126da086ad969","botonSha":"9409a50e4e65572d2e377946f7b1f535617d395284e187da294126da086ad969","filas":1,"clave":"v2:compartido"}
  ok   borrar una: bytes y ficha ausentes — {"apps":0,"lectura":"contenido","bytes":null,"filas":0}
  ok   borrar todas: manifiesto apps=[] — {"ruta":"/sdk/instaladas/compartido/apps/com.hola.apkcstudio-9409a50e4e65.apk","apps":1} {"apps":0,"lectura":"contenido","bytes":null,"filas":0}
  ok   interleaved: manifiesto y bytes coherentes — {"apps":1,"medidos":["9409a50e4e65"],"primera":"contenido","resultados":2}
launcher: modelos iguales (paquete, actividad, layout, pantalla, aproximado, nodos, raiz, ejecucion); excluidos: fecha, ruta, idSesion, contadores de instancias, marcas de tiempo
prueba del launcher: todo en orden
```

### Fronteras

- La persistencia es de **origen**, no entre orígenes.
- El worker devuelve `tipo:"contenido", bytes:null` para fichero ausente (no `tipo:"error"`).
- Sin `navigator.locks` el borrado se rechaza.
- `prueba-launcher.js` sin `APKC_WASM` queda `incierto`.
- No se afirma que las apps funcionen.

### Done esperado

Comandos: `node --check`, `node prueba.js`, `node prueba-instaladas.js`, `node prueba-launcher.js` con `APKC_WASM`; sonda CDP de cuatro estados; sin gate ni publicación.

### Fila propuesta

| § | Medición | Fichero |
| --- | --- | --- |
| §402 | Panel de apps instaladas junto al teléfono con persistencia real | [30-panel-apps-instaladas.md](evidencia/30-panel-apps-instaladas.md) |

Recuento final: 377 entradas numéricas en `docs/evidencia.md` (378 filas con cabecera); `AGENTS.md:11` registra 377 mediciones.

## §441 — El clic de fila en la sesión viva se despachaba por otro camino

Fecha: 2026-11-28. Sin gate, CDP de verificación ni publicación. La página sigue sin darse por
funcionando: lo que aquí se cierra es el intérprete, medido con tests focales y una sonda wasm.

### Síntoma y causa

`~/.cache/apkc-web/diag-clic-gestor-vivo.md` condujo chromium contra 8791 con el wasm y el
hospedador reales (el envoltorio de `hospedador.ejecutar` solo registraba y delegaba). El clic sobre
`test_files` llegó al worker (`sonda: 1`, `pulsos=["id/list:3"]`, argv
`["preview","--sesion","previa-2","--pulsar","id/list:3"]`) pero la orden no devolvió modelo. Quitar
`--rom` de la siembra no la hizo volver, así que esa bandera no era causa suficiente en la página.

La causa que sí se falsificó en Go está en `~/.cache/apkc-web/diag-clic-gestor-go.md`: la pasada
única atiende `id/X:N` en `previewinterprete.go:2904-2923` (`cortaFila` → `pulsaFila`), mientras
`previewsesion.go:289` entregaba el evento a `entregaEvento`, que toma el pedido como nombre literal
y lo rechaza en `previewinterprete.go:3304-3306`. Además, el `FlagSet` de la sesión JS solo
registraba `-sesion` y `-permiso`, y `modeloDeBytes` descartaba `o.rom`.

### Reparación

Commit del emulador `b6d89f5` (pin vigente), integrado en `studio/` `c3e608c`:

- `pulsaFilaPedida` (`previewinterprete.go:3388`) reutiliza `cortaFila`, `idDeEvento`, `pulsaFila` y
  `pulsaHijoContenedor`; lo llaman la pasada única y `aplicaEvento` (`previewsesion.go:308`), sin
  duplicar el error ni perder estabilización/drenaje.
- `previewsesion_js.go:31,54` registra `-rom` y entrega `opcionesPreview{rom, permisos}`;
  `modeloDeBytesConOpciones` usa `modeloVistaDeAPKConOpciones`, que ya llama a `cargaRom`.
- Sin campos JSON nuevos y con las firmas antiguas conservadas.

### Verificación

```
tcr -c 2 -m 2G -r 256M -- env GOTOOLCHAIN=local ~/sdk/go1.24.0/bin/go test -count=1 \
  -run 'TestLaSesionEntregaClicDeFilaEnOrdenesVivas|TestLaSesionArrancaConLaRomDelPanel|TestElCaminoDeUnaPasadaSigueAbriendoLaFila' -v .
--- PASS: TestLaSesionEntregaClicDeFilaEnOrdenesVivas
--- PASS: TestLaSesionArrancaConLaRomDelPanel
--- PASS: TestElCaminoDeUnaPasadaSigueAbriendoLaFila
ok github.com/ajinasokan/apkc 0.119s
```

Falsación negativa: al retirar la llamada desde `aplicaEvento` en una copia temporal, `la orden 2
devolvió código 2` y el test da `--- FAIL`; al re-materializar vuelve a `--- PASS`.

Sonda wasm con el arranque de la página y `--rom`: `fin-ordenes=[1:0,2:0,3:0]`, sin
`flag provided but not defined: -rom` ni `GO-EXIT: 2`, e `id/list=["test_file1.txt","test_file2.txt",
"test_file3.txt"]`. `node prueba.js` en `studio/` → `prueba: todo en orden`.

El crítico (`~/.cache/apkc-web/critico-clic-sesion.md`) falsificó el diff y lo aprobó sin ningún
`CONFIRMADO` en contra: canonical intacto en `a8f184ad…` al auditar, sin campos JSON nuevos, sin
regresión de alcance y con las firmas conservadas.

### Deuda del pin (no regresión de este cambio)

`tcr -c 2 -m 2G -r 256M -- env GOTOOLCHAIN=local ~/sdk/go1.24.0/bin/go test -count=1 ./...` da
`FAIL … 246.994s` con dos fallos: `previewinterprete_test.go:604` (`suma 7` frente a `suma 10`) y
`previewstubsframework_test.go:1207` (importa `"os"`). El crítico los reprodujo en una raíz aislada
materializada desde el pin sin los cambios del builder (`FAIL github.com/ajinasokan/apkc 0.018s`
para los dos focales), así que son **deuda del pin `a8f184ad…`**, no regresión de `b6d89f5`. No se
corrigieron por estar fuera del alcance.

### Verificación CDP sobre 8791 (cierre del falso negativo)

El primer informe (`~/.cache/apkc-web/verificacion-clic-8791/informe.md`) dio `FAIL` porque la
sonda esperaba con `/test_file/`, que coincide con la fila original `test_files` y la hacía salir
antes de que la orden volviera. Con `/^test_file[123]\.txt$/` y contando los mensajes del worker:

```
node ~/.cache/apkc-web/verificacion-clic-8791/sonda-final.mjs     # rc=0
TRAS CLIC REAL:
  filas DESPUES: 0 test_file1.txt, 1 test_file2.txt, 2 test_file3.txt
  pulsos ["id/list:3"], argv ["preview","--sesion","previa-2","--pulsar","id/list:3"]
  dtObservacionMs 604, vigilante ""
CONTADOR INBOUND (setterCalls 1):
  porTipo {error:1, wisp-nucleo:1, salida:1, apkc:fin-orden:1, fin-orden-recibido:1,
           terminado:1, contenido:2}  total 8
  dt 589 salida; dt 590 apkc:fin-orden id 1 codigo 0; dt 591 terminado id 33 codigo 0
```

Solo hubo un `salida` y un `apkc:fin-orden`, así que se falsaron tanto el reinicio continuo del
watchdog (`pestana.js:109`) como la hipótesis de que el bucle Go no publicara el fin de orden. El
`ENOENT /proyecto` es anterior al clic y no bloquea. La sonda mantuvo wasm y hospedador reales;
apagó su chromium sin dejar PID ni perfil.

### Alcance

La página abre la carpeta del Gestor y publica las tres filas en el clic real. No se corrió gate,
publicación ni push, y el asunto de la suite roja sigue abierto por separado; no se afirma
«0 pendientes» (regla 11). La guardia del pin vigente está en `AGENTS.md:124-127`.

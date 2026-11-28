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

### Alcance

No se ejecutó CDP de verificación sobre 8791 tras la integración, ni gate, ni publicación, ni push.
No se afirma que la página funcione, que el Gestor abra archivos en la pestaña ni que haya
«0 pendientes» (regla 11). La guardia del pin vigente está en `AGENTS.md:124-127`.

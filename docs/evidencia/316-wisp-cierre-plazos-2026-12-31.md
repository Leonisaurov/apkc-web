# §516 — Liberación de cola, opt-in y plazos del cliente WISP

Incremento sobre `62f280089b3def05e7f35d08be67f67be69cfe6a`,
CI funcional previo completo, no se extrapola al nuevo SHA.

## Falsaciones reproducidas

`go test -run '^TestWISP(CloseTras|WriteConPlazoYa)' -v .`:
close tras CLOSE remoto retenía 9 B de presupuesto global; escritura con
deadline expirado y crédito devolvía (1,nil) y enviaba DATA.
`go test -run '^TestWISPDeadlineNoEsperaMutex' -v .`:
escritura de otro flujo quedó detrás del mutex de envío y no despertó al
fijar deadline. `TestWISPReadConPlazoVencidoNoConsumeCola`: Read vencido
consumía 1 B ya recibido. `TestWISPAutorizadoNoAbreConConfigDeshabilitada`:
entrada pública TCP aceptaba configuración desactivada y emitía CONNECT.

## Correcciones propuestas en el candidato

- Close propio abandona siempre cola y crédito global, incluso tras CLOSE remoto;
  sello de cierre antes de liberar para impedir rearme de la cola, cierre
  local idempotente. Una sola notificación CLOSE por flujo.
- Envíos coordinados mediante puerta seleccionable que escucha deadline/cambio
  y cierre de flujo: un socket lento no impide que otro flujo cancele la espera.
  El crédito que no llegó a la red se devuelve solamente si la generación de
  la ventana absoluta no cambió; las entregas ambiguas cierran el flujo.
- Un deadline vencido no autoriza consumir cola ni emitir DATA por disponer
  de crédito o tener bufferedAmount bajo. Transmisión en curso ya iniciada
  conserva límites del transporte; no se promete abortar bytes ya entregados.
- CLOSE propio se encola sin esperar el envío de otro flujo. Si la cola de
  control se satura o falla su transporte, termina la sesión para no abandonar
  sockets del relay sin cierre. Pruebas nuevas para esas dos vías.
- AbrirTCPAutorizado valida la configuración completa antes del destino,
  conservando la primitiva cruda privada para los tests de framing.

La calificación exacta del cambio incluye nativo con -race, WASM con ambos
toolchains (1.24.0 canónico y 1.27.5 mantenido experimental), relay funcional,
tres navegadores y Studio CI de rama. La máquina de estados de flujo y la
capa TLS no pierden la validación estricta. Ninguna prueba autoriza cambiar
el pin de proyecto o desplegar el relay.

### Resultados locales en el candidato

Falsaciones anteriores rojas preservadas en el historial escrito (9 B sin
liberar, Write vencido 1/nil, deadline tras mutex ignorado, Read vencido
1/nil, TCP desactivado aceptado). Las siete pruebas focales nuevas de cierre,
deadline, opt-in y saturación de control pasaron en ambos binarios Go/WASM
1.24.0 y 1.27.5, con Node v24, GOMAXPROCS=1 y su wasm_exec.js correspondiente.
También pasó el conjunto `WISP|Wisp|wisp|PuenteWisp` de ambos binarios WASM.
Los cierres asíncronos no comprometen el orden: la puerta serializa los
mensajes, y un envío ambiguo nunca se repite silenciosamente en el flujo.

Suite nativa focal con detector de carreras: `go test -race -run
'WISP|Wisp|wisp|PuenteWisp' -count=2 .` PASS (6,242 s). CI posterior
requerido para validar el árbol exacto del candidato.

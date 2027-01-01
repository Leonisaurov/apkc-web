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

## Drenaje dinámico del WebSocket — incremento sobre fbd31f06

La puerta de envío atendía los deadlines dinámicos solo hasta entrar al
transporte. La prueba nueva `TestWISPTransporteDeadlineDinamicoDuranteDrenaje`
usa el transporte js/wasm real con un WebSocket de prueba cuyo getter
`bufferedAmount` señala la entrada efectiva al drenaje, sin falsear el
reloj ni la condición de crédito. Antes de la corrección, tres subpruebas
fallaron: acortar plazo y cerrar flujo no despertaban el Write en 500 ms,
y extender un plazo de 100 ms devolvía timeout aunque el nuevo plazo
seguía vigente. No se modifica el límite de seguridad de 10 s.

El transporte consulta el estado y el plazo vigentes cada 5 ms durante
contrapresión y justo antes de invocar send. Si el socket o el flujo se
cerraron, no envía DATA. Distingue errores previos al envío de entregas
ambiguas, sin volver a intentar estas últimas ni perder crédito por
deadline previo. Se mantiene el límite de buffer y no se cancela una
trama que ya entregó el navegador.

Resultados locales sobre el cambio: las tres falsaciones ahora PASS
(0,04 / 0,16 / 0,01 s con Go 1.24.0 WASM Node v24 GOMAXPROCS=1), incluido
reintento con el crédito original y cero DATA tras vencimiento/cierre.
Suite completa focal WISP/Puente PASS. Chromium real 2/2 con ese binario
(5,829 s total), TLS verificado, CA/nombre incorrectos y HTTP truncado
rechazados, Maven auténtico 1.708.006 B SHA-256
`35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e`.
La prueba de drenaje emplea un WebSocket instrumentado, no una medición
de latencia sobre un enlace WAN. El recorrido real de Chromium es una
prueba separada. La pareja configuración/relay no se amplía: las dos
entradas de producción crean el cliente y pasan la misma configuración.

Go 1.27.5 nativo `go test -race -run 'WISP|Wisp|wisp|PuenteWisp'
-count=2 .`: PASS (4,938 s).
Go 1.27.5 WASM Node con runtime correspondiente y GOMAXPROCS=1: suite
focal completa PASS; drenaje dinámico 3/3 (0,04 / 0,15 / 0,01 s).
Go 1.27.5 Chromium real 2/2 con el WASM del incremento, 4,273 s total,
misma fixture y verificación estricta de TLS y framing.

### CI del candidato anterior, antes de publicar el incremento

Run 53058682427, SHA fbd31f06921e0436f27ca324d852e75f1124716f:
ambos jobs SUCCESS. Job canónico 164298040940: parser fuzz 274.759
ejecuciones, estados 27.695, sesión real de latidos/expiración 125,01 s;
Maven exterior exacto 1.708.006 B, 164 DATA, CLOSE=02 y TLS verificado;
nativo y WASM, Chromium/Firefox/WebKit dos veces cada motor y sonda Studio
9/9 (12 peticiones locales, cero externas y cero WebSocket). Artefacto
18369135466, SHA-256 ZIP
`2830c8e0538dccbc47e4334511bf0e795f777ce15dc94593784c15b6329be261`.
Job mantenido y su evidencia en §515. No atribuir esas corridas al
incremento posterior; debe repetir su CI sobre el árbol exacto.

# WISP — disponibilidad del relay bajo fallos y saturación

Base exacta: `c91eba41b394f0d30c3dc7ec695c4ab8e03fafce`, rama aislada
`feat/go-toolchain-maintained-qualification`, con Go 1.27.5.
No se modifica el cliente WASM, Studio, las políticas de destinos, las
raíces TLS ni el protocolo de transferencia. No se fusiona ni despliega.

## Falsaciones de la base

En `tools/wispd`, con las cuatro pruebas de regresión añadidas pero sin
cambiar el relay, `go test -run '^(TestCupoReservadoAntesDeUpgrade|TestSobrecupoLimitaUpgradesDeRechazo|TestControlFallidoCierraSesion|TestFallbackIPv4TrasIPv6Bloqueada)$' -v .`
terminó con rc 1 (1,523 s):

- Cupo en la entrada al Upgrade = 0, debía ser 1.
- Tercer rechazo simultáneo: hijack=true, HTTP 500 del escritor de prueba;
  debía ser HTTP 503 sin intentar Upgrade.
- Un fallo al escribir un paquete de control dejó la sesión viva.
- IPv6 silenciosa impidió alcanzar IPv4 antes de 1,5 s: timeout de lectura
  sobre el WebSocket local. El dial de las IP se inyecta; no se simula el
  reloj del relay ni el transporte WS.

## Correcciones

1. Reserva normal de 16 sesiones antes del Upgrade. Dos plazas independientes
   para comunicar CLOSE/49 en stream 0 cuando se agota el cupo normal; si
   también están ocupadas se devuelve HTTP 503 con Retry-After sin Upgrade.
   Las reservas se devuelven incluso si falla el handshake. El handshake
   tiene 5 s y la escritura del rechazo 1 s; HTTP tiene WriteTimeout de 10 s.
2. El servidor limita a 64 conexiones TCP aceptadas antes de HTTP/TLS.
   Cerrar un socket dos veces no libera dos plazas. Cerrar el listener
   desbloquea el Accept que espera una plaza. La cola TCP del kernel no
   forma parte de esta cota.
3. Todo error de escritura de control termina la sesión y libera sus flujos,
   coherente con los errores en DATA/CONTINUE. No se reintenta una trama
   cuya entrega es ambigua.
4. DNS y dial conservan el plazo agregado de 5 s. Primero se validan todas
   las IP; luego se prueban numéricamente, sin repetir DNS. En TCP de doble
   pila se inicia la otra familia tras 300 ms o al agotarse antes la
   preferida, con no más de dos intentos simultáneos por flujo.
   Los intentos de cada familia reparten el plazo restante; los sockets
   que pierden la carrera se cierran y sus goroutines se recogen antes
   de retornar. La política UDP de prueba permanece serial.

## Pruebas locales

```sh
cd tools/wispd
go version
go test -race -count=10 -run '^(TestCupoReservadoAntesDeUpgrade|TestSobrecupoLimitaUpgradesDeRechazo|TestControlFallidoCierraSesion|TestFallbackIPv4TrasIPv6Bloqueada)$' -v .
go test -race -count=10 -run '^(TestDialFamiliasSimultaneasCierraPerdedor|TestDialCancelacionRecogeAmbasFamilias|TestDialMismaFamiliaRepartePlazo)$' -v .
go test -race -count=10 -run 'TestListener' -v .
go test -race -count=3 ./...
go vet ./...
go test -run '^$' -fuzz '^FuzzDecodificarTramaWISP$' -fuzztime=15s -parallel=2 .
go test -run '^$' -fuzz '^FuzzEstadosRelay$' -fuzztime=15s -parallel=2 .
```

Go 1.27.5 linux/amd64, las primeras cuatro pruebas pasaron 10/10
(4,236 s), incluyendo recuperación de cupo, cierre del socket del flujo
y eco tras IPv6 bloqueada en 0,30–0,32 s. Las tres pruebas de dial
pasaron 10/10 (7,170 s), incluido cierre del socket perdedor y recogida
de ambos intentos por cancelación. Listener + WSS real pasaron 10/10
(1,807 s): socket de respaldo admitido solo después de liberar una
plaza, cierre idempotente y cadena TLS verificada, CONTINUE y eco TCP.
WSS usa la CA local de la fixture, no desactiva validación.

Los 300 ms se miden con dial inyectado y WebSocket local, no como
latencia de Internet. Las cotas no son autenticación ni protección
completa contra denegación de servicio: la red y el perímetro de
producción requieren controles independientes. El escáner y las
pruebas de navegador/Maven se recalifican en CI sobre el commit exacto.

Suite final con el listener y el test WSS corregido: `go test -race -count=3
./...` PASS (16,871 s), `go vet ./...` rc 0. Fuzz del parser 165.903
ejecuciones (15,108 s), y de estados 8.611 (15,062 s), ambos PASS.
El primer test WSS inspeccionaba incorrectamente Response.TLS, que
Gorilla no rellena al leer directamente HTTP; el control final consulta
la cadena VerifiedChains de la conexión TLS real y conserva el eco.

# Cliente WISP: carga TLS multiplexada en navegador y adopción de DATA

Base de producción de la rama aislada: `559b182614dfdc75cb728d696d4bb013f7321a91`.
WISP [53221518178](https://github.com/Leonisaurov/apkc-web/actions/runs/53221518178),
matriz Go [53221518168](https://github.com/Leonisaurov/apkc-web/actions/runs/53221518168)
y gate [53221518162](https://github.com/Leonisaurov/apkc-web/actions/runs/53221518162)
verdes. ART no ejecutado sin KVM; producción sin desplegar.

## Banco real y metodología

Se amplía el oráculo Go/WASM existente, reutilizado automáticamente por los
tres motores del CI WISP. Relay local con detector de carreras, WebSocket
binario real, servidor HTTPS local certificado con la CA de la fixture, DNS
y dial de prueba explícitos. No es una prueba WAN ni del VPS. Cada variante
abre su propia sesión (la política deliberada limita también los CONNECT
acumulados), cuatro flujos simultáneos de 2 MiB cada uno, comparación completa
de bytes. En la variante degradada, un quinto pide 24 MiB pero no lee; debe
cerrarse con ErrColaDesbordada sin romper los otros cuatro. Luego se comprueba
una nueva petición TLS de 99.017 B en el mismo WebSocket, y reservas cero
después del cierre y de la recuperación. Conserva las pruebas del rechazo
CLOSE/49 y validación de TLS/nombre/CA. La primera ejecución de desarrollo
falló por gastar el cupo acumulado de una sesión con pruebas previas;
se corrigió la fixture con sesiones independientes, no el límite del relay.

Go oficial 1.27.5 Linux amd64, Chromium Headless Shell 158.0.8127.0
(obtenido de @sparticuz/chromium@158.0.1, no versión de CI), AMD EPYC 9V74,
GOMAXPROCS=2 para relay. Mismo código de medición, SHA-256
`494735317aab97234200a4fc3af16ca72054c39c44decfe2ad8ab29e9b069d88`;
fixture relay SHA-256
`8ce643906bd80f2308ffb7f95fc450a7602aabce525e3bd34d75059f0b72a427`.
WASM base (producción exacta 559b182 + oráculo) SHA-256
`f00acab48d15f6c21d7861462c7cc471987ab0e8b0543861d69339284b9760c8`;
WASM candidato SHA-256
`7f570a74eb36415ef3d47ec89cda7334315c010dff8c96ce53115bd7cad74d00`.
Compilación: `GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o test.wasm .`
desde apkc. Desde tools/wispd, con CHROME_BIN, APKC_WISP_BROWSER_WASM y
APKC_WISP_BROWSER_EXEC_JS absolutos:

```sh
go test -race -v -count=1 -run '^TestNavegadorWISPReal$' .
```

Orden base/candidato/candidato/base/base/candidato. Se registra TotalAlloc de
Go/WASM acumulado entre las dos lecturas de MemStats (después de preparar
la carga y, en degradado, mandar GET del lector detenido, hasta terminar la
recuperación); **no** es memoria residente ni pico de heap/JS. Las corridas
concurrentes del compilador/benchmark en el mismo entorno impiden atribuir
variaciones de tiempo a esta optimización. No se prueba bufferedAmount de
subida mediante este banco de lectura. Maven con fixture auténtica no
ejercitado localmente en esta ronda; permanece en CI.

| Orden | Build | Sin atasco TotalAlloc B / ms | Con atasco TotalAlloc B / ms | Cola lenta B |
|--:|--|--:|--:|--:|
|1|base|38584968 / 228.00|80236320 / 345.50|16767284|
|2|candidato|30080584 / 206.10|56574680 / 309.20|16763927|
|3|candidato|30124232 / 222.50|54640840 / 320.50|16768996|
|4|base|38668624 / 267.10|81379400 / 351.30|16764261|
|5|base|38654352 / 286.70|78788632 / 270.80|16762483|
|6|candidato|30105424 / 259.50|56389000 / 332.30|16771254|

6/6 PASS, 8.388.608 B exactos de flujos sanos por variante y corrida, más
recuperación. Mediana TotalAlloc sin atasco 38.654.352 → 30.105.424 B
(-22,1%); con atasco 80.236.320 → 56.389.000 B (-29,7%). En todos los casos
el flujo lento se cerró por su propia cota de 16 MiB y las reservas volvieron
a cero, sin reconectar. No se modificaron las políticas de seguridad, límites
ni endpoints públicos.

## Cambio de producción

El WebSocket del navegador ya crea un array Go nuevo por mensaje. Para DATA
sin controles delante (framing inequívoco), el cliente adopta ese array y
omite la segunda copia y el slice de paquetes del decodificador. Solo
transportes explícitamente propietarios pueden activar esta ruta; mensajes
coalescidos conservan el parser y copia defensiva. Contabiliza capacidad del
array completo, incluidas cabeceras, hasta leer el último byte o cerrar;
si no cabe la cabecera/capacidad extra, intenta la copia exacta de la carga.
Los límites de bytes y metadatos siguen vigentes; no se cambia la semántica
sobre flujos que conservan datos pendientes. Nuevos controles comprueban
identidad de array, reserva al consumir parcialmente, copia de contingencia
por cota global y de flujo, integridad y liberación final.

Calificación local: `go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .`
PASS (4.034 s). Node WASM real con GOMAXPROCS=1 y
`node --liftoff-only --stack-size=8192 wasm_exec_node.js test.wasm -test.run 'WISP|Wisp|wisp|PuenteWisp' -test.count=1`
PASS; `go vet .` PASS. El CI remoto se califica por SHA exacto después
de publicar el candidato, sin heredar el verde de la base.

Microbenchmark nativo (`go test -run '^$' -bench '^BenchmarkWISPColaPropiedad$' -benchmem -count=3 .`):
copia 34.848 B/op y 3 allocs/op; adopción 18.464 B/op y 2 allocs/op
en las tres muestras (-47,0% bytes asignados, exactamente una asignación
de 16 KiB evitada por iteración). Las medidas de tiempo no son un gate.

# WISP — disponibilidad, metadatos y control del cliente

Base `a157e5d858a0d0f8ba71ac2b8231ae2c37ec0ebe`, rama aislada
`feat/go-toolchain-maintained-qualification`, Go 1.27.5.
En el incremento anterior el CI exacto de WISP (53081239508) terminó
SUCCESS en ambos jobs. Artefactos 18377637979 y 18378910296 descargados
y sus SHA-256 verificados: parser 747.265 ejecuciones, estados 27.263,
latidos/expiración 125,01 s, Maven 1.708.006 B SHA-256
`35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e`,
TLS verificado y CLOSE/02, 141/221 DATA respectivamente; Chromium,
Firefox y WebKit dos veces por job; los dos escáneres mantenidos
no reportaron vulnerabilidades alcanzables conocidas. No se afirma
que no existan vulnerabilidades desconocidas ni que se haya desplegado.

## Falsaciones reproducibles en la base

En `apkc/`, `go test -run '^(TestWISPCreditoDespiertaEscritoresConcurrentes|TestWISPCloseDeSesionAntesDeCONTINUE|TestWISPDecodificacionAcotaMetadatosCoalescidos|TestWISPDecodificacionRechazaVacio)$' -v .`
con las pruebas nuevas sobre la base dio rc 1 (1,077 s):
- Dos Write estaban bloqueados con crédito 0. Un CONTINUE de 2
  despertaba uno; el otro no avanzó en 500 ms pese al crédito restante.
- CLOSE/49 del stream 0 antes de CONTINUE no cerró la sesión en 500 ms.
- Un mensaje de 4.097 paquetes coalescidos produjo 4.097 estructuras
  sin límite; un mensaje vacío se aceptó.
- En el WASM de la base, `TestWISPTransporteClosePropioLiberaEventosPendientes`
  retenía 1.048.576 B y dos eventos tras Close propio.
- En `TestWISPTransporteGrandePreservaControlAnterior`, un ArrayBuffer
  de 16.777.286 B con CONTINUE de stream 7 previo al DATA sobredimensionado
  de stream 9 perdía el CONTINUE y solo entregaba el fallo.

## Corrección y alcance

El crédito absoluto se aplica bajo el mutex del flujo y cierra un canal de
generación capturado bajo ese mismo mutex: despierta a todos los escritores
pendientes, que compiten por crédito contabilizado, sin perder avisos.
Devolver crédito también despierta las esperas solo en su generación.
CLOSE de stream 0 cancela la sesión y propaga el motivo a sus flujos;
no se espera otro mensaje ni se enmascara como timeout genérico.
Si WebSocket ya abrió y cerró antes de retomar la gorutina de apertura,
se conserva el transporte para procesar el CLOSE ya encolado.

El parser rechaza mensajes vacíos y más de 4.096 paquetes en un solo
mensaje, de manera atómica, sin exponer paquetes parciales. La cota limita
metadatos además de los límites de bytes previos. En un mensaje grande,
solo un DATA de stream no nulo precedido de control completo permite
aislar el fallo: se encola ese prefijo antes del fallo, si no es demostrable
se cierra toda la sesión. El límite del prefijo inspeccionado sigue siendo
1.024 B; no se copia la carga sobredimensionada. Close propio de transporte
libera eventos pendientes; cierre remoto conserva el orden de los eventos
hasta que se lean o se abandone la sesión.

Sin cambios en allowlists, TLS, tamaño DATA, créditos del relay ni política
de producción. Se amplía el gate de navegador con un relay de rechazo
separado: reserva las plazas normales de forma determinista, Upgrade y
CLOSE/49 reales, sin CONNECT ni tráfico exterior. El test comprueba la
recepción del motivo en Go/WASM; la cuota de TCP del servidor se probó
por separado en la ronda anterior. No se simula el evento de red en este
gate. El test WASM del ArrayBuffer sí es una fixture instrumentada.

## Comandos y resultados locales

```sh
cd apkc
go test -race -count=3 -run 'WISP|Wisp|wisp|PuenteWisp' .
go test -race -count=10 -run '^(TestWISPCreditoDespiertaEscritoresConcurrentes|TestWISPCloseDeSesionAntesDeCONTINUE|TestWISPDecodificacionAcotaMetadatosCoalescidos|TestWISPDecodificacionRechazaVacio)$' -v .
go test -run '^TestWISPDecodificacionRechazoNoAmplificaHeap$' -v .
go test -run '^$' -fuzz '^FuzzDecodificarClienteWISP$' -fuzztime=15s -parallel=2 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o /ruta/test.wasm .
GOMAXPROCS=1 node --liftoff-only --stack-size=8192 "$(go env GOROOT)/lib/wasm/wasm_exec_node.js" /ruta/test.wasm -test.run 'WISP|Wisp|wisp|PuenteWisp' -test.v
```

Las cuatro regresiones nativas pasaron 10/10 (1,631 s), con ambos Write
en 0,05 s, incluido tiempo de preparación. Suite nativa focal con detector
de carreras tres veces PASS (7,762 s); rechazar 1.572.864 B de control
coalescido asignó solo 422.976 B de TotalAlloc, por debajo de 2 MiB.
Suite focal WASM Node v24 PASS, incluidos Close, preservación del
prefijo, límites de metadatos y rechazo de prefijo ambiguo.

Navegador local real, Google Chrome for Testing headless 161.0.8219.4
(descarga oficial, MD5 del objeto comprobado) con el binario WASM del
incremento y runtime correspondiente. El paquete Maven auténtico se
descargó desde Maven Central y se verificó su SHA-256.

```sh
cd tools/wispd
# APKC_WISP_BROWSER_WASM, APKC_WISP_BROWSER_EXEC_JS, CHROME_BIN y
# APKC_WISP_MAVEN_FIXTURE apuntan a los insumos anteriores.
go test -v -count=3 -run '^TestNavegadorWISPReal$' .
```

PASS 3/3 (5,282 s), CLOSE/49 stream 0 recibido 3/3, HTTP largo y
chunked íntegros 99.017 B, HTTP truncado y certificados de nombre/CA
incorrectos rechazados, Maven 1.708.006 B y SHA-256 exacto las tres veces.
El Chromium del sistema no tenía ejecutable y el CDN de Playwright
devolvía 403; se usó la distribución oficial de Chrome for Testing.
Firefox y WebKit corresponden a nueva CI, no a esta prueba local.

Comparación de heap con el mismo mensaje (262.144 CLOSE, 1.572.864 B):
el parser exacto de la base, cargado mediante `go test -overlay` con
`git show a157e5d8:apkc/wisp.go` y una prueba que toma
`runtime.ReadMemStats` inmediatamente antes/después de
`decodificarPaquetes`, aceptó 262.144 paquetes y asignó 44.535.712 B
(rc 0 de la sonda que demuestra la aceptación anterior).
El nuevo parser rechaza el mismo mensaje con 422.976 B (+TotalAlloc),
99,05% menos asignación para ese caso adverso. No se extrapola a
throughput de Internet, RSS ni heap de todos los usos normales.

La ejecución posterior de la fixture de navegador con `-race` detectó
que el HTTP de prueba podía leer `env` y las allowlists antes de terminar
su inicialización. Se configura todo con `httptest.NewUnstartedServer`
antes de publicar ambos listeners. La repetición con el último WASM
(que incluye las nuevas pruebas de parser) pasó 3/3 con detector de
carreras del host Go (7,209 s); el WASM del navegador no se instrumenta
con race. El workflow exige ahora también `-race` en las corridas de
navegador y añade fuzzing del parser del cliente, con invariantes de
framing reversible, límite y rechazo atómico, y prefijo DATA verificable.

Fuzz del cliente: primera corrida 1.678 ejecuciones PASS. La semilla
de 4.097 controles hacía lenta la minimización, por lo que se conserva
el límite como test determinista y se usa una semilla de 8 controles.
Repetición del conjunto final 39.201 ejecuciones en 15,164 s, PASS,
ocho casos interesantes nuevos. El WASM final recompilado pasó el
conjunto focal completo, semillas incluidas; el navegador lo ejecutó
2/2 bajo race del host Go (5,880 s), rechazo y Maven íntegro en ambos.
El relay completo adicional `go test -race -count=2 ./...` PASS
(13,726 s), `go vet ./...` rc 0.

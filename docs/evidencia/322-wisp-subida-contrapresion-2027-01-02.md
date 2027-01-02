# WISP: subida con contrapresión, plazo parcial y cota exacta del WebSocket

Base productiva exacta: `279acce42b4d4bb13b3516de738a8fb283916a8d`, rama
aislada `feat/go-toolchain-maintained-qualification`. CI WISP
[53231014363](https://github.com/Leonisaurov/apkc-web/actions/runs/53231014363),
matriz [53231014351](https://github.com/Leonisaurov/apkc-web/actions/runs/53231014351)
y gate [53231014354](https://github.com/Leonisaurov/apkc-web/actions/runs/53231014354)
verdes; ART omitido por falta de KVM, publicación omitida.

## Dos niveles de prueba independientes

1. Cliente Go/WASM y **relay de producción real** en loopback, con destino
   TCP real local que deja de leer; send-buffer/receive-buffer de 32 KiB
   solicitados al sistema operativo (no se afirma que sea su capacidad real).
   DNS y dialer exclusivos de la fixture: no hay egress. El flujo solicita
   8 MiB, se espera crédito agotado y se demuestra que un hermano HTTPS
   autenticado por CA de la fixture termina con 99.017 B exactos antes del
   plazo de escritura (3 s). El primer Write devuelve un prefijo parcial más
   ErrDeadlineExceeded; otra petición TLS libera al receptor, se borra el
   plazo vencido y se reenvía solamente el sufijo en el **mismo flujo TCP**.
   El receptor obtiene 8.388.608 B y devuelve SHA-256
   `39dad7457b95c79dac8b9eae11a6dfa6cbacadc7d5fd34a339a3490fd8125ed1`.
   Se exigen colas del cliente vacías al cerrar. El control final en relay
   espera sesiones, flujos y reservas de entrada/salida liberados.
2. Fixture **solo de transporte** con WebSocket binario real, no relay WISP
   ni simulación de WAN: un servidor Gorilla pausa su lectura un segundo.
   El navegador envía 512 mensajes de 16.389 B (8.391.168 B exactos),
   numerados, y verifica el SHA-256 devuelto por el servidor
   `5423edbe27daab3621e174713bcd154e4bc99808c02bc618c5addc9789f99a51`.
   Se lee bufferedAmount inmediatamente tras cada send, exige presión
   observada >= 512 KiB y que ningún pico observado exceda 1.048.576 B.
   bufferedAmount mide bytes de aplicación encolados por el motor, no RSS,
   memoria del kernel, latencia WAN ni cabeceras de protocolo.

## Falsación real y corrección

El drenaje anterior permitía send cuando bufferedAmount era <= 1 MiB,
sin incluir la próxima trama. El pico real fue **1.049.008 B**, 432 B sobre
la cota. El control unitario determinista de frontera de un byte también
falló con el código exacto de la base: `exceso de un byte: false <nil>, envíos=2`.
La corrección usa `umbralBufferWISP - len(b)` como límite previo al send,
bajo el mismo mutex, y rechaza una trama intrínsecamente mayor que la cota
antes de crear un Uint8Array. Conserva plazos dinámicos, el resultado
sinEnviar y recuperación de crédito; no cambia las políticas TLS, destino,
origen ni los límites del relay. El nuevo test comprueba frontera exacta,
exceso de 1 B (plazo sin envío), trama de 1 MiB + 1 B (rechazo sin envío)
y recuperación.

## Resultados locales

Go 1.27.5 oficial Linux amd64, Chromium Headless 158.0.8127.0,
AMD EPYC 9V74, relay GOMAXPROCS=2 con race. Build final base mediante overlay
de `git show 279acce4:apkc/wispws_js.go`, resto del código productivo
invariable y mismos tests nuevos; build candidata sin overlay.
WASM base SHA-256
`fc6fa65e4f49c7db01fffdc582b08bf0168e8a8e6610322a093d5ae1b627e5e4`,
candidata `fc77c3e53dce7665dca4d2be5bf8b0b5c556ae47e5cb8183eaaa07d93423481d`.
Oráculo WASM SHA-256
`3f8c1ec8cefcb801ce7e1a70b4d716ef082c7a702045a6163678fc6deea11333`;
fixture de relay anterior a la comprobación final de reservas SHA-256
`49afa1401685f5318ffcc0efe56d149de9850b052f5b57e7a4b340662bdc3e8a`.

```sh
# apkc
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o test.wasm .
# tools/wispd; CHROME_BIN, APKC_WISP_BROWSER_WASM y APKC_WISP_BROWSER_EXEC_JS absolutos:
go test -race -v -run '^TestNavegadorWISPReal$' -count=3 .
```

| Build | Pico bufferedAmount (B) | Hermano TLS durante atasco (ms) | Resultado |
|---|---:|---:|---|
| base 1 |1049008|39.70|FAIL cota|
| base 2 |1049008|21.10|FAIL cota|
| candidata 1 |1032619|19.40|PASS|
| candidata 2 |1032619|23.20|PASS|
| candidata 3 |1032619|17.10|PASS|

Cada corrida de subida real entregó 1.048.576 B antes del plazo, continuó
con los 7.340.032 B restantes en el mismo flujo y verificó el hash íntegro.
El tiempo del hermano TLS es observado, no un objetivo de latencia ni
una afirmación de aceleración. El control de transporte se mantuvo
15.957 B por debajo de la cota en las tres corridas candidatas;
las dos bases la excedieron. La única falla de estas bases es el nuevo
control de cota, no la integridad ni el multiplexado.

Node WASM (GOMAXPROCS=1, wasm_exec de Go 1.27.5, `--liftoff-only --stack-size=8192`):
test específico de frontera rojo en base; suite focal WISP candidata PASS.
Cliente nativo `go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .`
PASS 4.359 s; `go vet .` PASS. Relay `go test -race -count=1 ./...`
PASS 6.087 s, `go vet ./...` PASS. La prueba Maven fixture auténtica no
se ejercitó localmente; su gate remoto sigue intacto. Los tests de
navegador existentes se conservan y estos nuevos se ejecutan por el mismo
workflow en los tres motores, sin rebajar requisitos.

Con la comprobación final de reservas añadida al relay (fixture SHA-256
`2b4130b899f99ea18ab0c81241b65738f42ec310b7f6043bbf23fdf975425098`,
mismo WASM candidato), repetición completa -race 3/3 PASS (19.361 s).
En las tres: sesiones=0, flujos admitidos/terminados=19/19, reservas
entrada/salida=0/0. El estado remoto se califica por el SHA exacto nuevo.

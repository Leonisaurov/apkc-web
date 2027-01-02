# WISP: ciclo de vida y recuperación del presupuesto de colas abandonadas

Base productiva exacta `db466f77aaa76af4798ae018e6ebef40bd3dbf0d`, rama
aislada `feat/go-toolchain-maintained-qualification`. WISP
[53239676472](https://github.com/Leonisaurov/apkc-web/actions/runs/53239676472),
matriz [53239676537](https://github.com/Leonisaurov/apkc-web/actions/runs/53239676537)
y gate [53239676633](https://github.com/Leonisaurov/apkc-web/actions/runs/53239676633)
verdes; ART no ejecutado sin KVM, publicación omitida.

## Defecto reproducido

El relay puede cerrar un flujo con DATA aún en la cola. Mientras una
referencia al flujo siga alcanzable, se deben conservar sus bytes válidos
y contabilizar la capacidad completa hasta que el cliente los lea o llame
Close. Pero si la aplicación abandona la última referencia sin Close,
el recolector alcanza los arrays y la cola mientras el contador global
permanece con una reserva huérfana. La sesión puede rechazar flujos
posteriores aun cuando ya no retenga esa memoria. No es una fuga del array
demostrada: es una fuga de presupuesto.

El nuevo test usa una referencia débil Go al objeto cola y fuerza el GC.
En la base exacta, nativo con race y Node WASM, el primer flujo cerró
remotamente con 65.536 B y se leyó un byte. Mientras el propietario era
alcanzable se preservaron los 65.536 B. Cuando la referencia débil pasó
a nil, el test falló con:

```text
cola recogida=true pero presupuesto pendiente: usados=65535 reservados=65536 trozos=1
```

En Chromium real, el mismo fallo se reprodujo con una descarga HTTPS
de 2 MiB abandonada tras el cierre remoto:

```text
cola recogida=true pero presupuesto pendiente: usados=2100726 reservados=2101476 trozos=150
```

Los bytes extra son framing TLS/HTTP y capacidad de los arrays WISP;
no se confunden con tamaño del cuerpo. Ambas pruebas rojas distinguen
que el objeto ya no es alcanzable de que el presupuesto siga cargado.

## Corrección

Se registra runtime.AddCleanup únicamente al cerrar una cola que aún
tiene capacidad reservada y contador compartido. El argumento es un token
de contabilidad con mutex, sin referencia a la cola, flujos ni arrays.
Lectura y Close explícitos actualizan el saldo exacto del token; cuando
lo devuelven todo, cancelan el cleanup y desvinculan el token de la cola.
runtime.KeepAlive conserva la cola hasta que las mutaciones y la
cancelación han terminado. Si se pierde la última referencia antes de
drenar/Close, el cleanup devuelve solamente el saldo restante al contador
global. No se depende del GC para el Close determinista, y el runtime
no promete que el cleanup ocurra inmediatamente (ni antes de salir del
proceso). No cambia semántica EOF, límites, protocolo, origen, TLS ni
política de destinos.

Tres tests nuevos: cierre remoto con consumo parcial, recuperación
repetida del presupuesto al recoger el objeto y nuevo flujo íntegro;
capacidad de un array adoptado (cabecera y bytes ya consumidos) hasta
desaparición de su propietario; drenaje o Close explícito repetido,
con otra cola viva, sin descontarla dos veces tras GC. Los controles
anteriores de cola y crédito siguen intactos.

## Banco de ciclo de vida en navegador real

El oráculo existente de Chromium/Firefox/WebKit añade 12 sesiones de
cliente reales contra el relay de producción en loopback. Cada sesión
abre una descarga TLS autenticada de 2 MiB, espera EOF sin leer, comprueba
que un GC mientras se conserva el propietario no devuelve la reserva,
abandona la última referencia y comprueba su recuperación con referencia
débil y GC forzado. Se abre un segundo flujo TLS en la misma sesión y
se verifica byte por byte su cuerpo de 2 MiB. Presupuesto de fixture
3 MiB (deliberadamente pequeño para evidenciar la reserva huérfana).
Se exige saldo 0 tras el Close, se llama Cerrar dos veces, se verifica que
los cuatro callbacks WebSocket estén retirados, lista de manejadores y
cola vacías, readyState=CLOSED real. Se comprueban las métricas del relay
al terminar el recorrido. No es un perfil del heap JS, de RSS, WAN o
garantía de ausencia universal de fugas.

Go 1.27.5 oficial Linux amd64, Chromium headless 158.0.8127.0, relay race,
AMD EPYC 9V74, GOMAXPROCS=2 para el relay. Oráculo de navegador SHA-256
`2edc1da22ee4041311f5d10c2cbe37a7e26b401cd51ea6e59a216774e72ec5a5`,
fixture relay sin cambios SHA-256
`2b4130b899f99ea18ab0c81241b65738f42ec310b7f6043bbf23fdf975425098`.
WASM base SHA-256
`4c685c6bc90b5d7e268444feaa0925b4c7a726752b820ef7d09598ae33767b80`
(base exacta + primer test nuevo y mismo oráculo de navegador),
candidato final SHA-256
`65355eb498f1e34482c5721d8e27c084b03367ac393ba3c4b8c504295a8b282c`.

```sh
# apkc
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o test.wasm .
# tools/wispd, con CHROME_BIN, APKC_WISP_BROWSER_WASM y
# APKC_WISP_BROWSER_EXEC_JS absolutos:
go test -race -v -count=3 -run '^TestNavegadorWISPReal$' .
```

Base 1/1 FAIL en ciclo-vida; controles previos PASS.
Candidato inicial 3/3 PASS; candidato final con Stop explícito 3/3
PASS (21.665 s, relay con race). **36 sesiones del ciclo de vida en el
candidato final**, 36 reservas recuperadas, 36 transferencias íntegras
de 2.097.152 B (75.497.472 B en total de cuerpos sanos), tres recorridos
con 43/43 flujos admitidos/terminados, sesiones=0, reservas=0/0.
Goroutines Go antes/después 6/6 en los tres. HeapAlloc del Go/WASM
antes/después de GC forzado (sólo observaciones, no pico ni RSS):

| Corrida | Antes (B) | Después (B) |
|---|---:|---:|
| 1 |620376|498720|
| 2 |614168|498688|
| 3 |624432|498320|

Los nuevos tests de navegador se ejecutan en el mismo workflow de
los tres motores. El Maven fixture auténtico no se ejercitó localmente;
su gate remoto no se modifica.

Calificación local: test focal nativo race inicial 5/5 PASS (1.273 s);
suite focal final `go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .`
PASS 4.303 s; `go vet .` PASS. Node WASM
`GOMAXPROCS=1 node --liftoff-only --stack-size=8192 wasm_exec_node.js test.wasm -test.run 'WISP|Wisp|wisp|PuenteWisp' -test.count=1`
PASS. Microbenchmark `go test -run '^$' -bench '^BenchmarkWISPColaPropiedad$' -benchmem -benchtime=200ms -count=2 .`
mantiene 34.848 B/op, 3 allocs/op en copia y 18.464 B/op, 2 allocs/op
en adopción en ambas muestras (idéntico a evidencia 321; no se infiere
una aceleración temporal). La base Node reprodujo el fallo.
El nuevo CI se califica por el SHA exacto después del push.

# wispd

Relay WISP v1.2 propio, en Go, para la pestaña de apkc-studio. Vive en su propio
módulo (`go.mod`, Go 1.24) para que `github.com/gorilla/websocket` **no entre**
en el wasm de `apkc/`. Es la única dependencia externa; su licencia BSD-2-Clause
está en `LICENSE-gorilla.txt`.

## Arranque

```sh
cd tools/wispd
/home/leonisauro/sdk/go1.27.5/bin/go build -o wispd .
./wispd -addr :443 -cert /ruta/cert.pem -key /ruta/key.pem
```

Sin `-cert`/`-key` el servidor habla `ws://` (para pruebas locales). Hay dos
paths **exactos**: `/wisp/` (siempre) y `/wisp-general/` (solo con
`-destinos general`); cualquier otra ruta recibe 404. `-origenes` solo **añade**
orígenes al primer path; el de producción ya está incluido. El segundo path
exige su propia clave de consentimiento con `-origenes-generales`.

El límite de memoria se fija dentro del proceso con `debug.SetMemoryLimit(512<<20)`
en `main.go:14-18`. Es el único mecanismo: no hace falta exportar `GOMEMLIMIT`.
`TestLimiteMemoriaActivo` comprueba que está activo.

## Banderas

| Bandera | Por defecto | Qué hace |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8800` | dirección de escucha |
| `-destinos` | `maven` | `maven` sirve solo `/wisp/`; `general` añade `/wisp-general/` |
| `-origenes` | vacío | orígenes adicionales para `/wisp/`, separados por comas |
| `-origenes-generales` | vacío | orígenes autorizados en `/wisp-general/`, separados por comas |
| `-cert` / `-key` | vacíos | TLS; si faltan, sirve `ws://` |
| `-credito` | `64` | paquetes del `CONTINUE` inicial (`streamID=0`), 1..64 |
| `-maxstreams` | `8` | máximo simultáneo y acumulado de CONNECT por conexión, 1..128 |
| `-dev` | falso | añade `http://127.0.0.1:8801`, `:8787` y `:8791` |

La allowlist de `Origin` contiene **exactamente** `https://apkc-studio.surge.sh`
en producción. El dominio del servidor (`wisp.dolci-vita.link`) no es un origen
del navegador y no se incluye. Un `Origin` vacío, `null` o ajeno recibe 403.
Es falsificable con `curl`, así que **no es autenticación**.

Hay **dos niveles de acceso independientes**. `/wisp/` mantiene la política
Maven: solo `repo1.maven.org:443` y `repo.maven.apache.org:443` por TCP.
`/wisp-general/` solo existe con `-destinos general` y exige, además, un
`Origin` de `-origenes-generales`: con `-destinos general` pero sin esa lista,
el path general recibe 403 aunque el `Origin` valga para Maven. Tampoco se
heredan los orígenes de producción ni los de `-dev`, y un `Origin` general no
abre `/wisp/`. **No hay proxy abierto por defecto.**

La allowlist de **destinos** (`destinos.go`) es la que impide el proxy abierto.
En el nivel general admite cualquier nombre DNS bien formado (expresión literal
en `destinos.go`, con al menos dos etiquetas, sin guiones en los extremos y
hasta 253 caracteres **de host**, sin contar el puerto) por el puerto 443 y TCP,
siempre que **todas** las IP resueltas sean globalmente enrutables. Se mide el
criterio «no enrutable globalmente», no «público»: se deniegan literales IP,
loopback (`127/8`, `::1`), privadas (`10/8`, `172.16/12`, `192.168/16`,
`fc00::/7`), link-local (`169.254/16`, `fe80::/10`), multicast, la dirección no
especificada y los bloques `100.64.0.0/10`, `192.0.0.0/24`, `192.0.2.0/24`,
`198.18.0.0/15`, `198.51.100.0/24`, `203.0.113.0/24`, `240.0.0.0/4` y
`2001:db8::/32`. IPv6 sólo admite el espacio unicast global 2000::/3,
excluyendo 2001::/23, 2002::/16 y 3fff::/20. El DNS es absoluto y todas sus
respuestas se validan antes de probar las direcciones numéricas con el mismo plazo. `localhost` (con o sin punto final) no pasa la expresión; los
nombres totalmente cualificados como `example.com.` **sí se normalizan**
quitando el punto final, igual que en la política Maven, antes de validarlos.
Los CONNECT denegados reciben `CLOSE 0x41` (datos inválidos/reservados) o `0x48`
(destino bloqueado, p. ej. UDP o un host ajeno a Maven).

## Cotas y crédito

Trama máxima de lectura 1 MiB + 5 bytes y 4096 paquetes coalescidos por
mensaje (se rechaza el mensaje completo antes de aplicar un exceso o un resto
malformado); cola de 64 paquetes de 16 KiB por flujo
(1 MiB) y 1024 paquetes globales (16 MiB), con contrapresión en el socket;
8 flujos por conexión y 16 sesiones (la reserva incluye el handshake);
dos plazas adicionales solo para entregar `CLOSE 0x49` en stream 0 por
compatibilidad; saturadas ambas, HTTP 503 con Retry-After sin Upgrade.
64 sockets aceptados en total, incluidos HTTP y TLS previos a Upgrade;
handshake WebSocket de 5 s y cierre de rechazo de 1 s en total; lectura de
cabeceras y escritura HTTP de 10 s;
DNS y dial comparten un tope de 5 s; en TCP de doble pila, se prueba la
familia alternativa a los 300 ms (o antes si falla la preferida), como máximo
dos intentos simultáneos por flujo, únicamente a IP previamente validadas.
Si no hay conexión, `CLOSE 0x43` (o `0x42`/`0x44` según el error);
inactividad de 120 s con ping de 30 s y escritura de 15 s. Además hay
FIFO de entrada por flujo (16 MiB de carga pendiente global), DNS y dial
por flujo cancelables. UDP (8 KiB) funciona exclusivamente bajo política
interna de pruebas; ambas políticas de producción lo deniegan.

El `CONTINUE` inicial (`streamID=0`, `-credito`) da crédito al cliente para
enviar DATA; el relay renueva tras recibir y drenar una ventana completa,
sin sobreconceder paquetes en vuelo. Si se excede el crédito o los topes,
se cierra el flujo con 0x49. En la
otra dirección, un `CONTINUE` del cliente (extensión propia) limita los DATA que el relay le envía; cero pausa,
hasta que llega el primero no hay tope, por compatibilidad con los clientes
Wisp v1 de este repo, que no lo envían. En UDP no hay contabilidad de crédito.

## Motivos de cierre

Tabla verificada el 2026-11-25 en la spec v1.2:
https://github.com/MercuryWorkshop/wisp-protocol/blob/v1/protocol.md
(la propia página la identifica como «Version 1.2» y la licencia es CC-BY-4.0 de
ading2210). Se usa `0x01` sin especificar, `0x02` voluntario, `0x03` error de
red, `0x41` información inválida/dirección reservada, `0x42` host inalcanzable,
`0x43` tiempo de espera, `0x44` conexión rechazada, `0x47` transferencia TCP
agotada, `0x48` destino bloqueado por el proxy y `0x49` conexión limitada.

## Alcance de esta fase

El relay queda listo y fail-closed: no se ha desplegado ni medido nada. El
núcleo `apkc/depswisp.go` sigue pidiendo `/wisp/` por comparación exacta, así
que la pestaña todavía no puede usar `/wisp-general/`; habilitar al cliente y
su consentimiento explícito es trabajo posterior. Tampoco se ha medido
`example.com`: esa comprobación y el arranque con `-destinos general` quedan
pendientes.

## Pruebas

```sh
GOTMPDIR=$HOME/.cache/apkc-web/wispd/gotmp go test ./...
go vet ./...
gofmt -l .
```

## EOF TCP y comprobación del despliegue

El EOF de lectura TCP es un cierre ordenado, no un aborto. El productor
marca el EOF antes de encolar los últimos bytes (incluido `Read(n>0, EOF)`),
cierra la cola cuando termina y el consumidor escribe los DATA en FIFO,
respeta sus créditos y emite un solo CLOSE/02 al final. Los errores de red,
cancelación y desconexión siguen la vía de aborto; el consumidor descarta
la cola hasta su cierre y libera los tokens que recibió, sin modificar
las políticas de destinos, Origin, TLS, memoria ni crédito.

Pruebas focales, suite previa y detector de carreras:

```sh
go test -race -count=20 -timeout=120s -run 'TestEOF|TestAborto|TestDesconexionDuranteDial'
go test -race -count=5 -timeout=120s ./...
go vet ./...
```

La sonda `cmd/wispcheck` realiza un handshake WISP autorizado y otro
denegado, TLS con validación de certificados y una descarga Maven inmutable
de Kotlin stdlib 1.9.0. Exige HTTP 200, cuerpo íntegro, SHA-256 exacto
y CLOSE/02 posterior; no reintenta ni admite un cuerpo cortado.
Solo permite WSS salvo el relay de prueba en una IP loopback. Ejecútese
contra el binario en prueba y, tras un despliegue autorizado, contra el
servicio real usando un Origin ya permitido por su configuración (sin
añadir excepciones para la sonda):

```sh
go build -trimpath -buildvcs=true -o /ruta/de/trabajo/wispd .
go version -m /ruta/de/trabajo/wispd
sha256sum /ruta/de/trabajo/wispd
go run ./cmd/wispcheck -relay wss://wisp.dolci-vita.link/wisp/ -origin https://apkc-studio.surge.sh
```

**No es evidencia de despliegue.** Antes de sustituir el servicio, verificar
en el VPS la unidad efectiva, `MainPID`, el ejecutable real, arquitectura,
SHA-256 y procedencia VCS del binario; guardar una copia exacta con permisos
y propietario intactos y verificar su hash. Usar el binario de la
arquitectura del servicio con SHA y VCS identificados, sustituirlo de forma
atómica y reiniciar solo `wispd.service`. Comparar la unidad y los drop-ins
antes y después, verificar `active`, el binario cargado y los handshakes/HTTPS.
Ante cualquier fallo, restaurar atómicamente el binario de respaldo,
reiniciar solo el mismo servicio y verificar la restauración. No modificar
la configuración de Origin, TLS, systemd ni otros servicios.

### Diagnóstico local sin datos de usuario

`-metricas-intervalo=30s` habilita JSON periódico de totales de proceso,
sin endpoint HTTP ni etiquetas de host, IP, Origin o ID de flujo. Por defecto
0 (desactivado), valor positivo mínimo 1s. No se registran los errores crudos
de destino o HTTP. Los totales de tramas escritas no son bytes garantizados
recibidos por la aplicación final; el snapshot no es transaccional. Los
picos de entrada y de paquetes de salida indican carga de cotas observada.
`sesiones_activas` cuenta plazas normales ocupadas, incluso durante el
handshake; `sesiones_admitidas` solo incrementa tras un Upgrade correcto.
Las denegaciones se cuentan antes de intentar un Upgrade de rechazo.
El listener limita a 64 sockets aceptados antes de HTTP/TLS; la cola TCP
del kernel queda fuera de esta cota. Las cotas no autentican al cliente ni
garantizan disponibilidad ante saturación; el perímetro necesita sus propios
límites y controles de acceso.


### Banco local de carga sostenida

Con Go fijado, sin red exterior, WebSocket TLS autenticado con la CA de prueba
y destinos TCP loopback reales:

```sh
GOMAXPROCS=2 APKC_WISP_CARGA_RONDAS=512 go test -v -run '^TestCargaSostenidaWISP$' -count=1 .
GOMAXPROCS=2 APKC_WISP_CARGA_SESIONES=16 APKC_WISP_CARGA_RONDAS=2048 go test -v -run '^TestCargaSostenidaWISP$' -count=1 .
```

Ocho flujos por sesión, dos pequeños y seis de 16 KiB; cada eco se compara
byte por byte, incluido el número de ronda y de flujo. Mide RTT p50/p95/p99,
caudal útil en ambas direcciones, presión de colas, HeapAlloc, RSS (Linux)
y liberación de sesiones/flujos. Un destino tiene retraso controlado de
15 ms y luego se recupera sin cerrar los flujos. Los procesos cliente, relay
y destinos comparten el proceso Go: heap/RSS no representan solo al relay;
el retraso de aplicación no equivale a pérdida de paquetes ni a WAN.


### Aislamiento del presupuesto de salida entre WebSockets

Los 1024 paquetes globales de salida se distribuyen en 896 compartidos y
8 privados por cada una de las 16 sesiones admitidas. No se aumenta su cota:
un WebSocket puede ocupar como máximo 904 (su parte más toda la bolsa común);
los demás conservan su parte incluso cuando se revoca el crédito de los DATA
ya encolados. La propiedad del permiso viaja con cada paquete hasta envío o
aborto. Es una garantía entre sesiones, no una nueva ventana de crédito ni una
garantía individual para cada flujo dentro de la misma sesión. Las políticas
de destinos, TLS y Origin permanecen intactas.

La entrada aplica el mismo aislamiento en bytes: 14 MiB comunes y 128 KiB
privados por cada sesión admitida, dentro de los 16 MiB agregados existentes.
Si una trama necesita más que la parte privada libre, se reserva el resto
de la bolsa común; si no cabe se revierte la reserva completa y se limita
sólo ese flujo, sin bloquear al lector WebSocket. La cuota privada garantiza
espacio para tramas ordinarias, no una trama individual mayor que la cuota
cuando la bolsa común está ocupada. Se conserva la ventana TCP y semántica UDP.

### Admisión del transporte cliente antes de copiar

El cliente WebSocket JS/WASM verifica los 32 MiB de carga y 4096 eventos
pendientes antes de copiar un ArrayBuffer normal a Go. Rechaza una trama
sin cupo sin asignar su carga en el heap Go; conserva los eventos
previamente admitidos en orden. No altera el tratamiento de prefijos
grandes, el crédito, los límites de flujo ni las políticas del relay.
Véase [§339](../../docs/evidencia/339-wisp-admision-transporte-2027-01-02.md).

El cliente también difiere la construcción de DATA hasta tomar la puerta
global de envío con crédito y plazo vigentes. Para WebSocket JS/WASM la
copia espera hasta que haya drenado bufferedAmount dentro de la cota
prospectiva; se vuelven a comprobar el estado y generación antes de Send.
Una cancelación previa a ese punto no necesita copiar su carga.
Véase [§340](../../docs/evidencia/340-wisp-admision-envio-2027-01-02.md).

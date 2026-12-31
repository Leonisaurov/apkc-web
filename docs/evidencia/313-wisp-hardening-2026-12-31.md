# §513 — Endurecimiento de extremo a extremo de WISP (en verificación)

Fecha: 2026-12-31. Rama exclusiva `feat/wisp-end-to-end-hardening`. Base
`884decc84d8bc128456089a38fe4ba55ff33e79b` de
`fix/wispd-orderly-eof-20261231`, descendiente de la integración y de main.
El fix de EOF de Jerome se conserva entero; no se modificó el VPS, Pages,
Surge, main ni las ramas de otros agentes.

## Arquitectura y fronteras

1. Studio (`deps.js`, `wisp.js`, `wisp-puente.js`, `hospedador.js`):
   solicitud Maven explícita, decisión de consentimiento por relay, bundle de
   CAs y huella, validación de ruta/coord., puente al worker vivo o comando
   `wisp-get` en reposo. El acceso general tiene otra decisión y ruta. No hay
   un socket por defecto. La salida exitosa contiene bytes, SHA-256 y ruta.
2. APKC (`depswisp.go`, `puente_wisp.go`, `wisp_get*.go`, `wisp.go`):
   validación de configuración y destino, cliente multiplexado, TLS con nombre
   de servidor y raíces explícitas/sistema, HTTP acotado. El módulo nativo
   no ofrece WebSocket real: las pruebas nativas emplean transportes de memoria.
3. Go/WASM (`wispws_js.go`): WebSocket binario del navegador, eventos FIFO
   acotados por bytes y cantidad, contrapresión de envío mediante bufferedAmount,
   conexión y cierre. El relay no descifra TLS de destino.
4. `tools/wispd`: upgrade con Origin permitido y path exacto, CONTINUE inicial,
   reserva de flujo antes de DNS, validación de todas las IP, conexión numérica
   sin repetir DNS, FIFO por flujo hacia TCP y del TCP al WS, CLOSE tras drenar
   EOF normal. Los semáforos y cotas no se comparten con el contenido del TLS.

Especificación primaria: [WISP v1.2](https://github.com/MercuryWorkshop/wisp-protocol/blob/29a27e29d9e6ef4566a6027f5350e6971b31d34a/protocol.md).
CONNECT, DATA, CONTINUE y CLOSE usan tipo u8 e ID u32 LE y las cargas de esa
versión. La coalescencia de CONTINUE/CLOSE de tamaño fijo es tolerancia propia
(no una promesa adicional de la spec); CONNECT/DATA ocupan el resto del mensaje.
La spec requiere UDP, pero la política **Maven/general de producción solo permite
TCP/443**; el eco UDP existe exclusivamente bajo política de prueba inyectada y
el cliente de APKC es TCP. Compatibilidad v1.2 parcial y deliberadamente
restringida. CONTINUE del cliente al relay es extensión de compatibilidad propia;
cero pausa la salida y el cliente APKC habitual no lo emite. CONTINUE inicial
anuncia ventana por flujo; se renueva cuando se recibe y drena íntegramente esa
ventana, sin sobrecontar paquetes en vuelo. No se afirma compatibilidad íntegra
con relays externos ni WISP v2.

## Matriz de compatibilidad y amenazas

| Superficie | Evidencia propia | Frontera |
|---|---|---|
| EOF TCP ordenado, n>0/EOF, FIFO, abortos, tokens | Suite relay heredada + regresiones, repetida con `-race` | No se cambia el fix original |
| Multiplexado con DNS bloqueado y TCP sin lector | Dos pruebas rojas antes, verdes tras aislar los tres trabajadores de cada flujo | Ventana de subida acotada; no hay prioridad de QoS |
| Crédito y cierre | Exceso cierra el flujo; desconexión durante DNS cancela y devuelve tokens; subida de 1,25 MiB, crédito de salida y FIFO previos pasan | Ventana 1..64, tope de CONNECT acumulado, no renovación anticipada |
| Origen y dos endpoints | Pruebas 403, rutas separadas, relay local real 403/101 | Origin **no autentica** clientes no navegador; no es suficiente para un relay general público |
| Destino y DNS | IPv6 especial que antes pasaba, texto/WS vacío, IP pública positiva, mezcla pública/privada y fallback sobre IP validada | Prefijos especiales bloqueados fail-closed; una IP global puede tener ruta interna del operador. Firewall/egress del VPS e identidad/auth requieren revisión separada |
| TLS | Eliminada la opción de omitir verificación (configuración antigua true rechazada); CA y nombre erróneos rechazados en WASM real | CA de fixture explícita, no se sustituye la CA real de Maven |
| HTTP | CL, chunked, truncamiento, bytes extra, CL/TE ambiguos, signo, CRLF, espacios indeseados; Maven no sigue redirecciones ni confunde 3xx con ausencia | Sin close-delimited, trailers o extensiones de chunk; solo 404/410 prueban siguiente extensión; general no sigue Location |
| Memoria cliente | Cola WS previa sin límite y errores reordenados; techo de 32 MiB/4096 eventos y FIFO; 16 MiB flujo, 64 MiB global, límite de fragmentos y backing array retenido; eventos JS retirados al cerrar | No equivale al RSS total de Chromium; presupuestos separados |
| Relay real desde Chromium | TLS/HTTP positivos 99.017 bytes exactos del cuerpo conocido, negativo truncado, CA/nombre; fixture Maven auténtica 1.708.006 bytes | DNS y socket externos no simulados solo en prueba Maven directa pendiente, fixture local tiene resolver/dialer inyectados |
| Studio en reposo | Sonda actualizada para rechazo sin consentimiento y aviso real, 9/9, 22 peticiones 0 externas, 0 WS externos, page y worker | No es el gate completo de build APK/AAB |
| Otros navegadores | Chromium 159.0.8154.112 real. Firefox 162.0.1 y WebKit 27.2 descargados; fallaron antes de abrir la página por perfil y dependencias del host | CI de rama preparado; no declarar Firefox/WebKit verdes |
| Abuso y datos | Cotas de conexiones, flujos, memoria, timeout de DNS/escritura, rutas y origen; no se abren puertos nuevos | Autenticación por usuario, cuotas por identidad, límites de red del operador, métricas de despliegue pendientes de decisión |

Origin no autentica: un cliente fuera del navegador puede falsificarlo. Los dos
endpoints no heredan permisos; el acceso general sigue apagado por defecto. La
política de egress debe estar también en red/firewall; ningún filtro de
direcciones sabe por sí solo la topología del VPS. Recomendación para post-gate:
token de sesión corto o identidad verificada, cuota por identidad/IP y límites
de tasa, sin cambiar silenciosamente los orígenes o destinos autorizados.

## Cambios y commits remotos verificados

- `6a8f1e090620902db8c17c370240f604893ca812`: IPv6 especial, rechazo de
  mensaje no binario/vacío, crédito antes de reserva global.
- `d9c273b8007db69da2e51996c15816c09ffa87f2`: plazo de escritura WS y TCP,
  escrituras cortas y cierre por transferencia agotada.
- `b304adf172edcaea8d3ec17239d90623beb3a53e`: DNS/dial y escritura de entrada
  aislados por flujo, FIFO, crédito, cancelación, cota global de entrada.
- `6af175baab4da0e21a98d5f74a1caea8738375ac`: segunda IP validada si falla la
  primera, DNS absoluto, búfer WS reutilizado y perfil previo de asignaciones.
- `ca0debdb32933be1e392e0bcbef9fdf8c1c7fc45`: TLS estricto, memoria y
  metadatos de colas, eventos ordenados y retirada al cierre, navegador real.
- `32fe60bcb5a5a50d2fe13ff9125262c181b43090`: marcos HTTP estrictos, chunked Maven,
  SHA-256 de artefacto Maven auténtico, conductor de navegador, Studio gitlink
  `dd9744208ec3589903b8e9d1311fb3cd072e2672` en la rama exclusiva de
  `Leonisaurov/apkc-studio` (solo sonda, no producción).
Todos los árboles remotos se cotejaron con los árboles locales probados; los
objetos de commit tienen otros SHA por metadatos del conector GitHub. No se
forzó ningún ref.

## Evidencia reproducible

Entorno: Linux amd64, AMD EPYC 9V74; Go 1.24.13 para relay/nativo inicialmente,
Go 1.24.0 canónico de APKC para WASM. Se comprobó SHA-256 de tarballs oficiales;
`wasm_exec.js` coincide con `0c949f4996f9a89698e4b5c586de32249c3b69b7baadb64d220073cc04acba14`.
Node v24.24.0; para evitar OOM de compilación JIT en el host, se ejecutó su
lanzador WASM con `--liftoff-only --stack-size=8192`, conservando las aserciones.

```sh
git submodule update --init --recursive
sh tools/materializar-emulador.sh
(cd tools/wispd && go test -race -count=3 ./...)
(cd tools/wispd && go test -run '^$' -fuzz '^FuzzDecodificarTramaWISP$' -fuzztime=8s -parallel=2 .)
(cd apkc && go test -race -run 'WISP|Wisp|wisp|PuenteWisp' -count=2 .)
(cd apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o /ruta/wisp-browser.test.wasm .)
(cd apkc && node --liftoff-only --stack-size=8192 "$(go env GOROOT)/lib/wasm/wasm_exec_node.js" /ruta/wisp-browser.test.wasm -test.run 'WISP|Wisp|wisp|PuenteWisp' -test.v -test.count=1)
```

- Falsaciones previas rojas: nueve IPv6 especiales, WS texto/vacío, token
  retenido sin crédito, escritura TCP corta, DNS y escritura bloquean flujos
  independientes, overflow de eventos sin tope, eventos reordenados, cola de
  backing array parcialmente leído, más de 4096 fragmentos mínimos, config TLS
  insegura, eventos JS que quedaban instalados, chunked Maven completo rechazado,
  parser que admitía LF, signo y nombre con espacio, una redirección que agotaba
  tres conexiones. Cada una tiene prueba focal en los ficheros nuevos/modificados.
- Relay: 5 repeticiones `-race` tras aislar DNS/TCP (9.611 s), 3 tras fallback
  (7.814 s), 3 tras reutilización del búfer (6.007 s). Fuzz inicial 68.373
  ejecuciones en 8 s, 39 corpus interesantes acumulados, PASS.
- Cliente: `go test -race -run 'WISP|Wisp|wisp|PuenteWisp' -count=2 .` PASS
  (6.125 s); Go/WASM focal PASS; regresiones de la cola, orden y liberación de
  eventos PASS. No se afirma la suite completa de APKC.
- Navegador, con Go 1.24.0 y Chrome for Testing 159.0.8154.112: 2 corridas finales
  del fixture Maven PASS (3.650 s); HTTP CL/chunked 99.017 bytes SHA-256
  `e4afa8edc6d9fe3fddf02049e40a94c1c85e6bdff63593b1ee226ee3e31b6aa9`;
  JAR auténtico de Kotlin 1.9.0 1.708.006 bytes SHA-256
  `35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e`.
  El JAR se obtuvo por HTTPS de repo.maven.apache.org, no se versiona ni se
  reconstruye, y se retransmitió por el relay local con TLS de fixture.
  Prueba explícita del relay con Maven remoto desde esta máquina:
  DENIED_ORIGIN=403, AUTHORIZED_ORIGIN=101, CLOSE/42 de resolución DNS. No
  se tocó el relay público; esto **no** califica DNS remoto ni descarga WISP
  real de Maven fuera de la fixture.
- Studio sonda previa fallaba en consentimiento antes de llegar al error de
  huella; la sonda corregida lo comprueba por separado y autoriza por el aviso
  antes de falsificar la huella. Salida: 9 comprobaciones verdes, 22 peticiones,
  0 fuera de origen, 0 WS; `node studio/prueba-wisp-gates.mjs` verde.

Comando de navegador y artefacto (el certificado y el DNS inyectado solo existen
adentro del test; la aplicación y su relay de producción quedan cerrados):

```sh
curl -fL https://repo.maven.apache.org/maven2/org/jetbrains/kotlin/kotlin-stdlib/1.9.0/kotlin-stdlib-1.9.0.jar -o /ruta/kotlin-stdlib.jar
APKC_WISP_BROWSER_WASM=/ruta/wisp-browser.test.wasm \
APKC_WISP_BROWSER_EXEC_JS="$(go env GOROOT)/lib/wasm/wasm_exec.js" \
APKC_WISP_MAVEN_FIXTURE=/ruta/kotlin-stdlib.jar \
CHROME_BIN=/ruta/chrome-headless-shell \
go -C tools/wispd test -v -count=2 -run '^TestNavegadorWISPReal$' .
```

## Medición antes/después, sin ocultar la regresión en paquetes pequeños

5 pares alternados, `GOMAXPROCS=2`, Go 1.24.13,
`BenchmarkRelayEcoTCP`, `-benchtime=300ms -benchmem` sobre binarios de test de
la base y candidato, TCP y WS loopback reales (el benchmark cuenta ida/vuelta).
Medianas, no latencia WAN ni carga saturada.

| Tamaño | Base ns/op | Candidato ns/op | Base MB/s | Candidato MB/s | B/op base→candidato | allocs/op base→candidato |
|---|---:|---:|---:|---:|---:|---:|
| 64 B | 51.769 | 71.107 | 2,47 | 1,80 | 1.182→733 | 6→6 |
| 16 KiB | 368.030 | 280.380 | 89,04 | 116,87 | 187.047→119.204 | 30→19 |

Antes de optimizar, el perfil de asignación encontró 82,93 % en io.ReadAll
(Gorilla ReadMessage en ambos extremos del ensayo). Se redujo la asignación y
reutilizó el búfer en el servidor; en esta pareja la mediana de 16 KiB mejora y
la de mensajes pequeños empeora. La máquina presentó variación considerable
entre tandas y compilaciones simultáneas; no se extrapola el porcentaje a
producción. La asignación por 16 KiB baja alrededor del 36 %. El coste de
handoff para aislar sockets lentos debe medirse con concurrencia y latencia WAN.
`go test -c` de ambos árboles, y cinco alternancias de
`./<test> -test.run '^$' -test.bench BenchmarkRelayEcoTCP -test.benchtime=300ms -test.benchmem`
reproducen la comparación.

## Pendientes de cierre

- CI de rama aislada; Maven real por relay propio en runner con DNS y TCP públicos,
  Chromium/Firefox/WebKit y check de Studio sobre el SHA final.
- Comparación bajo concurrencia, CPU/RSS y sesiones prolongadas, fuzz de estados
  más allá del parser, revisión de suministro y autenticación/rate limits; no
  concluir «sin vulnerabilidades» por pruebas focales.
- Configuración y despliegue son fase independiente, requieren autorización y
  rollback. No se modificó la producción ni se afirma cierre de la fase WISP.

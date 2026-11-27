## 406. Primera medición CDP del botón de red general (2026-11-27)

Primera medición del botón de red general contra el relay real, conducida por CDP
desde la pestaña. **Falló**: no se alcanzó el túnel del §403. El fallo se conserva
tal como se midió; la repetición al final de este § sí obtuvo el cuerpo real de
la pestaña. Esta medición se integró en el índice cuando tenía 376 entradas
(`§1` al `§406`: 377 filas con cabecera); tras `§407` el índice tiene 377 entradas
y 378 filas, según `AGENTS.md:11`.

### Oráculo

El frente es el conductor propio `/home/leonisauro/.cache/apkc-web/boton-relay-real/conductor.mjs`,
ejecutado con `node conductor.mjs` desde esa carpeta. Levanta el servidor estático
propio en `127.0.0.1:8813` y chromium con `--headless=new`, `--no-sandbox`,
`--remote-debugging-port=9443` y `--user-data-dir=…/chromium` (`conductor.mjs:24-36`).
El wasm servido es `/home/leonisauro/.cache/apkc-web/boton-relay-real/apkc.wasm`,
sha256 `03a75c2430930419a16ed7d63e1baa3631f8527abdf4a653f479ffdd0962ad8a`,
17.100.946 bytes (`sha256sum` y `ls -l`). El botón invoca `wisp-general-get` en un
disparo único, con la petición (CAs incluidas) en `go.env` y respuesta chunked
(`sitio/red-general.js:118-142`, `sitio/wisp-puente.js:38`).
Ids de conductos: destino del navegador `bd3856d8-82d0-43fb-a590-f62e5c7d9f7c`
(`resultado.json:56`) y `sessionId` del socket `5D38534A2C315D02DF032A0EFF172331`
(`resultado.json:24`).

### Salidas medidas

Contenido de `/home/leonisauro/.cache/apkc-web/boton-relay-real/resultado.json`
y de `conductor.out`, sin reescritura:

- Caso A (rechazo en el diálogo): `0 WebSockets` (`socketsAntes: 0`, `sockets: []`),
  estado `red-sin-respuesta: consentimiento general rechazado en el diálogo`,
  `eventos: []` (`resultado.json:5-10`, `:49`; `conductor.out:2-9`).
- Caso B (consentimiento aceptado): **1 WebSocket** a
  `wss://wisp.dolci-vita.link/wisp-general/`, `handshake: []`, `modeloCrudo: null`,
  error literal `red-sin-respuesta: wisp-general-get terminó con código 1: wisp-general-get: wisp: error del WebSocket del relay`
  (`resultado.json:14`, `:21-27`; `conductor.out:11-19`).

### Causa confirmada después

- `Origin: http://127.0.0.1:8813` → `403`; `8801` y producción → `400`;
  `mal.example` → `403`. Control de acceso del relay; en esta primera medición
  no se obtuvo cuerpo de respuesta, pero los códigos y sus cuerpos se midieron
  después por curl de solo lectura (ver la salvedad de la repetición).
- Causa adicional: `pestana.js:3869` usaba `documento` sin definir; se parcheó
  solo en la copia de caché para poder medir. Verificado después:
  `studio/pestana.js:3869` y la copia de caché ya leen `document`.
- El PEM de `cas-wisp.js` tiene 178255 bytes (`cas-wisp.js:5`) y excede el tope
  de ~8 KiB de `wasm_exec.js`: `total length of command line and environment variables exceeds limit`.
  La copia de caché subió el tope a 24 MiB solo en banca (`goroot/lib/wasm/wasm_exec.js:506-514`).

### Fronteras

- En **esta primera medición** no se obtuvo cuerpo real ni código HTTP en la
  pestaña; `handshake: []`. La repetición más abajo sí lo obtuvo.
- El relay general ya medido por cliente Go (`§403`) no se alcanzó desde la pestaña.
- El parche de GOROOT fue solo de caché, no de producto; no se afirma que la app funcione.
- Los códigos `403`/`400` de esta primera medición no tenían aquí comandos de
  reproducción; la medición posterior por curl (otro frente) está transcrita en
  la salvedad de la repetición, más abajo.
- Este bloque original no re-ejecutó CDP, chromium ni red: solo leyó los ficheros citados.
- Sin gate ni publicación.

### Criterio de cierre

Tras corregir `documento`, pasar el PEM por OPFS y arreglar el `Origin`: 0 sockets
al rechazar; 1 socket con respuesta 101, `handshake` no vacío y cuerpo real al
aceptar. La repetición cumplió el criterio: la fila `§406` está escrita en
`docs/evidencia.md`; el recuento en ese momento era 376 entradas / 377 filas,
hoy 377/378.

## Repetición CDP con cuerpo real (2026-11-26)

### Oráculo

Conductor `/home/leonisauro/.cache/apkc-web/repeticion-boton/conductor.mjs`, servidor
propio en `127.0.0.1:8813`, chromium `--headless=new` con CDP `9447`, perfil propio
(`/home/leonisauro/.cache/apkc-web/repeticion-boton/chromium`) y sin captura del
escritorio (`conductor.mjs:9-19`, `:40-52`). Las salidas quedaron en `conductor.out`,
`resultado.json`, `capturas/caso-{A,B}.png`, `respuesta-B2.json` y
`oraculo-example.html` de esa carpeta. El wasm servido tiene sha256
`5a88f390c91a8fd6cd73fc6b9ceb9d10b874de0cfff27847df01e01bfde15549` y 17.102.770
bytes; la fuente es el HEAD `824a995b19529b0f377de1e5ba00440167b627af`
(`integra la entrega de CAs por OPFS sin env`). `sitio/red-general.js` usa
`ruta_cas`/`prepararCASOficial` (`:11`, `:130`, `:142`) y ya no lleva
`pem: CAS_WISP_PEM`.

Comandos literales de la repetición y de la reverificación local de este frente
(el `curl` y los conductores se ejecutaron en la repetición; aquí solo se volvieron
a comprobar los hashes, el tamaño, la igualdad de bytes, el HEAD y la ausencia del
`pem`, sin red externa):

```sh
cd /home/leonisauro/.cache/apkc-web/repeticion-boton
node conductor.mjs > conductor.out 2>&1
node sonda-respuesta2.mjs > sonda-respuesta2.out 2>&1
curl -sS https://example.com/ > oraculo-example.html
sha256sum apkc.wasm cuerpo-relay.html oraculo-example.html
wc -c cuerpo-relay.html oraculo-example.html
cmp cuerpo-relay.html oraculo-example.html
git log -1 --format='%H %s' 824a995
grep -c 'pem: CAS_WISP_PEM' sitio/red-general.js
```

Salidas recortadas, literalmente:

```text
$ sha256sum apkc.wasm cuerpo-relay.html oraculo-example.html
5a88f390c91a8fd6cd73fc6b9ceb9d10b874de0cfff27847df01e01bfde15549  apkc.wasm
25ddf2c883e0d1958ea971d279a7e4f0fd446724ee3db7db19dadabd4a62e484  cuerpo-relay.html
25ddf2c883e0d1958ea971d279a7e4f0fd446724ee3db7db19dadabd4a62e484  oraculo-example.html
$ wc -c cuerpo-relay.html oraculo-example.html
 577 /home/leonisauro/.cache/apkc-web/repeticion-boton/cuerpo-relay.html
 577 /home/leonisauro/.cache/apkc-web/repeticion-boton/oraculo-example.html
1154 total
$ cmp cuerpo-relay.html oraculo-example.html
(sin salida, rc 0)
$ git log -1 --format='%H %s' 824a995
824a995b19529b0f377de1e5ba00440167b627af integra la entrega de CAs por OPFS sin env
$ grep -c 'pem: CAS_WISP_PEM' sitio/red-general.js
0
```

Los tres números CDP salen de `resultado.json`: caso A, `sockets: []` (`:12`) y
`estado` `red-sin-respuesta: consentimiento general rechazado en el diálogo`
(`:6`); caso B, `estado` `respuesta 200 de https://example.com/: cuerpo de 577 caracteres`
(`:535`), un socket con `url` `wss://wisp.dolci-vita.link/wisp-general/`
(`:544-549`) y `status: 101` en el handshake (`:556-565`). El evento
`Network.webSocketCreated` lleva la URL en `:832-835` y
`Network.webSocketHandshakeResponseReceived` el `status: 101` en `:841-848`.
`respuesta-B2.json:1` registra para B `codigo: 200`, `Transfer-Encoding: chunked`
y el cuerpo de 577 bytes con `<title>Example Domain</title>`.

| Campo | Valor medido |
| --- | --- |
| SHA del wasm | `5a88f390c91a8fd6cd73fc6b9ceb9d10b874de0cfff27847df01e01bfde15549`, 17.102.770 bytes (`sha256sum apkc.wasm`; fuente `824a995…`) |
| `origen` | `http://127.0.0.1:8813` (`resultado.json:920`), CDP `9447` (`:922`) |
| Sockets (rechazo / aceptación) | 0 / 1 (`resultado.json:12`, `:544-549`); el de B es `wss://wisp.dolci-vita.link/wisp-general/` |
| `handshake` | `status: 101` en CDP (`resultado.json:558`, `:841-848`) con `Network.webSocketCreated` y su URL (`:832-835`); el booleano del conductor `handshake101: false` (`:904`, `:913`) por no traer `response.url` el evento CDP |
| `#vista-red-estado` | A: `red-sin-respuesta: consentimiento general rechazado en el diálogo` (`:6`, `:9`); B: `respuesta 200 de https://example.com/: cuerpo de 577 caracteres` (`:535`, `:542`) |
| `modeloCrudo` | `null` en A (`:10`) y en B (`:541`): no hay APK previa en OPFS y `eventosPrevia: 0` |
| Cuerpo real | 577 bytes / 577 caracteres, byte a byte idéntico a `curl -sS https://example.com/` (`identicos: true` según el encargo); aquí reverificado con `cmp … …` (rc 0) sobre `cuerpo-relay.html` y `oraculo-example.html` |
| sha256 del cuerpo | `25ddf2c883e0d1958ea971d279a7e4f0fd446724ee3db7db19dadabd4a62e484`, el mismo en `cuerpo-relay.html` y en `oraculo-example.html` |
| Comando literal del conductor | `cd /home/leonisauro/.cache/apkc-web/repeticion-boton` y `node conductor.mjs > conductor.out 2>&1`; para el cuerpo, `node sonda-respuesta2.mjs > sonda-respuesta2.out 2>&1` |

### Salvedades

- Los booleanos del conductor `handshake101: false` y `cuerpoConLongitud: false`
  (`resultado.json:904-905`, `:913-914`) son del criterio del propio conductor:
  el evento CDP no trae `response.url` (la URL sí está en `webSocketCreated`) y
  el relay responde `Transfer-Encoding: chunked` sin `Content-Length`. El
  `status: 101` y el cuerpo real están medidos por separado, como se ve arriba;
  el criterio del conductor queda tal cual, sin reescribirlo.
- `modeloCrudo` quedó vacío porque no había APK previo en OPFS para
  `apkc preview` (`eventosPrevia: 0`). El conductor usa
  `apkc:previa-actualizada` (`conductor.mjs:194`). Lo medido es
  `modeloCrudo: null`.
- Una pasada intermitente dio `red-sin-respuesta: wisp-general-get terminó con código 1: wisp-general-get: red general: marco chunked cortado: EOF`
  (`resultado-respuesta.json:535`, `sonda-respuesta.out:532`); un reintento con
  perfil nuevo (`chromium-respuesta2`) volvió a 200 con cuerpo de 577 caracteres.
- Retirada del drop-in confirmada por curl de solo lectura, ejecutado por otro
  frente el `Fri, 27 Nov 2026 03:44:41 GMT`: los cuatro comandos salieron con
  rc 0 y el VPS no se tocó.

  ```sh
  ssh -o BatchMode=yes ubuntu 'systemctl cat wispd.service | grep -E "ExecStart|Drop-In"'
  curl -sS -i -X GET -H 'Origin: http://127.0.0.1:8813/' https://wisp.dolci-vita.link/wisp-general/ | head -8
  curl -sS -i -X GET -H 'Origin: http://127.0.0.1:8801/' https://wisp.dolci-vita.link/wisp-general/ | head -8
  curl -sS -i -X GET -H 'Origin: https://mal.example' https://wisp.dolci-vita.link/wisp-general/ | head -8
  ```

  La unidad efectiva ya no lleva `30-origenes-prueba.conf` ni `8813`: muestra
  `ExecStart=… -origenes http://127.0.0.1:8801 …` y
  `ExecStart=… -destinos general -origenes http://127.0.0.1:8801 -origenes-generales http://127.0.0.1:8801,https://apkc-studio.surge.sh …`.
  Respuestas: `8813` → `HTTP/2 403`, cuerpo `origen no autorizado`;
  `8801` → `HTTP/2 400`, `sec-websocket-version: 13`, cuerpo `Bad Request`;
  `mal.example` → `HTTP/2 403`, cuerpo `origen no autorizado`. El borrado de
  `30-origenes-prueba.conf`, el `daemon-reload` y el `restart` quedan como
  contexto transferido; lo medido aquí es el estado efectivo y esas tres
  respuestas.
- Frontera: **no** se afirma que las apps funcionen, ni gate, ni publicación.
  La fase sigue sin marcarse «hecha» por la regla 11 de `AGENTS.md`.

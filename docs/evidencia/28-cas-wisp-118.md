## 399. Bundle de 118 CAs para el modo general de WISP (2026-11-26)

Medido por otros frentes el 2026-11-26 y **transferido literalmente** a este registro: el worktree
`wisp-cas-118-nucleo` preparó los fixtures y los tests del núcleo, el worktree
`wisp-cas-118-pagina` sustituyó el bundle servido por la página, y la verificación viva del preview
y del relay comprobó el servicio. Este frente documental no re-ejecutó ninguna de esas mediciones:
solo leyó su caché. Sin `git push`, gate, CDP, chromium, red externa ni publicación.

El punto de partida es `§349`: allí se fijaron tres raíces del mismo `cacert.pem` de curl como
bundle incrustado en el propio origen, con el módulo WISP opt-in y apagado por defecto. Aquí se
amplía ese bundle a las **118 raíces** del store, se re-fija la huella del PEM normalizado y se
comprueba que el núcleo y la página aceptan el nuevo y rechazan el viejo.

### Medición

| Comprobación | Comando literal | Salida |
| --- | --- | --- |
| Bundle oficial, sha del fichero crudo | `sha256sum "$HOME/.cache/apkc-web/cas-curl/cacert.pem"` | `427c064216761a1e72a8b30f0d954d08cb6e4435a82091fb865afd20c8497285` |
| Bundle oficial, certificados | `grep -c 'BEGIN CERTIFICATE' "$HOME/.cache/apkc-web/cas-curl/cacert.pem"` | `118` |
| Normalización, solo bloques PEM | `awk '/-----BEGIN CERTIFICATE-----/{dentro=1} dentro {print} /-----END CERTIFICATE-----/{dentro=0}' "$HOME/.cache/apkc-web/cas-curl/cacert.pem" > "$HOME/.cache/apkc-web/cas-curl/cas-118-normalizado.pem"` | rc 0 |
| Huella fijada del normalizado | `sha256sum "$HOME/.cache/apkc-web/cas-curl/cas-118-normalizado.pem"` | `69d60370b6d680784c6be5dfbf5065e794d9333042a8af5099712536938b350b` |
| Tamaño del normalizado | `wc -c "$HOME/.cache/apkc-web/cas-curl/cas-118-normalizado.pem"` | `178255` |
| Bloques del normalizado | `grep -c 'BEGIN CERTIFICATE' "$HOME/.cache/apkc-web/cas-curl/cas-118-normalizado.pem"` | `118` |
| Bundle viejo, extraído de la página | `awk 'NR==8{…} NR>=8 && NR<=58{print}' /home/leonisauro/Develop/Go/apkc-web/studio/cas-wisp.js > …/cas-wisp-3.pem && sha256sum … && wc -c …` | `c2b67c490da9b82d68b77f88c924288faa78fcc66077088c530921053ff19a2c`, `3487` bytes, 3 certificados (GTS Root R4, ISRG Root X1 e ISRG Root X2) |
| Receta sobre la versión previa | `node --input-type=module -e "import('./cas-wisp.js').then(async m=>{const {createHash}=await import('node:crypto'); const b=new TextEncoder().encode(m.CAS_WISP_PEM); console.log(b.length, createHash('sha256').update(b).digest('hex'));})"` | `3487 c2b67c490da9b82d68b77f88c924288faa78fcc66077088c530921053ff19a2c`: la receta reproduce la huella vieja exacta |
| Huella en la página | `grep -n '69d60370' studio/cas-wisp.js` | `studio/cas-wisp.js:2534` fija `69d60370…350b`; no aparece ni la huella cruda `427c0642…` ni la vieja `c2b67c…` (`grep -rn -e c2b67c -e 427c0642` sobre los cuatro ficheros, rc 1) |
| Plantilla contra el fichero normalizado | `cmp …/cas-wisp-template.pem "$HOME/.cache/apkc-web/cas-curl/cacert-normalizado.pem"; echo rc=$?` | `rc=0`: byte a byte idénticos |
| Tope y mensaje | `grep -n 'MAX_CAS_BYTES\|256 KiB\|256 \* 1024' studio/wisp.js studio/prueba.js` | `studio/wisp.js:254`, `studio/wisp.js:380`, `studio/prueba.js:5623-5625`; sin mensaje de `64 KiB` |
| Regresión de la página | `node prueba.js` | `prueba: todo en orden` |
| Falsación de los gates WISP | `node prueba-wisp-gates.mjs` | `falsificación: los dos gates rechazan lo que tienen que rechazar` (rc 0) |
| Sintaxis | `node --check cas-wisp.js`, `node --check wisp.js`, `node --check prueba.js` | rc 0, sin salida |
| Coste de importar el módulo | `time node --input-type=module -e "import('./cas-wisp.js').then(m=>console.log(m.CAS_WISP_PEM.length))"` | `178255`; `real 0m0.052s`, `user 0m0.035s`, `sys 0m0.017s` |
| Focales del núcleo, desde `apkc/` | `tcr -r 256M -q -- env GOTMPDIR=$HOME/.cache/apkc-web/gotmp /home/leonisauro/sdk/go1.24.0/bin/go test -run 'TestCargarCAs118\|TestWISPTLS118' -v .` | `TestCargarCAs118`, `TestCargarCAs118RechazaViejo` y `TestWISPTLS118`: **3 PASS** (`ok … 0.020s`) |
| Suite completa del núcleo | `tcr -r 256M -q -- env GOTMPDIR=$HOME/.cache/apkc-web/gotmp /home/leonisauro/sdk/go1.24.0/bin/go test ./…` | `ok github.com/ajinasokan/apkc 215.800s`, rc 0, **0 FAIL** |
| Whitespace y caracteres ajenos | `git diff --check`; chequeo con `git diff -U0` sobre los cuatro ficheros | rc 0, sin salida; `líneas añadidas: 2501 caracteres de otros alfabetos: 0 []` |
| Pin del emulador durante las mediciones | `git -C studio rev-parse HEAD:apkc-emulador` | `c57446f33bfdb90b32b507929f19e7d6635b9582` |

Los tests del núcleo viven en `apkc/wisp_cas_118_test.go`: `TestCargarCAs118` (:76) exige 118
bloques y la huella nueva, `TestCargarCAs118RechazaViejo` (:103) exige el error literal «la huella
sha256 del bundle de CAs no coincide», y `TestWISPTLS118` (:119) hace el handshake con el bundle
nuevo y exige `x509: certificate signed by unknown authority` con una CA ausente. Los fixtures son
`apkc/testdata/cas-wisp-118.pem` y `apkc/testdata/cas-wisp-3.pem`; el commit del frente del núcleo
fue `a90894a07c6fe34e8f0ca9b62402cc320b9472b1` y el de la página `0018f2db3d480f1ba092f85c1a4dbd5ddb9d61ab`.

### Contrato

- El bundle viaja **como template literal en el propio origen** (`studio/cas-wisp.js`), sin
  `fetch`, sin CDN y sin subrecurso externo: conserva la decisión de la regla 4 y la forma de
  `§349`. No hay petición nueva que registrar y no entra en el service worker.
- La huella fijada es la del **PEM normalizado**, `69d60370…350b` (`studio/cas-wisp.js:2534`), no
  la del fichero crudo `427c0642…`: el crudo lleva líneas `#` que `validarCAsPEM`
  (`studio/wisp.js:279-300`, rechazo de bytes fuera de bloque en `:287-289`) no acepta.
- La huella se comprueba **dos veces**: en JavaScript (`studio/wisp.js:434-438`,
  `huellaPedida !== huellaReal`) y en el núcleo Go (`apkc/puente_wisp_js.go:185-188` ->
  `apkc/depswisp.go:327-330`). Cambiar el bundle sin cambiar la huella falla cerrado; el test
  `TestCargarCAs118RechazaViejo` demuestra que el bundle de 3 raíces ya no se acepta.
- El tope sigue siendo `MAX_CAS_BYTES = 256 * 1024` (`studio/wisp.js:254`), es decir 262144 bytes.
  Con 178255 bytes quedan 83889 bytes de margen. `studio/prueba.js:5623-5625` aserta 118 bloques,
  178255 bytes y el mensaje `/256 KiB/`.
- El módulo WISP **sigue opt-in y apagado por defecto**; el relay nunca es fuente de confianza.

### Fronteras

- El handshake positivo de `TestWISPTLS118` **añade la CA de prueba al pool de 118**: no hay
  claves privadas de las raíces reales, así que esa prueba verifica la carga y la validación del
  bundle, **no demuestra internet real**.
- El relay real sí estaba vivo: `wispd` activo con
  `ExecStart=/home/ubuntu/wispd -addr :443 -origenes http://127.0.0.1:8801 -cert … -key …`
  (`systemctl cat`, `LISTEN *:443`), con origen permitido
  `curl -sS --http1.1 -i -X GET -H 'Connection: Upgrade' -H 'Upgrade: websocket' -H 'Sec-WebSocket-Version: 13' -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' -H 'Origin: http://127.0.0.1:8801/' https://wisp.dolci-vita.link/wisp/`
  -> `HTTP/1.1 101 Switching Protocols`, `Upgrade: websocket`, `Connection: Upgrade`,
  `Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=` (el `curl` cierra con
  `curl: (56) OpenSSL SSL_read: … unexpected eof while reading, errno 0`), y origen ajeno
  `curl -sS -o /dev/null -w '%{http_code}\n' https://wisp.dolci-vita.link/wisp/` -> `403`.
  **Pero** ese handshake fue contra el endpoint `/wisp/` (Maven), no contra `/wisp-general/`.
- Por tanto, el handshake real del **relay general sigue incierto**: el modo general aún no está
  desplegado. **No se anuncia internet general**; este `§` cubre el bundle, su pin y los tests, no
  una navegación general verificada.

### Done esperado

- Bundle oficial crudo: `427c0642…7285`, 118 certificados; normalizado: `69d60370…350b`,
  178255 bytes, 118 bloques; viejo: `c2b67c…19a2c`, 3487 bytes, 3 certificados.
- Tope 256 KiB (262144 bytes), margen 83889 bytes, 118 bloques y 178255 bytes asertados en
  `prueba.js` junto al mensaje `/256 KiB/`.
- `node prueba.js` -> `prueba: todo en orden`; `node prueba-wisp-gates.mjs` -> `falsificación: los
  dos gates rechazan lo que tienen que rechazar`; importar el módulo cuesta `0m0.052s`.
- Tres focales PASS (`ok … 0.020s`) y suite `215.800s` con 0 FAIL; la positiva usa CA de prueba.
- Pin del emulador `c57446f33bfdb90b32b507929f19e7d6635b9582`.
- Relay con `-origenes http://127.0.0.1:8801`: `101 Switching Protocols` con el origen permitido
  y `403` con uno ajeno, sobre `/wisp/`; `/wisp-general/` sigue sin desplegar.

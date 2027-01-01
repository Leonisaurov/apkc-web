# WISP: cierre de rechazo interoperable y acotado (2027-01-01 UTC)

Base: `5203f67ab58bd5d2413d2c6237243e8f936d917a`.
Rama aislada `feat/go-toolchain-maintained-qualification`; sin despliegue.

## Hallazgo y evidencia previa

La ejecución [53083151060](https://github.com/Leonisaurov/apkc-web/actions/runs/53083151060) quedó roja en ambas variantes por `rechazo-sesion`: Firefox 162.0.1 falló 3/4 veces con «no se recibió el WebSocket de rechazo», aunque Chromium y WebKit pasaron 4/4 cada uno. Los ZIP 18379695191 y 18379605494 se descargaron y verificaron contra sus SHA-256 publicados (`eab0f393079c34d7ce130c6b2554e56b6d79f71942cbc6cfa0426fe6efc4cedf` y `c505765f9a609778415df0cc3e6786d9a29e3ac0fa90b3339226c6bb4c0f476b`).

El servidor enviaba CLOSE WISP 0x49 y cerraba abruptamente el TCP, antes del handshake WebSocket. Regression `TestLimiteConexiones` en base: 3/3 fallos, código 1006/EOF inesperado. Firefox local real reprodujo el mismo error 3/5 veces (29.853s) con el archivo del relay de la base mediante overlay de Go, conservando el WASM exacto probado.

El resto de los controles de la ejecución roja no convierte el conjunto en aprobado: cliente nativo race, WASM, fuzz en CI (108209 cliente, 329866 parser relay, 21462 estados), Maven auténtico (1708006 bytes, TLS verificado, SHA-256 `35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e`), latidos 125.01s y govulncheck sin vulnerabilidades conocidas encontradas.

## Corrección

Enviar primero CLOSE WISP binario, luego CLOSE WebSocket 1013 (Try Again Later), esperar la respuesta de cierre como máximo dentro del plazo original de un segundo. No se admite CONNECT/DATA de una sesión rechazada; se establece límite de lectura de 128 bytes y se descarta cualquier dato no de control. Dos reservas de rechazo siguen siendo el máximo; exceso recibe HTTP 503. El límite de sesiones normales, origen, destinos, TLS y demás políticas no cambia.

## Calificación local

Go 1.27.5 fijado, detector de carreras del host:
- `TestLimiteConexiones`: 10/10, exige CLOSE WebSocket 1013 posterior a CLOSE WISP 49.
- `TestCierreRechazoAcotadoSinRespuesta`, `TestSobrecupoLimitaUpgradesDeRechazo` y `TestLimiteConexiones`: 5 repeticiones verdes (6.345s); dos pares sin respuesta retienen únicamente sus reservas, tercero 503, ambas se liberan dentro del plazo acotado, cero flujos admitidos.
- `go test -race -count=2 ./...` del relay: PASS 14.203s. `go vet ./...`: PASS.
- Firefox 162.0.1, Playwright revisión 1589 desde CDN oficial alternativo, entorno HOME/XDG/TMPDIR escribible: 10/10 recorrido real (53.415s) con el mismo cliente WASM, razón CLOSE/49, Maven fixture, TLS de CA/nombre verificados y negativos, longitud/chunked/truncamiento.
- Chromium real 161.0.8219.4: 3/3 recorrido real (8.873s), mismos controles.

La primera tentativa local de iniciar Firefox no ejecutó las pruebas por directorio de perfil inaccesible; se resolvió usando directorios escribibles. No se considera evidencia de fallo del protocolo. WebKit y calificación integral del nuevo SHA quedan pendientes del CI exacto. No se afirma ausencia absoluta de errores ni se altera el criterio de CI.

# §337 — Reserva de salida WISP entre sesiones (2027-01-02)

**Alcance**: relay de rama aislada `feat/go-toolchain-maintained-qualification`, base exacta `c9a0bdcc0004f3089c65f3dbb4f67211cb4b65e2`. No se cambia cliente, protocolo, TLS, Origin ni egress. Go 1.27.5, Linux amd64, GOMAXPROCS=2, GOMEMLIMIT=1536MiB.

## Falsación y corrección

`go test -count=1 -run '^TestSalidaReservaEntreSesiones$' -v .` en `tools/wispd`: fixture de dos conexiones WebSocket reales locales con presupuesto compartido. El banco llena las colas de 16 flujos (64 DATA cada uno), revoca el crédito al llenar cada flujo, y no consume esos paquetes hasta el cierre. La base agotó las 1024 reservas; la segunda sesión no recibió DATA en la ventana de observación de 300 ms (rc1, 0,308 s). Modela la retención de paquetes ya encolados tras revocación, no una medición de latencia WAN ni una carga contra servidores externos.

Candidato divide las 1024 reservas existentes en 896 comunes y 8 privadas por sesión admitida (16×8), con prioridad a la privada antes de tomar de la común. El relay contabiliza el mismo semáforo global; cada descriptor en cola lleva el permiso que recibió y lo devuelve exactamente una vez, tanto al abortar antes de encolar como al consumir o descartar DATA. Una sesión puede retener como máximo 904 reservas: no puede agotar la parte de otras sesiones. No se garantiza una cuota por flujo dentro de la misma sesión. Las reservas privadas no prestadas reducen el máximo de memoria de salida utilizable por una sola conexión; el descriptor añade un puntero por ranura (8 B en amd64). No se amplía la cota global ni se cambian las ventanas de crédito.

- Focal race 5/5 con comprobación de 904/1024 y DATA íntegro `sano` en la otra sesión, 1,866 s. Tras cierre: cero permisos globales, comunes y privados de ambas sesiones. No se fuerza cierre ni se devuelve crédito anterior a los flujos pausados.
- Relay `go test -race -count=2 ./...`: PASS 13,246 s; `go vet ./...` rc0.
- Cliente producción idéntica, `go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .` PASS 6,311 s, vet rc0. WASM reconstruido `72c64a4bca881597e75adde540ac49f4ab011f3182e9e08dba4860136baf12d8`, igual byte a byte al candidato anterior, Node focal PASS.

## Carga pareada TLS real local

Compilar binario de base desde `git archive c9a0bdc tools/wispd`, y candidato en el mismo entorno. Ejecutar B,C,C,B sin otros bancos locales concurrentes con `APKC_WISP_CARGA_RONDAS=128 APKC_WISP_CARGA_SESIONES=8` y después 16. Todos los bytes verificados, 8/64 y 16/128 sesiones/flujos respectivamente, 258285568 y 516571136 B por dirección y ejecución, total 6198853632 B bidireccionales en las ocho corridas. Demora 15 ms de aplicación en fase degradada, no netem.

| Sesiones | Corrida | Sostenida MiB/s | Degradada MiB/s | Recuperada MiB/s | Pico heap B |
|---:|---|---:|---:|---:|---:|
|8|B1|431,41|92,52|448,47|8702624|
|8|C1|472,18|92,06|379,19|9512208|
|8|C2|383,59|93,27|278,05|10200592|
|8|B2|381,55|92,43|349,31|9165672|
|16|B1|398,20|177,94|418,46|18555384|
|16|C1|406,31|171,16|453,16|17480576|
|16|C2|391,68|183,69|399,75|18143056|
|16|B2|454,85|179,04|444,22|16304896|

Ocho PASS y reservas liberadas al final. Variabilidad visible, especialmente recuperación de 8 sesiones; no se reclama mejora de velocidad ni equivalencia estadística. El objetivo es aislamiento de memoria/salida sin pérdida de integridad.

## Navegador real

`APKC_WISP_BROWSER_WASM=<wasm> APKC_WISP_BROWSER_EXEC_JS=<GOROOT>/lib/wasm/wasm_exec.js CHROME_BIN=<chromium> go test -race -count=2 -run '^TestNavegadorWISPReal$' -v .`: PASS 15,738 s, 90/90 flujos terminados con cero reservas entrada/salida y cero sesiones; 24 sesiones de ciclo de vida y pruebas previas de WebSocket, TLS, tamaño, contrapresión, recuperación, memoria y créditos verdes. CI exacta pendiente al publicar. ART no se verifica localmente; no se despliega.

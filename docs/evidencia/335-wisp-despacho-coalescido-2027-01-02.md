# §335 — Despacho de controles coalescidos sin amplificación de heap (2027-01-02)

**Alcance:** cliente Go/WASM WISP, rama aislada `feat/go-toolchain-maintained-qualification`. Base exacta `3f1ddf108a1839389ff8605d895f417418c9fd04`. Go 1.27.5 oficial, Linux amd64, AMD EPYC 9V74, GOMAXPROCS=2 y GOMEMLIMIT=1536MiB. Sin cambios en egress, TLS, origen, relay, producción o protocolo de crédito.

## Falsación y cambio

El lector aceptaba un mensaje de 4096 CLOSE (24.576 B), pero antes de despacharlo construía un vector dinámico de paquetes, incluso si todos eran de IDs ya olvidados. El nuevo test usa el bucle real `ClienteWISP.bucleLectura` y un transporte síncrono que presta un mensaje inmutable, sin asignar sus bytes ni arrancar gorutinas. La base falló:

```text
64 mensajes de 24576 B, asignación total 27040280 B, promedio 422504 B/mensaje
amplificación de heap en el despacho: 422504 B/mensaje
--- FAIL: TestWISPDespachoCoalescidoSinAmplificacion
```

El lector valida ahora el mensaje entero mediante vistas acotadas y después recorre las mismas vistas sin materializar un vector. Un mensaje unitario sólo se decodifica una vez; la ruta DATA propia conserva su adopción directa. Un prefijo malformado no aplica ningún control, se conserva la cota de 4096 incluyendo el último paquete y el orden de entrega/cierre. La ruta coalescida sigue copiando DATA al admitirlo en la cola; no retiene los controles de un array prestado. Se conserva el contrato de errores del decodificador materializado usado en las pruebas.

## Medición

Comandos desde `apkc/` (misma prueba superpuesta a base y candidato):

```sh
go test -count=3 -run '^TestWISPDespachoCoalescido' -v .
go test -run '^$' -bench '^BenchmarkWISPDespachoCoalescido$' -benchmem -benchtime=100ms -count=3 .
```

Candidato: 6/6 casos; las tres repeticiones de 64 mensajes sólo asignaron 56 B totales (coste final de sesión), frente a 27.040.280 B en la base. El test de atomicidad pasó antes y después: control inicial no aplicado si el último es truncado o supera el límite, motivo CLOSE de sesión preservado.

| Controles/mensaje (IDs ausentes) | Base B/op | Candidato B/op | Base allocs/op | Candidato allocs/op |
|---:|---:|---:|---:|---:|
| 1 | 32 | 0 | 1 | 0 |
| 64 | 4416 | 0 | 6 | 0 |
| 4096 | 422464 | 0 | 14 | 0 |

Observaciones de tiempo del microbanco (ns/op, tres muestras): 1: base 49,28/38,58/37,70, candidato 14,44/14,43/20,93; 64: base 6347/1784/1651, candidato 1010/1036/928,5; 4096: base 157431/161328/161937, candidato 58286/65662/72190. La asignación es el criterio de aceptación; no se extrapolan tiempos a WAN, ni se afirma cero asignaciones al actualizar flujos activos o copiar DATA.

## Oráculos de regresión

- `go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .`: PASS 5,078 s; `go vet .`: rc 0.
- `GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o client.test.wasm .`: SHA-256 `62e2981b39d69da942d27b0ba6543977ba208c81d772aa07b344f98993411c3e`. Node con el runner oficial wasm_exec_node.js, GOMAXPROCS=1, misma expresión focal: PASS.
- Relay sin cambios: `go test -race -count=2 ./...`: PASS 13,426 s; `go vet ./...`: rc 0.
- Chromium real, WebSocket y TLS locales, `APKC_WISP_BROWSER_WASM=<wasm exacto> APKC_WISP_BROWSER_EXEC_JS=<GOROOT>/lib/wasm/wasm_exec.js CHROME_BIN=<chromium> go test -race -count=2 -run '^TestNavegadorWISPReal$' -v .` desde `tools/wispd/`: PASS 15,448 s; 90/90 flujos, 24 sesiones de ciclo de vida, 14 casos mock focales; 0 sesiones/reservas entrada/salida al cierre. Pico bufferedAmount 1.032.619 B en ambas vueltas (límite 1.048.576), subida 8.388.608 B íntegra SHA-256 `39dad7457b95c79dac8b9eae11a6dfa6cbacadc7d5fd34a339a3490fd8125ed1`. Descargas TLS/HTTP y recuperación bajo atasco verificadas. Rechazos CA/nombre y truncamiento conservados. Prefijos grandes 29.640 y 29.272 B de heap retenido.

- `go test -run '^$' -fuzz '^FuzzDecodificarClienteWISP$' -fuzztime=20s -parallel=2 .`: PASS, 138.374 ejecuciones, 12 entradas interesantes nuevas (21,027 s).

CI exacta pendiente al publicar; no se confunde la prueba local con la matriz completa ni con ART. No se habilita despliegue.

# §336 — Compactación de metadatos de colas WISP tras ráfagas (2027-01-02)

**Alcance**: cliente Go/WASM de WISP; rama aislada `feat/go-toolchain-maintained-qualification`, base exacta `9b15fb8719f09213159cba9ecca8d3162871e130`, Go mantenido 1.27.5, Linux amd64, GOMAXPROCS=2, GOMEMLIMIT=1536MiB. El relay de producción, TLS, egress, origen y topes de protocolo no cambian; se amplía su fixture de navegador.

## Falsación y mecanismo

Al retirar un descriptor de una cola, el slice avanzaba su cabeza. Aunque el contador global registraba únicamente el trozo vivo, la última vista retenía el array completo de descriptores usado antes de drenar la ráfaga. El test usa 64 colas, cada una llena de 4096 DATA de 1 B y drenada secuencialmente hasta dejar únicamente el último byte (sin infringir la cota global de trozos); comprueba todos los bytes en orden y mide heap Go tras GC, conservando las 64 colas.

```sh
cd apkc
go test -count=3 -run '^TestWISPColasDespuesDeRafagaNoRetienenMetadatos$' -v .
```

| Repetición | Base heap retenido | Candidato heap retenido |
|---|---:|---:|
| 1 | 8410112 B (FAIL) | 169104 B (PASS) |
| 2 | 8410144 B (FAIL) | 168976 B (PASS) |
| 3 | 8410144 B (FAIL) | 168976 B (PASS) |

En esta medición, ~98% menos heap retenido. Cota de aceptación 4 MiB, suficientemente separada de la falsación y la corrección. El presupuesto lógico continúa en 64 B mientras viven las últimas cargas, vuelve a cero (bytes, capacidad y trozos) al drenarlas. No se presenta la diferencia como RSS, ahorro de cualquier patrón de tráfico ni medida de la red.

Candidato registra la capacidad del array de descriptores al asignarlo, no `cap(slice)` después de adelantar su cabeza. Con capacidad real de al menos 128 y número vivo <= un cuarto, compacta los descriptores en otro array con holgura de 2× el vivo; no copia las cargas, ni cambia crédito, orden, reservas o semántica de cierre. Al vaciar o abandonar restablece el registro. La compactación ocasional no opera en colas pequeñas, ni conserva arrays de miles de descriptores por un solo byte vivo.

## Regresión local

- Focal 3/3 candidato, 0,083 s; base 3/3 rojas, 0,076 s.
- Cliente `go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .`: PASS 6,426 s; `go vet .` rc0.
- Relay `go test -race -count=2 ./...`: PASS 12,295 s; `go vet ./...` rc0.
- JS/WASM `GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o client.wasm .` SHA-256 `72c64a4bca881597e75adde540ac49f4ab011f3182e9e08dba4860136baf12d8`. Node con wasm_exec_node.js, misma expresión focal WISP: PASS. Test específico 3/3 = 169120 B cada uno; base con test superpuesto (sólo `wisp.go` reemplazado mediante `go test -overlay` por `git show 9b15fb8:apkc/wisp.go`) SHA-256 `1296df39937fb5b861842ac40a0d40e5641085890e86359fe0e368d96e4d1ced`, Node 3/3 rojas: 8410272/8410224/8410224 B.
- Chromium real local: `APKC_WISP_BROWSER_WASM=<wasm> APKC_WISP_BROWSER_EXEC_JS=<GOROOT>/lib/wasm/wasm_exec.js CHROME_BIN=<chromium> go test -race -count=2 -run '^TestNavegadorWISPReal$' -v .` desde `tools/wispd/`. Candidato PASS 15,808 s, nuevo test incorporado al navegador 2/2 con 165800 B cada uno. Base superpuesta mismo fixture con count=1 rc1, 8406968 B retenidos; TestWISPNavegadorRelayReal PASS en la base, sólo nuevo test de memoria rojo. En candidato el banco real WS/TLS: 90/90 flujos, 24 sesiones de ciclo de vida, 14 casos mock previos y 2 nuevos ensayos de heap; cero reservas/sesiones, goroutines 6/6. Pico bufferedAmount=1032619 (límite1048576), subida 8388608 B íntegra, carga múltiple con/sin atasco 8388608 B verificados por vuelta y recuperación. No se afirma velocidad global por los tiempos de este banco no pareado.

CI exacta pendiente al publicar. ART no corresponde a la verificación local de este cambio; no se despliega.

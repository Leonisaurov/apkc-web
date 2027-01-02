# §340 — Construir DATA sólo después de admitir su envío (2027-01-02)

Base exacta `726f8a8811b4aea782cafaf97236f032d221722b`, rama aislada
`feat/go-toolchain-maintained-qualification`, Go 1.27.5, Linux amd64,
Go/WASM y Chromium real. El relay de producción y todas las políticas
de TLS, origen y destinos quedan intactos.

## Falsación

`Write` formaba `paqueteData` (cabecera y copia de hasta 16 KiB) antes
de entrar a la puerta de envío; incluso una revocación de crédito o un
deadline durante la espera generaba una asignación que nunca se enviaba.
El WebSocket también retenía esa copia Go mientras esperaba drenaje.

Dos arneses propios: 64 flujos con crédito inicial uno, puerta retenida,
cada uno espera para enviar una carga inmutable de 16.384 B; cancelar por
plazo o por CONTINUE/0 antes de Send; comprobar que ninguno llega al
transporte, crédito y generación exactos, recuperación al renovar y eco
byte a byte. El segundo arnés JS usa un WebSocket simulado para saturar
bufferedAmount, cancela 64 DATA antes de Send y verifica recuperación
íntegra de una trama. No se mide la memoria del ArrayBuffer del navegador
ni el payload propiedad del llamador.

Test-only overlay sobre base, `go test -run '^TestWISPEnvioAdmiteAntesDeCopiar$' -v .`
rc1 2/2; WASM con las dos pruebas rc1 3/3. La fixture de Chromium real con
ese mismo WASM base también rc1 (7,817 s), sólo por los tres casos de
asignación, no por la carga TLS.

## Candidato

`Write` pasa la vista de la carga (válida hasta retornar) a envío con
plazo, construye el paquete sólo tras adquirir puerta y verificar la
generación/deadline. El transporte JS implementa admisión diferida:
conserva el límite de bufferedAmount prospectivo, verifica estado/plazo
antes de construir DATA y después de copiar a Uint8Array antes de Send.
La ruta de control conserva su envío ordinario. Los demás transportes
mantienen copia defensiva; revalidación de crédito/plazo inmediatamente
antes de Send. No cambia el contrato de entrega ambigua ni pretende
revocar bytes ya enviados.

Go TotalAlloc de las 64 escrituras canceladas (B):

| Caso | Base | Candidato |
|---|---:|---:|
| Nativo, plazo | 1275776 | 47008–96128 |
| Nativo, crédito | 1238104 | 46512–77608 |
| Node/WASM, plazo | 1273712 | 56448–94064 |
| Node/WASM, crédito | 1238264 | 58552 |
| Node/WASM, drenaje | 1250496 | 70336–70848 |
| Chromium, plazo | 1269344 | 89696 |
| Chromium, crédito | 1238200 | 58552 |
| Chromium, drenaje | 1250016 | 70368–70496 |

Elimina una copia de cada DATA cancelado antes de su admisión y reduce
el total asignado de la ráfaga; no se promete cero asignaciones, cambio
de capacidad ni aceleración general. Native focal 3×2 PASS 0,029 s;
Node focal 3×3 PASS, incluyendo todos los plazos/renovaciones.

## Cualificación local

- Candidato `GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c` SHA256
  ecccd179744b1b0eea82bdfd4e1ffd967874107d0bb33c23edaa95c55b820c96;
  base con pruebas superpuestas
  59afd18006be143c263f4705a6f72cab913a1e96429a5519ee77ea04903af27a.
- Node regex WISP completa 96 pruebas/fuzz seeds principales PASS.
  Cliente race2 5,566 s, vet nativo y JS/WASM rc0; relay race2 13,082 s,
  vet rc0.
- Chromium local real TLS, `TestNavegadorWISPReal` con APKC_WISP_BROWSER_WASM,
  APKC_WISP_BROWSER_EXEC_JS y CHROME_BIN: dos corridas PASS 16,595 s,
  90/90 flujos, 24 ciclos de vida, goroutines 6/6, cero reservas y sesiones.
  Nuevos casos incluidos en la fixture que CI ejecuta en Chromium, Firefox
  y WebKit. Tráfico sano multiplexado 8.388.608 B exactos: base
  224,2/363,2 ms sin/con atasco, candidato 208,9/343,9 y 211,1/389,2 ms.
  TotalAlloc sano base 30.110.952 B, candidato 30.038.688/30.121.032 B;
  con atasco 55.665.744 B vs 53.855.848/54.620.448 B. No se afirma
  aceleración estadística con estas muestras.
- Logs locales en el banco admision-envio: base-native, base-con-drenaje,
  native-focal, js-focal, node, client-race, vets, relay-race,
  chromium-base-red y chromium. Cualificación CI exacta pendiente; nada
  de despliegue o cambios en ramas ajenas.

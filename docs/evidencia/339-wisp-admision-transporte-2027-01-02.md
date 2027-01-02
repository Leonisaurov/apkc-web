# §339 — Admisión de ArrayBuffer antes de copiar en transporte WISP (2027-01-02)

Base exacta `810aa73f609749c61063c86a735e5c1cc11e0867`, rama aislada
`feat/go-toolchain-maintained-qualification`, Go 1.27.5, Linux amd64 y JS/WASM.
No se cambia el relay de producción, las políticas TLS/Origin/destinos, el
crédito ni los límites de transporte. Se prueba la vía de eventos real en
JS/WASM con WebSocket simulado y ArrayBuffer nativo, y el relay TLS local
desde Chromium real.

## Falsación y corrección

La ruta normal de `onmessage` convertía/copiaba un ArrayBuffer entero a Go
antes de verificar los 32 MiB y 4096 eventos de la cola receptora. Con dos
mensajes de 16 MiB pendientes, o una cola de 4096 CONTINUE (36.864 B), otro
mensaje binario válido de 16 MiB se rechazaba igualmente, pero incurría en
una asignación transitoria de otros 16 MiB de heap Go.

El candidato consulta el tamaño exacto y ambos presupuestos bajo el mismo
mutex que publica la trama; sólo crea la vista/copia cuando caben. El
cierre conserva el motivo y el orden de eventos ya admitidos; la lectura
vacía la cola y recupera todas las reservas. Los prefijos grandes y su
admisión atómica siguen por la ruta previa. No se afirma que desaparezca la
memoria del ArrayBuffer recibido por el navegador, ni que la cota de la
cola cubra todo el heap JS/WASM.

`GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c`, Node con el
`wasm_exec_node.js` oficial y `-test.run '^TestWISPTransporteRechazaAntesDeCopiar$' -test.v`.
Prueba superpuesta solamente sobre la base exacta, binario
f1107bc3e938e8af12fb6964a4eea162ba69b90a94a37d3556c8a4bbd57c1030:
rc1, ambos subcasos fallan por TotalAlloc. Candidato
2f0e09f11243e830834c3028ac2e419b2f9d2edf5aad2a0a4804cefde2252c8b:
3 repeticiones, 6/6 subcasos PASS.

| Medio, caso | Base Go TotalAlloc (B) | Candidato Go TotalAlloc (B) |
|---|---:|---:|
| Node, bytes llenos | 16777992 | 760 (3/3) |
| Node, eventos llenos | 16778008 | 376 (3/3) |
| Chromium, bytes llenos | 16778024 | 792 / 760 |
| Chromium, eventos llenos | 16778008 | 376 / 376 |

La misma fixture Chromium real con la prueba nueva incluida resulta roja
en el binario base (rc1, 7,99 s) y verde en el candidato (dos repeticiones,
16,509 s total). Se comprueba que los mensajes previos conservan orden,
tamaño y centinelas, error de desborde y presupuesto de transporte cero
tras drenar. La corrección elimina la copia completa rechazada, no
promete rendimiento superior en la transferencia sin rechazo.

## Cualificación acumulativa local

- Cliente `go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .`
  PASS 5,962 s; vet nativo y vet JS/WASM rc0. Node regex completa 94
  pruebas/fuzz seeds principales PASS.
- Relay sin modificación de código de producción: `go test -race -count=2 ./...`
  PASS 12,868 s, vet rc0.
- Chromium real local TLS `TestNavegadorWISPReal` con APKC_WISP_BROWSER_WASM,
  APKC_WISP_BROWSER_EXEC_JS y CHROME_BIN, dos corridas: 90/90 flujos,
  24 sesiones de ciclo de vida, goroutines 6/6, cero sesiones y reservas;
  subida, crédito, prefijos, heap y tráfico multiplexado pasan.
  Carga 4 flujos sanos de 8.388.608 B exactos: base 287,8/357,5 ms
  (sin/con atasco), candidato 238,4/512,5 y 183,2/306,7 ms. No se
  interpreta la variabilidad de latencia como mejora ni regresión estadística.
- El nuevo subcaso entra en la misma fixture de navegador que se ejecuta
  en Chromium, Firefox y WebKit; estos dos últimos quedan pendientes de
  CI exacta. Nada de despliegue ni modificación de ramas ajenas.

Evidencia local: logs base-red, focal, node, client-race, vet, relay-race,
chromium-base-red y chromium en el banco de admisión del transporte.

## Cierre CI del commit exacto 726f8a8 (2027-01-02 15:17 UTC)

[WISP 53313060131](https://github.com/Leonisaurov/apkc-web/actions/runs/53313060131)
ambas variantes al primer intento, 552/552 flujos, 144 ciclos de vida,
24/24 subcasos nuevos y 1.604.473 ejecuciones fuzz, cero reservas/sesiones.
[Gate 53313060111](https://github.com/Leonisaurov/apkc-web/actions/runs/53313060111)
al primer intento: 288 checks Chromium, APK/AAB y recarga fría verificadas,
WebKit Linux y Playwright WebKit macOS rc0; ART omitido KVM=no y publicación
omitida. [Matriz 53313060113](https://github.com/Leonisaurov/apkc-web/actions/runs/53313060113)
candidato aprobado al primer intento (31.888 native + 31.075 WASM =
62.963, 347 skip, cero fallo); base histórica extra TestCheckTiempo WASM,
reintento exacto sin cambios aprobado al reproducir los fallos esperados
(1 native, 9 WASM), TestCheckTiempo PASS ambos targets. Base reintento
artifact 18472048273 SHA256
83792b6207e64881a49333c01868d909975a253ba04f151b11ef6df2fa0a2b4b.
Candidato artifact 18471814511 SHA256
78ae1ba95416b815f19f0ac2f8e62d0f4b63aab1aa0ee7fabd670e3f01dafc0b.
CRC y SHA de artefactos verificados; sin merge ni despliegue.

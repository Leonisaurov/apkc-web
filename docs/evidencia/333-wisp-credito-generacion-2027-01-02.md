# WISP: revalidar crédito absoluto antes de entregar DATA

Base exacta e64e46d31170334a316d4752ff88600550c67fc7,
rama feat/go-toolchain-maintained-qualification, Go 1.27.5.
Sin despliegue ni cambios de destino, origen, TLS o egress.

## Regresión

El protocolo [WISP v1.2](https://github.com/MercuryWorkshop/wisp-protocol/blob/v1/protocol.md)
define CONTINUE como ventana absoluta de paquetes; DATA no debe salir
si el crédito vigente es cero. La implementación ya tenía generación
para devolver reservas, pero no la revalidaba antes de gastar una
reserva. Si el Write reservaba crédito y esperaba la puerta multiplexada
o el drenaje WebSocket, un CONTINUE/0 podía invalidarla entretanto.

- Base nativa, puerta ocupada controlada: reserva de generación anterior,
  CONTINUE/0 observado, liberar puerta: Write devolvía 1,nil en vez de
  plazo vencido sin DATA. Test nuevo falla con ese resultado.
- Base JS exacta con overlay de wisp.go, WebSocket mock y bufferedAmount
  detenido: CONTINUE/0 observado antes de liberar drenaje, DATA "xs"
  en lugar de sólo "s" (hermano). Test nuevo reproduce la violación.

Candidato: comprobación de generación y cierre bajo mutex antes de
enviar, también durante drenaje y justo antes de send. Si la reserva
perdió su generación y no se entregó DATA, suelta puerta global y
obtiene crédito de la ventana nueva sin devolver crédito viejo. Respeta
plazo dinámico, motivo de cierre y política de entrega ambigua;
no reintenta una entrega ya iniciada. No garantiza revocar bytes que
ya llegaron al transporte ni sincronizar CONTINUE con DATA en vuelo.

El test JS comprueba que al renovar la ventana a 0 el otro flujo
envía "s" sin bloqueo, que una nueva concesión de 1 permite exactamente
"x", y que el siguiente "z" vence sin enviar ni duplicar crédito.

## Calificación local

- Native race focal 10/10 PASS 2.045s; suite WISP race2 PASS 4.876s;
  vet exit 0. Node Go/WASM focal2×10 PASS; suite WISP Node count2
  PASS. SHA256 WASM test
  f0fbf89568f19f0ba4f58a3af658a22883b26af66763d039cf564ed88207c274.
- Chromium real/relay real count2 PASS 15.664s, 90/90 flujos,
  24 sesiones de ciclo de vida, 2 EOF ambiguos, zero reservas/sesiones.
  Banco ejecuta nuevo test mock de crédito en cada pasada (2 PASS)
  además de seis casos mock de prefijos por pasada; no se afirma que
  la revocación simulada ocurrió por el relay real. Maven no fue
  ejecutado localmente. Regex de navegador conservó pruebas anteriores.

## Base calificada

e64e46d3: tres workflows exactos verdes al primer intento.
WISP 53290541451 ambos bancos, 552/552 flujos, 144 ciclos de vida,
12 EOF, 72 casos mock de prefijos (heap delta ~29 KiB),
870731 fuzz; Maven TLS y Studio verdes. Maintained ZIP18463047347
SHA c84c0f35d238100ea79cd42489f3366363c8969a172936dd863c1ca1abe05e62;
relay ZIP18462249184 SHA d3fe91535f95f172a8275e5de60bbf3c0b5efb8cd8db267d09c7cdd69b5d6338,
CRC OK ambos. Matrix53290541446 candidate 62951 (31884 native,
31067 WASM) PASS, 160/187 skips, 0 fail; artifact18463303076
SHA0838e0b4df4f1251654e35234a6fa40b40381c74709ce35becaab3f33b323321,
CRC OK. Gate53290541437 288 Chromium, APK/AAB firmas, cold reload,
WebKit Linux/macOS y verificador verdes; ART omitido KVM=no,
publicación omitida. CI exacta del nuevo incremento pendiente.

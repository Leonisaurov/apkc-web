# WISP relay: ventana absoluta y reservas FIFO de salida

Base exacta d8eaf61b93e8d280fccd05ca8c23eb2a80f70734,
rama feat/go-toolchain-maintained-qualification, Go1.27.5.
Sin despliegue ni cambios TLS/egress/origin, destinos ni cupos.

El relay ya admitía CONTINUE del cliente para controlar su salida TCP
(compatibilidad propia, aparte del sentido server→cliente de v1.2).
Antes decrementaba el crédito al encolar, no al entregar DATA. Una
trama que esperaba el mutex WebSocket seguía saliendo tras CONTINUE/0.
Test con WebSocket real y productor/escritor reales; base rojo:
type=2 stream=1 carga="primero" sin crédito vigente.

Candidato: separar ventana absoluta de reservas FIFO pendientes
(productor, cola y escritor). El productor no reserva otro token si
los pendientes ya cubren el crédito vigente. El escritor espera crédito
sin mutex global, revalida y lo consume justo antes de entregar la
trama; una nueva ventana pequeña no puede ser robada por un productor
más nuevo (los pendientes anteriores tienen prioridad). Aborto drena
tokens y reservas sin gastar crédito no enviado. UDP no contabilizado,
cliente sin CONTINUE conserva el comportamiento de ventana inicial
sin límite práctico. No pretende cancelar bytes ya entregados a la red.

- Test real WS: primer paquete en cola, revocación observada antes de
  escritura; sin DATA, hermano stream2 entrega/cierra, 3 renovaciones
  de 1 preservan "primero", "segundo", "final", EOF/CLOSE posterior.
  Segundo test revoca dos reservas y aborta mientras productor y
  consumidor esperan: sólo CLOSE y cero tokens/reservas. Race focal
  40/40 PASS2.800s; suite relay completa race2 PASS12.103s, vet0.
- Cliente sin cambios: suite WISP race2 PASS5.396s; WASM recompilado
  idéntico al anterior f0fbf89568f19f0ba4f58a3af658a22883b26af66763d039cf564ed88207c274,
  Node suite PASS. Chromium real/relay real count2 PASS15.592s,
  90/90 flujos, 24 sesiones de ciclo de vida, 2 EOF ambiguos,
  14 mock-client cases, zero reservas/sesiones. Test de revocación
  servidor es el WS directo real descrito arriba, no un claim del
  banco browser. Maven no ejecutado localmente.

## Medición pareada local

Sin race en banco opt-in existente, TLS WS y TCP real local, GOMAXPROCS2,
APKC_WISP_CARGA_RONDAS=128 APKC_WISP_CARGA_SESIONES=8, orden B,C,C,B,
base por overlay exacto d8eaf61b (se sustituye sólo el nuevo test
que referencia campo ausente por package vacío para compilar el banco);
candidato mismo trabajo. Cada corrida 8 sesiones,64 flujos, 258285568 B
por dirección verificados y reservas 0, dos parejas total 2066284544 B
ambas direcciones. Fase degradada con retraso de destino 15ms, no netem.

| corrida | sostenida MiB/s | degradada MiB/s | heap pico B | TotalAlloc delta B |
|---|---:|---:|---:|---:|
| B1 | 488.98 | 93.54 | 9548248 | 1480147808 |
| C1 | 515.70 | 93.70 | 8833664 | 1479981760 |
| C2 | 450.07 | 93.39 | 9172744 | 1479935312 |
| B2 | 358.11 | 93.23 | 9404680 | 1480055944 |

Cuatro corridas PASS; no degradación consistente observada, tiempos
locales variables y sólo dos muestras por variante; no afirmar mejora
de throughput. Heap incluye generador, destinos, TLS y servidor local.
Cotas y bytes exactos son los gates; timing no.

## Base calificada

d8eaf61b tres CI exactas verdes al primer intento:
WISP53293239137 552/552 flujos,144 sesiones,12 EOF,84 casos mock
incluyendo12 de crédito,838226 fuzz y Maven TLS/Studio.
Maintained18463283864 SHA7b81c350b99903065fe6476175816360865bf5fb63a739a6d00112320c5b96b4;
relay18463693499 SHA48110199c814d8685ac10b785cb8fae895f5912e3ae8b68e69f8cff6448bcfae,
CRC OK. Matrix53293239226 candidate62954 pass (31885 native/31069 WASM)
160/187 skip,0 fail, ZIP18464960045
SHAd26af334adc3f27d27adb18c9a4223b948d2bbc0f0e5c77d341322907d1d716a CRC OK.
Gate53293239240 288 Chromium, APK/AAB firmas, cold reload,
WebKit Linux/macOS/verificador verdes, ART omitido por KVM=no,
publicar skip. CI exacta del nuevo incremento pendiente.

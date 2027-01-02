# WISP: ráfaga legítima de cierres mientras otro flujo escribe

Base exacta: 92436b9124a1b42649c86e08f300f163a7e1187d.
Rama aislada feat/go-toolchain-maintained-qualification, Go 1.27.5.

## Regresión y cambio acotado

TestWISPRafagaDeCierresLegitimos abre 128 flujos, detiene DATA del
hermano en la puerta de escritura y cierra los 127 restantes en paralelo.
Base roja (0.007 s): «127 cierres legítimos tumbaron flujo hermano:
wisp: cola de control agotada; sesión cerrada (cola=8/8)».
La cota anterior de ocho avisos no cubría la capacidad legítima de
flujos activos. La cola acotada admite ahora 128 avisos (un CLOSE
pendiente por cada flujo vivo permitido). No se vuelve ilimitada:
TestWISPControlSaturadoCierraSesion verifica la capacidad exacta y
provoca saturación artificial con 130 avisos, preservando el cierre
defensivo de sesión. Esto no garantiza un límite global de heap ni
que secuencias de aperturas/cierres ilimitadas no saturen la cola.
No cambia TLS, origin, destinos, transporte ni despliegue.

## Verificación local antes de publicar

- Ambos casos focales, 20 repeticiones con race: 40/40 PASS, 1.249 s.
  El hermano recupera eco exacto «sano»; se observan 127 CLOSE
  voluntarios y cero presupuesto residual.
- Suite WISP con race, dos repeticiones: PASS 4.714 s; go vet PASS.
- JS/WASM compilado con SHA-256
  2bbde978057a44ac24f6333a1a9fe86be4bda4523f8ce93ea9bc2252e736620a;
  suite Node WISP PASS.
- Chromium real con relay local y dicho WASM: 2/2 PASS, 15.339 s;
  90/90 flujos, 24 recorridos de ciclo de vida, dos CONNECT ambiguos
  con EOF, cero reservas de entrada/salida y sesiones al terminar.
  El banco de ráfaga usa transporte de memoria; el banco Chromium
  es control de compatibilidad, no reproduce 127 cierres simultáneos.
  Maven no ejecutado localmente.

## Calificación de la base

92436b91: WISP 53275081011 y matriz 53275080997 verdes al primer
intento. 552/552 flujos, 144 ciclos de vida, 991729 ejecuciones fuzz,
62935 pruebas/subpruebas aprobadas (31880 nativas + 31055 WASM),
160/187 omitidas, cero fallos candidato. Gate 53275081024: 288
comprobaciones Chromium, firmas APK/AAB, WebKit Linux 3/3 y
marcador ART omitido por falta de KVM. macOS no ejecutado:
jobs 164987869005 y 164993726872 cancelados desde cola; primer
verificador 164993054349 y segundo 164998788001 fallaron solo
por falta del marcador macOS. Segundo log: webkit rc=0,
safari vacío, art kvm=no|omitido=si. No hay evidencia de ejecución
de macOS; gate general incompleto, no atribuido al código.
Publicación omitida. No se vuelve a lanzar ciegamente.
CI exacta de este incremento pendiente.

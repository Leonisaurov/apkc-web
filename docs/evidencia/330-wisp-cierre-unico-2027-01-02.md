# WISP: exactamente un aviso CLOSE por ganador del cierre

Base exacta ae8336823c6797a9cc5bfaf0920e3ae30c93b4da, rama aislada
feat/go-toolchain-maintained-qualification, Go 1.27.5.

## Regresión reproducida y cambio

TestWISPDesbordeYCloseUnSoloAviso fuerza un interleaving sin confiar
en el orden del planificador. DATA retiene el mutex de la cola
(confirmado por TryLock) al esperar el presupuesto global de 1 byte;
Close gana el bit de cierre del flujo y queda bloqueado tras ello.
Se libera el presupuesto, DATA de dos bytes desborda, y ambos terminan.
En base: dos avisos CLOSE para el mismo flujo, genérico y voluntario
(hex 040100000001 y 040100000002), rc1, 0.006 s. Ambigüedad de
motivo y carga inútil sobre la cola de control acotada.

Candidato: en despacharData y en el error de flujo del bucleLectura
se encola CLOSE genérico sólo si cerrarCon devuelve true, como ya
hacían Write y Close. El primero gana y conserva su motivo. No cambia
los límites, no desactiva la defensa de saturación, no altera TLS,
origin, destinos ni producción. No afirma que cualquier secuencia
ilimitada de aperturas/cierres deje de saturar la cola.

## Calificación local

El test observa el aviso de control pendiente sin iniciar el bombeo:
interleaving real de primitivas de cliente; no prueba la carrera
directamente en el navegador. Verifica un único CLOSE voluntario,
flujo cerrado/olvidado, hermano vivo y los tres contadores reales
(usado/reservado/trozos) a cero. Un error inicial de la aserción
comparaba capacidad() (límite constante) con uso, corregido antes
de repetir rojo y verde; no se elimina la aserción de presupuesto.

- Base exacta con test corregido falla por doble CLOSE.
- Candidato race 40 repeticiones PASS 1.133 s.
- Suite WISP race 2 repeticiones PASS 4.613 s; go vet PASS.
- JS/WASM SHA-256
  b6c5aecd25db60f6da8fa62011e38a55ce0f779a1e3f0d7ef768bdd627219152;
  suite Node completa WISP PASS, incluida la prueba nueva.
- Chromium real, relay local y WASM candidato: 2/2 PASS 15.112 s,
  90/90 flujos, 24 sesiones de ciclo de vida, dos EOF de CONNECT
  ambiguo, cero sesiones y reservas al terminar, hermanos TLS sanos
  con flujo lento. No Maven local ni carrera exacta reproducida
  por el navegador; control real de compatibilidad.

## Calificación de la base
ae833682: WISP 53280373243 y matriz 53280373222 al primer intento,
552/552 flujos en Chromium/Firefox/WebKit, 144 sesiones, 667567
ejecuciones fuzz, 62937 pruebas/subpruebas aprobadas (31881 nativas
+ 31056 WASM), 160/187 omitidas y cero fallos candidato.
Gate 53280373205 segundo intento, sin cambio de código: primer macOS
165005225384 cancelado desde cola, verificador 165010285574 faltaba
únicamente su marcador. Segundo macOS 165010601148 y verificador
165010949495 verdes; marcador 18458989475 SHA-256
12199d62b260147f6b3ff6bc11ac140ab35e28393a3b7ab6b1ffbc4bc5fbaced
CRC OK, Playwright WebKit rc0 (no Safari.app). 288 comprobaciones
Chromium, WebKit Linux 3 rc0, firmas APK/AAB; ART omitido porque
no hay KVM. Publicación omitida; tres workflows exactos aprobados.
CI del incremento nuevo pendiente.

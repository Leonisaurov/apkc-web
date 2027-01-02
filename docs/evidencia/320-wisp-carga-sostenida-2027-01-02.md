# WISP: carga sostenida, latencia concurrente y límite de controles

Punto de partida calificado: `fab5f3ff9816c8275d177b7c773042272a668408`,
rama aislada `feat/go-toolchain-maintained-qualification`. Su WISP
[53084747916](https://github.com/Leonisaurov/apkc-web/actions/runs/53084747916),
matriz Go [53084747911](https://github.com/Leonisaurov/apkc-web/actions/runs/53084747911)
y gate [53084747966](https://github.com/Leonisaurov/apkc-web/actions/runs/53084747966)
acabaron verdes. ART no ejecutado (KVM inexistente); publicación omitida.

## Banco y comparación controlada

Mismo Go 1.27.5 oficial Linux amd64, archivo tar SHA-256
`174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91`,
AMD EPYC 9V74, `GOMAXPROCS=2`. Se tomó como base histórica la revisión
`62f280089b3def05e7f35d08be67f67be69cfe6a`, que ya tenía cotas y métricas
compatibles, no la base original sin endurecimiento. Se ejecutó en módulos
separados, con la **misma** fuente de medición (SHA-256
`04a3f0f0409a3e6726178547881be75e5ec6cfd2a7b64b15d6ae21bebd840d46`).
El test definitivo añade la opción de modificar el número de sesiones;
ocho sigue siendo su valor por defecto. Ninguna sesión accedió a producción.

```sh
GOMAXPROCS=2 APKC_WISP_CARGA_RONDAS=512 go test -v -count=1 -run '^TestCargaSostenidaWISP$' .
```

Orden base/candidato/candidato/base/base/candidato (sin ejecuciones
simultáneas). TLS de WSS autenticado con CA del fixture, destinos TCP
loopback, ocho sesiones, ocho flujos por sesión (dos de 64 B, seis de
16 KiB), un mensaje en vuelo por flujo, crédito respetado, eco completo
comparado byte por byte. Se registran todas las muestras RTT (desde escritura
del mensaje hasta eco completo) y percentiles. Calentamiento 8 rondas,
sostenida 512, degradada 64 (un destino de 64 B por sesión añade 15 ms tras
cada lectura), recuperada 128 con los mismos flujos. 560.668.672 B por
dirección en cada ejecución, 64 flujos terminados, reservas cero. Los
seis ensayos pasaron. La demora de aplicación es una condición degradada
controlada, no emulación de pérdida de paquetes o WAN.

**Datos crudos resumidos:** caudal útil bidireccional MiB/s; p95 pequeño
sano, pequeño controlado y bulk, en ms (medidas redondeadas a 2 decimales).
No se mezclan las tres fases en un único número.

| Orden | Revisión | Sostenida MiB/s | p95 sano/lento/bulk | Degradada MiB/s | p95 sano/lento/bulk | Recuperada MiB/s | p95 sano/lento/bulk |
|---:|---|---:|---|---:|---|---:|---|
|1|base|120.21|24.03/24.27/24.31|56.56|29.69/40.72/28.71|114.88|23.70/23.13/24.25|
|2|fab5f3f|137.05|19.22/19.06/19.58|84.55|7.25/21.65/7.28|135.50|17.63/17.49/17.74|
|3|fab5f3f|138.82|18.90/18.84/18.93|78.29|12.31/28.80/12.13|95.79|32.70/32.63/33.55|
|4|base|133.89|22.02/21.85/22.31|62.39|30.01/40.70/28.12|87.38|32.99/32.86/33.69|
|5|base|137.87|19.41/19.46/19.51|84.48|7.64/22.25/7.77|160.21|16.99/16.78/17.20|
|6|fab5f3f|174.08|14.18/14.23/14.37|81.41|9.83/24.95/10.34|103.40|26.48/26.40/26.30|

Mediana sostenida 133.89→138.82 MiB/s, p95 pequeño sano
22.02→18.90 ms; mediana recuperada 114.88→103.40 MiB/s. Los resultados son
ruidosos en la máquina compartida; no justifican afirmar aceleración general
ni que se haya mejorado la WAN. En cada ejecución candidata, el p95 del
destino retrasado en fase degradada superó al sano y luego volvió a la misma
banda que los flujos sanos sin reconectar. Se preserva la diferencia de los
resultados de recuperación.

En los tres ensayos de `fab5f3f`: pico de entrada 541.312–689.152 B, salida
52–57 paquetes, heap Go de proceso completo pico 10.081.448–10.409.840 B,
RSS muestreado pico 25.403.392–25.665.536 B (incluye generador, TLS,
destinos y relay; no es RSS del relay ni cota máxima real). Heap tras GC
1.179.640–1.182.024 B; goroutines 5 antes, 286 pico, 6 al terminar
(incluye el muestreador). Las reservas y flujos del relay quedan en cero,
no se deduce ausencia universal de fugas. Las tres bases registraron
3.206.926.720–3.207.883.736 B TotalAlloc; las tres candidatas
3.207.233.328–3.207.611.880 B: sin mejora concluyente de asignaciones
totales bajo esta carga (proceso completo).

## Hallazgo nuevo reproducido

El cliente limita 4096 paquetes coalescidos en un mensaje, pero el relay
aceptaba cualquier cantidad hasta 1 MiB + 5 B. La prueba real
`TestCotaPaquetesCoalescidosRelay` falló contra `fab5f3f`: 4097 paquetes
(4096 CLOSE de un flujo inexistente y CONNECT al final) dejaron
`SesionesActivas=1, FlujosAdmitidos=1, MensajesInvalidos=0`. El caso válido
de 4096 sí pasó. La corrección impone exactamente la cota de 4096 también
en el relay y valida el resto del mensaje antes de aplicar el primero;
un mensaje de paquete único no se decodifica dos veces. Se conserva el
límite de bytes y no se altera la política de origen/destinos/TLS.
El caso negativo exige cero flujos admitidos y un mensaje inválido; el
límite positivo exige eco correcto. Ambos pasaron 10 repeticiones con
detector de carreras (1.184s). Otro caso, `TestRestoMalformadoNoAplicaCierreVoluntario`, confirmó en
overlay del `relay.go` exacto de `fab5f3f` que un CLOSE válido seguido de
tipo desconocido registraba `CierresVoluntarios=1` antes de rechazar el
mensaje; la corrección lo clasifica como cierre de red al abortar la sesión,
sin aceptar el control parcial. Ambos tests focales, incluida la
frontera válida y el exceso, 10 repeticiones PASS (1.320s) con race.

El fuzz general compara el preflight con el parser previo; el corpus
general con semillas directas de 24 KiB redujo el ritmo (961 entradas en
21 s, PASS). Se mantienen fronteras en pruebas deterministas y se añade
fuzz independiente de cantidades numéricas, con casos de 4096 y 4097
controles y resto malformado, sin penalizar la minimización del fuzz
general.



## Calificación de carga al cupo de 16 sesiones

Con el candidato que incorpora el preflight, `GOMAXPROCS=2
APKC_WISP_CARGA_SESIONES=16 APKC_WISP_CARGA_RONDAS=128 go test -race
-v -run '^TestCargaSostenidaWISP$' -count=1 .` completó 128 flujos y
516.571.136 B exactos por dirección en 39.06 s de prueba (40.150 s
Go), PASS. Pico entrada 1.000.960 B, salida 52 paquetes, sesiones,
flujos y reservas liberados. Heap muestreado pico 18.872.016 B y
1.846.392 B tras GC. RSS pico 261.890.048 B bajo instrumentación race:
incluye el shadow memory y no es comparable con una corrida sin race.
Este control se incorpora al CI WISP sin umbrales de latencia arbitrarios
en runners compartidos.

Sin instrumentación, con las mismas 16 sesiones y 128 flujos, se elevó la
fase sostenida a 2048 rondas. PASS, 49.36 s de prueba (49.381 s Go),
3.540.402.176 B exactos por dirección, total 7.080.804.352 B.
La fase sostenida: 3.225.419.776 B por dirección en 43.153 s, 142.56 MiB/s
agregados y p50/p95/p99 pequeño sano 14.90/40.57/75.95 ms.
Fase degradada: 128.74 MiB/s, p95 sano/lento/bulk 18.10/32.72/18.08 ms.
Recuperada mismos flujos: 99.40 MiB/s, p95 sano/lento/bulk
52.59/52.57/51.99 ms. La dispersión temporal de la máquina compartida
no permite comparar la fase recuperada contra la sostenida como una
regresión causada por el retraso; sí constata recuperación de la paridad
entre destinos y la integridad completa.

Pico entrada 1.000.960 B, salida 103 paquetes; heap antes/pico/después
238.320/22.317.984/1.863.960 B, RSS 10.973.184/44.318.720/34.103.296 B
(medido en todo el proceso). Goroutines 5/566/6, incluyendo muestreador.
Cero reservas de entrada/salida y sesiones al terminar, 128/128 flujos
terminados. No es el caudal del VPS ni mide latencia/paquetes perdidos
por la WAN.

Los registros completos de las muestras se incluyen en
`320-wisp-carga-sostenida-muestras.txt`. La calificación remota del
nuevo commit corresponde exclusivamente a su SHA exacto; no se transfiere
el CI del punto de partida.

Calificación local definitiva (Go 1.27.5, GOMAXPROCS=2):
- `go test -race -count=2 ./...`: PASS 15.244 s; `go vet ./...`: PASS.
- Fuzz general 90.709 entradas / 20.101 s, 48 interesantes nuevas, PASS.
- Fuzz de cota coalescida 37.505 entradas / 10.136 s, 10 interesantes nuevas,
  PASS. Ambas variantes integradas en el workflow, además del nuevo banco
  TLS a 16 sesiones con race. No se relajó ningún gate.

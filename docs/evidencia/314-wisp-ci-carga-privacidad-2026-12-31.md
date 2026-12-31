# §514 — CI integral, privacidad, carga y sesiones prolongadas WISP

Rama aislada, sin desplegar. Base de este incremento:
`bd7f418b348d8b04dd518df39ade9cb12d8e490f`, calificado en
[run 53056401520](https://github.com/Leonisaurov/apkc-web/actions/runs/53056401520),
job 164290631030, conclusión **success**, artifact 18367018404
(digest SHA-256 `7d6b19526e0619fb43a4fd418a1f5ca261cfce795e80f6de1b852e486ec92529`).
No se traslada ese resultado a un SHA posterior: este incremento requiere una
nueva corrida. La evidencia §513 era anterior a la ejecución CI.

## Resultado remoto del SHA base

- Relay: detector de carreras 3 corridas; parser fuzz 709.504 ejecuciones y 61
  entradas interesantes acumuladas en 30 s, PASS.
- **Maven directo**: DENIED_ORIGIN=403, AUTHORIZED_ORIGIN=101,
  HTTPS_STATUS=200 BYTES=1708006
  SHA256=35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e
  DATA_FRAMES=238 CLOSE=02 TLS_verified=true. El relay fue local al runner, con
  DNS/TCP real a Maven Central; no se tocó el VPS.
- Cliente nativo/WASM verde; Chromium 161.0.8219.4, Firefox 162.0.1 y WebKit
  27.2, dos corridas cada uno, CL/chunked de 99.017 bytes exactos y JAR de
  1.708.006 bytes vía fixture TLS dentro del proceso, negativos TLS y trunca.
- Studio: puertas de consentimiento y sonda real 9/9, sin red exterior.
  Los tres controles finales (Maven, navegadores, Studio) dieron success.

## Incremento local

Falsación roja: `leerRed` registraba el error crudo que podía revelar el
destino y el stream ID. Se eliminó; `http.Server.ErrorLog` también suma
ocurrencias sin conservar la dirección/texto. Se añade snapshot de contadores
atómicos acumulados, sin etiquetas por usuario, IP, Origin, host, flow ID ni
contenido; no se añade ningún endpoint HTTP y los logs agregados se activan
explícitamente con `-metricas-intervalo` (0 por defecto, mínimo 1 s). Las
métricas son aproximaciones no transaccionales durante concurrencia. Tramas
hacia la red se cuentan solo si se escriben completas; DATA hacia WS solo
si la escritura finaliza con éxito; no equivalen a bytes entregados al
usuario final. Las dos rutas comparten contadores y semáforos, no permisos.

Regresión roja adicional: `/%77isp/`, `/wisp%2F`, `/wisp/?x=1`, `/wisp/?`
recibían 101. Ahora 404; sin rutas codificadas ni query. El servidor HTTP
limita cabecera (16 KiB, más tolerancia propia de net/http) y keepalive frío
(30 s); no altera el heartbeat de WS. El auth y firewall del operador
continúan como decisiones independientes.

```sh
cd tools/wispd
go test -race -run 'TestRutaWISPCanonica|TestErrorRedNoRegistra|TestMetricasAgregadas|TestLogHTTPCuenta' -count=3 -v .
go test -race -run '^TestCargaMultiplexadaRecuperaCotas$' -count=3 -v .
go test -run '^$' -fuzz '^FuzzEstadosRelay$' -fuzztime=20s -parallel=2 .
APKC_WISP_SESION_LARGA=1 go test -race -run '^TestSesionLargaLatidosYExpiracion$' -count=1 -v .
```

Go 1.24.13, Linux amd64. Carga TCP y WS reales de loopback, 8 sesiones
simultáneas x 8 flujos x 3 rondas por prueba: 24 sesiones, 192 flujos,
25.165.824 bytes por dirección, hashes distintos por flujo comprobados.
Tres repeticiones PASS (2,69 / 7,07 / 3,09 s bajo detector de carreras),
picos entrada 1.212.416 / 1.048.576 / 1.245.184 bytes, pico salida observado
115/127/85 paquetes. Goroutines 4→4 en las tres, después de GC heap
544.880 / 572.432 / 583.440 bytes, reservas cero y sesiones cerradas.
Heap de Go no equivale a RSS total. Fuzz de estados WS/CONNECT/DATA/CONTINUE/
CLOSE, net.Pipe aislado, secuencias de hasta 32 operaciones, 16.126 casos en
21 s, 54 entradas interesantes acumuladas, PASS. Prueba real sin reducir
plazos: cliente sin pong cerrado en 2m0,0529s; cliente con cuatro ping/pong,
mismo flujo y eco después de 2m5,0013s, PASS.

## Latencia y rendimiento: oráculo respetuoso del crédito

El benchmark anterior podía enviar una trama cuando se agotaba el crédito,
antes de recibir CONTINUE (error reproducido en pequeña trama en una
tanda). El benchmark se ha corregido, sin debilitar el eco byte-exacto:
consume la ventana, espera renovaciones y verifica ID de CONTINUE.
Cinco ternas alternadas, GOMAXPROCS=2, Go 1.24.13, 300 ms por muestra,
TLS no incluido (TCP/WS loopback). Medianas:

| Trama | Base EOF | CI base de este incremento | Con métricas | B/op base→actual | allocs/op base→actual |
|---|---:|---:|---:|---:|---:|
| 64 B | 52,100 µs | 63,247 µs | 69,789 µs | 1182→732 | 6→6 |
| 16 KiB | 276,616 µs | 297,909 µs | 224,917 µs | 187044→119202 | 30→19 |

A 16 KiB baja la asignación un 36%; la latencia de 64 B empeora respecto
a la base. No se afirma que contar métricas acelere el relay: las ternas
son ruidosas bajo carga compartida y la comparación no mide WAN ni QoS.
Se conserva la regresión pequeña como deuda explícita frente al aislamiento
de flujos; el experimento de carga valida integridad/cotas, no saturación
del VPS. Siguiente corrida de CI revalida el SHA final con métricas, fuzz
de estados y la prueba real larga. Ni el CI verde anterior ni estos ensayos
autorizan despliegue o sustituyen revisión de dependencias y egress.

## Recalificación remota del incremento

[Run 53057382298](https://github.com/Leonisaurov/apkc-web/actions/runs/53057382298),
job 164293822255, SHA `62f280089b3def05e7f35d08be67f67be69cfe6a`,
conclusión **success**. Artifact 18366934177,
`wisp-evidencia-62f280089b3def05e7f35d08be67f67be69cfe6a`.
- Carreras, carga y métricas PASS; parser fuzz 637.443 ejecuciones en 30 s;
  estados fuzz 26.494 en 20 s. Sesión sin pong terminada 120,0239 s,
  sesión viva 125,0044 s con cuatro pings/pongs.
- Maven directo HTTPS 200, 1.708.006 B, SHA-256
  `35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e`,
  138 DATA, cierre 02, TLS verificado.
- Cliente WISP nativo y WASM PASS; Chromium, Firefox y WebKit, dos ensayos
  cada uno, y Studio 9/9 PASS. Los tres controles finales success.
- La cualificación funcional de Go 1.24.0 no certifica seguridad del
  toolchain. Véase §515 para evaluación separada de una versión mantenida.

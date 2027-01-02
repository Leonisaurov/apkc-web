# WISP: conservar datagramas UDP y detectar truncamiento (2027-01-02)

Base calificada `fd38fe1e7857d17604e53a08d87c0c16f5194301`, rama
aislada `feat/go-toolchain-maintained-qualification`. No despliegue.

## Defecto y alcance

El relay usaba un buffer de exactamente 8192 bytes para leer UDP. Si un
destino respondía por encima de ese límite, el socket UDP descartaba la
parte sobrante y el relay publicaba los primeros 8192 bytes como DATA
válido, indistinguible de un datagrama íntegro. Además, `Read` de un
datagrama vacío devuelve (0, nil), que el relay ignoraba.

El buffer UDP reserva un byte de guarda (8193, no una ampliación de la
cota de protocolo). El exceso cierra solo ese flujo con CLOSE/41,
la misma política vigente para DATA UDP excesivo en sentido contrario.
No se envía el contenido parcial. El datagrama vacío genera exactamente
un DATA de 5 bytes de cabecera y mantiene la misma reserva de paquete
global que cualquier otro datagrama. TCP conserva su tratamiento
anterior y su límite. No cambian los destinos permitidos, origen, TLS,
cuotas, permisos ni política de egress; el cliente web sigue siendo TCP.

## Reproducción (sockets reales loopback y WebSocket real)

Linux AMD64, Go 1.27.5 (SHA256 tarball oficial
`174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91`),
GOMAXPROCS=2. Desde tools/wispd:

```sh
go test -count=1 -run '^TestUDPDatagrama' -v .
```

Base, con solo las pruebas nuevas:

```
=== RUN   TestUDPDatagramaVacioYTope
    udp_cota_test.go:25: datagrama 0: tipo=02 id=7 bytes=8192; esperado DATA de 0 bytes
--- FAIL: TestUDPDatagramaVacioYTope (0.00s)
=== RUN   TestUDPDatagramaExcesivoNoSeTrunca
    udp_cota_test.go:56: datagrama excesivo: tipo=02 id=7 bytes=8192; esperado CLOSE/41 sin DATA parcial
--- FAIL: TestUDPDatagramaExcesivoNoSeTrunca (0.00s)
FAIL
FAIL    wispd  0.007s
```

La primera prueba envía datagramas vacío y de 8192 bytes a un eco UDP
real, exige dos DATA íntegros en orden. La segunda genera una respuesta
UDP de 8193 bytes en el peer real, exige CLOSE/41 sin DATA parcial y eco
TCP sano en el mismo WebSocket. No se abre ningún destino externo.

```sh
go test -race -count=20 -run '^TestUDPDatagrama' -v .
go test -race -count=2 ./...
go vet ./...
```

Candidato: 40/40 casos focales PASS, `ok wispd 1.159s`; suite de relay
race dos repeticiones `ok wispd 12.002s`; vet exit 0. Las pruebas son
de UDP loopback en Linux; no afirman cobertura del cliente web UDP ni
de otros SO. Gates CI exactos pendientes.

## Control de navegador del cliente existente

Chromium 158.0.8127.0, relay candidato con race; cliente Go/WASM sin
cambios (se reutiliza el binario exacto de pruebas del hito §325,
SHA256 `8a1e381d40c0c45ddf1d82845599d70818af867ef00cf4c94e8fbc840dcb7d6e`).
Con APKC_WISP_BROWSER_WASM, APKC_WISP_BROWSER_EXEC_JS y CHROME_BIN
fijados a esos artefactos:

```sh
go test -race -count=2 -run '^TestNavegadorWISPReal$' -v .
```

`ok wispd 15.690s`, 2 recorridos, 45/45 flujos en cada uno, 24
sesiones de ciclo de vida y sendas aperturas ambiguas recuperadas sin GC,
EOF confirmado y TLS hermano sano, cero reservas de entrada/salida y
sesiones. La fixture Maven auténtica no se ejecutó localmente; la CI la
mantiene. No se atribuye a estos recorridos cobertura UDP del navegador.

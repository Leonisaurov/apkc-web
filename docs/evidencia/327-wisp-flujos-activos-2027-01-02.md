# WISP: acotar flujos vivos del cliente (2027-01-02)

Base calificada `dd0ad2ae655feaf7cf30868049592b61f056c426`, rama aislada
`feat/go-toolchain-maintained-qualification`. No despliegue.

## Defecto y contrato

Los límites de bytes y fragmentos no acotaban los metadatos de flujos
vacíos. Un relay que no conteste ni cierre podía retener indefinidamente
canales, plazos, colas y entradas del mapa. La prueba previa al cambio (sin
la comprobación del nuevo error tipado) hizo 256 aperturas concurrentes
contra un transporte en memoria que no cierra flujos:

```
aceptados=256 rechazados=0 vivos=256 bytes=0; máximo=128
FAIL
```

El cliente reserva la plaza bajo el mismo mutex del mapa, antes de elegir
ID y construir el flujo. Máximo de 128 vivos, igual al tope por sesión
del relay propio. La apertura adicional falla con
`ErrFlujosWISPAgotados` y conexión nil; no emite CONNECT, no cierra la
sesión ni afecta al crédito o al presupuesto de los flujos existentes.
Los cierres locales y remotos devuelven la plaza. No es un límite
acumulativo de aperturas, no altera TLS, origen, egress ni los límites
de cola. Un relay puede imponer sus propios límites más restrictivos.

La regresión exige 128 aceptaciones y 128 rechazos de 256 intentos,
128 CONNECT visibles por el relay, eco íntegro en un flujo ya abierto,
cero bytes reservados y recuperación de dos plazas (cierre propio y
remoto), sin cerrar la sesión. No mide un límite total de heap.

## Pruebas locales

Linux AMD64; Go 1.27.5, GOMAXPROCS=2 (Node GOMAXPROCS=1).
Desde apkc:

```sh
go test -race -count=20 -run '^TestWISPFlujosActivosAcotados$' -v .
go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .
go vet .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o candidate.wasm .
```

Focal race 20/20 PASS, 1.279s; suite WISP race 2 repeticiones PASS,
4.832s; vet exit 0. WASM del candidato SHA256
`a89e29185c1597fb9fc756e22d7548a2366fd03d9bf54ff03d56eff13f56f900`.
Node WASM focal 20/20 PASS. Suite WISP WASM, primer intento exit 2
por panic en el fixture previo TestWISPTransporteRetiraEventosAlCerrar
(onopen undefined; el mock programa un Sleep de 1 ms antes de invocar
una propiedad asignada después de crear el WebSocket). En comprobación
focal posterior, binario de base anterior y candidato 20/20 PASS cada
uno, sin reproducir el panic. Repetición completa del candidato sin
cambios PASS (fixture de navegador omitida en Node por diseño); no se
modificó la prueba ni se redujeron los gates. Se conserva la observación
como intermitencia de la prueba, no como causa confirmada del cambio.

## Control navegador real

Chromium 158.0.8127.0, WASM candidato recién compilado, relay local
bajo race. Desde tools/wispd con APKC_WISP_BROWSER_WASM apuntando al
binario anterior, APKC_WISP_BROWSER_EXEC_JS al wasm_exec.js de Go
1.27.5 y CHROME_BIN a Chromium:

```sh
go test -race -count=2 -run '^TestNavegadorWISPReal$' -v .
```

PASS 14.603s; 2/2 recorridos, 90/90 flujos admitidos y terminados,
24 sesiones de ciclo de vida, cero sesiones y reservas entrada/salida,
pico bufferedAmount 1032619/1048576 B en ambos, subida 8388608 B
íntegra y TLS hermano sano. Este control es de compatibilidad real, no
repite los 256 intentos de la regresión en memoria. La fixture Maven
auténtica no se ejecutó en local; CI conserva esa prueba. Gates CI
exactos pendientes.

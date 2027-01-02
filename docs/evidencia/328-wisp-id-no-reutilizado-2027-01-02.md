# WISP: no reutilizar identificadores de flujo en una sesión (2027-01-02)

Base exacta `18cfeb01e0953b3e72e688b80a9c5d46633a1fcc`,
rama aislada `feat/go-toolchain-maintained-qualification`. No despliegue.

## Defecto y corrección

El cliente escogía un ID aleatorio por apertura y únicamente excluía IDs
de flujos vivos. Si el valor volvía a salir después de cerrar un flujo,
una trama tardía con ese ID podía confundirse con una conexión posterior.
Esto es un defecto de identidad de protocolo, no una afirmación de
explotabilidad contra un relay malicioso que ya conoce todos los IDs.

Regresión determinista en Go 1.27.5: el test utiliza
`testing/cryptotest.SetGlobalRandom` con semilla 20270102 antes de dos
aperturas, cerrando y confirmando el CLOSE de la primera. Antes del
cambio (test-only overlay sobre base exacta):

```
stream ID 1345031803 reutilizado dentro de una sesión: una trama tardía puede afectar al nuevo flujo
FAIL
```

El cliente usa un inicio aleatorio por sesión y una secuencia de IDs no
nulos sin repetición hasta consumir los 2^32-1 posibles. Contador uint64
bajo el mutex del mapa, sin crecer un historial de IDs; agotamiento
tipado `ErrIDsWISPAgotados` y conexión nil sin alterar los flujos vivos.
La cota de 128 flujos activos se mantiene independiente. El inicio
aleatorio no es una garantía criptográfica; la propiedad nueva es la
unicidad dentro de la sesión. Sin cambios de TLS, destinos, origen,
egress ni relay.

La prueba inyecta CLOSE tardío del ID antiguo y exige eco íntegro de
la nueva conexión. Otro caso simula (no ejecuta miles de millones de
aperturas) el extremo aritmético del contador y el salto de cero;
agotamiento no emite otro CONNECT ni perjudica a un flujo hermano.

## Pruebas

Go 1.27.5 Linux AMD64, GOMAXPROCS=2; pruebas en overlay exacto
`wisp.go` + `wisp_id_reuse_test.go`, materializado sin diferencias
una vez calificó el HEAD anterior. Desde apkc, con el overlay candidato:

```sh
go test -overlay candidate.json -race -count=20 -run '^TestWISP(NoReutilizaID|IDLimites)' -v .
go test -overlay candidate.json -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .
go vet -overlay candidate.json .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -overlay candidate.json -c -o candidate.wasm .
```

40/40 casos focales race PASS, 1.424s; suite race 2 repeticiones PASS,
5.056s; vet exit 0. WASM
SHA256 `acbd5b937063cf01ba1131d7a26293b95823303e751d8c555bdee18cd1da7945`.
Node Go/WASM suite WISP PASS al primer intento, incluyendo ambos casos.
Test etiquetado go1.27 para utilizar fuente determinista oficial.

Chromium 158.0.8127.0 real, WASM candidato y relay local, desde tools/wispd:

```sh
go test -race -count=2 -run '^TestNavegadorWISPReal$' -v .
```

Con APKC_WISP_BROWSER_WASM, APKC_WISP_BROWSER_EXEC_JS y CHROME_BIN
fijados, PASS 14.948s, 90/90 flujos, 24 sesiones de ciclo de vida, cero
sesiones/reservas y dos EOF TCP de CONNECT ambiguo con TLS hermano sano.
Control real de compatibilidad, no reproduce el caso de semilla
determinista ni el extremo de contador en navegador. CI exacta pendiente.

## Calificación previa de la base

18cfeb01: WISP 53272169447 y matriz 53272169505 verdes al primer intento.
552/552 flujos Chromium/Firefox/WebKit, 144 sesiones de ciclo de vida,
1.521.585 ejecuciones fuzz, matriz 31.878 nativas + 31.053 WASM =
62.931 PASS, 160/187 omitidas, 0 fallos. Gate 53272169464 verde en
segundo intento, sin modificar código: el primero había fallado la
aserción de dos documentos/tercer marcador del service worker mientras
ya estaba aislado; segundo 288 comprobaciones Chromium, APK/AAB e
inventario/reinicio; WebKit Linux y macOS Playwright verdes. ART omitido
por KVM no disponible. Publicación omitida. No se atribuye éxito al
candidato nuevo hasta que sus propios workflows terminen.

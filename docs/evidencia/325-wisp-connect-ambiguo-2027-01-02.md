# WISP: cierre de una apertura de entrega ambigua (2027-01-02)

Base calificada `83d4e91edeed4b6a54597c517cf36e97a23bd4f6`, rama
aislada `feat/go-toolchain-maintained-qualification`. No despliegue.

## Falsación y corrección

`abrirTCPCrudo` registraba el flujo antes de enviar CONNECT. Si Enviar
devolvía error después de entregar la trama, el cliente olvidaba el flujo
sin avisar al relay. También dejaba pendiente el presupuesto de datos
recibidos antes del error, aunque no se devolvía ningún net.Conn que los
pudiera leer o cerrar; desde §323 un GC posterior podía recuperarlo, pero
no de forma inmediata. Se reproduce con transporte de prueba que entrega
CONNECT, recibe 64 KiB y luego devuelve un error, tanto con relay aún
abierto como con CLOSE/02 remoto previo. No implica que el navegador
normalmente lance una excepción tras una entrega exitosa.

El camino de error guarda la primera causa, cierra la cola y la suelta
explícitamente aunque exista cierre remoto anterior. Si el cierre local
es el primero, encola CLOSE/01 sin bloquear los demás flujos, como en
DATA de entrega ambigua. Si se llena la cola de control, el mecanismo
existente cierra la sesión. No se reintenta CONNECT, no se cambia el
motivo devuelto al llamador ni se amplían permisos/colas de red.
Se mantiene el error original, el ID desaparece del mapa y el flujo
siguiente tiene eco íntegro en la misma sesión.

## Reproducción nativa y WASM

Linux AMD64, Go 1.27.5 (tarball oficial SHA-256
`174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91`).
Se restauró checkout exacto de base, submódulos recursivos studio
`a58571de197ffdd0c7f7f410374b68b23d12665d`, emulador
`09c535230bf459c03a20e77a239e7a2e3a44a9b5`; materializados 56
archivos de emulador. Fixture de base lleva el mismo test nuevo, con
overlay de `apkc/wisp.go` extraído del SHA base. GOMAXPROCS=2 nativo,
1 Node. Desde apkc:

```sh
go test -v -run '^TestWISPConnectAmbiguoLiberaFlujoYCola$' .
go test -race -count=20 -run '^TestWISPConnectAmbiguoLiberaFlujoYCola$' .
go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .
go vet .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o test.wasm .
GOMAXPROCS=1 node --liftoff-only --stack-size=8192 "$(go env GOROOT)/lib/wasm/wasm_exec_node.js" test.wasm -test.run 'WISP|Wisp|wisp|PuenteWisp' -test.count=1
```

Base nativa 2/2 FAIL: ambos casos conservan 65536 bytes usados,
65536 reservados, un trozo; relay vivo no recibe CLOSE/01. Se conserva
una referencia de prueba hasta comprobar el presupuesto, para que la
falsación no dependa de cuándo decida recoger el objeto el GC.
El oráculo candidato exige cero usado/reservado/trozos sin GC,
CLOSE/01 en el caso vivo, error original y eco posterior. No es una
afirmación de ausencia universal de fuga.

## Navegador real

Se añade un peer TCP loopback al banco existente, que saluda con 64 KiB
antes de leer. La fixture enruta un destino ficticio solo localmente al
peer de prueba. El WebSocket real usa el sender y la cola de adopción
habitual; el envoltorio Go inyecta el resultado ambiguo después de
entregar CONNECT. El GET TLS hermano solo responde 200 con cuerpo
`sano` cuando el peer confirma EOF TCP, mientras la sesión WISP
sigue viva. Se exige saldo cero inmediato sin GC y luego se ejecutan
los controles de red existentes, sin cambios de egress/origen/TLS
productivos. La simulación afecta únicamente al resultado del envío,
no al WebSocket o al TCP reales.

```sh
# Desde tools/wispd, variables absolutas a Chromium, WASM y wasm_exec.js.
go test -race -v -count=3 -run '^TestNavegadorWISPReal$' .
```

Chromium 158.0.8127.0 local, relay con race. WASM base con fixture
nueva SHA-256 `95aa10bc2e8b8baa2ba5f33830c08cf78c073f42250fccd8b3ed13ab571d6942`;
candidato `8a1e381d40c0c45ddf1d82845599d70818af867ef00cf4c94e8fbc840dcb7d6e`.

- Base 1/1 FAIL del subcaso nuevo: 65.536 B usados, 65.556 B
  reservados y cuatro trozos; GET hermano devolvió HTTP 504 por ausencia
  de EOF TCP. Todos los subcasos de navegador anteriores pasaron.
- Candidato 3/3 PASS (22,486 s): tres aperturas ambiguas liberaron
  todos sus bytes/arrays/trozos, tres EOF TCP confirmados antes de cerrar
  la sesión y tres respuestas TLS de 4 bytes íntegras. Además,
  36 sesiones de ciclo de vida, 36 descargas abandonadas recogidas y
  36 sanas de 2 MiB, 45/45 flujos terminados por recorrido (135/135),
  sesiones/reservas de entrada y salida cero. El fixture Maven auténtico
  no se ejecutó localmente; los gates remotos lo mantienen.
- Native race focal 20 repeticiones PASS (1,170 s), suite WISP native
  race 2 repeticiones PASS (4,878 s). Suite relay race 2 repeticiones
  PASS (13,492 s). Vet del cliente y relay rc 0.
- Node/WASM base 2/2 FAIL, mismos 65536 B y falta CLOSE/01;
  candidato suite focal PASS. La primera ejecución del candidato final
  desde la raíz falló al abrir las CAs de fixture con ruta relativa
  `../studio/cas-wisp.js`; repetición desde apkc, mismo binario, PASS.
  El subcaso de navegador se omite en Node (requiere relay real).
- El navegador local usa paquete `@sparticuz/chromium@158.0.1`;
  el CDN Playwright del pin de CI devolvió 403 en este entorno. No se
  cambia la instalación de CI ni se afirma Safari.app.

Calificación remota del SHA candidato pendiente. No se modifican las
políticas de origen, TLS o egress, el protocolo ni el despliegue.

## 400. Dos niveles de acceso WISP: Maven e internet general (2026-11-27)

Este bloque no duplica el §399: aquel fija el bundle de 118 CAs; aquí se mide la
separación de los dos niveles de acceso. Se integra aquí el borrador
`docs/evidencia/wisp-dos-niveles-400.borrador.md` del worktree `wisp-400-borrador`,
con las salidas que dejaba pendientes ya completadas.

### Oráculo

- F1 (`821c19e` -> `dd7c572`, `feat(wispd): dos endpoints con destinos maven y general`).
  El default de `-destinos` es `maven`. `/wisp-general/` responde 404 sin la bandera
  y 403 con `-destinos general` pero sin `-origenes-generales`; con esa clave el
  handshake de `/wisp/` sigue dando 101. La allowlist de destinos deniega 8 CIDR no
  enrutables. Salidas literales: `ok wispd 1.362s` y `go vet ./...` rc 0.

- F2 núcleo (`6de1fc9`, `feat(wisp): autoriza la ruta general del relay propio`).
  `relayPropioGeneralWISP` en `apkc/depswisp.go:80`; doble igualdad por
  `EscapedPath()` en `apkc/depswisp.go:403-408`: URL configurada exacta y ruta
  escapada del URL parseado.
  `tcr go test -run 'TestRelayPropioGeneralAutorizado|TestRelayAjenoRechazado|TestRelayPropioAceptadoPorComparacionExacta' -v .`
  → 4 `--- PASS`, `ok github.com/ajinasokan/apkc 0.083s`; suite
  `ok github.com/ajinasokan/apkc 213.101s`.

- F3 página (`6a65faf`, `feat(studio): dos avisos WISP sin herencia de permisos`).
  Dos claves de consentimiento sin herencia. `prueba-pestana.js` con CDP propio →
  `la pestaña no pide nada fuera de su origen (385 peticiones, 0 websockets)`;
  `node prueba-wisp-gates.mjs` → `falsificación: los dos gates rechazan lo que tienen que rechazar`.

- Intención de red (`be84e075`, `feat(preview): registra la intención de red para
  WISP (sobre NewPipe)`). Tres `--- PASS`, `ok github.com/ajinasokan/apkc 0.026s`;
  NewPipe 3627 pasos; suite `ok github.com/ajinasokan/apkc 249.261s`.

- Relay desplegado: `/wisp-general/` con Origin permitido → `HTTP/2 400` +
  `sec-websocket-version: 13`; Origin ajeno → `403 origen no autorizado`; ruta
  inexistente → 404; binario sha
  `1e90114cc3c6ff609efb884fd98cc52841d986fa469e0bf95423cd4cc00bfa1b`.

### Contrato

- Dos paths exactos y distintos: `/wisp/` (política Maven) y `/wisp-general/`
  (general, solo con `-destinos general`). Cualquier otra ruta recibe 404.
- Dos consentimientos independientes, sin herencia en ningún sentido: el origen
  Maven no abre el general y el origen general no abre Maven.
- `localStorage`/sessionStorage donde aplique: cada clave se guarda y se consulta
  por separado, sin que una habilite a la otra.
- `red-sin-respuesta:` y código 0 son la forma de fallo registrada en el preview.
- Pin vigilado del emulador: `be84e07518e2e7abb49a2285a7520dc17e311559`.

### Fronteras

- El relay general ya está desplegado en `/wisp-general/`, pero el **handshake real
  y el cuerpo de la respuesta siguen sin medir**: lo registrado arriba es la
  negociación y los rechazos, no un cuerpo intercambiado.
- No se anuncia internet general hasta medir un handshake real con body; el nivel
  general queda como evidencia local, de despliegue y como intención de red, no como
  servicio ofrecido con cuerpo verificado.
- `prueba-sitio.js` no es oráculo de WebSockets; no sirve para cerrar esta medición.
- Los 10 fallos de `prueba-pestana.js` son preexistentes, no regressions de aquí.
- Sin gate, red externa ni publicación.

### Done esperado

Comandos reproducibles de F1, según `tools/wispd/README.md:103-109`:

```sh
cd tools/wispd
GOTMPDIR=$HOME/.cache/apkc-web/wispd/gotmp go test ./...
go vet ./...
gofmt -l .
```

Salidas literales recibidas, sin reejecutar aquí (sin gate, CDP, red ni publicación):

```text
ok wispd 1.362s
go vet ./... -> rc 0
4 --- PASS; ok github.com/ajinasokan/apkc 0.083s; suite ok github.com/ajinasokan/apkc 213.101s
la pestaña no pide nada fuera de su origen (385 peticiones, 0 websockets)
falsificación: los dos gates rechazan lo que tienen que rechazar
3 --- PASS; ok github.com/ajinasokan/apkc 0.026s; NewPipe 3627 pasos; suite ok github.com/ajinasokan/apkc 249.261s
/wisp-general/: HTTP/2 400 + sec-websocket-version: 13; Origin ajeno: 403 origen no autorizado; ruta inexistente: 404
```

### Fila de `docs/evidencia.md` (escrita en la fila `§400`)

| §400 | Dos niveles de acceso WISP: `/wisp/` con política Maven por defecto y `/wisp-general/` solo con `-destinos general` y `-origenes-generales` propios, sin herencia de consentimientos; F1 (`821c19e` -> `dd7c572`) da 404 sin bandera, 403 sin la clave general, 8 CIDR no enrutables denegados, `ok wispd 1.362s` y `go vet` rc 0; F2 (`6de1fc9`) añade `relayPropioGeneralWISP` con doble igualdad por `EscapedPath()`, 4 `--- PASS` en `0.083s` y suite `213.101s`; F3 (`6a65faf`) separa dos claves en la página con CDP propio: `la pestaña no pide nada fuera de su origen (385 peticiones, 0 websockets)` y `falsificación: los dos gates rechazan lo que tienen que rechazar`; intención de red (`be84e075`) con tres `--- PASS` en `0.026s`, NewPipe 3627 pasos y suite `249.261s`; relay desplegado con Origin permitido → `HTTP/2 400` + `sec-websocket-version: 13`, Origin ajeno → `403 origen no autorizado`, ruta inexistente → 404, binario sha `1e90114c…4cc00bfa1b`; pin `be84e075…`. El handshake real con body sigue sin medir: no se afirma internet general, sin gate, red externa ni publicación | [29-dos-niveles-wisp.md](evidencia/29-dos-niveles-wisp.md) |

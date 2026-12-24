# Permisos, tema y filas del gestor: evidencia (2026-11-27)

Seis `§` (423-428) que registran, con su comando y su salida, las mediciones de los frentes de
permisos, tema, filas del gestor y paridad de la ROM que siguen al bloque `§417-§422`. Los datos se transfieren de los
informes recibidos; **no se reejecutaron aquí**: no están autorizados ni gates ni suites completas ni
`e2e.sh`. Se separa **HECHO** (comando ejecutado con salida, o cita `archivo:línea`) de **HIPÓTESIS**
y de **PENDIENTE**. Lo que no tiene medición propia se dice expresamente, sin completar cifras por
analogía.

---

## 423. Fila correcta en la fidelidad de iconos del Gestor

**HECHO — la fila pulsada abre `test_files` y ya no publica las dos entradas de siempre.** Tras sembrar
`test_files/`, `id/list:3` abre `test_files` y ya no publica `fotos`/`leeme.txt`; `id/list:0` sí.
Comando, en `apkc/` y tras `sh tools/materializar-emulador.sh`:

```sh
tcr -c 2 -m 1G -r 128 -- env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH GOTMPDIR=/home/leonisauro/.cache/apkc-web/gotmp go test -count=1 -run 'TestFidelidadIconosGestor' -v .
```

Salida literal:

```text
=== RUN   TestFidelidadIconosGestor
--- PASS: TestFidelidadIconosGestor (0.01s)
PASS
ok github.com/ajinasokan/apkc 0.015s
```

**HECHO — falsación.** Con `id/list:3` falla con «no se puede pulsar la fila 3 de "id/list"»; con
`id/list:4` la ROM canónica abre `Android`, así que la falsación anterior ya no prueba este caso.
Pin del emulador `aedcefd…`, hoy histórico. No se corrió suite ni gate.

---

## 424. Alfa opaco en el color corto `#RGB`

**HECHO — la causa y su oráculo.** `apkc/valores.go:994` anteponía los seis dígitos sin `ff`; el
`aapt2 dump resources` del APK de apkc daba `#00eeeeee`/`#00333333` frente a `#ffeeeeee`/`#ff333333`
del cell. Tras anteponer `ff`, comando en `apkc/`:

```sh
tcr -c 2 -m 1G -r 128 -- env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH go test -count=1 -run 'TestColorCortoTraeAlfaOpaco' -v .
```

Salida literal:

```text
--- PASS: TestColorCortoTraeAlfaOpaco (0.00s)
```

**HECHO — oráculo acotado.** `aapt2 dump resources …/color-arsc/proyecto/build/app.apk 2>/dev/null | grep -E '0x01010098|0x010100d4'` da:

```text
0x01010098=#ffeeeeee
0x010100d4=#ff333333
```

Antes daba `#00eeeeee`/`#00333333`. Commit `f312619`.

**PENDIENTE — frontera del oráculo.** No se promete el `dump` completo byte a byte; `#RRGGBB` sigue
dando `0xff333333`.

---

## 425. Tema efectivo del pintor de ApkShare

**HECHO — el pintor ya usa el color del modelo y el respaldo solo si falta.** En
`studio/vista-previa.js`, `colorParaPintar` convierte `#00RRGGBB` en RGB opaco, `temaEfectivo(modelo,
respaldo)` usa el color del modelo y, si no lo declara, el respaldo de `colorDe("--superficie")`/
`colorDe("--texto")`; `divisorDe` aplica ±12 por componente. `temaDelModelo(modelo)` no cambió y su
prueba con `#ffffff` sigue pasando.

**HECHO — oráculo CDP.** `~/.cache/apkc-web/audit-apkshare-tema/pintar-modelo.mjs` sobre
`~/.cache/apkc-web/mapa-apkshare/apkshare-preview.json`:

```text
{"nodos":5,"tema":{"fondo":"#333333","texto":"#eeeeee","divisor":"#3f3f3f","acento":"#eeeeee"},"divisor333":"#3f3f3f","divisorEee":"#e2e2e2","fondo180300":[51,51,51],"pixeles333333":227076,"pixelesEeeeee":87,"pixeles3f3f3f":0,"pixelesViejos":0}
```

Los cero píxeles del divisor se deben a que el modelo congelado trae la `ListView` con `alto: 0`; no
se amplió a banda, iconos ni seis filas. La guarda de los siete temas con `getComputedStyle` real da
`SIETES TEMAS CDP: OK`. `cd studio && node prueba.js` → `prueba: todo en orden`; `node
sonda-layout.js --directorio=.` → `7/7 casos en PASS` y `[origen] PASS`. Sin gates. Commits
`53b9456` (studio) / `edfdbf9` (padre).

---

## 426. Campo estructurado `solicitudesPermisos`

**HECHO — el estado publicado es estructurado y se publican TODAS las peticiones.** El aviso
`permisos-peticion` es texto resuelto y la entrega del callback es síncrona cuando la actividad lo
declara; si no lo declara, o si el estudio sintetiza un helper ante un permiso denegado, la petición
queda `entregada:false` y, en el helper, `helper:true` (`previewestado.go:170-205`,
`previewinterprete.go:1531-1555`). No se publica una etiqueta «pendiente», pero sí peticiones sin
entregar. `previewestado.go`/`previewinterprete.go` publican `ejecucion.solicitudesPermisos` con
`paquete`, `permisos`, `resultados`, `entregada` (solo verdadero si un callback se resolvió) y
`helper` (solo en la sintética); el aviso se conserva. Comando, en `apkc/` del árbol materializado:

```sh
tcr -c 2 -m 1G -r 128 -- env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH go test -count=1 -run 'TestSolicitudesPermisos' -v .
```

Salida literal:

```text
=== RUN   TestSolicitudesPermisos/denegada
=== RUN   TestSolicitudesPermisos/concedida
--- PASS: TestSolicitudesPermisos (0.02s)
ok github.com/ajinasokan/apkc 0.024s
```

JSON publicado:

```json
[{"paquete":"com.hola.reloj","permisos":["android.permission.BLUETOOTH_CONNECT","android.permission.BLUETOOTH_SCAN"],"resultados":[0,0],"entregada":true},{"paquete":"com.hola.reloj","permisos":["android.permission.READ_EXTERNAL_STORAGE"],"resultados":[-1],"entregada":false,"helper":true}]
```

**PENDIENTE — el `codigo` no se publica.** No se publica `codigo` porque el parser de
`previewinterprete.go:8923-8927` solo lo lee de un arreglo `[I`. Pin del emulador `806f2ea…`, hoy
histórico.

---

## 427. Diálogo de permisos en la página

**HECHO — el diálogo lee solo el campo estructurado.** `index.html` añade
`#dialogo-peticion-permisos`; `permisos.js` lee SOLO el campo estructurado (no parsea el aviso),
deduplica SOLO las peticiones normales con `leerDecision(idPermisosApk)` —una decisión guardada no
calla a un helper—, botones de 44 px, `Escape` = denegar; la decisión de peticiones normales va a
`localStorage` con clave `paquete|sha256` y nunca a `sessionStorage`; la petición helper se relanza en
cada corrida sin deduplicar ni persistir y no conmuta los ajustes
(forma real de `solicitudesPermisos` en `permisos.js:275-304` y dedupe en `:537`); `aplicarPermisos` relanza `preview` con `--permiso`. No se
promete repetir el callback (D1).

**HECHO — verificación.** Comando, en `studio/`:

```sh
LD_LIBRARY_PATH=/home/leonisauro/.cache/apkc-web/chromium-libs node --check permisos.js && LD_LIBRARY_PATH=/home/leonisauro/.cache/apkc-web/chromium-libs node prueba-dialogo-permisos.js --directorio=.
```

Salida final literal:

```text
[origen] PASS — ninguna petición ni websocket fuera del propio origen (45 observadas)
dialogo: 21 comprobaciones, 0 fallos
```

**HECHO — recuento histórico.** Las 21 comprobaciones son las del commit original de este §
(`6008ece` / `9e2e9d3`); sobre el árbol final el oráculo da `dialogo: 53 comprobaciones, 0 fallos`
(§431, `critico-final-cierre.md:33`). No se atribuye el `21` al árbol final ni se borra la medición
original.

Sin `e2e.sh`. Commits `6008ece` (studio) / `9e2e9d3` (padre).

---

## 428. Paridad ROM→UI y ampliación de etiquetas

**HECHO — la prueba comprueba la ROM, no el CSS.** `studio/prueba.js` lee
`apkc-emulador/rom.json` (5 reglas / 4 permisos con regla) y exige que `rutasPermiso(nombre)` devuelva
exactamente `{prefijo, conceder}` por cada permiso; así se detecta divergencia de la UI respecto de la ROM sin comparar CSS
contra CSS ni export duplicado. Comando y salida, en `studio/`:

```sh
cd studio && node prueba.js
```

```text
prueba: todo en orden
reglas: 5 permisos con regla: 4 fallos: 0
```

**HECHO — falsación.** Mutar `conceder` de `READ_EXTERNAL_STORAGE` en `rom.json` del arnés da:

```text
FALLO: rutasPermiso(android.permission.READ_EXTERNAL_STORAGE) diverge de rom.json
PRUEBA FALLA: 1 problemas
```

con exit 1; restaurado vuelve a verde.

**PENDIENTE — la medición de este § es solo ROM→UI.** La guarda bidireccional (`clavesRutasRom()` y
el bucle UI→ROM, con `rom.json` vacío falsificado) se integró después, en `90ed4b3` (studio) /
`5eeb43b` (padre), con RC=1 al añadir una clave a `RUTAS_ROM` o al vaciar `reglas`. No se reescribió
este § para atribuirle una medición posterior. El crítico que encontró la Dirección única pide
además no afirmar fidelidad visual de ApkShare: el usuario reportó Outlook visual con «Search...»
repetido, causa que se investiga en un frente aparte.

**HECHO — etiquetas y diálogo.** `permisos.js` pasa de 19 a 38 etiquetas de presentación (las 19
nuevas del plan, sin duplicar `SEND_SMS` ni `ACCESS_COARSE_LOCATION`); `RUTAS_ROM` no cambia.
Comando, en `studio/`:

```sh
cd studio && LD_LIBRARY_PATH=/home/leonisauro/.cache/apkc-web/chromium-libs node prueba-dialogo-permisos.js --directorio=.
```

```text
dialogo: 21 comprobaciones, 0 fallos
[origen] PASS (45 observadas)
```

F3 está integrada y verificada en el árbol principal (studio `2c015d2`, padre `9c91350`). Sin gate.

---

**Nota común.** Ninguno de estos `§` se reejecutó en este frente: las salidas se transfieren de los
informes recibidos. No se corrió ninguna suite, `e2e.sh`, `tools/entorno.sh gate` ni CDP nuevo, y no
se afirma que ninguna app funcione ni que fase alguna quede «hecha» ni «0 pendientes»; F3 quedó
integrada y verificada en el árbol principal, pero sin gate.

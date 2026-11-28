# ROM parcial de Apps instaladas y el error de almacenamiento: evidencia (2026-11-27)

Un `§` (433) que registra, con su comando y su salida, el reporte del usuario, la causa en la ROM
que genera `studio/instaladas.js`, la corrección en `cargaRom`, la falsación sin el merge y el
oráculo del MISMO wasm que sirve la pestaña, tras el bloque `§423-§432`. Los datos se transfieren
de los informes recibidos; **no se reejecutaron aquí**: no están autorizados ni gates ni suites
completas ni publicación. Se separa **HECHO** (comando ejecutado con salida, o cita
`archivo:línea`) de **HIPÓTESIS** y de **PENDIENTE**. Lo que no tiene medición propia se dice
expresamente, sin completar cifras por analogía.

---

## 433. ROM parcial de Apps instaladas y el error de almacenamiento

**HECHO — el reporte del usuario.** Con la captura
`~/Pictures/Screenshots/Screenshot From 2026-11-27 23-10-38.png` el usuario reportó: «no se pudo
abrir share.apps.util: preview: la ROM "/sdk/instaladas/compartido/rom.json" no declara
almacenamiento», y confirmó que el Gestor daba el mismo error.

**HECHO — la causa y la corrección.** `studio/instaladas.js` genera una ROM con solo
`apps:[{paquete,etiqueta,actividad}]`; `cargaRom` (`preview.go:563-577`) antes sustituía la ROM
sembrada por el fichero y exigía `almacenamiento.ruta`. Corrección: con `--rom`, deserializar
primero `romPorDefectoJSON` y después el fichero encima, para que los campos ausentes conserven
el valor canónico y `apps` gane. Sin `--rom`, sin cambios; `Apps` nil vs `apps: []` se distingue
igual.

**HECHO — la prueba focal.** Copia aislada de 35 ficheros `preview*.go` y tests no-`preview`
aparte. Comando:

```sh
tcr -c 2 -m 1G -r 128 -- env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH GOTMPDIR=/home/leonisauro/.cache/apkc-web/rom-incompleta/gotmp HOME=/home/leonisauro go test -count=1 -run 'TestRomParcialConservaAlmacenamiento|TestAppsDelJsonAlimentanAlPackageManager|TestVolcadoConservaLasAppsDeLaRom' -v .
```

Salida transferida: los tres PASS, `ok github.com/ajinasokan/apkc 0.115s` (tiempo de ESTOS TRES
focales; los `0.177s` de §432 corresponden a los once de aquel §, `37:175`);
`TestVolcadoConservaLasAppsDeLaRom` con tres subcasos (dos apps reales, clave ausente,
`apps: []`).

**HECHO — la falsación.** Sin el merge (`git show af40344:preview.go`) el mismo test da
`la ROM ".../rom-parcial-….json" no declara almacenamiento` / `--- FAIL` / exit 1; restaurado
vuelve a PASS.

**HECHO — el oráculo con el MISMO wasm que sirve la pestaña** (`~/.cache/apkc-web/preview/apkc.wasm`,
mtime 2026-11-27 23:32:54) en el hospedador de Node. Comando:

```sh
node shim/navegador-sim.js --montar <rom-pagina.json>:/rom.json --montar <ApkShare.apk>:/in.apk <wasm> preview --rom /rom.json /in.apk
```

Salida transferida: JSON con `"paquete":"share.apps.util"`, `"nodos":11`, `"pasos":323`, sin el
error. El mismo comando con el Gestor (`com.martinmimigames.simplefileexplorer_20.apk`) →
`grep -c 'no declara almacenamiento'` da **0**, JSON con `"nodos":30`. Con
`--permiso android.permission.READ_EXTERNAL_STORAGE` el Gestor da 35 nodos y la lista real
(oráculo del builder).

**HECHO — la ROM generada por `romDeManifiesto`.**

```json
{"apps":[{"paquete":"share.apps.util","etiqueta":"Apk Share","actividad":"share.apps.util.MainActivity"},{"paquete":"com.martinmimigames.simplefileexplorer","etiqueta":"Little File Explorer","actividad":"com.martinmimigames.simplefileexplorer.MainActivity"}]}
```

**HECHO — el pin y los commits.** Pin final `0db6d9631604f3bcd4ac621885e4eb90c06e2b4a`, guardia
vigente en `AGENTS.md:125-127`; commits `816dab2` (padre), `7832bb0` (studio), `77a4642` (guardia).
Sin gate, sin suite completa, sin publicación.

**Rutas efectivas del oráculo (añadidas por el orquestador con comandos ejecutados aquí).**
`rom-pagina.json` = `/home/leonisauro/.cache/apkc-web/rom-incompleta/rom-pagina.json` (259 bytes),
`ApkShare.apk` = `/home/leonisauro/Develop/Android/ApkShare/build/app.apk`, `wasm` =
`/home/leonisauro/.cache/apkc-web/preview/apkc.wasm` (el servido por 8791, mtime `2026-11-27
23:32:54`). La focal se ejecutó de nuevo sobre el pin integrado: tres `PASS` y `ok
github.com/ajinasokan/apkc 0.115s`; la salida línea por línea está en el informe del builder
(`fijar-rom-incompleta`). El `critico` de este frente cerró: **APROBAR sin hallazgos
`CONFIRMADO`** (`critico-rom-parcial.md:39`), seis ataques `DESCARTADO` (`critico-rom-parcial.md:37-39`).

---

**Nota común.** Ninguna de estas mediciones se reejecutó en este frente: las salidas se transfieren
de los informes recibidos. No se corrió ninguna suite completa, `e2e.sh` ni
`tools/entorno.sh gate`, y no se afirma que ninguna app funcione ni que ninguna fase quede «hecha»
ni «0 pendientes».

# UI real de ApkShare, `test_files`, auditorías y pin final: evidencia (2026-11-27)

Cuatro `§` (429-432) que registran, con su comando y su salida, la reparación visible de ApkShare,
la semilla `test_files` en la ROM canónica, el cierre de cinco auditorías y la verificación Go del
pin final, tras el bloque `§423-§428`. Los datos se transfieren de los informes recibidos; **no se
reejecutaron aquí**: no están autorizados ni gates ni suites completas ni `e2e.sh`. Se separa
**HECHO** (comando ejecutado con salida, o cita `archivo:línea`) de **HIPÓTESIS** y de
**PENDIENTE**. Lo que no tiene medición propia se dice expresamente, sin completar cifras por
analogía.

---

## 429. UI real de ApkShare: síntoma, causa y reparación visible

**HECHO — el síntoma y las dos capturas.** El usuario reportó «no deja de repetir Search... y todo
está distorsionado». La captura `/home/leonisauro/.cache/apkc-web/apkshare-actual/antes.png` muestra
seis filas idénticas con la pista «Search. . .» y cuadrados azules; el oráculo del cell
`/home/leonisauro/.cache/apkc-web/apkshare-cell/apkshare-virtual.png` muestra seis nombres de app.

**HECHO — el modelo real, no una aproximación.** Comando:

```sh
apkc preview /home/leonisauro/Develop/Android/ApkShare/build/app.apk
```

Salida transferida: JSON de **23 nodos** y **671 pasos**, con seis `textoDinamico` reales.

**HECHO — la causa, medida con CDP.** Guion
`/home/leonisauro/.cache/apkc-web/apkshare-actual/pintar-actual.mjs`; salida:

```text
regiones:[{x:0,y:64,ancho:360,alto:576,texto:"Search. . .",fondo:""}]
sintesis:{filas:6,cabeceras:0}
```

Causa: `regionesDeLista` leía solo hijos directos (contenedores sin texto) y caía al primer texto
del modelo, la pista del `EditText`.

**HECHO — la geometría, antes y después.** De `apkshare-geometria/preview.json`:

```text
antes:   filas {y:64,400,736,1072,1408,1744; alto:336}
después: filas {y:64,120,176,232,288,344; alto:56}, nombres dentro de pantalla
```

La corrección está en `medirLineal`, con `UNSPECIFIED` para las filas `match_parent` en un
`AdapterView`.

**HECHO — la verificación final con recarga sin caché.** Guion
`/home/leonisauro/.cache/apkc-web/apkshare-actual/verificar-final.mjs` (`Page.reload` sin
`ignoreCache`); salida:

```text
exports.keys:32
regiones:[]
sintesis:{filas:0,cabeceras:0}
nodos:23
PNG: final.png
```

Los cuatro exports exigidos están presentes. El PNG `final.png`, leído con `read`, muestra una
franja blanca con «Search. . .»/«SEARCH», la lista `#333333` continua hasta el borde, seis filas con
robots, tinta `#eeeeee` y cinco divisores `#3f3f3f`.

**FUERA DE ALCANCE — diferencias que quedan.** La altura de fila del device, los iconos reales (el
JSON no publica drawables) y la banda negra del sistema. No se corrió gate.

---

## 430. `test_files` en la ROM canónica

**HECHO — la carpeta ya está en la ROM canónica.** Antes `rom.json` no contenía esa carpeta (el
builder anterior la sembró en una ROM temporal). Ahora `rom.json:45-48` y `romPorDefectoJSON` traen
`/storage/emulated/0/test_files` con `test_file1..3.txt`, entre `Music/cancion.mp3` y `Android`.

**HECHO — el modelo del Gestor.**

```text
preview-inicial.json  → [["Download","Documents","Music","test_files","Android"]]
preview-testfiles.json → [["test_file1.txt","test_file2.txt","test_file3.txt"]]
```

**HECHO — la prueba focal.** Comando, en `apkc/`:

```sh
go test -count=1 -run 'TestRomElFicheroCoincideConElValorSembrado|TestFidelidadIconosGestor|TestPulsarFilaVisibleConHijosRetirados' -v .
```

Salida transferida: tres `PASS` y `ok … 0.042s`.

**HECHO — la ruta.** La auditoría `~/.cache/apkc-web/audit-5-testfiles-ruta.md` confirmó que es la
única ruta documentada (§423) y que debe ir entre `Music` y `Android`.

---

## 431. Cinco auditorías y cierre de sus hallazgos

**HECHO — las cinco auditorías.** Cinco `critico` en paralelo produjeron
`audit-5-regresion-visual.md`, `audit-5-identidad-total.md`, `audit-5-testfiles-ruta.md`,
`audit-5-evidencia-claims.md` y `audit-5-permisos-robustez.md`.

**HECHO — hallazgos CONFIRMADO cerrados.** El fondo blanco de Notas/Contador se restauró:
`temaEfectivo` usa `TEMA_APARATO` cuando el modelo no declara color y el CSS queda solo para el
divisor y el acento. El rollback de permisos no persiste si `ejecutarPreviewDe` devuelve `null`.
Se avisa cuando no hay cajas. El hash real entra en las vías de build. La identidad
`paquete|sha256` queda unificada en el arrastre, el launcher, la `meta` nula y la última APK.
`solicitudesPermisos` publica todas las peticiones, incluidas las no entregadas y la del helper del
estudio con `entregada:false`/`helper:true`.

**HECHO — oráculos finales en `studio/`.** Comandos y salidas:

```sh
node prueba.js
```

```text
prueba: todo en orden
```

```sh
node sonda-layout.js --directorio=.
```

```text
7/7 casos en PASS
[origen] PASS
```

```sh
node prueba-dialogo-permisos.js --directorio=.
```

```text
dialogo: 53 comprobaciones, 0 fallos
[origen] PASS (45 observadas)
```

```sh
node prueba-identidad-panel.js --directorio=.
```

```text
identidad: 33 comprobaciones, 0 fallos
[origen] PASS (121 observadas)
```

---

## 432. Verificación Go del pin final

**HECHO — el pin y su guardia.** Pin `af40344cc4a35ce04aebaaf261d01378bc215ba4` (`git -C studio
rev-parse HEAD:apkc-emulador`), guardia vigente en `AGENTS.md:123,126`; los pines
`71956cac29680799c0a8c3aa067598ca8be5e7e4` y `aea4de6250936be69709b839ec6764aef97ef87c` quedan
como registros históricos fechados.

**HECHO — recuento real tras el helper.** Comando, en `apkc/`, con el mismo envoltorio `tcr` y el Go
fijado de las pasadas anteriores, tras materializar los 35 `preview*.go` y copiar aparte
`geometriafilas_test.go`, `solicitudes_permisos_entregadas_test.go`, `previewromapps_test.go` y
`volcadoapps_test.go`, además de los cuatro focales nuevos
(`TestSolicitudesPermisosEntregadaYNoEntregada`, `TestAppsDelJsonAlimentanAlPackageManager`,
`TestRomSinAppsConservaLaListaSembrada`, `TestAvisosDelGestorRegistranUnSoloHelper`):

```sh
tcr -c 2 -m 1G -r 128 -- env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH GOTMPDIR=/home/leonisauro/.cache/apkc-web/gotmp go test -count=1 -run 'TestLasFilasDelAdaptadorSeApilanDentroDeLaPantalla|TestRomElFicheroCoincideConElValorSembrado|TestPulsarFilaVisibleConHijosRetirados|TestAppsDelJsonAlimentanAlPackageManager|TestRomSinAppsConservaLaListaSembrada|TestAvisosDelGestorRegistranUnSoloHelper|TestSolicitudesPermisos|TestConcesionTrasPeticionConGuard|TestFidelidadIconosGestor|TestSolicitudesPermisosEntregadaYNoEntregada|TestColorCortoTraeAlfaOpaco' -v .
```

Salida transferida: once focales PASS — `TestLasFilasDelAdaptadorSeApilanDentroDeLaPantalla`,
`TestRomElFicheroCoincideConElValorSembrado`, `TestPulsarFilaVisibleConHijosRetirados`,
`TestAppsDelJsonAlimentanAlPackageManager`, `TestRomSinAppsConservaLaListaSembrada`,
`TestAvisosDelGestorRegistranUnSoloHelper`, `TestSolicitudesPermisos`,
`TestConcesionTrasPeticionConGuard`, `TestFidelidadIconosGestor`,
`TestSolicitudesPermisosEntregadaYNoEntregada` y `TestColorCortoTraeAlfaOpaco` — y:

```text
ok github.com/ajinasokan/apkc 0.177s
```

**HECHO — pasadas anteriores, de entonces.** Los focales de entonces (ocho `PASS`,
`ok github.com/ajinasokan/apkc 0.133s`) y la segunda pasada de cuatro `PASS`
(`ok github.com/ajinasokan/apkc 0.141s`) sobre los 34 `preview*.go` no re-midieron los cuatro focales
nuevos; el recuento actual es el de arriba.

**LÍMITE — lo que no se corrió.** Sin suite completa ni gate; no se afirma que fase alguna quede
«hecha» ni «0 pendientes».

---

**Nota común.** Ninguno de estos `§` se reejecutó en este frente: las salidas se transfieren de los
informes recibidos. No se corrió ninguna suite completa, `e2e.sh` ni
`tools/entorno.sh gate`, y no se afirma que ninguna app funcione ni que ninguna fase esté terminada.

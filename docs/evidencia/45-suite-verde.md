## §443 — La suite vuelve a estar en verde por causa real

Fecha: 2026-11-28. Sin gate, publicación ni push. Los dos fallos de deuda del pin (`§441`, `§442`)
se cerraron arreglando la causa: el emisor de dex pisaba el índice vivo de un bucle, y el test
inerte prohibía toda la API `os` cuando el emulador usa `os.LookupEnv` deliberadamente. Ningún
aserto se relajó: la frontera se estrechó.

### Emisor: `suma 7` era un bug de `cuentaEntera`

`apkc/dexinstr.go:2174-2247` elegía `/2addr` (`0x01b0`) porque `vivo(b)` era falso: `ultimaLectura`
guardaba un solo pc y la lectura de `i` en la condición del bucle (pc 10) tapaba la del cuerpo
(pc 11). El resultado de `t += i` se escribía en el contador y daba `suma 7` frente a los `10`
correctos. El commit `1340a1f` añade `saltoAtras` (`:219`), los mapas `lecturas`/`retrocesos`
(`:243-244`), `destinosDeSalto` (`:1710`), `vivoTrasSaltoAtras` (`:1727`) y la guardia en
`cuentaEntera` (`:2255`), dejando los anchos (`cuentaAncha`, `:442-597`) y `negacion` (`:598`)
intactos. No se redefinió `vivoLocal` globalmente.

```
tcr -c 2 -m 2G -r 256M -- env GOTOOLCHAIN=local … go test -count=1 \
  -run 'TestElInterpreteDecodificaCuentasRamasArreglosYAnchos|TestLaCuentaDelBucleNoPisaElIndiceVivo' -v .
--- PASS: TestLaCuentaDelBucleNoPisaElIndiceVivo
--- PASS: TestElInterpreteDecodificaCuentasRamasArreglosYAnchos
ok github.com/ajinasokan/apkc 0.039s
```

Palabras del dex: `[0x12 0x112 0x5135 0x8 0x290 0x100 0x2001 0x1d8 0x101 0xf928 0xf]`. El `0x290`
es `add-int` 23x y el `i++` (`0x1d8`) escribe en v1, distinto del destino de la cuenta. Falsación
en copia aislada con el guardia revertido: `no aparece el add-int de tres registros (0x90)` y
`la palabra 4 es 0x01b0, una cuenta /2addr que escribe sobre el índice vivo v1` → `--- FAIL`.
La regresión §66 `TestLaCuentaNoPisaUnOperandoVivo` sigue `--- PASS`.

### Frontera inerte: estrechada, no relajada

`studio/apkc-emulador/previewstubsframework_test.go:1204-1288` (commit `2028010`): se quitó solo
`"os"` de la lista de imports prohibidos; se añadieron `os.ReadFile`, `os.Create`, `os.ReadDir`,
`os.Getenv`, `net.`, `http.` y `exec.`; un escáner exige que todo `os.` sea `os.LookupEnv(` con
`usos > 0`; y el nuevo `TestInertesConsentimientoSinFicherosNiRed` fija `HOME` a un directorio
inexistente. El código acusado es `previewinterprete.go:1145-1150`, que consulta variables del
entorno de la app, no ficheros ni red.

```
tcr … go test -count=1 -run 'TestInertesSinCargaNativaNiRedEnElCodigo|TestInertesConsentimientoSinFicherosNiRed' -v .
--- PASS: TestInertesSinCargaNativaNiRedEnElCodigo
--- PASS: TestInertesConsentimientoSinFicherosNiRed
ok github.com/ajinasokan/apkc 0.011s
```

Falsaciones: reintroducir `"os"` en la lista prohibida da
`el intérprete importa "os", fuera de la frontera inerte` → `--- FAIL`; meter un `os.Clearenv()`
ajeno da `solo se permite os.LookupEnv en la frontera inerte` → `--- FAIL`.

### Suite completa

```
pwd → /home/leonisauro/.cache/apkc-web/suite-roja-build/apkc
tcr -c 2 -m 2G -r 256M -- env … GOTOOLCHAIN=local JAVA_HOME=… \
  ANDROID_HOME=<build>/sdk34 APK_FDROID=/home/leonisauro/Downloads/F-Droid.apk \
  go test -count=1 ./...
ok github.com/ajinasokan/apkc 249.335s
```

El crítico la repitió con el mismo entorno: `ok … 253.716s`, 0 `FAIL` (sin `APK_FDROID` fallaba
`TestComposeSetContentPublicaTexto`, por omisión del oráculo, no del código). El crítico también
repitió los cinco focales: `ok … 0.074s`. Informes: `~/.cache/apkc-web/critico-suite-diff.md` y
`~/.cache/apkc-web/diag-suite-roja/informe.md`.

### Alcance

`banco/banco.sh` **no se corrió**: en este escritorio no hay `rish`/`sudo`/`dexdump` ni
`app_process64`. La siguiente vía, para el aparato/Termux, es correrlo con el binario construido
desde `1340a1f` y comparar los cinco códigos de salida; el sustituto ejecutado aquí es el
intérprete, que sí ejecuta nuestro dex, más el test de palabras. No se afirma por tanto validez ART
por analogía, ni «0 pendientes» (regla 11). El emulador pasó al pin `b4a5abc…` y `studio/` a
`28770db`; no hubo push ni publicación.

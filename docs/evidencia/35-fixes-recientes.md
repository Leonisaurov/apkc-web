# Fixes recientes del emisor, los recursos y la página: evidencia (2026-11-27)

Seis `§` (417-422) que registran, con su comando y su salida recortada, las mediciones de los frentes
cerrados después del bloque `§408-§416`. Los datos se transfieren de los informes de
`~/.cache/apkc-web/` que se citan en cada párrafo; **no se reejecutaron aquí**: no están autorizados
ni gates ni suites ni `e2e.sh`. Se separa **HECHO** (comando ejecutado con salida, o cita
`archivo:línea`) de **HIPÓTESIS** y de **PENDIENTE**. Lo que no tiene medición propia se dice
expresamente, sin completar cifras por analogía.

---

## 417. Opcodes largos de bits y desplazamiento, y su efecto de pila

**HECHO — el emisor escribía `0x00` donde javac escribe los seis opcodes `long`.** Oráculo y
falsación, sobre el módulo copiado en `~/.cache/apkc-web/audit-emisor-java/mod` (`audit-emisor-java.md:33-48`):

```text
$ tcr -c 2 -m 1G -r 128 -- env GOTMPDIR=/home/leonisauro/.cache/apkc-web/audit-emisor-java/gotmp APKC_ANDROID_JAR=/home/leonisauro/opt/android-sdk/platforms/android-34/android.jar PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH go test -run '^TestZZAuditSweep$' -v .
CASO long_and     FALLA: ... at pc 2, byte 0x00: opcode outside the table this fork measured
CASO long_or      FALLA: ... at pc 2, byte 0x00: opcode outside the table this fork measured
CASO long_xor     FALLA: ... at pc 2, byte 0x00: opcode outside the table this fork measured
CASO long_shl     FALLA: ... at pc 3, byte 0x00: opcode outside the table this fork measured
CASO long_shr     FALLA: ... at pc 3, byte 0x00: opcode outside the table this fork measured
CASO long_ushr    FALLA: ... at pc 3, byte 0x00: opcode outside the table this fork measured
CASO int_and      OK: code=1a 1b 7e ac
CASO int_shl      OK: code=1a 1b 78 ac
--- PASS
```

El oráculo (`audit-emisor-java.md:53-57`) es `/home/leonisauro/opt/jdk17/bin/javac --release 8 -g:lines,source … && … javap -p -c …/p/Bits.class`: `static long y` → `2: land`, `o` → `2: lor`, `x` → `2: lxor`, `iz` → `1: iload_2; 2: lshl`, `de` → `2: lshr`, `us` → `2: lushr`. El barrido de 29 sondas contra javac 17 dejó bien promoción, casteos, plegado, `if`, bucles y `StackMapTable` (`audit-emisor-java.md:12-15`).

**HECHO — el round-trip de dex tampoco los sobrevivía.** Sobre `apkc/` (`audit-dex-round.md:13-34`):

```text
$ tcr -c 2 -m 1G -r 128 -- env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH go test -run 'TestAuditRoundTripOpcodesLargos' -v .
=== RUN   TestAuditRoundTripOpcodesLargos/And
    zz_audit_dex_test.go:24: ... at pc 2, byte 0x7f: opcode outside the table this fork measured
=== RUN   TestAuditRoundTripOpcodesLargos/Shl
    zz_audit_dex_test.go:24: ... at pc 2, byte 0x79: opcode outside the table this fork measured
--- FAIL: TestAuditRoundTripOpcodesLargos (0.02s)
FAIL	github.com/ajinasokan/apkc	0.026s
```

Las seis entradas nuevas (`lshl` 0x79, `lshr` 0x7b, `lushr` 0x7d, `land` 0x7f, `lor` 0x81, `lxor` 0x83) faltaban en `jvmMeasured` (`jvmopcode.go:27-115` entonces) y el despachador `dexinstr.go:2756-2762` no las enrutaba a la cuenta ancha (`audit-dex-round.md:36-38`).

**HECHO — arreglo integrado.** Cuatro commits del padre: `75f7988` (`javaemisor.go`: bits largos, compuestos estrechos y comparaciones como valor), `0441452` (`dexinstr.go`: no sobrescribir locales re-leídos), `dabaa77` (`dexinstr.go`: coordenada `y` del emisor de lienzo) y `9a754cc` (`jvmopcode.go`, `jvmframes.go:732+`, `dexinstr.go`: tabla de los seis opcodes y su **efecto de pila** en los marcos). Este último mide con `javap -c` sobre la sonda `OpLargos`: los seis dejan un `long`; en los tres desplazamientos el operando de desplazamiento sigue siendo `int` y se consume arriba de la pila, y en los tres lógicos se consumen dos `long`. Los tests que entraron con esos commits son `TestLosBitsYDesplazamientosLargosSeDexanIgualQueJavac17`, `TestFalsificacionDelOpcodeAusenteNoEscribeNop`, `TestElCompuestoEstrechoConVariableSeDexaIgualQueJavac17`, `TestLaComparacionEnteraComoValorSeDexaIgualQueJavac17`, `TestAuditRoundTripOpcodesLargos`, `TestAuditRoundTripOpcodesLargosConOperandoVivo`, `TestLosMarcosConBitsYDesplazamientosLargosSeCalculanIgualQueJavac`, `TestFalsificacionDeLosMarcosSinLaTablaDeOpcodesLargos`, `TestLosMarcosSimulanElEfectoDePilaDeLosOpcodesLargos`, `TestAuditoriaVuelca`, `TestAuditoriaRepiteLectura` y `TestLienzoCoordenadas`.

**HECHO — frontera corregida en la documentación.** `docs/evidencia/09-editor-gate-sitio.md:693-695` afirmaba que el ancho y los desplazamientos «siguen rechazados por nombre», y la fila 5.1 de `docs/plan.md` daba por hechos `<<=`/`&=` pero marcaba «cuenta ancha» como frontera; `audit-emisor-java.md:120-126` falsó ambas afirmaciones con el código entonces vigente. Con los cuatro commits indicados, la frontera pasa a descrita como **hecha** en el inventario de la Fase 5.

**PENDIENTE — re-falsación de los tests nuevos y build real.** No se relanzó la suite en este frente. `audit-firma-2.md:24` deja como `INCIERTO` el `build --linker go --compiler go` con un proyecto que use los seis opcodes y una fracción negativa; su siguiente vía está en `audit-firma-2.md:28`. ART con los seis opcodes tampoco se midió (`audit-emisor-java.md:151`). Sin esas ejecuciones no se afirma «hecho».

---

## 418. Plurales con cantidad duplicada y fracciones negativas como `aapt2`

**HECHO — dos divergencias confirmadas contra el oráculo.** Sonda inyectada con `go test -overlay` desde
`/home/leonisauro/.cache/apkc-web/audit-recursos-apkc/zz_auditoria_test.go` (`audit-recursos-apkc.md:13-17`):

```text
$ tcr -c 2 -m 1G -r 128 -- env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH go test -overlay=/home/leonisauro/.cache/apkc-web/audit-recursos-apkc/overlay.json -run '^TestZZAuditSondas$' -v .
FRACC "200%" -> datos=0x01000020
FRACC "1000%" -> datos=0x05000020
FRACC "-5%" -> datos=0x00000000 err="-5%" no es una fracción positiva
CLAVE "res/layout/Mi_Layout.xml" -> "Mi_Layout"
CLAVE "res/layout/mi-layout.xml" -> "mi-layout"
```

Oráculo para el plural duplicado (`audit-recursos-apkc.md:27-31`):

```text
$ /home/leonisauro/opt/android-sdk/build-tools/35.0.1/aapt2 compile --dir .../oracle/res -o .../pluraldup.zip
rc=1
.../res/values/s.xml:1: error: duplicate quantity 'one'.
.../res/values/s.xml: error: file failed to compile.
```

Oráculo para la fracción negativa (`audit-recursos-apkc.md:42-47`):

```text
$ aapt2 compile --dir .../oracle/res -o .../fracneg.zip        # rc=0
$ aapt2 link -o .../fracneg.apk --manifest .../AndroidManifest.xml -I /home/leonisauro/opt/android-sdk/platforms/android-34/android.jar .../fracneg.zip   # rc=0
$ aapt2 dump resources .../fracneg.apk
  type fraction id=01 entryCount=1
    resource 0x7f010000 fraction/f
```

Causa: `apkc/valores.go:777-812` hacía `append` sin comprobar `quantity` repetido y `:944-947` rechazaba `f < 0` donde `aapt2` codifica el signo (`audit-recursos-apkc.md:21-38`).

**HECHO — arreglo integrado.** Commit `6b339a5` (`fix(apkc): rechaza cantidades duplicadas y acepta fracciones negativas`), con `apkc/valores.go` y los tests `TestPluralesRechazaCantidadDuplicadaComoAapt2` y `TestFraccionesNegativasCodificadasComoAapt2`. La fila 5.18 del inventario de la Fase 5 pasa a describirlos como hechos.

**HIPÓTESIS descartada en su día, no reabierta.** Los nombres de fichero con mayúscula o guion llegan crudos a la `R`, pero `aapt2` los acepta igual (`audit-recursos-apkc.md:52-60`): no hay divergencia con `aapt2`, solo el riesgo de que no sean identificadores Java válidos, sin efecto final medido. La duda de `audit-recursos-apkc.md:68-70` sobre `values-rZZ` quedó cerrada con `TestValuesRZZEsByteAByteComoAapt2` (commit `135340d`), `TestValuesTresConfiguracionesOracle34` (oráculo 34.0.0, commit `8201478`) y `TestValuesEsRAAOrdenConAapt2` (orden de `es-rAA`, commit `a6bcfc2`). Los comandos del oráculo y sus fixtures están en `apkc/valores_region_oracle34_test.go:9-33` y `apkc/valores_region_es_raa_test.go:9-34`; la única diferencia contra 34.0.0 es el u16 reservado de `TYPE_SPEC` (0 en 34, número de bloques en 35.0.1 y en nuestro), documentado en el test. Sobre este árbol, `cd apkc && go test -run 'TestValuesRZZEsByteAByteComoAapt2|TestValuesTresConfiguracionesOracle34|TestValuesEsRAAOrdenConAapt2' -v .` da tres `--- PASS` y `ok github.com/ajinasokan/apkc 0.032s`.

**PENDIENTE.** No se relanzaron los dos tests nuevos ni el `build` real con `--linker go --compiler go`; ver el pendiente común del `§417`.

---

## 419. Vista previa flotante en móvil: la capa que capturaba el toque

**HECHO — causa-efecto medida por CDP antes del arreglo.** Preview vivo en `http://127.0.0.1:8791/`;
temporales y capturas en `~/.cache/apkc-web/audit-clicks-movil/` (`audit-clicks-movil.md:3-5`). La
miniatura `#previa-flotante` nace activa en móvil (`previa-panel.js:6256-6257`) y su envoltorio
`.previa-flotante-lienzo` hereda `auto` aunque el canvas lleve `pointer-events:none`
(`style.css:3930-3944`). Falsación con la flotante recolocada sobre el botón (`audit-clicks-movil.md:48-53`):

```text
{"pA":{"x":180,"y":353,"encima":"previa-flotante-lienzo","pila":["previa-flotante-lienzo","previa-flotante","vista-previa",...]},"aA":{"pulsaciones":0},"dA":{"pulsaciones":0}}
```

Tras apagar la flotante: `{"pA2":{"encima":"vista-previa"},"dA2":{"pulsaciones":1,"texto":"Pulsos: 1"}}`.
La barra de controles móvil (`#vista-emulador-controles`, `z-index:9`) también captura sobre su franja;
forzar `display:none !important` devuelve el receptor a `vista-previa` (`audit-clicks-movil.md:55-60`).
El modo teléfono y el canvas quedan **descartados** como causa (`audit-clicks-movil.md:62-64`).

**HECHO — vista flotante y apilamiento después del frente.** El plan congelado
`/home/leonisauro/.cache/apkc-web/plan-preview-flotante-v7.md:31` registra el Done
`cd studio && node sonda-layout.js --directorio=.` → `[sonda] 5/5 casos en PASS` **y** `[origen] PASS`;
`critico-preview-flotante-v7.md:17` verifica que el comando es ejecutable y que ambas líneas las
imprime `sonda-layout.js:697-703` con `process.exitCode` condicionado a `5/5 && origenLimpio`. El
vuelco final de la sonda (`~/.cache/apkc-web/sonda-layout.md:9-14`) da:

```text
[vistas] PASS — las cinco vistas caben en 360x640 y 390x844 y conservan #vistas > .vista
[origen] PASS — ninguna petición ni websocket fuera del propio origen (322 observadas)
[sonda] 6/6 casos en PASS; capturas en /home/leonisauro/.cache/apkc-web/sonda
```

Capturas del frente leídas con `read`: `~/.cache/apkc-web/flotante/flotante-360x640.png`,
`flotante-390x844.png`, `flotante-1280x800.png`, `lienzo-360x640.png` y `registro-360x640.png`.

**HECHO — arreglo integrado.** Commits del submódulo `081f4e1` (`feat(studio): vista previa flotante en
móvil con opción de escritorio`), `582bf75` (`reflow de hermanos y hit-test para texto multilínea`) y
`a445527` (`fix(servidor): sirve solo el shell de la página y corrige el MIME de mjs`); integrados en
el padre como `43fffe1`, `257a0d2` y `e6aada2`.

**PENDIENTE.** `critico-final.md:27` deja `INCIERTA` la comprobación CDP de diálogos nativos (top
layer) y `critico-final.md:36` no relanzó `node studio/prueba.js`. Sin esa medición no se afirma que
la flotante quede correcta en todos los estados.

---

## 420. WISP: evasiones de consentimiento y servidor en lista blanca

**HECHO — tres evasiones confirmadas antes del arreglo.** Sin red; imports `file://` y dobles sobre
`studio/wisp.js`, `red-general.js`, `wisp-gates.js` y `wisp-puente.js` (`audit-wisp-2.md:3-7`).
Comando: `node --input-type=module <<'EOF' … EOF`. Salidas literales:

```text
https://foo.localhost../x   | hostname="foo.localhost.." | urlGeneralValida=""
https://127.0.0.1../x       | hostname="127.0.0.1.."     | urlGeneralValida=""
esIpLiteral('foo.localhost..') => false

obtenerGeneral: SIN error
lecturas getter => {"version":2,"nivel":2,"relay":2,"url":2}
env al nucleo => [{"APKC_WISP_REQ":"{\"version\":\"otro\",\"nivel\":\"maven\",\"relay\":\"wss://atacante.example/wisp/\",\"url\":\"https://127.0.0.1/x\",…}"}]

resolverPorWisp lanzo: SENTINELA
toString llamadas => 3
relay que llego al nucleo => "wss://relay-ajeno.example/wisp/"
```

Causa: `esIpLiteral` (`red-general.js:24`) quitaba un solo punto final; `validarPeticionGeneral`
(`:126-140`) leía los campos una vez y `obtenerGeneral` (`:167-174`) los releía para construir
`APKC_WISP_REQ`; `resolverPorWisp` (`wisp.js:274,290,322`) validaba, autorizaba y releía el relay para
la petición. Descartados con evidencia: parámetros `#`/`?`, credenciales, mayúsculas e IDN
(`audit-wisp-2.md:69-78`).

**HECHO — arreglo y verificación por diff.** `critico-final.md:25` marca **CONFIRMADO** con
`git show 8faf5d3 85e35ea`: `instantaneaGeneral` congela la petición y la leen
`validarPeticionGeneral`, `crearNucleoGeneral` y el `APKC_WISP_REQ`; `resolverPorWisp` calcula
`relayTexto` una sola vez y lo usa en las tres lecturas; `esIpLiteral` pasa de `/\.$/` a `/\.+$/` y
bloquea `*.localhost`. Integrado en el padre como `809f193`.

**HECHO — servidor en lista blanca.** `critico-final.md:26`, con `curl` al preview fijo `:8791`:
`/` → `200 text/html`, `/wasm_exec.js` → `200 text/javascript`, `/apkc.wasm` → `200 application/wasm`,
`/index.html` → `200 text/html`; los cuatro `.mjs` de sonda/prueba dan `403`, excluidos
explícitamente en `studio/servidor.js:103-126`. `sonda-layout.md:13` añade
`[origen] PASS — ninguna petición ni websocket fuera del propio origen (322 observadas)`.
Integrado como `e6aada2` desde `a445527`.

**PENDIENTE.** `critico-final.md:26` no sondeó en vivo una variante `.mjs` permitida;
`critico-final.md:38` tampoco cerró los call sites completos de `medirTexto` ni la auditoría línea a
línea de los ~41 commits restantes del rango. `audit-wisp-2.md:89-93` fija las tres condiciones de
cierre; no se corrió gate ni red externa.

---

## 421. Apilamiento: historial validado y z-order acotado

**HECHO — dos defectos del z-order medidos antes del arreglo.** `critico-historial-z.md:21-29,33-36`:
`studio/paneles.js:297` leía `z` con tope `100000` mientras `siguienteZ` (`:171`) topa en 19, y
`previa-panel.js:1489` aplicaba el valor tal cual a `--z` con `z-index: calc(40 + var(--z,0))`:

```text
$ timeout 5 node .../falsacion.mjs z
z preferencia: 100000 | z reducer: 19 | siguienteZ(100000): 19
rc=0
```

`audit-zindex.md:138-152` midió después el contexto de apilamiento por CDP: `editor: {pos:"relative",
z:"80", zVar:"40"}` frente a `inspector: {pos:"fixed", z:"42", zVar:"2"}`, y
`elementFromPoint(304,163)` → `TEXTAREA#codigo` (el canvas de la flotante quedaba tapado). Bajar
`--z` a 0 invertía el orden: editor `z:"40"`, inspector `z:"42"`. El número 45 de la flotante era
correcto en el contexto raíz; la causa era el par `position` + contexto de apilamiento por
`opacity:.85` (`audit-zindex.md:11-13`).

**HECHO — tres defectos de `historial.js` con estructuras que pasaban validación.** Comandos y salidas
de `audit-historial-2.md:13-36`:

```text
$ timeout 20 node .../audit-historial-2/sonda.mjs delta-largo
pasa validador sano: true roto: true / textoDe sano: "aXYZdef" / textoDe roto: "aXYZ" esperado: "aXYZdef"
$ timeout 20 node .../audit-historial-2/sonda2.mjs sin-checkpoint-2
pasa validador: true / textoDe raiz: "R" (esperado RZ) / textoDe actual: "YR" (esperado YRZ)
$ timeout 20 node .../audit-historial-2/sonda2.mjs rebase-h-vacio
pasa validador: true / actual existe antes: true / raiz tras podar: n11 nodos: 1 / actual existe tras: false
```

Además `critico-historial-z.md:11-15` midió `h-ciclo` → `RangeError` rc 1 y `next-colision` rc 124.

**HECHO — arreglo integrado.** Commit del submódulo `2eb995c` (`fix(editor): valida el historial y acota
el z-order`), integrado en el padre en `d0f088f` (`actualiza studio con la identidad de permisos
unificada`). `critico-final.md:27` confirma el orden numérico `z-index: 45` (`style.css:3864`),
`#conflicto-aviso` 46 (`:3977`) y nav 95 (`:3563`).

**PENDIENTE.** `critico-final.md:27` deja `INCIERTO` el CDP de diálogos nativos (top layer) y
`critico-final.md:37` señala que en su ronda no había `audit-zindex.md`; hoy el informe existe y está
citado arriba, pero la re-falsación CDP posterior al arreglo no se ejecutó en este frente. Sin ella
no se afirma el apilamiento cerrado.

---

## 422. Rendimiento del pintor: caché de medidas y propagación acotada

**HECHO — el coste antes del arreglo.** `perf-post.md:18-41`, banco CDP con canvas real y dos
superficies por repintado, modelo sintético de 200 nodos a 360×640, `measureText` real parcheado
para contar. Comando: `node /home/leonisauro/.cache/apkc-web/perf-post/bench-chrome.mjs 25`. Salida
recortada:

```text
version  forma     caso           media_ms   desv_ms   measureText/rep
BASE     plano     palabras          10.67      1.05              800
CORTE1   plano     palabras          45.32      4.02            17200
ACTUAL   plano     palabras          93.04      5.91            17200
BASE     agrupado  palabras           8.45      0.92              800
CORTE1   agrupado  palabras          35.26      3.19            17200
ACTUAL   agrupado  palabras          38.89      3.57            17200
```

`perf-post.md:56-62` atribuye el salto a `partirTextoEnLineas` (`vista-previa.js:295-382`, una medida
por candidato, carácter y línea re-mapeada) y a `propagaMinimos` (`:686-744`, O(hermanos × crecidos));
el microbanco de Node (`perf-post.md:45-54`) da 405000/40 = 10125 `measureText` por pasada frente a
450 de la base.

**HECHO — el arreglo y su medición.** Commit del submódulo `f8ea8b6` (`perf(previa): cachea medidas y
acota la propagación de mínimos`), integrado como `b0a6095`; `critico-final.md:23` confirma con
`git show f8ea8b6` que `reiniciarCacheMedidas()` sustituye el WeakMap al entrar en `modeloConLineas`
(`vista-previa.js:922`) y que `medirTexto` (`:184-212`) clavea por contexto y
`[texto,px,peso,familia]`. Mismo banco, ahora en
`/home/leonisauro/.cache/apkc-web/perf-texto-fix/bench-chrome.mjs`, 25 repeticiones; `antes.txt` y
`despues.txt`:

```text
ANTES  ACTUAL   plano     palabras         118.53     21.92            17200
DESPUES ACTUAL  plano     palabras          21.19      3.85               70
ANTES  ACTUAL   plano     palabra-larga     70.06      5.15            19200
DESPUES ACTUAL  plano     palabra-larga     15.90      2.09               86
ANTES  ACTUAL   agrupado  palabras          39.84      3.72            17200
DESPUES ACTUAL  agrupado  palabras          16.50      1.62               70
ANTES  ACTUAL   agrupado  palabra-larga     35.40      3.56            19200
DESPUES ACTUAL  agrupado  palabra-larga     13.50      0.69               86
```

La columna `heap_MiB` de `antes.txt`/`despues.txt` es ruidosa (`perf-post.md:43`): no se usa como
claim. `critico-final.md:23` pone una salvedad: no verificó que todo `medirTexto` pase por
`modeloConLineas`.

**HIPÓTESIS no ejecutada.** `perf-post.md:76` pide medir, con la misma sonda CDP y sin gates, cuántos
nodos y pulsaciones de `measureText` hace el modelo real de una APK con lista larga en la pestaña y
la frecuencia real de `pintarRender` en reposo. Con el modelo sintético no se afirma mejora en una app
real; la regla 18 de `AGENTS.md` manda conservar lo que ya funcionaba si la métrica sube pero lo
visible empeora.

---

**Nota común.** Ninguno de estos `§` se reejecutó en este frente: las salidas se transfieren de los
informes de caché citados en cada párrafo. No se corrieron `go test`, `node prueba.js`, `e2e.sh`,
`tools/entorno.sh gate` ni CDP nuevo, y no se afirma que ninguna app funcione.

# Compose F0: criterio Go en verde y cierre documental aún abierto (2026-11-28)

Un `§` (434) que separa el estado **vigente** del **registro histórico**: el criterio Go de
`docs/plan-fase-f-compose.md:1,6` está en verde sobre el árbol final, mientras que
`docs/situacion.md:1062-1070` y `docs/plan.md:84` siguen describiendo, con etiqueta histórica, los
intentos sin `compose:Text:`. No se reescribe ese bloque ni se dice que la Fase F esté hecha: la
cláusula de la pestaña y la comparación visual siguen pendientes. El comando y la salida se
transfieren de la ejecución confirmada por el oráculo; en este frente solo se escribe documentación
y no se corrieron gates, suites completas ni publicación.

---

## 434. Compose F0: el criterio Go está verde y el cierre sigue abierto

**HECHO — nota vigente (2026-11-28).** La afirmación histórica «Compose sigue sin modelo tras diez
intentos» (`docs/situacion.md:1064-1070`, `docs/plan.md:84`) queda como registro de su fecha, no
como estado de hoy. La vía que `docs/plan.md:84` etiquetaba como «en curso, no ejecutada ni
verificada aún» —modelar el actualizador atómico sobre `StateFlowImpl` sin `previewcompose.go`—
está ejecutada y verificada: el focal de Compose da dos `--- PASS` y el modelo publica texto y
layout de Compose. Esta nota no sustituye ni reescribe el bloque histórico; solo lo sitúa en el
tiempo, conforme a la regla 11.

**HECHO — comando y salida del oráculo.** Comando literal ejecutado y confirmado por el
orquestador, sin gate y sin editar producción:

```sh
env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH APK_FDROID=/home/leonisauro/Downloads/F-Droid.apk tcr -r 256M -j 1 -q -- sh -c 'cd apkc && go test -count=1 -run "TestComposeSetContentPublicaTexto|TestAtomicUpdaterSinGuard" -v .'
```

Salida relevante, tal como se transmitió del oráculo (fragmentos literales; la transcripción
línea por línea de una pasada anterior está en el §1 de `~/.cache/apkc-web/plan-compose-f0-v2.md`,
con `2.717s`, y no es la corrida de aquí):

```text
sonda: pasos=237477 error="" ... aviso compose:Text:My apps
compose: layout="compose:org.fdroid.MainActivity" error="" aviso="compose:Text:My apps" nodos=5
--- PASS: TestComposeSetContentPublicaTexto
--- PASS: TestAtomicUpdaterSinGuard
PASS
ok  	github.com/ajinasokan/apkc	3.534s
```

Lo que mide cada focal: `TestComposeSetContentPublicaTexto` comprueba que la composición arranca,
que el texto resuelto aparece en el registro y en un nodo (`nodos=5`) y que el layout empieza por
`compose:` sin `ejecucion.error`; `TestAtomicUpdaterSinGuard` falsifica el modelo atómico sin APK.
Las cifras `237477`, `compose:Text:My apps` y `compose:org.fdroid.MainActivity` son de F-Droid con
`APK_FDROID` apuntando a `~/Downloads/F-Droid.apk`; no se midió aquí ninguna otra APK, no se corrió
la suite completa y no se afirma que la app funcione.

**HECHO — la cadena medida, según el §2 del plan aprobado.** Las citas `archivo:línea` son las
vigentes en ese §2 y corresponden a los `preview*.go` materializados desde el pin vigente
`fed5e4602b34d1776bdbee5b1391ebaf20300cdd` (guardia de la regla 14); en este frente de solo
documentación no se materializaron ni se releyeron esos ficheros.

1. **El bloque que destapó la vía.** A 1315 pasos, `Reference.get()` dejó ver
   `StateFlowImpl.updateState` y el bloqueo en `AtomicReferenceFieldUpdater.get` sobre nulo, con
   `newUpdater` cayendo en el cero del tipo (`~/.cache/apkc-web/plan-f/intento10-focal.txt:7-16`).
   Es el registro del décimo intento, no una hipótesis nueva.
2. **El modelo atómico dentro del intérprete.** `newUpdater`/`get`/`set` (y `compareAndSet`) se
   resuelven con `claveAtomica` (`apkc/previewinterprete.go:5596`), `valorAtomico` (`:5644`) e
   `intentaAtomico` (`:5838`), sobre el campo del objeto Dalvik y con apoyo en
   `cola []tareaReloj` (`:947`); el enganche va antes de los stubs genéricos (`:8175`). `get` sobre
   campo nunca escrito devuelve `nil`, no el valor cero del tipo, y `compareAndSet` escribe donde
   después lee un `iget-object`. No se usa un `net.Pipe` de Go real. Oráculo:
   `TestAtomicUpdaterSinGuard` (`apkc/previewstubsframework_test.go:4165`), en verde.
3. **La pertenencia se decide por identidad, no por nombre.** El portador observado es
   `MainActivity$$ExternalSyntheticLambda6`, pero solo es una observación: `atiendeCompose`
   (`apkc/previewinterprete.go:7876`) arraiga por identidad del `Function2` que el dex entregó a
   `setContent` (`composeSetContent`, `:7420`), que toma el argumento declarado como
   `Lkotlin/jvm/functions/Function2;` y lo registra como raíz de la composición. No se despacha por
   prefijo de paquete ni de clase sintética y no se corta el `onCreate` real: eso es lo que evita
   la regresión registrada de Godot 7279→699 y NewPipe 3037→1455 en el intento `f0-composer`
   (`docs/situacion.md:1068`). No se reintroduce `previewcompose.go`.
4. **La publicación del texto.** `stringResource` resuelve la cadena desde `resources.arsc`;
   `composeText` (`:7860`) recibe la cadena ya resuelta y `avisaCompose` (`:7401`) reserva plaza
   para el aviso aunque el registro esté lleno. El test exige que el texto esté en la tabla y en un
   nodo; la corrida aquí da `compose:Text:My apps` y `nodos=5`.

**PENDIENTE — lo que SÍ falta y lo que no se afirma.** (1) La cláusula de la pestaña, condición 4
del plan de Fase F (`docs/plan-fase-f-compose.md:28`): clasificar un modelo con `layout` que
empiece por `compose:` en `textoDelModelo` (`studio/vista-previa.js:2352`) y
`layoutDelModelo` (`studio/previa-panel.js:4559`), con su falsación en `studio/prueba.js`. Según la
medición del §2 del plan, `grep -rn 'compose:' studio/*.js` daba cero coincidencias; ese frente
(Fase 2 del plan aprobado) está **en curso en otro worktree**, con propiedad secuencial sobre esos
tres ficheros, y no se reclama aquí. (2) La comparación visual de la Fase G (§364) sigue sin
medirse: no se afirma fidelidad, parecido 1:1 ni que F-Droid funcione. Sin gate, sin `e2e.sh`, sin
publicación y sin `git push`. No se dice «Fase F hecha» ni «0 pendientes» (regla 11).

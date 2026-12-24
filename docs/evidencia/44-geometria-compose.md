## §442 — Geometría de Compose: apilado medido y measure pass no publicable

Fecha: 2026-11-28. Sin gate, publicación ni push. Nivel 1 es geometría contigua medida, **no
fidelidad**. Nivel 2 no es alcanzable con el intérprete actual por una causa medida, no por falta de
intento. La foto del cell sigue siendo el oráculo visual, no una métrica ciega.

### Causa del amontonamiento y reparación

`publicaCompose` (`preview.go:2469-2478`) fabrica un `Column` con cuatro `Text`, pero
`tipoDeContenedor` (`:3969-3986`) no reconocía `Column`/`Row` y `colocar` dejaba los hijos en el
origen. El commit del emulador `23fd208` añade solo esos dos casos y fija `orientacion:"vertical"`
en la raíz, sin tocar `LinearLayout`, `FrameLayout` ni el sufijo `Layout` de la tabla de regresión.

```
cd ~/.cache/apkc-web/fidelidad-compose-build/apkc && pwd && go test -count=1 \
  -run "TestComposeColumnNoApilaEnElOrigen|TestComposeNoCambiaModeloNoCompose|TestComposeSetContentPublicaTexto" -v .
--- PASS: TestComposeColumnNoApilaEnElOrigen
--- PASS: TestComposeNoCambiaModeloNoCompose
--- PASS: TestComposeSetContentPublicaTexto   pasos=237477, compose:Text:My apps, nodos=5
ok github.com/ajinasokan/apkc 2.818s
```

Falsación: al retirar `Column` del `switch` en la raíz aislada, el test falla con rects repetidos,
no contiguos y tres pares solapados en `{0,0,80,24}`.

### Regeneración desde el pin fusionado

```
sha256sum ~/.cache/apkc-web/verificacion-compose/fdroid.json
e037fc2bb61206e9b935acc014207434e195418b668f50b378d1a82b595387d7
```

Coincide byte a byte con el JSON generado por el builder desde `<build>/apkc`. Los cuatro hijos
quedan en `y=0,24,48,72`, raíz `360×640`, `nodos=5`, contiguos y sin solape. El golden no Compose
de la misma corrida (`e702468b…`) es idéntico antes y después (`cmp` rc 0); los rects de una APK de
control propia coinciden y solo difiere el nombre del paquete (`com.hola.contador` frente a
`com.mi.app`). No hay campos JSON nuevos: se reutiliza `Rect` (`json:"rect"`, `preview.go:251`).

### Nivel 2: irrealizabilidad medida

Sonda temporal en `<build>/apkc/previewinterprete.go:6101` (jamás en el worktree ni en el
canónico), con `getDisplayMetrics` (`:8840`) sembrado y applier con identidad (`:7821`):

```
contadorPlace resumen: map[]                       # base y con density: cero
pasos=237477  compose:Text:My apps  nodos=5
contadorPlace resumen: map[sonda:createNode:43 sonda:getApplier:43 sonda:startReusableNode:43]
nodosApplier=86
```

Cero `remeasure-_Sx5XlM$ui$default`, `placeAt-f8xVGno`, `setMeasuredSize-ozmzZPI` y `applyChanges`.
Causa: `composeSetContent` (`previewinterprete.go:7428-7455`) ejecuta solo el lambda con
`composerSintetico` (`:7451`), `getApplier` es inerte (`:7821`) y `createNode`/`startReusableNode`
devuelven cero (`:7854-7857`): no hay measure pass del que publicar posiciones. El crítico lo
confirmó por código en `~/.cache/apkc-web/critico-compose-diff.md`. No se escribió ninguna
coordenada en el JSON.

Los umbrales `Discover 60±8`, `Search 180±8`, `My apps 300±8`, separación `≥100 dp` y
`y∈[560,640]` proceden de la foto del cell `celda-fdroid.png` leída en §440 y **no** se publican en
el JSON ni se aplican sin un rect medido. El usuario eligió la vía siguiente: medir en el cell sin
cambiar el esquema y declarar la procedencia en la evidencia.

### Verificación y alcance

CDP local sobre 8791 con la sonda del §440: `[origen] PASS — {"limpio":true,"ajenas":[]}` y
`jobs vivos: 0`. La lectura de `lienzo-compose-g.png` frente a `celda-fdroid.png` sigue mostrando
fondo claro y cuatro textos apilados arriba a la izquierda frente al tema oscuro, cabecera, iconos,
secciones y barra inferior del cell: la contigüidad es real, la fidelidad no.

La suite completa sigue con los dos fallos de deuda del pin ya registrados en §441
(`suma 7`/`suma 10` e importación de `"os"`); este diff toca otros ficheros y no los introduce.
No se afirma «Fase G hecha», «F-Droid funciona» ni «0 pendientes» (regla 11).

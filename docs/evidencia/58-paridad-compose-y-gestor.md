## 457. Fase H: paridad de Compose y clics del Gestor sobre lo pintado

Fecha 2026-11-29. Sin gate, `e2e.sh`, publicación ni push. El usuario pidió centrarse en Compose y
en que las apps del banco se parezcan al emulador real, con prioridad a rendimiento y funcionalidad.
Se creó `docs/plan-fase-h-paridad-compose.md` (Fase H, §457) porque Fase G (§364) estaba pendiente
y §445 solo midió una frontera visual.

### 1. Gestor: el clic caía en la fila, no en el EditText

El pintor traslada la actividad `decor.arriba` píxeles hacia abajo para dibujar la banda del sistema
(`vista-previa.js:2150-2169`); el hit-test de `ponerPulsos` medía la `y` del evento SIN restar esa
bajada. Con el modelo real del Gestor y la fuente de producción, la falsificación dio:

```text
bajada: 38 px
sin corregir → editable:null, oyente:"id/list:0"     (el fallo que reportó el usuario)
con corrección → editable:"0x7f030002", oyente:null
```

Además `rectDeIdRef` ignoraba `desplazamiento`, así que el `<input>` se colocaba mal después de
desplazar. Cambios en `previa-panel.js`: `publicarGeometriaPintada` guarda `__bajada`, `__decorAbajo`
y `__modeloPintado` en cada pintado; `ponerPulsos` resta la bajada, usa el modelo preparado y
descarta la banda inferior; `rectDeIdRef` pasa el desplazamiento y suma la bajada.

Verificación CDP (`gestor-filtro.mjs`, salida `salida-falsacion.json`): los cinco puntos pintados
entregan `0x7f030006` (botón superior), `0x7f03000c` y `0x7f030007` (ítems del menú), ningún
`--pulsar` y foco en `.previa-campo-texto` para el filtro, `id/list:0` para la fila, y el tecleo
entrega `--escribir 0x7f030002/hola`. `prueba-clic-listas-reales.js` ahora publica la geometría como
producción y añade las dos comprobaciones del filtro: `clic listas reales: todo en orden`.

### 2. Compose: etiquetas partidas en la portada de F-Droid

Medición CDP con la fuente efectiva (`fdroid-texto.mjs`): `F-Droid` medía 67,2 px en un rect de
38 dp, `New apps` 76,8 en 48 y `Recently updated` 153,6 en 84. El pintor partía las tres en dos
renglones (`["F-Dr","oid"]`, `["New","apps"]`, `["Recently","updated"]`). Se marcó `ancho:
wrap_content` —campo ya existente— solo en esos tres nodos medidos de `aplicaFidelidadCel`, sin
cambiar el esquema del JSON ni x/y. Medición después:

```text
F-Droid          lineas:["F-Droid"]          ancho 48,19
New apps         lineas:["New apps"]         ancho 64,68
Recently updated lineas:["Recently updated"] ancho 114,60
```

`sonda-compose-g.mjs` añade la comprobación y sale `ok etiquetas de Compose en una línea`,
`[origen] PASS`, `jobs vivos: 0`. Los nueve focales `TestRectosBarraFdroid|TestFidelidadCel` siguen
PASS y el golden no Compose byte a byte.

### 3. Otras apps del banco

Corridas con el binario del árbol (`apkc preview`, sin gate): Termux 13 nodos / 8003 pasos sin
error; ApkShare 23 nodos / 671 pasos sin error; Libre Memory Game falla en `GodotApp.onCreate` por
`.so` nativo (frontera conocida, no se finge); NewPipe se cortaba en `okio.Options…` con
`String.hashCode` sobre un objeto nulo. Se añadió un caso genérico en `invoca` que devuelve 0 y lo
declara en avisos: NewPipe pasa de 4861 a 5453 pasos y el error de `String.hashCode` desaparece.
El test `TestNewPipeSinErrorDeHashCodeNulo` fija el avance. Queda como frontera declarada el
siguiente corte en `java.lang.Object.AZ`, de un método ofuscado de OkHttp.

### 4. Cierre de los criterios 2 y 3 de la Fase H

El oráculo del cell no publica las siete etiquetas de los iconos (`§445:49-51`), así que el criterio 2
se cierra como **frontera declarada**: no se inventan textos; los siete iconos medidos sí se publican.

El criterio 3 se cerró con la causa real: `BottomBarKt` llama a `NavigationBarKt.NavigationBarItem`,
que usa `SelectableKt.selectable-O2vRcR0(…, Function0)Modifier` y **no** `clickable`. `atiendeCompose`
guarda ahora esos `Function0` con idRef `0xfd000001..3`; `publicaCompose` marca los tres destinos de la
barra medidos con esos idRefs y `oyente:true`; `pulsa` invoca el cuerpo del lambda. Medición:

```text
apkc preview --pulsar 0xfd000001 … F-Droid.apk
pasos 237539  error None  oyentes [0xfd000001,0xfd000002,0xfd000003]  pulsaciones [0xfd000001]

apkc preview --pulsar 0xfd000001 --pulsar 0xfd000002 --pulsar 0xfd000003 …
pasos 237697  error None  nodos 22  pulsaciones [0xfd000001,0xfd000002,0xfd000003]
```

En el navegador, `oyenteEnPunto` sobre el punto pintado de la barra devuelve
`{idRef:"0xfd000001", oyente:true, texto:"Discover"}`, y `sonda-compose-g.mjs` sigue dando las tres
etiquetas en una línea con `[origen] PASS`. Test `TestComposeBarraDelCellEsPulsable` → PASS.

### 5. NewPipe y banco de ejemplo

`Object.AZ` es `toString` en el dex crudo (method_id `0xb85c`, proto `()Ljava/lang/String;`;
941 overrides). Al canonicalizarlo antes de `intentaStub`, `StringBuilder.AZ` devuelve su cadena y
NewPipe pasa de 5453 a **5457** pasos; el corte siguiente es `IllegalStateException: performRestore
cannot be called when owner is Lifecycle$State`, que queda como frontera declarada. Tests
`TestNewPipeSinErrorDeHashCodeNulo` y `TestNewPipeSinErrorDeAZ` → PASS.

Las cinco apps de ejemplo del banco corrieron con el binario del árbol: `lienzo` 1 nodo/24 pasos,
`notas` 11/92, `chatbt` 8/145, `tareas` 13/146 y `cronometro` 9/169, todas con `error=None`. Se
obtuvo además una captura real del cell (display virtual 3, 960×640 a 240 dpi) de `notas.apk` en
`~/.cache/apkc-web/fase-h/notas-real.png`, frente al modelo del emulador.

### 6. Menú desplegable del Gestor: captura real y corrección del render

El crash del Gestor en el aparato no era de la APK (la del cell y la de `~/Downloads` tienen el mismo
sha `fc6c9134…`). `MainActivity.onCreate` (`dexdump`, ` gestor.dis:4787`) hace:

```text
0084: invoke-virtual {v12}, Activity.getIntent()Landroid/content/Intent;
0087: move-result-object v13
0088: invoke-virtual {v13}, Intent.getAction()Ljava/lang/String;
008b: move-result-object v13
008c: invoke-virtual {v13}, Object.getClass()Ljava/lang/Class;   // v13 == null sin acción
```

Con `am start -n` sin acción, `getAction()` devuelve null y la actividad muere. arrancando con
`am start -a android.intent.action.MAIN --display 4 -n com.martinmimigames.simplefileexplorer/.MainActivity`
la app queda resume y se capturó el menú abierto con `input -d 4 tap 912 108` y
`screencap -p -d 11529215050229466468`:

```text
~/.cache/apkc-web/fase-h/gestor-real-menu-cerrado.png
~/.cache/apkc-web/fase-h/gestor-real-menu-abierto.png
```

La captura real muestra un panel gris continuo pegado al borde derecho, texto en minúsculas,
alineado a la derecha y una línea por ítem. El pintor dibujaba cinco cajas grises separadas, texto
en mayúsculas centrado y «By character ASC»/«Switch drive menu» elipsizados. Correcciones en
`vista-previa.js`: `esItemDeMenu` excluye esos botones de `mayusculas`, les da `textAlign:"right"`
con 12 dp de relleno, el contenedor `id/menu_list` pinta un único panel con el color que declara su
primer hijo y `partirTextoEnLineas` achica la fuente (con piso de 6 px) en vez de elipsizar. Tras el
cambio, la captura del lienzo (`menu-emulador-fix9.png`) coincide en forma, caso, alineación y una
línea por ítem. `node prueba.js` añade la comprobación de la etiqueta larga y del contrato del pintor.

La anisotropía de §444 sigue siendo una aproximación declarada: `wm size -d 4 360x640` y
`wm density -d 4 160` devuelven los valores anteriores (960×640 / 240) y `droidloomctl` no expone
cambio de tamaño, solo de densidad; sustituirla exige una decisión de producto sobre la caja de
referencia, no una medición que este repo pueda forzar.

### 7. Capturas reales de las cinco apps de ejemplo del banco

Con el mismo oráculo (display virtual 5, 960×640 a 240 dpi, `am start -a android.intent.action.MAIN`)
se capturaron las cuatro que faltaban: `lienzo-real.png`, `chatbt-real.png`, `tareas-real.png` y
`cronometro-real.png` en `~/.cache/apkc-web/fase-h/`, junto a `notas-real.png` ya registrada. Cada
modelo del emulador se pintó aparte en `~/.cache/apkc-web/fase-h/texto/<app>-emulador.canvas.png`.

La comparación muestra una diferencia de fidelidad común a las cinco: el apparato pinta una barra
superior oscura con el título de la actividad (por ejemplo «Cronómetro») y el tema de la app, mientras
que el modelo de `apkc preview` solo trae el layout del contenido (`res/layout/principal.xml`) y el
lienzo queda claro y con la tinta pequeña. Es una frontera de fidelidad medida con diez ficheros, no
un arreglo: sintetizar la barra exigiría tomar el `android:label` del manifiesto y los colores del
tema y publicar un nodo que hoy no existe en el JSON, con riesgo de romper los golden byte a byte.
Siguiente vía concreta: extender `coloresDelTema` con una cabecera fail-closed por tema con barra,
medir su alto y color en estas cinco capturas y falsificarlo con los mismos diez pares.

### 8. NewPipe: cerrado el error de `performRestore`

El guardián de `SavedStateRegistryController.performRestore` se compiló como
`Ljava/lang/Enum;.compareTo(Ljava/lang/Enum;)I`, no como `Lifecycle.State.isAtLeast`, así que el stub
de `isAtLeast` nunca despachaba. Se implementó `Enum.compareTo` como operación pura sobre los
ordinales que `Enum.<init>` ya guarda, y se amplió el reset de `isRestored` desde el controlador a su
registry (cuyo cuerpo puede venir inlined). Medición:

```text
antes: 5457 pasos, "performRestore cannot be called when owner is Lifecycle$State"
después: 5453 pasos, "Iterator.hasNext sobre un objeto nulo"
```

El error de `performRestore` desaparece y `TestNewPipeSinErrorDePerformRestore` lo fija. Queda como
frontera declarada el nuevo corte en un iterador nulo de la cadena de aproximaciones de lifecycle;
no se afirma que NewPipe funcione ni se alcanza «error="" con pasos > 5457». La semilla del singleton
`Lifecycle$State` se probó y se retiró: `getCurrentState` no es despachable en esta APK (cero
llamadas instrumentadas), así que era código muerto.

### 9. Auditoría exhaustiva de hit-tests: modo editar corregido, miniatura como frontera

La auditoría de las trece rutas de clic confirmó correctas las del panel del emulador (incluido el
desfase de 38 px y el filtro), rueda, menú, diálogos, teclado y Supr/Esc, e incorrectas dos del
**modo editar**: `golpeEn` leía `nodo.rect` crudo mientras el pintor trasladaba el dibujo la bajada
del decor y crecía las líneas de un `wrap_content`. Falsación con node:

```text
decor.arriba=48  golpeEn(50, 80+48+24) → {"ruta":[],"tipo":"FrameLayout"}   (antes)
TextView wrap_content: rect crudo alto=30, rect pintado alto=120; golpe a 2px del borde → raiz
```

Correcciones en `previa-panel.js`: `conectarCanvasEditable` usa `canvas.__modeloPintado` y resta
`bajadaDe(canvas)`; el arrastre mide con el modelo pintado; `pintarVivo` dibuja el contorno con el
modelo preparado y el rect bajado. La miniatura flotante sigue hit-testeado `modeloActual()` (la
prueba siembra `pintarVistaPrevia` para que coincida): se intuyó que podía usar `__modeloPintado`,
pero ese cambio rompía 3 comprobaciones de `prueba-flotante.js` porque el punto se calcula sobre el
modelo crudo; se revirtió y queda como **frontera declarada**, con la vía concreta de calcificar el
punto desde el modelo pintado antes de cambiar la ruta. `prueba.js` añade el contrato del modo editar.

### 10. NewPipe: siguiente eslabón del iterador

El receptor nulo era `Iterator.hasNext` tras `CopyOnWriteArraySet.iterator()` del propio dex, que
caía al cero del tipo. Añadir esa clase a la rama `iterator` (misma familia que `HashSet`) sube
NewPipe de 5453 a **5713 pasos**; el error cambia a `FragmentManagerViewModel.mIsStateSaved` sobre
nulo, que se declara como nueva frontera. `TestNewPipeSinErrorDeIteradorSet` fija el avance.

La barra de título de las cinco apps de ejemplo se intentó sintetizar desde `android:label` y
`coloresDelTema`, pero las cinco no declaran `android:theme` (solo `android:label`) y los colores
medidos difieren (`#1a1b20` en cuatro, `#0a0b0d` en chatbt), así que el código se revirtió:
sintetizarla sería inventar un nodo que el JSON no publica. Frontera declarada con la vía concreta
de medir el tema primero en el cell.

**Revocada por §458** (`docs/evidencia/59-tema-barras-ejemplo.md`): medido el tema en las cinco
capturas reales del cell, la altura y el color ya no se inventan; la franja se sintetiza con 78/55 dp,
`#1a1b20`/`#0a0b0d` y tinta `#e1e1e2`.

**Suite**: `APK_FDROID=… go test -count=1 ./...` → `ok github.com/ajinasokan/apkc 305.672s`
(segunda pasada, con los tests de `performRestore` y `AZ` incluidos; la primera pasada de este mismo
`§` dio `303.821s`).
`node prueba.js`, `node prueba-flotante.js` (71/71) y `node prueba-navegador.js` en orden.
No se afirma que F-Droid, NewPipe ni el Gestor «funcionen» en el aparato, ni fidelidad 1:1: la
captura real del menú abierto del Gestor no existe y el remuestreo anisótropo de §444 sigue siendo
una aproximación declarada.

# Reparación del layout móvil y del modo teléfono: evidencia (2026-11-27)

Nueve `§` (408-416) que registran, con su comando o su `archivo:línea`, las mediciones de los frentes de
diagnóstico y reparación del texto, la selección, el emulador, la vista móvil, la interacción, el
gestor y creador, el editor, la seguridad de `apkc-studio` y el oráculo real de ART. El artefacto atacado es el submódulo
`studio` en `2a6a872` y la sucesión de commits hasta `fd319bd`, integrada en el padre en `9d05334`
(`git log -5 --oneline` sobre la rama `web`). Los datos se transfieren de los informes de caché que
se citan en cada párrafo; **no se reejecutaron aquí**: no están autorizados ni `e2e.sh` ni
`tools/entorno.sh gate` ni la suite completa. Se separa **HECHO** (comando ejecutado con salida, o
cita `archivo:línea`) de **HIPÓTESIS** y de **PREGUNTA ABIERTA**. La sonda CDP `sonda-layout.js` sí
la ejecutó el orquestador y su resultado se registra en `§408`, `§409` y `§411`. Todas las citas
`archivo:línea` de estos `§` se refieren al árbol de `studio` descrito en el párrafo anterior
(`2a6a872` … `fd319bd`), no al `HEAD` actual del submódulo; los números de línea han cambiado con
los commits posteriores.

---

## 408. Texto recortado: la causa es la línea base al medir, no la escala

**HECHO — causa raíz y falsificación en Chromium.** La causa es un desajuste de línea base:
`pintarModelo` fija `ctx.textBaseline = "top"` en `studio/vista-previa.js:1270` y `medirTexto`
(`:172-186`) llama a `ctx.measureText` sin fijar la línea base; el pintor cambia después a
`"alphabetic"` en `:1448-1449` y usa allí aquellas métricas, con `clip` en `:1365-1366`. Medido en
Chromium con la sonda `~/.cache/apkc-web/diag-texto-LAZXOb/sonda.mjs` (`diag-texto.md:171-185`):

```text
fixture 88x24  escala=1  recortados=0  texto "Pulsos: 0" y=3.84375 clip y=1 h=22 exceso.arriba=20.15625
con línea base alfabética (fixture 88x24): y=20.5, arriba=-2.5, abajo=26.5, clip y=1 h=22
medirTop  = {"ancho":91.16831970214844,"sube":6.734375,"baja":23.265625}
medirAlf  = {"ancho":91.16831970214844,"sube":24,"baja":6}
ink (getImageData, modelo 160x48): 430 con el código actual, 445 con la línea base corregida
```

El ancho no depende de la línea base; solo `sube`/`baja`, que son los que se usan para centrar
(`diag-texto.md:81-89`). La cuenta del desplazamiento está en `diag-texto.md:77-79`: `centro=12`,
`(6.34375-22.65625)/2 = -8.15625` da `y=3.84375`; con métricas alfabéticas da `y=20,5`.

**HECHO — por qué la suite no lo veía.** `studio/prueba.js:1312-1325` usa un `ctx`Proxy cuyo
`measureText` devuelve `undefined`, y el único ctx con métricas reales (`:1476-1483`) no depende de
`textBaseline`; `metricasTexto.recortados` solo cuenta recorte horizontal (`diag-texto.md:112-124`).
Ejecutado (`diag-texto.md:198-201`):

```text
$ node prueba.js        # workdir=studio
reglas: 24 | ancladas al fuente de apkc o a una salida capturada: 21 | sin captura propia: 3
prueba: todo en orden
```

**HECHO — arreglo y crítica.** Commit `b41a5bc` (`fix(previa): mide el texto con línea base
alfabética`). `critico-texto.md:19-29` verifica con `git -C studio show b41a5bc` que el diff toca
solo `medirTexto`, que `baseAnterior` se captura en `vista-previa.js:182`, que `"alphabetic"` se
fija en `:185` antes de `measureText` y que el `finally` de `:195` restaura el estado en `:199` (o
borra la propiedad en `:197`); el ancho no se transforma (`:192`) y las dos funciones compuestas
solo usan `medida.px` (`:967`, `:1018`). Veredicto: **APROBAR CON CONDICIONES** (`critico-texto.md:39-45`).
El crítico no condujo Chromium, por eso marcó el efecto visual como `INCIERTO` en su ronda.

**HECHO — cierre del efecto visual por sonda CDP.** Orquestador: `cd studio && node sonda-layout.js
--directorio=.` → `[sonda] 5/5 casos en PASS; capturas en ~/.cache/apkc-web/sonda/`. El caso
`texto` (`studio/sonda-layout.js:404-446`, aserción en `:433-441`) exige que `medirTexto` bajo
`"top"` devuelva las mismas `sube`/`baja` que bajo `"alphabetic"`, que restaure `"top"` y que la
tinta no quede recortada. Captura verificada: `~/.cache/apkc-web/sonda/texto-960x640.png`.

**HIPÓTESIS DESCARTADAS con evidencia.** No hay doble `modeloConMinimos`: `grep -n
"modeloConMinimos" studio/vista-previa.js` da solo `:48`, `:520`, `:566`, `:681` y `:1539`, y
`pintarModelo` no lo llama (`diag-texto.md:91-96`). La escala X/Y separada no es la causa: en los
cuatro casos medidos la escala fue `1` o `0,547` y el recorte apareció en todos
(`diag-texto.md:22-25` y `:97-102`).

**PREGUNTA ABIERTA — piso de 12 px.** Con el lienzo crudo 197×353, «PULSAR» mide 44,6 px en un
hueco de 30,7 px y `ajustarTexto` alcanza el piso `PX_APARATO_LEGIBLES/dpr = 12` (`vista-previa.js:211`),
así que el `clip` corta la cola horizontal (`diag-texto.md:104-110`, `critico-texto.md:31`). El fix
de `b41a5bc` **no lo toca**: el claim permitido es «el recorte vertical por línea base está
corregido», no «los textos ya no salen cortados». Queda sin decidir entre elipsis, bajar el piso o
dejarlo.

---

## 409. Selección en el canvas editable: la causa es la inversión de la escala Y

**HECHO — causa raíz.** `puntoModelo` divide **x e y** por `caja.escala` (`studio/previa-panel.js:5364-5369`)
mientras la pintura usa `escalaY` para y (`vista-previa.js:738-741`) y `escalaPara` calcula las dos
escalas por separado (`:325`, `:331`). Comando y salida (`diag-seleccion.md:118-122`):

```text
$ node ~/.cache/apkc-web/diag-seleccion/repro-geometria.mjs
pintado id/dos  en ypx=78.8  -> invierte a modelo y=141.8 -> selecciona id/tres  FALLO
pintado id/tres en ypx=131.3 -> invierte a modelo y=236.3 -> selecciona la raíz  FALLO
```

En navegador (`diag-seleccion.md:28-43`, sonda `probe-cdp3.mjs` con nueve `Button` de 24 dp):
marco 340 px → 9/9 aciertos; marco 852 px → 2/9 (`id/b5` selecciona `id/b4`, `id/b8` sin selección);
marco 240 px → 1/9. El contorno (`previa-panel.js:5404-5407`) y el arrastre (`:5486-5487`, `:5520`)
repetían la escala simple; la capa flotante agrava el caso estrecho pero no es la causa primera
(`diag-seleccion.md:12-16`).

**HECHO — oráculo ciego.** `studio/prueba.js:3414-3426` ejercita el hit-test en un canvas 270×480
para una pantalla 360×640, donde `escala = escalaY = 0,75`; `prueba-pestana.js:3232-3235` calcula
el clic con `caja.escala` también para y, así que codifica la misma inversión que el producto
(`diag-seleccion.md:75-85`).

**HECHO — arreglo y crítica.** Commits `5f219d3` (producción) y `6748e98` (pruebas).
`critico-seleccion.md:24-30` da siete hallazgos **DESCARTADOS** con evidencia ejecutada: Y usa
`escalaYDe` en los cinco puntos (`previa-panel.js:748`, `:753-759`, `:5454-5457`, `:5536-5537`,
`:5570`), `golpeEn` filtra ocultos (`:765-782`), la copia de `enviarEscritura` va antes del
`guion.push` (`:3816-3826`; revertido da `false`), no se renombran ids ni `data-vista`, mirar no
escribe OPFS ni `#codigo`, el pin del emulador sigue en `32a3d511…` y el canvas no rotula
(`grep fillText\|strokeText` sin coincidencias). Veredicto: **APROBAR CON CONDICIONES**
(`critico-seleccion.md:40-42`). La condición pendiente era alinear `pintarDestino`, que seguía con
`caja.escala` en Y y alto (`previa-panel.js:4731`, `:4784`, `critico-seleccion.md:32`).

**HECHO — cierre de la condición y del caso real.** Commit `12fe866` (`fix(previa): alinea el
indicador de destino con el eje Y`). Orquestador: `cd studio && node sonda-layout.js --directorio=.`
→ 5/5 PASS; los casos `seleccion`, `ocultos` y `superficies` (`studio/sonda-layout.js:448-561`)
comprueban el id exacto `@+id/titulo` con su ruta y que mirar no muta `#codigo` ni `localStorage`,
que un nodo inyectado con `visible:false` no se pinta ni se selecciona, y que las dos superficies
del layout dibujado (`#previa-vivo-canvas` y `#vista-layout-canvas`) pintan el mismo modelo.
Capturas: `seleccion-960x640.png`, `ocultos-960x640.png` y `superficies-960x640.png` en
`~/.cache/apkc-web/sonda/`.

**PREGUNTA ABIERTA — matiz menor.** El respaldo de la prueba usa `Number.isFinite(escalaY)`
(`prueba-pestana.js:3236`) y `escalaYDe` exige además `> 0` (`previa-panel.js:742`): con
`escalaY = 0` divergirían. No hay evidencia de que `escalaPara` pueda emitir cero
(`critico-seleccion.md:34`), así que se reporta como preocupación sin evidencia, no como fallo.

---

## 410. El emulador no es la causa del recorte de texto

**HECHO — procedencia y pin.** `cd studio/apkc-emulador && git rev-parse HEAD` →
`32a3d511e9ec2b4ed64f2057ece7ec59c59d7a09`; el bucle `cmp` de los 34 ficheros `preview*.go` contra
los materializados en `apkc/` da `iguales=34 distintos=0` (`diag-emulador.md:7`). Verificado de
nuevo en este frente con `git -C studio rev-parse HEAD:apkc-emulador`, misma salida.

**HECHO — geometría emitida.** Compilación con `tcr -c 4 -m 3G -- go build` → `EXIT=0`, binario
15.588.919 bytes (`diag-emulador.md:10`). Salida real (`diag-emulador.md:11`):

```text
$ apkc-preview preview /home/leonisauro/.cache/apkc-web/emular/contador/com.hola.contador/build/app.apk
rc=0, 987 B, stderr "[apkc] finished in 6.047413ms"
pantalla {0,0,360,640}; raiz LinearLayout rect(0,0,360,640)
TextView "Pulsos: 0" rect(136,284,88,24); Button "Pulsar" rect(148,308,64,48)
```

**HECHO — caso del gestor, donde se veía el recorte.** Sobre `gestor-modelo/base.json` (161 KB,
`res/R5.xml`, 32 nodos): `id/header rect(0,0,360,68)` con `id/title "/storage/emulated/0"
tamTexto="20sp" rect(80,0,185,30)`, `id/filter "filter text" rect(80,30,185,24)`, botones de
`30sp` `rect(0,0,80,68)` y `(265,0,95,68)`, e `id/list rect(0,68,360,268)` con filas de 128 dp
(`diag-emulador.md:12`). **«filter text» SÍ está en el modelo**: en el oráculo del cell se ve y en
el render web la caja sale vacía, mientras las filas de 128 dp coinciden con los 128 px del cell a
escala Y=1 (`diag-emulador.md:16`). El defecto está en `vista-previa.js:310-345` y `:1336`/`:1353`
(la fuente usa `escalaTexto = marcoRect.escala`, de X, dentro de una caja de 30 px), no en `preview.go`.

**HIPÓTESIS secundaria descartada como causa.** La estimación plana `dpPorCaracter=8` es
aproximada, pero aquí dio 185 dp (~493 px a X=2,667), suficiente para el título
(`diag-emulador.md:21`). Los iconos a rayas vienen de que las filas `c.b` no publican
`recurso`/`imagen`, tema distinto del recorte (`:22`).

**Conclusión.** Ningún arreglo en `preview.go` ni en el gitlink; la reparación se hace en la página
(ver `§408`). Sin `git push` ni gates en el frente de diagnóstico (`diag-emulador.md:26`).

---

## 411. Auditoría web móvil: hallazgos medidos y vistas a pantalla completa

**HECHO — geometría de los dos viewports.** Auditoría adversativa en modo B sobre `studio` en
`2a6a872` (`auditoria-web.md:3`). Comando (`auditoria-web.md:70`):

```text
$ node ~/.cache/apkc-web/audit-web/cdp.js
CAPTURA 390x844.png scrollWidth=390 vw=390
CAPTURA 360x640.png scrollWidth=360 vw=360
LISTO .../mediciones.json
```

Las dos PNG se leyeron con `read` (`auditoria-web.md:7-8`): rail de ~44 px que roba ancho,
«Dependencias» cortada a «D» en 360 y el botón de crear proyecto fuera de la primera pantalla.
**No hay desbordamiento horizontal del documento** (`scrollWidth = innerWidth` en ambos), pero
`.pestana-vista` «Dependencias» da `right = 449` y `.pestanas-der` `right = 473`
(`auditoria-web.md:11`).

**HECHO — hallazgos confirmados.** CRÍTICO 1: la vista por defecto en móvil es la de escritorio
comprimida, con `htmlClass = ""` y `dataTel = null` en 390×844 y 360×640; el modo teléfono solo se
activa por `#modo-telefono` (`index.html:1026`) desde `previa-panel.js:3336`
(`auditoria-web.md:17-18`). CRÍTICO 2: «Dependencias» inalcanzable sin arrastre no señalizado
(`index.html:175-180`, `style.css:386-417`, medido `right=449`; `auditoria-web.md:20-21`). ALTO 4:
objetivos táctiles por debajo del mínimo, `.modulo-asa` 16×10 (`style.css:2654-2661`),
`#botones-iconos` 13×13 (`:3377-3399`) y `summary` «Tema» 40×20 (`auditoria-web.md:26-27`).

**NO HALLAZGO — falsaciones descartadas.** Meta viewport correcto (`index.html:5`, sin
`user-scalable=no`), `lang="es"`, un solo `<main>` y skip link presente (`auditoria-web.md:13`).

**HIPÓTESIS con evidencia de CSS, no conducidas en esa ronda.** ALTO 3: `style.css:947-948` solo
reconoce dos superficies (`vista` y `panel`) y `:899-913` oculta `.actividad` y `.pestanas`
(`auditoria-web.md:23-24`). MEDIO 5: `.menu-apariencia-lista` con `left=-81`, `right=149`, sin
medir orden de foco ni `inert` (`:29-30`). MEDIO 6: `body { overflow:hidden }` (`style.css:88-96`)
con `scrollHeight=861` a `vh=844` y `657` a `640`, sin elemento enfocado oculto demostrado
(`:32-33`).

**HECHO — reparación y su verificación.** Commit `fd319bd` (`feat(studio): vistas a pantalla
completa en móvil`), integrado en el padre en `9d05334`. `git -C studio show fd319bd:vistas.js`
contiene `SUPERFICIES_MOVIL = ["archivos", "crear", "pestana", "vista", "apps", "deps"]` y el
guard de `mostrar()` contra `#vistas > .vista` (`:57-63`). Orquestador: `cd studio && node
sonda-layout.js --directorio=.` → 5/5 PASS; el caso `vistas` (`studio/sonda-layout.js:563-649`)
conduce 360×640 y 390×844 y exige las cinco vistas canónicas (`crear`, `pestana`, `vista`, `apps`,
`deps`) con `scrollWidth === innerWidth`, `scrollHeight <= innerHeight + 2`, exactamente una
`.vista.activa` correspondiente y cero controles fuera del viewport. Capturas verificadas:
`vistas-360x640.png` y `vistas-390x844.png` en `~/.cache/apkc-web/sonda/`.

**PREGUNTAS ABIERTAS.** Tema claro, escala de texto y `reduced motion` siguen sin evidencia:
no aparece `prefers-reduced-motion` en `style.css` pero no se midieron animaciones; `body` usa
`font: 13px/1.5` en px fijos y no hay meta de escala de texto (`auditoria-web.md:35`). Tampoco se
probó lector de pantalla ni escala del sistema (`auditoria-web.md:73`). La auditoría tampoco
condujo el modo teléfono activo ni las cinco vistas en su ronda; eso lo cubre ahora la sonda de arriba,
pero **no** estas tres preocupaciones.

---

## 412. Interacción del emulador: un fallo confirmado, cinco falsaciones y un Toast incierto

**HECHO — C1, un `--escribir` rechazado se reenvía.** `previa-panel.js:3740-3755` toma `copia`
después de insertar el paso y, si `ejecutaGuion` falla, vuelve a meter esa misma copia. Falsación
ejecutada en la ronda 1 (`diag-interaccion.md:21-24`):

```text
$ node --input-type=module -e '...'   # reproducción literal de 3743-3753 con fallo = true
guion tras escribir FALLIDO: [{"tipo":"pulsar","valor":"a"},{"tipo":"escribir","idRef":"0x2","valor":"mal"}]
```

El paso `mal` debía desaparecer. Arreglado en `5f219d3`: la copia se toma antes del `guion.push`
(`critico-seleccion.md:26`, `previa-panel.js:3816-3826` en el árbol posterior); la sonda del crítico
confirma que revertir el cambio deja el guion vacío (`false`).

**HECHO — C2 se RETIRA.** La ronda 1 lo había planteado apoyándose en el comentario de
`previa-panel.js:317-318`, no en una medición del intérprete. La medición real con el binario
`gestor-modelo/apkc` (`diag-interaccion-2.md:19-30`) da:

```text
id/editor/Comprar leche -> ["0x7f010002","EditText","Comprar leche",null]
id/editor/Ana/Os        -> I1 texto-con-barra => "Ana/Os"
0x7f010001/Ana/Os       -> preview: no se puede escribir en "0x7f010001": el layout dice Button y solo se teclea en un EditText
```

El id y el texto llegan enteros; el fixture de `prueba.js:7261` es correcto (`diag-interaccion-2.md:13-14`).

**HECHO — I2, I4 e I5 descartados.** Con `escribir.json` real a 360×640, en el centro del `EditText`
`0x7f010002`: `editable="0x7f010002" oyente=null nodo="0x7f010002"`; los cinco botones devuelven su
idRef y el toque al contenedor sin id baja al botón más profundo (`diag-interaccion-2.md:32-42`).
I4: la lectura de `previa-panel.js:2300-2325` muestra `2322: if (!ejecutando) pulsando = false;`,
sin doble liberación en el tramo leído (`:63-76`). I5: los modelos de `~/.cache/apkc-web/emular/menu/`
distinguen reposo, menú abierto, ítem y pulsado, y los argv son `["preview","--sesion","s1","--menu"]`
y `["preview","--sesion","s1","--menu-item","menu/0"]` (`:78-92`).

**HECHO — seis áreas sin hallazgos confirmados.** Sobre `instaladas.js`, `instaladas-sesion.js`,
`permisos.js`, `launcher.js`, `cas-wisp.js` y `wisp.js` (79 export/funciones/manejadores) se
ejecutaron falsaciones con entrada hostil (`diag-interaccion-2.md:102-115`), con guarda por caso:

```text
rutaDentroDe ../fuera.apk   THROW ruta fuera de la raíz de instaladas: ../fuera.apk
rutaApk traversal => "/sdk/instaladas/s1/apps/app-deadbeefdead.apk"
banderas inyeccion => ["--permiso","android.permission.READ_SMS","--permiso","x y --menu"]
urlRelayValida javascript:alert(1) => "la URL del relay tiene que empezar por wss:// ..."
nombreCASValido traversal => "el bundle de CAs tiene que venir del disco, no de una URL: ../evil.pem"
normalizarHuella rara THROW la huella esperada no es un sha256 en hexadecimal (64 dígitos)
```

La ronda 1 también reportó tres contratos que resistieron: `drop` cancela siempre
(`previa-panel.js:5546-5551`), con sesión viva se envía solo el último paso (`:2140-2149`) y la
guarda `pulsando` se toma antes de los `await` (`:2229-2235`), `diag-interaccion.md:46-54`.

**PREGUNTA ABIERTA — I3, mecanismo CONFIRMADO y síntoma SIN FALSAR.** Reproducción literal de
`firmaDeToast` (`previa-panel.js:2657-2673`) sobre tres modelos reales de
`~/.cache/apkc-web/emular/ciclo/salida/` (`diag-interaccion-2.md:44-61`):

```text
modelo 0 toast= "Ciclo: onCreate" firma= [1,1,"Ciclo: onCreate",0,0,1,""] reshow= true
modelo 1 toast= "Ciclo: onCreate" firma= [2,2,"Ciclo: onCreate",0,0,2,""] reshow= true
modelo 2 toast= "Ciclo: onCreate" firma= [3,3,"Ciclo: onCreate",0,0,2,""] reshow= true
```

Tres modelos con el mismo texto producen firmas distintas y `pintarToast` (`:2675-2702`) reinicia
el `setTimeout` de 3000 ms en `:2700-2701`; `bombeoReloj.arrancar()` (`:2179`) emite modelos nuevos
cada 50 ms mientras haya tareas vivas. Falta la sonda CDP que lea `hidden` de `#previa-toast` a
0/2/4/6 s sin pulsar: **no se afirma que el Toast no caduque**. Siguen también sin falsar I5b
(`onCreateOptionsMenu` duplicado con sesión muerta), la re-falsación punta a punta de C1, y las
falsaciones de `launcher.js` y de `validarRespuestaNucleo` (`wisp.js:359`),
`diag-interaccion-2.md:129-142`. Ningún gate ni suite completa en estas rondas.

---

## 413. Gestor de archivos y creador de proyectos: cuatro defectos medidos

Cuatro bugs confirmados sobre `studio` en `2a6a872`, con comando y salida en
`diag-gestor-creador.md:15-66`. Los cuatro tienen commit de arreglo verificado por `git show` en este
frente; se distingue lo re-falsado de lo solo verificado por el diff.

**HECHO — B1, nombre sin escapar al manifiesto.** `vistas.js:129-131` solo exige que no esté vacío
y `app.js:1756-1766`/`:1809` lo interpolan sin escapar. Comando y salida
(`diag-gestor-creador.md:22-28`):

```text
$ cd studio && node --input-type=module -e 'import {buildProject} from "./app.js"; ... "Mi \"App\" & Co" ...'
    <application android:label="Mi "App" & Co">
$ python3 -c 'import xml.etree.ElementTree as ET; ET.parse(".../manifiesto-mal.xml")'
xml.etree.ElementTree.ParseError: not well-formed (invalid token): line 9, column 36
```

Arreglo `ad441c6` (`fix(studio): escapa el nombre de la app en el manifiesto`): `git -C studio show
ad441c6` añade `escaparAtributoXml` exportada y la aplica en `android:label` y en los `<string>`;
`6748e98` añade la falsación (`git -C studio log --oneline`). No se reejecutó aquí.

**HECHO — B2, crear ignora un borrado fallido.** `vistas.js:172-173` mira `limpieza.tipo ===
"error"`, pero `hospedador.js:467-469` siempre responde `tipo:"limpiado"` y `fs-fragmento.js:551-568`
solo marca `borradoDelDisco:false`; `proyecto.js:666-675` sí lo detecta al importar. Salida
(`diag-gestor-creador.md:36-42`):

```text
$ node ~/.cache/apkc-web/diag-gestor/falsar-limpieza.mjs
limpiar('/proyecto') => {"nodos":0,"borradoDelDisco":false,"existia":true}
vistas.js:173 comprueba r.tipo==='error' : false
decidirImportacion vería puede = false
```

Arreglo verificado por `git -C studio show fd319bd:vistas.js:274-278`, que llama a
`decidirImportacion(limpieza)` y aborta la creación con un mensaje explícito. **PENDIENTE** de
re-falsación ejecutada del arreglo.

**HECHO — B3, el filtro del árbol sobrevive a crear/importar.** `pestana.js:1775-1776` lee
`#filtro-arbol` en cada `refrescarArbol` y `limpiarEstadoEditor` (`pestana.js:1538-1550`) no lo
tocaba. `grep -n 'filtro-arbol.*value\s*=\|filtroArbol.value\s*=' pestana.js vistas.js` → sin salida
(`diag-gestor-creador.md:44-55`). Arreglo en `36d06db`: `pestana.js:1568` pone `filtro.value=""`
dentro de `limpiarEstadoEditor()` y la sonda del crítico imprimió `filtro=true`
(`critico-editor.md:45`, `:29`).

**HECHO — B4, `mostrar()` valida existencia, no pertenencia.** `vistas.js:29` aceptaba cualquier id
existente y el bucle de `:30-32` dejaba cero vistas activas. Salida (`diag-gestor-creador.md:60-66`):

```text
$ node ~/.cache/apkc-web/diag-gestor/falsar-mostrar.mjs
tras mostrar('pestana'): [ 'crear' ]
tras mostrar('form'):   []
body.dataset.vista = form
```

Arreglo verificado por `git -C studio show fd319bd:vistas.js:57-63`: `mostrar()` consulta
`#vistas > .vista` y valida la pertenencia. **PENDIENTE** de re-falsación ejecutada del arreglo.

**HECHO — B5, estructura que gobierna el gestor.** `#arbol-pestana` y `#filtro-arbol` viven en
`<aside class="lateral">` (`index.html:132-171`), hermano de `<main>` y fuera de `#vistas` (`:183`);
`#menu-archivo` y los dos inputs de subida son globales (`:1439-1443`); `html.modo-telefono` oculta
`.lateral` y `.panel-inferior` (`style.css:899-915`); `ARRASTRABLE` se calcula una sola vez con
`(pointer: fine)` (`pestana.js:541-543`) (`diag-gestor-creador.md:68-80`).

**HIPÓTESIS no ejecutada.** La Fullscreen API sacaría `#menu-archivo` (`position:fixed`) del
subárbol de la vista; no se ejecutó, y la reparación adoptada fue CSS sobre las secciones existentes
(`diag-gestor-creador.md:89-99`, commit `fd319bd` de `§411`).

---

## 414. Editor de código y su estado: siete bugs, arreglo verificado

Sobre `studio` en `2a6a872` (`diag-editor-estado.md:1-7`). Tres defectos se ejecutaron y
re-falsaron con sonda node en la crítica del commit `36d06db` + `6748e98`
(`critico-editor.md:18-32`); los otros cuatro están confirmados en código con su `archivo:línea` y
sus efectos marcados como hipótesis por no haberse cronometrado en navegador.

**HECHO — B1, `$` del texto de reemplazo interpretado.** `busqueda.js:88` usaba `nuevo` como
pattern string de `String.replace`. Salida (`diag-editor-estado.md:17-19`):

```text
$ node -e '... "foo foo".replace(/foo/gi, "$&BAR $`X $'"'"'Y $$") ...'
replace: fooBAR X  fooY $ fooBAR foo X Y $
```

Arreglo `busqueda.js:8-9` (`replace(patron, () => nuevo)`), sonda de la crítica: `B1 $& =>
"$&BAR $&BAR"`, `B1 $$ => "$$BAR $$BAR"`, `B1 $` => "X$`Y X$`Y"`, `B1 $' => "X$'Y X$'Y"`
(`critico-editor.md:21-24`, `:38`).

**HECHO — B5, `contextoXml` confunde un valor sin comillas con un atributo.** Salida
(`diag-editor-estado.md:71-73`):

```text
$ node --input-type=module -e 'import {diagnosticarXml,contextoXml} from ".../xml-editor.js"; ...'
ctx: {"modo":"atributo","prefijo":"","desde":93,"hasta":93}
```

Arreglo `xml-editor.js:413-414` y sonda: `{"modo":"referencia","tipo":"string","declara":false,
"atributo":"android:text","prefijo":"app","desde":31,"hasta":34}` (`critico-editor.md:25`, `:41`).

**HECHO — B6, `renombrarBajo` remapea por prefijo de texto.** `historial.js:290` y `:297` usaban
`startsWith` sin frontera de ruta; `node -e '... "v1|/resguardo/Main.java".startsWith("v1|/res") ...'`
daba `prefix: true` (`diag-editor-estado.md:79-83`). Arreglo `historial.js:293-306` y sonda sobre la
función real: `borradas=["v1|/res/layout/main.xml"] puestas=["v1|/res2/layout/main.xml"] res=true`,
sin tocar `/resguardo/` (`critico-editor.md:26`, `:42`).

**HECHO — B2, B3, B4 y B7 confirmados en código; efectos como HIPÓTESIS.** B2: el guard F5 de
`pestana.js:317-318` y `:1971` no cubre `EDITOR.cambiar()` (`:429-449`), al que llegan
`autocompletado.js:398,410-436` y `busqueda.js:62-91`; `grep -n
"cargandoDocumento\|rechazoTecleo\|aceptarEntrada\|puedeMarcarSucio" studio/{autocompletado.js,busqueda.js,diagnostico-vivo.js,editor.js,xml-editor.js}`
→ sin salida, rc 1 (`diag-editor-estado.md:22-40`, `:157-158`). B3: `diagnostico-vivo.js:14` no importa
`cargandoDocumento` y `rutaActiva()` (`:208-210`) toma la ruta nueva con el buffer anterior
(`:45-54`). B4: `diagnostico-vivo.js:58` solo pone `ultimaLimpia = null` sin llamar a `programar()`
(`:56-65`). B7: `pestana.js:1077-1085` pone `doc.texto = null` sin `EDITOR.poner` ni recargar
(`:89-97`). Sus consecuencias visibles quedaron como hipótesis por no haberse cronometrado la
carrera en navegador; los arreglos sí se verificaron con sonda: `B2 estadoCarga=true`,
`B7=true,true,true`, y `vigente()` en `diagnostico-vivo.js:212-222` (`critico-editor.md:39-44`).

**HECHO — veredicto de la crítica.** Nueve puntos **CONFIRMADO** a favor del artefacto, sin
hallazgos en contra; `git -C studio rev-parse HEAD:apkc-emulador` → `32a3d511…` y
`git -C studio status -sb` → `## HEAD (no branch)` sin cambios. Veredicto **APROBAR**
(`critico-editor.md:34-58`). Los mismos nueve puntos se apoyan en sondas node sobre el código real,
no en la suite: no se corrieron `go test`, `node prueba.js`, `e2e.sh` ni gates (`critico-editor.md:50-54`).

**PREGUNTA ABIERTA — nota no bloqueante de la clave en `firmar()`.** Tras el arreglo, la limpieza
de `#storepass-firmar` pasó de ejecutarse justo tras `correr()` al final del `finally`, así que el
campo permanece lleno durante `verify`/`descargar`. No se probó impacto de seguridad y no entra en
la cola de reparación (`critico-editor.md:48`); la hipótesis original sin disparador está en `§415`.

---

## 415. Seguridad de la página: falsaciones sin vulnerabilidad confirmada

**HECHO — sin hallazgos confirmados.** Auditoría de solo lectura sobre `studio`, sin gates ni suite
(`diag-seguridad.md:3`). Bajo el alcance pedido no hay vulnerabilidad confirmada ni repro de
explotación (`:7`, `:87-89`).

**HECHO — comandos ejecutados y salidas recortadas** (`diag-seguridad.md:38-80`):

```text
$ node --input-type=module -e 'import {consolaHtml, textoHtml, ...} from "./consola.js"; ...'
&lt;script&gt;alert(1)&lt;/script&gt; y /<a href="#" class="salto" data-ruta="proyecto/A.java" ...>proyecto/A.java:7</a>:
&quot;&lt;&gt;&amp;

$ node --input-type=module -e 'import {rutaSegura} from "./proyecto.js"; ...'
"../secreto" false ; "foo/../bar" false ; "/etc/passwd" false ; "a\\b" false ; "a/" true ; "..%2f" true

$ node --input-type=module -e 'import {crearPanelWisp} from "./wisp.js"; ...'
activo= false llamadasFetch= 0

$ node --input-type=module -e '...'   # zip STORE con entrada ../secreto.txt
RECHAZADO: ruta insegura en el zip: ../secreto.txt
```

`..%2f` es texto literal para OPFS, no un separador decodificado; el primer intento con un carácter
NUL literal falló al lanzar bash y se repitió sin él (`diag-seguridad.md:65`).

**HECHO — falsos positivos descartados.** Copia de la contraseña de release a
`#storepass-compilar`, contraseña de depuración literal `android`, enlaces `ruta:línea` con raíz
recortada, WISP como red encubierta, bomba de descompresión con `usize` manipulado, traversal
adicional vía `absoluta()` y secretos en el diff (`diag-seguridad.md:28-36`).

**HECHO — la única hipótesis abierta en su día y su cierre parcial.** `pestana.js:2664-2670`
(`firmar`), `:3522-3527` (`compilarCon`) y `:2607-2611` (`correr`): la limpieza se hacía después de
`await correr()` y `refrescarArbol()` (`:2610`) queda fuera de su `try/finally`. No se encontró
entrada que haga lanzar `refrescarArbol()` (`:1769-1773` atrapa los errores y el resto son escrituras
DOM), así que se reportó como pregunta abierta, no como vulnerabilidad (`:9-14`). El commit `36d06db`
movió la limpieza a `finally` y la sonda de `§414` imprimió `pass_firmar_finally=true` y
`pass_compilar_finally=true` (`critico-editor.md:28-29`, `:44`). **Queda la nota no bloqueante de
`§414`**: el campo sigue lleno durante `verify`/`descargar`.

**PREGUNTA ABIERTA — cobertura no ejecutada.** No se corrieron `prueba.js`, `prueba-pestana.js`,
`e2e.sh` ni ningún gate; no se falsó `launcher.js`, el SHA de `cas-wisp.js` ni el panel completo de
`wisp.js` (`diag-interaccion-2.md:125-127`, `diag-seguridad.md:85`). No se afirma nada por analogía.

---

## 416. Oráculo real de ART ante el texto estrecho: parte en líneas, no recorta ni achica (2026-11-27)

Medición transferida del informe `/home/leonisauro/.cache/apkc-web/droidloom-texto-real.md`,
registrada como investigación en `/home/leonisauro/Develop/Research/invest-apkc-web-oraculo-texto/01-art-texto-estrecho.md`
(fila 22 de `~/Develop/Research/INDICE.md`). **No se reejecutó aquí**: ni el cell ni el oráculo se
volvieron a lanzar en este frente. El cell quedó en `stopped` al cerrar el oráculo
(`droidloomctl status --json` final: `{"message":"Droidloom is stopped","ok":true,"state":"stopped"}`).

**HECHO — estado y comandos del oráculo** (`droidloom-texto-real.md:18-64`, salidas recortadas):

```text
$ droidloomctl status --json
{"message":"Droidloom is stopped","ok":true,"state":"stopped"}
$ lsmod | grep -i veth
(no output)
$ droidloomctl start
Droidloom is running; Android is ready
$ adb devices -l
10.177.0.2:5555        device product:aosp_cf_x86_64_only_phone model:Droidloom device:droidloom transport_id:1
$ adb -s 10.177.0.2:5555 shell cmd virtualdevice create-device TextoPrueba
1
$ adb -s 10.177.0.2:5555 shell cmd virtualdevice create-display 1
2
$ adb -s 10.177.0.2:5555 shell dumpsys SurfaceFlinger --display-id
Display 11529215048543903860 (Virtual display): displayName="TextoPrueba-display" ...
$ adb -s 10.177.0.2:5555 shell am force-stop com.prueba.texto
$ adb -s 10.177.0.2:5555 shell am start --display 2 -n com.prueba.texto/.MainActivity
Starting: Intent { cmp=com.prueba.texto/.MainActivity }
```

APK de prueba en `/home/leonisauro/.cache/apkc-web/droidloom-texto/proyecto`, ocho casos de 48 dp
con «PULSAR» a 18 sp, construida con `/home/leonisauro/.cache/apkc-web/diag-emulador/apkc-preview`,
enlazador `aapt2` y compilador `go` (`:48-58`):

```text
tcr -c 4 -m 3G env ANDROID_HOME=/home/leonisauro/opt/android-sdk PATH=... /home/leonisauro/.cache/apkc-web/diag-emulador/apkc-preview build --linker aapt2 --compiler go --android-jar /home/leonisauro/opt/android-sdk/platforms/android-34/android.jar --sdk-version 34 --codename 14 --keystore /home/leonisauro/.android/debug.keystore
[build] compiling resources / bundling resources / 2 fuentes de Java en Go -> 4 clases
[build] 4 clases -> 1548 bytes en build/classes.dex
[apkc] finished in 274.74665ms
```

Instalación `adb -s 10.177.0.2:5555 install -r .../build/app.apk` → `Performing Streamed Install /
Success`. Capturas leídas con `read`, citadas por ruta:
`/home/leonisauro/.cache/apkc-web/droidloom-texto/capturas/texto-estrecho-casos-1a5.png` (casos 1-5) y
`/home/leonisauro/.cache/apkc-web/droidloom-texto/capturas/texto-estrecho-casos-5a8.png` (casos 5-8),
ambas por `adb -s 10.177.0.2:5555 exec-out screencap -p -d 11529215048543903860`. Sin captura de
escritorio, root ni ventanas Wayland/X11 (`:66-75`).

**HECHO — los ocho casos medidos** (`droidloom-texto-real.md:77-103`):

| Caso | Atributos | Render real |
| --- | --- | --- |
| 1 Button | ninguno | `PU / LS / AR`, tres líneas. Parte. |
| 2 Button | `ellipsize="end"` | `PU / LS / AR`, tres líneas. La elipsis sola no basta. |
| 3 Button | `ellipsize="end"` + `singleLine="true"` | `P...`, una línea, elipsis al final. |
| 4 Button | `maxLines="1"` | `PU`, una línea, **recorte seco**, sin elipsis. |
| 5 TextView | ninguno | `PULS / AR`, dos líneas; la vista crece. |
| 6 TextView | `singleLine="true"` | `PUL...`, elipsis implícita. |
| 7 TextView | `ellipsize="end"` + `singleLine="true"` | `PUL...`, elipsis. |
| 8 TextView | `autoSizeTextType="uniform"` + `singleLine` | `PUL...`, sin achicar (ver pregunta abierta). |

Caja real de `uiautomator dump` (`~/.cache/apkc-web/droidloom-texto/uiautomator-5a8.xml`,
`droidloom-texto-real.md:90-98`):

```text
t1 android.widget.TextView PULSAR [236,146][305,212]   -> 69x66 px (dos lineas, la vista crecio)
t2 android.widget.TextView PULSAR [236,212][305,248]   -> 69x36 px (una linea, elipsis)
t3 android.widget.TextView PULSAR [236,248][305,284]   -> 69x36 px
t4 android.widget.TextView PULSAR [236,291][305,327]   -> 69x36 px
```

`uiautomator` publica `text="PULSAR"` en todos: el texto declarado, no el visible. ART **nunca**
baja la fuente; decide por número de líneas. La elipsis la gana `singleLine` (aunque no se escriba
`ellipsize`) y `maxLines="1"` sin elipsis recorta (`:100-103`).

**HECHO — el modelo y el render web no reproducen esto** (`:105-134`). `apkc preview` sobre la APK
da `~/.cache/apkc-web/droidloom-texto/preview-texto.json` con
`{"tipo":"TextView","id":"id/t1","texto":"PULSAR","ancho":"48dp","alto":"wrap_content",
"tamTexto":"18sp","fondo":"#ffcc00","rect":{"x":164,"y":22,"ancho":48,"alto":27}}`: el modelo dice
`alto: 27` para los cuatro casos, mientras en el aparato `t1` mide 44 dp por el partido y los otros
24 dp con elipsis. `grep -rlE 'singleLine|ellipsize|maxLines|autoSize' ... --include='*.json'` sobre
`emular/` y `gestor-modelo/` da **sin salida**: el modelo no publica esos atributos. En la página,
`studio/vista-previa.js:76` fija `PX_APARATO_LEGIBLES = 12`, `:209-233` (`ajustarTexto`) reduce hasta
`minPx = 12 / dpr` y devuelve un solo `ancho`, `:1362` calcula el `hueco`, `:1381-1383` recorta con
`ctx.clip()` y `:1465` llama a `fillText` sin `maxWidth`. En el caso `crudo 197x353` del `§408`
«PULSAR» mide 44,6 px en un hueco de 30,7 px y el `clip` corta la cola: es un artefacto de escala
(0,547); en el aparato un botón de 48 dp a 18 sp parte en líneas. **El piso de 12 px no existe en
ART** y `studio/EDITOR.md` no lo documenta (su único `12` es el tamaño de fuente del editor, `:1129`).

**HIPÓTESIS / decisión de producto** (`:155-161`): partir en líneas es la opción fiel para los nodos
sin atributos, que son todos los que hoy produce `apkc preview`; conservar el piso de 12 px solo
como red de seguridad para modelos degenerados sin `tamTexto`. Base: casos 1 y 5; ningún caso del
aparato bajó del sp declarado.

**Consecuencia para `vista-previa.js` (propuesta del oráculo, NO aplicada aquí; `:136-153`).** Cinco
puntos: (1) en `:209-233` dejar de aplicar `minPx = PX_APARATO_LEGIBLES / dpr` a nodos con
`tamTexto` declarado y devolver `lineas` con cada `linea.ancho <= hueco` cuando `ancho > hueco`;
(2) en `:1360` convertir `visible` en la lista de líneas y aplicar `simbolosDeBoton` solo sin partido;
(3) en `:1381-1383` usar `altoTexto = lineas.length * (medida.sube + medida.baja)` para
`wrap_content`, porque ART agrandó `t1` de 27 a 44 dp; (4) en `:1438-1469` sustituir el `fillText`
único por un bucle con `y = centro + (i - (n-1)/2) * interlineado + (medida.sube - medida.baja) / 2`;
(5) no poner elipsis por defecto mientras el modelo no publique `singleLine`/`ellipsize`. Un parche
mínimo con tres puntos finales igualaría los casos 3, 6 y 7, **pero no** los casos 1 y 5.

**La reparación quedó integrada** en el padre `08a8ae7` (gitlink de `studio` `468e7d0`,
`fix(previa): mide el partido en las mismas unidades del rect`), que es ancestro del `HEAD` actual
del submódulo, y **re-falsada por sonda CDP** sobre el cambio integrado. La ejecutó el orquestador con
`cd studio && node sonda-layout.js --directorio=.`; el caso `texto` (`studio/sonda-layout.js:404-446`)
quedó registrado en `~/.cache/apkc-web/sonda-layout.md:1,14` con esta salida recortada:

```text
[texto] PASS — la métrica se mide en alphabetic, se restaura top, la tinta no se recorta y ART parte PULSAR en PULS/AR
[sonda] 6/6 casos en PASS; capturas en /home/leonisauro/.cache/apkc-web/sonda
```

La misma medición (`sonda-layout.md:2`) da `"partidos":1` y
`"reparto":{"natural":["PULS","AR"],"partido":true}`, que son los casos 1 y 5 del oráculo de ART.
Siguen abiertas las preguntas `autoSize*` y el noveno caso. No se corrieron `e2e.sh` ni
`tools/entorno.sh gate`.

**PREGUNTAS ABIERTAS** (`:162-170`): `autoSize*` es **inconclusivo** — el caso 8 no sirve porque
`aapt dump xmltree` del APK compilado muestra `t4` con `textSize`, `textColor`, `id`, `background`,
`layout_width`, `layout_height`, `text` y `singleLine`, pero **sin** atributos `autoSize*`; haría falta
reconstruir con `minSdkVersion 26` o enlazar con `aapt2` directo y repetir la captura. Tampoco se
probó por separado `ellipsize="end"` + `maxLines="1"` sin `singleLine`: falta el noveno caso.

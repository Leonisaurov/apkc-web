# Situación — el recap de lo medido

Movido desde `AGENTS.md` el 2026-11-03, con el texto sin tocar: hasta aquí llegaba el bloque que
`AGENTS.md` ya no admite, porque se leía entero en cada sesión y era la tercera copia de lo medido.

**Qué es.** Un recap, bullet por bullet, de lo que se fue midiendo. El original de cada afirmación es el
párrafo de `docs/evidencia.md` que el bullet cita con su `§`: ahí está el comando que la reproduce.

**Qué no es.** La frontera. Lo que el subconjunto de Java acepta o rechaza hoy, con el `file:line` que
lo rechaza, es la tabla «Inventario» de la Fase 5 de `docs/plan.md`; esa tabla manda sobre este documento.

**Cómo se mantiene.** Aquí no entran bullets nuevos. Una medición se escribe como `§` en
`docs/evidencia.md` y, si cambia algo operativo, actualiza su fila en el inventario del plan. La
excepción es la sección «El estado final, en un recorrido»: no es una medición nueva, es el índice del
producto —qué se hace, en qué orden y con qué comando se comprueba—, y sus cifras son las del `§` que
cita (§202). La lista de bullets de abajo es el histórico y no se reescribe: lo que cambió se anota en
el bullet que lo contaba y se cierra en el `§` correspondiente.

## El estado final, en un recorrido (2026-11-22)

El producto se usa de una sola manera y se comprueba de una sola vez. El gate que lo cierra se lanza
con `PREFIX` propio y puertos libres —nunca un entorno compartido con otro gate—, y estas son sus
líneas reales (medición completa en `docs/evidencia.md` §202):

```sh
PREFIX=$HOME/.cache/apkc-web-clicker-final sh tools/entorno.sh gate
# crear: todo en orden (35 comprobaciones)
# pestaña: 184 comprobaciones, apk firmada dentro de chromium de 10285 bytes y verificada
# e2e: todo en orden
```

Esas cifras son las de `§202` (2026-11-22). El gate posterior sobre el árbol del 2026-11-23 (`§242`)
subió a **36 comprobaciones** en crear y **229** en pestaña; lo que este recorrido describe no cambió,
solo el recuento del gate.

El recorrido, en el orden en que se hace:

1. **Inicio** crea el proyecto en OPFS desde el formulario (nombre, `package` e icono opcional) y
   entra al **Editor** con el `AndroidManifest.xml` abierto; el aviso dice eso mismo, no otra cosa.
2. **Editor**: explorador de OPFS a la izquierda (cerrado al empezar, `build/` marcado como
   generado), pestañas por fichero con carga diferida y undo tree en IndexedDB. Al teclear, el
   panel de **Diagnóstico** pinta lo que dice `apkc check` dentro de la pestaña, y el autocompletado
   ofrece recursos del proyecto y APIs del `android.jar` en `.java`, y etiquetas, atributos y
   valores en `.xml`, cada rama con su contexto y sin cruzarse.
3. **Vista previa** (el panel de la derecha, y a página completa en **Pantalla**): dibuja el
   `res/layout` del editor sin compilar. Con el **lápiz** se enciende el modo editar: paleta de
   cinco tipos, arrastre que escribe márgenes en un marco o reordena en un `LinearLayout`, `Supr`
   para borrar; todo pasa por `EDITOR.cambiar()`, así que entra en el undo tree y el fichero queda
   sucio hasta que se guarda. La vista Pantalla es de solo lectura.
4. **Emulador** (pestaña del mismo panel): al compilar, `apkc preview` devuelve el modelo de la
   pantalla y el panel pinta la app —no una aproximación del XML— con su **registro** (escrituras
   de vista, pasos, avisos) y su **consola** (`println` y `Log.*`, con su secuencia), separadas de
   la consola de los comandos de compilación. Pulsar una vista con `OnClickListener` manda el clic a
   `apkc preview --pulsar` y la pantalla responde («Pulsos: 1»).
5. **Compilar** (el botón Compilar de la barra del fichero abre la pestaña del mismo nombre) escoge la clave (depuración generada en la pestaña o
   keystore de release), compila y firma con `build --linker go --compiler go`, verifica con el
   lector propio y deja `app.apk` enlazado en la barra de descargas; la barra de estado termina
   diciendo el resultado, no se queda en «compilando».
6. **Cerrar y volver**: las pestañas, la carpeta abierta y el ancho del panel sobreviven a la
   recarga; el proyecto vive en OPFS y se exporta e importa como `.zip`.

Lo que ese recorrido **no** hace, con su comando o su `§`: ART y Safari reales en CI (§194), el
host real con truncamiento (§196, §198) y un advisory del detector (contraste calculado; §197)
(`INFORMA-SEGURIDAD.md`). El incremental propio (`docs/plan-incremental-web.md`) ya está activo:
I1 e I2 hechas, I3 cerrada en `d3803bb`, I4 hecha en el camino nativo con el gate pendiente e I5 medida
por debajo del criterio. El `android.jar` propio ya existe y
tiene un run de GitHub Actions en verde (`docs/plan-android-jar-propio.md`, J4 cerrada); **no se
usa para compilar en la página** en el recorrido descrito aquí (registro histórico fechado al
2026-11-28): la pestaña sigue cargando el `android.jar` de la SDK del usuario o del servidor
(`/android-jar` → `/sdk/android.jar`, 26.361.808 bytes), y el jar generado solo se había probado
como oráculo y en el autocompletado (J5 local; «J5 en sitio pendiente», registro histórico
fechado). Actualización (2026-11-29): J5 quedó cerrada con el stub full publicado en el sitio y
el oráculo `18 comprobaciones bien, 0 mal` (§453). Fuera del gate
por falta de red: `zipcheck.py` solo si el clon de `apkc-harness` está en `$APKC_HARNESS` —sin él
`e2e.sh` avisa y omite ese oráculo, no lo finge.

## Lo que ya se sabe, para no reabrirlo

- El bloque de apkc que no lanza procesos (escritor con alineado, firma v1+v2, lectores de keystore,
  `create`) **corre en hospedador tipo navegador**: 98/98 tests (§1; el recuento de 98 es el de §8).
- **Y corre en chromium de verdad**: `studio/` tiene hospedador con OPFS (worker de módulo + servidor
  sin dependencias con COOP/COEP) y editor de fuente; `create`, editar entre sesiones y `sign` funcionan
  dentro de la pestaña, verificado por fuera (16 comprobaciones en `docs/evidencia.md` §11 y §15).
- **`apkc sign` existe** (§7, apkc `a909214`) y **firma dentro de wasm** (§8): 1,20 s para un apk de 9504
  bytes, cuyo resultado verifica `apksigner` (v1 y v2), `zipalign -c -p 4`, `jarsigner -verify` y
  `zipcheck.py`. Es la primera pieza de un build real que corre del lado del cliente.
- **`apkc dex` existe y corre dentro de wasm** (§23, rama `web`): `.class` -> `classes.dex` en Go, sin
  `d8` ni proceso. Sobre el proyecto del studio: 2680 bytes (2392 hasta el §55, que quitó el relleno
  entre `class_data_item`; 2436 desde el §56, que añade el área de depuración; 2696 desde el §59, que emite
  el bloque de anotaciones; 2680 desde el §60, que interna los `type_list` por contenido y suelta la
  posición de la llave de cierre que el `--release` no escribe). La diferencia con los
  2844 de `d8` son hoy su marca de origen (descartada a propósito, §60), el orden de los ítems del área de
  anotaciones y los offsets absolutos, todo medido, con
  `type_ids`/`field_ids`/`method_ids` byte a byte iguales y los
  nueve cuerpos con la misma secuencia de instrucciones, los mismos índices y el mismo número de
  palabras. El oráculo que lo cierra: `d8` lee el dex que escribimos y lo re-dexa con `rc 0`, y el
  fichero que sale del binario `GOOS=js` es **idéntico byte a byte** al del binario nativo.
  Formato medido en §20, §21 y §22: cuatro afirmaciones que estaban mal en el §20 se corrigieron
  comparando nuestro fichero con el de `d8`, no con un manual.
- (§9) Al re-firmar un archivo que no hicimos nosotros hay dos reglas que **se leyeron de un oráculo**, no
  se adivinaron: los **directorios** viajan en el paquete y **fuera del manifiesto** (así lo hace
  `java.util.jar`, medido con `jarsigner`), y el firmante anterior se descarta **por sufijo** porque
  este keystore de debug hace que `apksigner` escriba `ANDROIDD.SF`, no `ANDROID.SF`.
- (§4) `apkc build` en wasm responde `aapt2 compile never started: pipe: not implemented on js`: el muro
  es la ausencia de proceso, no una ruta mal. **Ningún flag lo arregla.**
- **No se presta una JVM: se emite en Go** (decisión 2026-10-27, sin conexión y sin terceros). El
  objetivo del dexer está medido (§13: 2844 bytes, 217 objetos para el proyecto del studio) y la
  prueba de que la página no habla con ningún CDN está automatizada (§15). El orden ahora es
  **2G -> 3 -> 1G**; ver `docs/plan.md`.
- **La Fase 3 está cerrada, y enlazando desde texto** (§29 a §37): `apkc/arscwriter.go` emite la tabla de
  recursos (idéntica hasta donde aapt2 la parte en dos configuraciones por API), `apkc/axmlwriter.go`
  emite **exactamente** los 784 bytes del layout y los 2000 del manifiesto, `apkc/r.go` emite la misma
  `R.java` que `link --java`, `apkc/marco.go` saca de `android.jar` los ids del framework (incluidos los
  enum y flags de cada atributo) y `apkc/enlazar.go` + `arbol.go` + `valores.go` **enlazan el proyecto
  desde sus ficheros de texto**, sin `aapt2`. `apkc/empaquetar.go` ensambla un apk de 9868 bytes que
  `apksigner` verifica por v1 y v2, que `zipalign -c -p 4` aprueba y que `aapt2 dump badging` entiende.
- **`apkc build --linker go` enlaza sin `aapt2`** (§38): con esa bandera no se ejecuta `aapt2 compile` ni
  `aapt2 link`; `apkc/linker.go` escribe `build/AndroidManifest.xml`, `build/resources.arsc`,
  `build/res/layout/*.xml` y `src/<pkg>/R.java`, y el empaquetado y la firma de siempre los toma. Sobre el
  proyecto del studio los tres AXML y la `R` salen **idénticos byte a byte** a los de aapt2, el dex
  idéntico, y solo la tabla difiere por la única configuración base declarada en el §28; el apk (10194
  bytes) lo verifica `apksigner` por v1 y v2, lo aprueba `zipalign -c -p 4` y `aapt2 dump badging` lo
  entiende. El enlace acepta además PNG en `res/drawable`/`res/mipmap` (§93: el fichero viaja literal y
  `aapt2 dump resources` declara la entrada) y `values-xx` de dos letras (§94: dos sondas byte a byte
  contra aapt2, con `spec_map` 0x0004 y el offset ausente). El portero rechaza con nombre lo no medido:
  calificadores de layout/densidad/región (`res/layout-land`, `drawable-hdpi`, `values-es-rMX`),
  recursos que no sean values/layout/menu/xml/drawable/mipmap/raw, subcarpetas, no-XML en los XML,
  `<permission>` y una versión de platform no medida.
  **Con `--linker go` a secas sí se ejecutan `javac` y `d8`**; lo que ya no se ejecuta es aapt2. Con
  `--compiler go` tampoco esos dos: ver el párrafo de abajo.
- **El objetivo está cubierto dentro de la pestaña** (§45): `studio/index.html` pide el
  `android.jar` (selector de fichero o `/android-jar` del propio servidor) y lo guarda en OPFS como
  `/sdk/android.jar`; el botón `compilar-apk` corre `build --linker go --compiler go` con `--keystore` y deja
  el apk listo para descargar. Medido en chromium real: 26361808 bytes de jar que entran y se releen
  iguales, último código de salida `0`, apk de **9141 bytes** con **los mismos bytes en cada entrada** que el
  build nativo del mismo proyecto (salvedad de §44: el apk **no** es reproducible byte a byte —dos
  `build` separados por dos segundos difieren en 301 bytes por la hora que el zip guarda—; la comparación
  es entrada por entrada), aprobado por `apksigner` (v1 y v2), `zipalign -c -p 4`, `zipcheck.py` y
  `aapt2 dump badging`; 12 peticiones y ninguna fuera del origen. Cuesta dos fallos del hospedador arreglarlo
  (carrera de arranque en `hospedador.js`, directorios intermedios que `fs-fragmento.js` no creaba en
  memoria), y el aviso de «intermitencia de OPFS» del §39 era en realidad el primero.
- **Y también el proyecto que la página genera** (§46): con la clase anónima del botón, el `@+id` y el
  `@style`, chromium escribe los cinco ficheros en OPFS con el propio `buildProject`, saca **seis clases y
  el dex del fixture (2680 bytes desde el §60; 2696 con el bloque de anotaciones del §59; 2436 hasta el §58)**
  y un apk igual entrada por entrada al
  nativo, y `d8` releee ese dex con `rc 0`. Lo pide `studio/e2e.sh` (bloque 4c).
- **El `android.jar` entra sin red por el camino del usuario y dura** (§46, comprobaciones 9 y 9b): se le
  pone en el `<input type="file">` con `DOM.setFileInputFiles` de CDP, la página lo guarda en OPFS con
  **cero peticiones** en ese tramo, y tras recargar la página sigue ahí (26361808 bytes, sin volver a
  pedirlo) y el build vuelve a salir `0`. La prueba de pestaña llega a **32 comprobaciones**.
- **`apkc verify` dictamina el apk dentro de la pestaña** (§47): recalcula el digest de cada entrada,
  digiere el manifiesto sección a sección contra el `.SF`, verifica el PKCS#7 sobre los bytes del `.SF` y
  comprueba el bloque v2 (registro final con el desplazamiento sustituido). `apksigner` coincide en los
  ocho casos medidos, mismo veredicto y mismo código de salida, **incluidos dos que apkc no escribió**:
  un apk firmado por el propio `apksigner` y uno con un par de id desconocido. Dos reglas del formato las
  dijo el oráculo, no un manual: **el bloque de firmas no entra en el digest del contenido** (un byte en
  el par de relleno no lo detecta nadie; uno en el valor del par de la v2 lo detectan los dos) y **los
  pares desconocidos se ignoran y se anotan**, porque herejarlos daría menos aprobados que `apksigner`.
  No valida la cadena de confianza (sin ancla). EC P-256/P-384, v3/v3.1, v4 y la v1 SHA-1 se
  escriben y verifican después (§121-§126); siguen fuera DSA y los digest que no sean SHA-256.
- **El subconjunto de Java crece midiendo, y ya acepta un fuente propio** (§49 y §50): campos con
  modificadores leídos de `javap -v` (0x0000 a 0x0010), inicializadores bajados al `<init>` con su
  `LineNumberTable`, `<clinit>` al final, locales con `checkcast`, asignación a campo y aritmética entera
  (`add-int/2addr 0xb0` y su familia, medida sobre palabras que escribió `d8`). Un proyecto con
  `private int pulsos = 0`, `Button b = (Button) findViewById(R.id.pulsar)` y `total * 2` compila entero en
  Go: **834 ms y un apk de 9555 bytes** frente a 10,1 s con `javac`+`d8`; `apksigner` (v1+v2), `zipalign`,
  `zipcheck`, `aapt2 dump badging` y `apkc verify` lo aprueban, y `d8` releee nuestro dex con `rc 0`.
- **El `if` entró en el subconjunto medido, no adivinado** (§52): javac emite la **condición invertida**
  (`a == b` sale `if_icmpne`, `a > 0` sale `ifle`, `o == null` sale `ifnonnull`) y el desplazamiento se cuenta
  **desde el opcode**; el `goto` solo aparece cuando el `then` no sale por su cuenta; un método de una línea
  lleva **una** fila en la `LineNumberTable`. En dalvik son tres formas de rama (`10t`, `21t`, `22t`), todas
  medidas contra las palabras de `d8`, y el `22s` de los literales. Dos defectos
  reales salieron de la comparación: un `goto` que no encadenaba por encima de una etiqueta vacía (javac escribe
  `13: goto 27`, no `13: goto 20`) y el formato `22s` mal leído. La rama hacia atrás se midió después
  (§63, §69 y §70), así que los bucles ya no están rechazados; siguen fuera `goto/16`, el booleano
  suelto como condición y el `null` a la izquierda.
- **Concatenar cadenas y plegar constantes, medidos contra javac** (§53): en la versión 52 javac pega con
  `StringBuilder` (`new`/`dup`/`<init>`/una fila de `append`/`toString`, sin usar el constructor
  `StringBuilder(String)`), los literales adjacentes se doblan en **una** constante (`"hola" + " " + 3` es un
  solo `ldc "hola 3"`; si no queda otra cosa no hay `StringBuilder`) y las cuentas de literales se doblan
  (`1 + 2 * 3` es `bipush 7`) **salvo con divisor cero**: `1 / 0` se emite entero, porque la excepción tiene
  que saltar en ejecución. Costó dos huecos reales: `areturn` (0xb0) no estaba en la tabla del caminante
  (el dexer paraba en cuanto un método devolvía una cadena) y el paréntesis de `(x + 1)` se leía como molde.
  `d8` reescribe esa cadena (siete instrucciones y quince palabras donde nosotros escribimos diez y veinte),
  y ese es el motivo principal por el que nuestros cuerpos no coinciden con los suyos palabra por palabra.
  Fuera del subconjunto quedan **arreglos y bucles** (y `switch`/`try`); y sigue en pie una forma de `d8`
  para `a*b` entre dos parámetros (dos unidades, `0x0192` + `0x0201`) que no hemos descifrado — nosotros
  emitimos `mul-int/2addr` y `d8` lee el resultado.
- **La app del contador, y por qué el campo no puede ser `private`** (§54): una anónima sobre
  `View$OnClickListener` que escribe `pulsos = pulsos + 1` en el exterior, decide con `if` y arma el texto
  con concatenación — las tres piezas medidas, juntas por primera vez en un `onClick`. javac **vuelve a
  cargar la captura** (`aload_0; getfield this$0` dos veces) en vez de hacer `dup`, y el estático del
  exterior se lee con `getstatic` sin pasar por ella. Si el campo del exterior es **privado**, javac no
  escribe el campo: escribe `access$000`/`access$002` sintéticos del exterior (el de escritura *devuelve* el
  valor, de ahí el `pop`); el número y el orden se midieron después (§72), así que ese caso ya
  se compila.
- **El teléfono es el oráculo que faltaba, y encontró cuatro defectos** (§55): con `rish` (el shell de Shizuku,
  sin `adb`) el apk del enlace en Go **se instala y la actividad arranca** —`pm install -r` `Success`,
  `am start -W -S` `Status: ok` / `LaunchState: COLD`, `Displayed com.myapp/.MainActivity: +527ms`, sin `FATAL`,
  y `pm compile -f` `Success` con `[status=verify]`—. Antes de eso ART rechazaba el dex con tres avisos que ni
  `d8` ni nuestros tests veían, porque **nadie recorre las áreas de forma contigua ni mira el `map_list`**:
  (1) el `encoded_array_item` es **0x2005**, no 0x2007, y su área no se alinea a 4 —los arrays de `d8` empiezan
  en 2746, 2749, 2755 y 2761—; (2) los `class_data_item` van **pegados**, sin relleno entre ítems —el relleno
  desincronizaba el caminante y salía `Bad index for class_data_item field_idx: 8 >= 6`—; (3) los `proto_ids`
  se ordenan por **tipo de retorno** primero (`Out-of-order proto_id return types`); y (4) el `encoded_value` de
  un estático tiene que ser **del tipo del campo**: un `static int total = 5` sin `ConstantValue` anunciado con
  `0x1e` cortaba con `unexpected static field initial value type: 'L' vs 'I'`. Prueba permanente:
  `apkc/dexlayout_test.go`, que replica las cuatro comprobaciones y corre también **sobre el fichero de `d8`**.
  El oráculo barato: `/apex/com.android.art/bin/dexdump <dex>` empujado con `rish`, un segundo por fichero.
- **El `debug_info_item` está hecho y se ve en el `logcat`** (§56): el formato se midió con una sonda
  propia y `dexdump -d` del aparato, no con un manual. Cuatro cosas: el item **empieza por la línea
  inicial** —el `header_addr` del manual `d8` lo salta, como el `initial_value` del `encoded_field`—;
  el recuento de argumentos **no cuenta `this`**; los nombres van como bytes `00` cuando el `.class` no
  trae `LocalVariableTable`, y **no** se toman de `MethodParameters` (recompilada la sonda con
  `-parameters` el área sale idéntica y lo único que cambia es la anotación
  `Ldalvik/annotation/MethodParameters;`); y la posición se marca con el especial
  `0x0a + 15·dpc + (dlinea + 4)`, dlinea en [-4, +10]. Emisor en `apkc/dexdebug.go`, área `0x2003` detrás
  de `0x2001`, `debug_info_off` parcheado al conocer la base, e items idénticos compartiendo offset (nueve
  cuerpos del fixture → ocho items). Dos de tres métodos salen **idénticos byte a byte** a `d8`. Prueba en
  el teléfono: una variante que divide por cero imprime
  `java.lang.ArithmeticException: divide by zero at com.myapp.MainActivity$1.onClick(MainActivity.java:18)`
  —la línea exacta—; antes las trazas salían sin número.
- **La frame del dex pone los argumentos al final, y eso solo lo comprobaba ART** (§57): el traductor
  copiaba el orden del `.class` (`slot i → v(base+i)`), que coincide con lo que exige el formato solo
  cuando `locales == ins`. Con dos locales de más, nuestro `code_item` decía `registers=10`, `ins=2` y leía
  `this` en `v6`, y el teléfono cortaba con `VerifyError: … instance field access on object that has
  non-reference type Undefined`. Medida la numeración de `d8` en la misma forma (`registers=3`, `ins=2`,
  `this` en `v1`) y corregida con una permutación en `local(n)` que es **identidad** cuando
  `locales == args` —por eso ninguna de las sucesiones ya medidas contra las palabras de `d8` se mueve—.
  Prueba: `TestLaFramePoneLosArgumentosArriba`. En el aparato: la fuente que antes no verificaba ahora da
  `dexdump rc 0`, instala, corre y imprime `ArithmeticException: divide by zero at
  com.myapp.MainActivity$1.onClick(MainActivity.java:21)`.
- **El 2G.3 está cerrado; lo que separaba nuestro fichero del de `d8` eran las anotaciones, medidas en el §58
  y emitidas en el §59**
  (§58): `annotation_item` (`0x2004`, alineación 1) = visibilidad + `type_idx` + `size` + pares
  `name_idx`/`encoded_value`; el `encoded_value` lleva el tipo en los **cinco bits bajos** y la anchura en
  los **tres altos** (`arg + 1` bytes), con `0x1e` null, `0x17` cadena, `0x18` tipo, `0x1a` método y `0x1c`
  array. El `annotation_set_item` **no va ordenado ascendente** (medido `{2623, 2614}`). El directorio
  (`0x2006`) tiene **cuatro `u32` de cabecera** —`class_annotations_off`, `fields_size`,
  `annotated_methods_size`, `annotated_static_fields_size`— y luego las listas pegadas; los dos `u32` más
  que cita el manual no los escribe `d8`, y `annotations_off` de campo/método apunta directo a un
  `annotation_set_item` sin que exista el kind `0x1002`. `d8` emite `InnerClass`, `EnclosingMethod` o
  `EnclosingClass` en las clases y `MethodParameters`/`Signature` en los métodos, y `MethodParameters` solo
  si el `.class` trae el atributo —lo que javac sí pone en el `<init>` sintético de la anónima; nuestro
  emisor también, y **si al emitir las anotaciones el doble oráculo diverge, eso se resuelve midiendo**,
  no ajustando—. El lector ya guarda esos contenidos (`apkc/classreader.go`: `Enclosing`,
  `Parametros`, `Signature`), y el emisor está en el párrafo siguiente.
- **El bloque de anotaciones se emite, y `dexdump -a` ya no distingue el nuestro del de `d8`** (§59):
  `apkc/dexanota.go` escribe las tres áreas (`0x2004` items, `0x1003` sets, `0x2006` directorios) con sus
  cuentas en el `map_list` —17 entradas, las mismas de `d8`—, los items idénticos compartidos (10
  referencias, 8 items) y `annotations_off` cero en quien no lleva nada, como `d8` con `MainActivity`. Reglas
  que dijo el oráculo: **el índice de las listas del directorio es un `u32` entero** (un uleb desfasa el
  fichero dos bytes), `accessFlags` de `@InnerClass` **viaja sin traducir** (25 = los flags del `.class`, no
  `accesoClaseDex`), `@MemberClasses` lleva los tipos miembro **en el orden de las filas del `.class`**, y
  `@EnclosingClass` es para las miembro **con nombre** (la anónima usa `@EnclosingMethod`). Tres defectos
  salieron del camino: leer `EnclosingMethod` como tres `u2` cuando son **dos** (el segundo es una entrada del
  pool con nombre *y* descriptor; de ahí salían una cadena vacía, un proto `()""` y un `method_id` fantasma
  que rompían la identidad byte a byte de las tablas fijas), el `parameters_count` de `MethodParameters`
  leído como `u2` siendo **`u1`** (el array de flags salía `{0}` en vez de `{32784}`) y la conversión de flags
  de `@InnerClass`. Prueba permanente: `apkc/dexanota_test.go` decodifica las tres áreas y exige volcado
  idéntico y los mismos bytes de item contra el fixture de `d8`. En el aparato, sobre el proyecto del
  contador: `dexdump` **verificando** `rc 0`, `d8 --release` re-dexa `rc 0`, y el bloque `dexdump -a` de 21
  líneas sale **igual con `diff` mudo** contra el dex de `d8` hecho desde las clases de `javac` del mismo
  proyecto; `pm install -r` `Success`, arranque en frío y `[status=verify]` en `dexopt`. Signature (genéricos)
  sigue sin emitirse: la troceadura que hace `d8` no está medida y el subconjunto de Java no tiene parámetros
  de tipo.
- **Las dos diferencias que quedaban, resueltas: el `type_list` sobrante era un bug y la marca de `d8` se
  descarta a propósito** (§60): `areaListas` guardaba cada lista con prefijo de origen (`"i|"`/`"p|"`), así que
  dos listas **iguales** se escribían dos veces; `d8` las interna **por contenido** —en el fixture el item
  `[Landroid/view/MenuItem$OnMenuItemClickListener;]` lo apuntan a la vez el proto
  `(L…OnMenuItemClickListener;)Landroid/view/MenuItem;` y el `class_def` de `MainActivity$1`—, y corregido eso el
  área sale **byte a byte igual** (ocho listas, offsets `+0 +8 +16 +28 +36 +44 +52 +60`) y el fichero baja a 2680
  bytes. Medido también que el área no se remata con relleno. La cadena `~~D8{"backend":"dex",…,"sha-1":"…",
  "version":"9.2.4-dev"}` es la firma con la que `d8` nombra su propia herramienta y su versión sobre un digest
  del fichero que él escribió: **no se copia** (sería mentira de origen y de digest), y ninguna columna de las
  tablas la nombra —es la única cadena de más, 53 contra 52—; `TestLaMarcaDeOrigenDeD8NoSeCopia` lo vigila. El
  tercer punto era la política de líneas: dexando las mismas clases en los dos modos, con `d8 --debug` las nueve
  sucesiones de posiciones son **las nuestras**, y con `d8 --release` falta en tres cuerpos la última, que es la
  pegada a la **última instrucción** (la llave de cierre); `apkc` invoca `d8` con `--release` (`build.go`), así que
  `itemDebug` suelta esa posición cuando hay más de una y el fixture queda con **siete `debug_info_item`, los
  mismos que declara el mapa de `d8`**. Comprobado en el aparato con una sonda que falla **en `onCreate`** (no
  necesita ningún toque): la `LineNumberTable` termina en la fila de la llave del método (la 25, pegada al
  `return-void`) y esa es la que ahora se suelta, y la traza dice
  `MainActivity.java:17` —la de la sentencia— **en los dos caminos de la herramienta**, el de `--compiler go`
  (289 ms) y el de `javac`+`d8` (6,39 s). Suite: **214 PASS + 2 SKIP** nativa, **192 PASS + 24 SKIP** en el
  hospedador; gate de `studio/e2e.sh` en orden (el apk del proyecto generado, 10014 bytes, igual entrada por
  entrada al nativo).
- **El oráculo que faltaba era un ejecutor, no un comparador de bytes** (§61): `app_process64` del aparato
  corre un `.dex` suelto con `CLASSPATH` y un `main`, **sin instalar la app** (`base64 -w0 x.dex | rish -c
  'toybox base64 -d > /data/local/tmp/x.dex'; export CLASSPATH=…; /system/bin/app_process64 /data/local/tmp p.Arranque`).
  `banco/banco.sh` ejecuta el mismo fuente por cuatro caminos y compara el **código de salida**: JVM,
  nuestro dex (1008 bytes), `d8` sobre javac y `d8` sobre nuestra `Ver` (1104 bytes, **idénticos entre sí**
  → el doble oráculo sigue entero); los cuatro dan `rc 9` y `dexdump` verifica `rc 0`. Al ejecutar aparecieron
  tres cosas que ningún `cmp` ni `javap` enseñaba: **`invokestatic` de cero argumentos estaba rechazado por
  error** (medido: `d8` escribe `7100 0600 0000`, la forma 35c vale con recuento cero; arreglado en
  `dexinstr.go` con `TestLlamadaSinArgumentosSaleTresCincoceta`), **nuestro `.class` no verificaba en una
  JVM real** porque al emisor le faltaba `StackMapTable` en los destinos de rama (`d8` lo acepta, `java
  -Xverify:all` no; cerrado en el §65), y dos huecos del traductor que el banco esquiva: `getstatic` de una
  **referencia** (`System.out`, plan 5.24) y el **presupuesto de temporales en la unión de un `if` con
  `else`** (plan 5.25, con la diana de `d8` copiada en el §61: `registers 3, ins 0, outs 0`, 20 palabras y el
  pliegue `total - 4` sobre el registro previo, que sale `add-int/lit8 …, #-2`).
- **Ejecutando de verdad salieron tres fallos más, y el banco ya compara el texto** (§62): el fuente de
  prueba imprime con `System.out.println`, así que los cuatro caminos se comparan por **texto y código de
  salida** (`total 7` / `total 9`, `rc 9` en los tres dex, `dexdump` verificando `rc 0`). Lo que apareció:
  **`sget-object`/`sput-object` medidos** (`6200 0000` y `6901 0100`, misma 21c con el hueco del `wide` en
  medio, plan 5.24) y, al usarlos, que **el internado no recorría los estáticos de otra clase**
  (`System.out` nunca entraba en `field_ids`: `collectCode` sólo seguía `getfield`/`putfield`); **cada
  `putstatic` se llevaba un temporal** porque `accesoEstatico` pedía uno con `toma` y luego usaba el que
  sacaba de la pila —con dos en un método el marco se quedaba vacío, y era la causa real que el plan
  llamaba 5.25, no la unión de brazos—; y **la sobrecarga se elegía por nombre y aridad**, así que
  `println(que)` con un String salía `println:(Z)V`: ahora es exacta por descriptores y, si no, la
  aplicable **más específica** por padres e interfaces del jar (JVMS 15.12.2.5, lo que pide
  `Menu.add("…")`), y sin candidata se rechaza por nombre (plan 5.26). De paso, llamar **sin receptor
  desde un `static`** ya se emite como `invokestatic` (5.27). El dex de `d8` sobre nuestra `Ver` y el de
  javac difieren de forma (javac pliega el primer `append` en el constructor `StringBuilder(String)`):
  el banco lo informa y exige sólo que ejecuten igual. Pruebas: `apkc/javaemisor_sobrecarga_test.go`
  (tres, saltan sin jar).
- **Los bucles entraron midiendo el `goto` de vuelta** (§63): `d8` escribe la vuelta con el `goto` 10t y
  el desplazamiento **negativo en el byte alto** (`28f7`, -9 unidades) y la salida con un 22t; el
  traductor rechazaba `rel < 0` «porque el reparto de registros no está medido», y no hace falta
  análisis de viveza: los locales van clavados (`guardaLocal`) y en la cabecera del bucle la pila JVM
  está vacía. Nuestro cuerpo sale con el mismo `28f7` y una instrucción de más donde `d8` pliega
  `i + 1` a `add-int/lit8`. En el emisor, `while` es un nodo propio y `for` **se desdobla** como
  `init; while (cond) { cuerpo; paso }`: el `.class` de los dos sale con el **mismo `Code`** que el de
  javac y el dex **byte a byte** el de javac (`TestElBucleSeDexaIgualQueElDeJavac`, dos fixtures nuevos),
  `TestLaRamaHaciaAtrasSeEscribeComoD8` fija la vuelta en el traductor y `TestDoYTtrySiguenRechazados`
  la frontera (`do`, `try`; `i++` se nombró aquí y entró en el §67). Ejecutado: el dex
  de javac's `Bucle` traducido por nosotros imprime `10`/`rc 10` en `app_process`, el `.class` nuestro
  también, y el banco lleva un `while` (los cuatro caminos: `total 7|total 9|total 42`, `rc 42`, `dexdump
  rc 0`). Ojo al preparar fuentes para el dexer: **javac 21 compila el `+` de cadenas con
  `invokedynamic`**; se desugra en §110-§116, aunque el `Arranque` del banco sigue imprimiendo
  enteros porque así se midió primero.
- **El `switch`, del `.class` y del fuente, ya está** (§64): `tableswitch` (`0xaa`) y
  `lookupswitch` (`0xab`) se caminan con el relleno hasta el múltiplo de cuatro **contado desde el
  principio del `Code`**, y salen como `packed-switch` (`0x2b`) / `sparse-switch` (`0x2c`) con el
  payload al final del cuerpo, alineado a cuatro bytes: `0x0100`+tamaño+`first_key`+destinos, y
  `0x0200`+tamaño+**todas las claves y después todos los destinos**. Intercalar clave y destino pasa el
  `dexdump` y lo corta ART en ejecución (`invalid target offset 1000 … target index 1`). En DEX el
  «ninguna clave casa» es el pase de lista, así que el `default` se emite como un `goto` detrás del
  switch en vez de reordenar bloques como hace `d8` —que además **rebaja** las switches pequeñas a
  cadenas de `if-eq` en `--release`, y solo en `--debug` deja ver el `sparse-switch`—. Y ART exige
  `ACC_CONSTRUCTOR` en `<clinit>` con el mismo bit que en `<init>` (`TestElClinitLlevaConstructor`).
  Probado con `Ramas` (densa de ocho y dispersa de tres) en los tres caminos: nuestro dex, la JVM y el
  dex de `d8` sobre nuestras clases dan `100/105/999/3/9`, `rc 240`, `dexdump rc 0`. Y **también se lee
  del fuente**: el analizador acepta `switch` con claves literales enteras y brazos que terminan en
  `break` o `return`; la caída al siguiente se midió después (§129) y el emisor escribe
  `tableswitch`/`lookupswitch` con el relleno desde el principio del `Code` y destinos de 32 bits desde
  el opcode; el `.class` sale **con el mismo `Code`** que el de javac (el `StackMapTable` llegó en el
  §65) y el dex **byte a byte** el suyo (1432 bytes,
  `TestElSwitchSeEscribeComoJavac`). La elección entre las dos formas es de este emisor (`tableswitch`
  cuando el rango no pasa del doble de los casos): el criterio de javac 21 se sondeó y no es una
  desigualdad sencilla. El banco lleva bucle y `switch`: `total 7|total 9|total 102`, `rc 102`.
- **El `StackMapTable`, y con él la JVM real** (§65): el único oráculo que quedaba sin satisfacer era
  `java -Xverify:all`, porque `d8` acepta un `.class` sin marcos y ART nunca ve un `.class`. Medido con
  `javap -v`: sin ramas no hay atributo; hay marco en cada destino de salto y en la instrucción que sigue
  a un salto incondicional o a un `return`; el `offset_delta` del primero es su pc; con la cabecera de un
  bucle en el pc 0 javac escribe un marco con delta 0; y **`top` gana en la unión** (la vuelta del bucle
  trae un entero al hueco que la entrada ve sin asignar, y la JVM lo acepta: prohíbe usarlo, no que
  llegue). `apkc/jvmframes.go` es un intérprete abstracto sobre el cuerpo **parcheado** que une estados
  (`top` gana; dos referencias distintas → `Object`) y escribe **`full_frame`** siempre, recortando los
  `top` finales —no copia la compresión `same`/`append` de javac porque el verificador compara contenido,
  no forma—; los tipos de campos y métodos salen del pool ya escrito. Exige además que el alto simulado
  no pase del `max_stack`. Oráculos: `TestLosMarcosSonLosDeJavac` decodifica los dos atributos (el nuestro
  y el del fixture de javac) a un estado por pc y exige que digan lo mismo en `while`, las dos formas del
  `switch` y `Cab.f`/`Cab.g` (cabecera en el pc 0, con y sin local previo), y `TestSinRamasNoHayStackMapTable`
  fija la ausencia; el paso 6 del banco ejecuta nuestra `Ver` con el `Arranque` de javac bajo
  `java -Xverify:all` y ahora dice `rc=102 y salida igual a la JVM  ok`. El dex y los apks no cambian
  (el dexer ignora el atributo).
- **Los arreglos, y un `main(String[])` que corre en ART sin javac ni d8** (§66): el `.class` usa
  `newarray`/`anewarray`/`arraylength`/`iaload`/`iastore`/`aaload`/`aastore` y el dex `new-array`
  (0x23, 22c), `array-length` (0x21, 12x), `aget`/`aget-object` (0x44/0x46) y `aput`/`aput-object`
  (0x4b/0x4d), todos 23x con `op|AA` y `BB|CC<<8`. El analizador lee `T[]` en declaraciones y
  parámetros, `new T[n]`, `v[i]` (lectura y destino) y `v.length`; más de una dimensión se rechaza por
  nombre y el inicializador `new T[] {…}` entró después, midido en el §73. El dex de la sonda
  `Arreglos` (diez métodos) es **byte a
  byte** el de javac. Ejecutar destapó dos defectos: **una tabla vacía escribía su desplazamiento en la
  cabecera** (`field_ids_off` tiene que ser 0; ART: `Offset(228) should be zero when size is zero`) y
  **la cuenta pisaba un operando vivo** (`v[i] = i + 1` daba 3 en ART y 5 en la JVM): `d8` usa `/2addr`
  sobre la izquierda, `/2addr` sobre la **derecha** si conmuta (izquierda viva) y la forma de tres
  registros (0x90 suma … 0x94 residuo) si no. También se midió `move-result` entero (`0a00`).
  `TestLaCuentaNoPisaUnOperandoVivo` fija las palabras. Y el banco tiene un quinto camino: las dos
  fuentes compiladas y dexadas solo por este fork (`main(String[])` incluido) corren en `app_process`
  con el mismo texto y `rc` que la JVM (`total 7|total 9|total 102|10`, `rc 102`).
- **`i++` y `--i`, con `iinc` en el `.class`** (§67): medido `iinc` (índice y constante de un byte con
  signo) para el local, `getstatic; iconst_1; iadd; putstatic` para el estático y `aload_0; dup;
  getfield; …; putfield` para el de instancia; el traductor baja `iinc` a `add-int/lit8 vA, vB, #±1`
  (`d800 0001`, `d800 00ff`) y el `dup` del campo desaparece al traducir, así que el dex de nuestra
  `Inc` es **byte a byte** el de javac. El analizador acepta `++`/`--` como tokens (en prefijo, sufijo
  y paso de `for`); como **valor** se midió en §156 y `+=`/`-=` en §67 y §68. El banco usa
  `i++` y un `for` con `j++` en los cinco caminos.
- **`+=`/`-=` y `do-while`** (§68 y §69): javac baja `x += lit` a `iinc` cuando el literal cabe en un
  byte y a la lectura-cuenta-escritura cuando no (`*=`, `/=` y deltas grandes); el analizador reescribe
  el caso del literal al nodo del incremento y compone el resto. El `do-while` es el cuerpo primero y
  la condición **directa** saltando atrás (`if_icmplt 2`), al revés que el `while`; `condicionBranca`
  devuelve la forma que salta al no cumplirse, así que se le pasa la comparación negada. Dos filas de
  la `LineNumberTable` que dijo javac: **no hay fila para el `do`** y la condición lleva la del
  `while`. Los dex de `Mas` y `Doo` salen byte a byte los de javac; el banco lleva `do { k++; }
  while (k < n)` y los cinco caminos dan `total 7|total 9|total 102|10|3`.
- **`break` y `continue`, con su destino medido** (§70): `break` sale al fin del bucle o del switch (el
  switch también apila su fin, para el `break` anidado en un `if` de un brazo); `continue` va a la
  cabecera del `while`, a la **condición** del `do-while` y al **paso** del `for` (medido: `goto 21`
  con el `iinc` del paso). Por eso el `for` tiene nodo propio, `jpara`, con el paso fuera del cuerpo;
  el dex de `Corte` sale byte a byte el de javac. De paso se corrigió que `anonimasDe` no recorría
  `if`/`while`/`switch`: una anónima dentro de un `if` no se compilaba.
- **`try`/`catch` y `throw`, y el defecto de locales que destapó ART** (§71): medido que el rango de la
  exception_table es exclusivo, **excluye un `return`/`goto` final e incluye el `athrow`**, que el
  handler empieza en el `astore` y que `catch_type` lleva el nombre **interno** (no el descriptor). En
  el dex: `try_item` + `encoded_catch_handler_list` (con el relleno de una unidad si el cuerpo es
  impar), `move-exception` 0x0d y `throw` 0x27; `d8` omite el `move-exception` si nadie usa la
  excepción. ART cortó el primer intento con `VerifyError … register v2 has type Undefined`: la fusión
  de `istore` (local = registro del valor) no vale con **dos asignaciones en caminos distintos**, y el
  traductor ahora funde solo la primera escritura de un local que no es argumento desde un temporal y
  suelta `move`/`move-object` (`0110`, `0730`) en el resto. Marcos del handler con la excepción en la
  pila y los locales unidos sobre el rango. El banco lleva `leeSeguro` y los cinco caminos dan
  `total 7|total 9|total 102|10|3|2|4|7|-1`.
- **`private`/`protected` y los `access$NNN` de javac** (§72): los flags de un método son `0x0002` y
  `0x0004`, y un privado de la propia clase se llama con `invokespecial`. Una anónima no toca el
  privado del exterior: javac escribe al final de su `ClassFile` (entre los métodos declarados y el
  `<clinit>`) `access$` + posición del miembro × 100 + sentido (`0` leer o llamar, `2` escribir), con
  posición por orden de **primera creación** compartida entre campos y métodos; la escritura se crea
  antes que la lectura del lado derecho y las anónimas se procesan antes que las anidadas con nombre.
  Cuerpos: `iget`, `aload_0; iload_1; dup_x1; putfield; ireturn` (devuelve el valor, el llamador pone
  el `pop`), `getstatic`, `iload_0; dup; putstatic; ireturn`, `invokespecial`/`invokestatic`; flags
  `0x1008` y una fila de línea con la declaración de la clase. En el dex un privado de instancia es
  método **directo** (si no, `dexdump`: `Direct/virtual method … not in expected list`),
  `invokespecial` es `invoke-direct` y el `dup_x1` no emite nada (las tres entradas comparten registro).
  Destapado ejecutando: el `.class` del accesor escribía `max_locals=0` y la JVM lo rechazaba con
  `Arguments can't fit into locals`. Sonda `Q` (campo y métodos privados tocados desde una anónima):
  JVM `-Xverify:all`, nuestro dex en ART y `d8` sobre nuestras clases dan `3`/`6`; el banco lleva
  `Ver.privados` (devuelve `10`) y los cinco caminos coinciden. Frontera por nombre: una clase anidada
  `private` (constructor sintético y clase marcador) o `protected` con nombre y sin `static` (`this$0`).
- **El inicializador `new T[] {…}`, y una clase llamada `B` que se leía como el primitivo** (§73):
  javac **no** usa `filled-new-array` en el `.class` —es `iconst_N`, `newarray`/`anewarray` y por cada
  elemento `dup`, índice, valor y `iastore`/`aastore`, con el arreglo vivo en la pila—; el emisor
  escribe esa cadena y `d8 --release` la compacta a `filled-new-array` + `move-result-object` al dexar
  (medido sobre la misma sonda). Dos cosas salieron del camino: un **estático de tipo arreglo** se lee
  y escribe con `sget-object`/`sput-object` (`6200`/`6900`), no con `sget`/`sput`, y el nombre interno
  de una clase del paquete por defecto **puede ser una letra de primitivo** —`descriptorOf` devolvía
  `B` tal cual y el dex quedaba con `type_id "B"`, que `dexdump` corta con `Invalid descriptor for
  class_idx`—; por eso `descriptorDeClase` (entradas `Class` del pool) envuelve siempre salvo `L`/`[`.
  Sonda `B` (campo estático con inicializador, suma sobre `new int[] {1,2,3}` y `.length` de un
  `String[]`): JVM `-Xverify:all`, nuestro dex en ART (`dexdump rc 0`) y el dex de `d8` sobre nuestras
  clases dan `6`/`9`/`2`; el banco lleva `Ver.inicial` y los cinco caminos coinciden.
- **El `long` en el `.class`, medido hasta el último hueco** (§74): dos huecos de local y **dos palabras
  de pila** (con `max_stack` contado por elementos la JVM corta con `Operand stack overflow` en un
  `<clinit>` que empieza con `ldc2_w`), la entrada `Long` del pool reserva su segunda posición
  (`agregarDos`), `1L`/`0L` salen como `lconst_1`/`lconst_0` y todo lo demás por `ldc2_w` incluso `2L`,
  y el ensanchado va **en el sitio del operando** (`n + m` largo es `iload_0; i2l; lload_1; ladd`), lo
  que obligó a saber el tipo de los dos lados antes de escribirlos (`tipoPrevisto`). Los marcos ponen
  `ITEM_Long` una sola vez por variable y la segunda mitad no se escribe. Nuestro `L` sale con el mismo
  `Code`, `max_stack` y `max_locals` que el de javac y la JVM lo ejecuta (`306`/`8`). **Y el dex también**:
  `const-wide/16` 0x16, `const-wide/32` 0x17 y `const-wide` 0x18, `lload`/`lstore` como `move-wide` 0x04 con
  **par de registros**, la familia 23x `0x9b..0x9f` y `/2addr` `0xbb..0xbf` con la misma regla de viveza del
  entero, `int-to-long` 0x81 / `long-to-int` 0x84, `iget-wide` 0x53 / `iput-wide` 0x5a / `sget-wide` 0x61 /
  `sput-wide` 0x68, `return-wide` 0x10 con `move-result-wide` 0x0b, y los argumentos largos que valen dos
  registros (`(JJ)J` sale `registers=6, ins=4`). Nuestro dex sobre nuestras clases es **byte a byte** el
  mismo que sobre las de javac (1104 bytes, `cmp` mudo) y ART lo ejecuta: `306` y `8`. Tres defectos salieron
  al ejecutar: el `encoded_value` de un `static long` debe anunciar `valueLong` con 8 bytes, el
  `parameters_count` del `debug_info_item` va por **parámetros declarados** y no por palabras, y una clase
  llamada `L` chocaba con el `L` de un descriptor. `double` no lo arma ni el léxico (`1.0`); el `lcmp` y las
  comparaciones de NaN entraron en el §81 y `dup2`/`dup2_x1`/`pop2` en el §83; siguen sin medir los arreglos de
  largos y el `ConstantValue` de un `static final long`.
- **El `finally` y los dos `catch`, con la copia en cada camino** (§75): javac no escribe subrutina —copia el
  bloque al pie de cada camino que puede caer (el normal y el de cada `catch`) y añade un último manejador
  `any` que guarda la excepción en un local, copia el bloque y hace `aload`+`athrow`—. Las filas de la tabla
  salen en ese orden (tipos del cuerpo, `any` del cuerpo, `any` de cada cuerpo del `catch`), y dos rangos que
  van al mismo manejador con el mismo tipo **se mezclan** (`Fin3.soloLanzaConCatch` protege `0..11`). Cada
  `catch` declara su excepción **en el mismo hueco** y el temporal del `any` va en el **más alto que vio el
  método** (`astore_1` los dos brazos de `multi`, `astore_3` el `any` de un `try` anidado). Las filas de
  línea: la copia lleva la línea de la primera sentencia del `finally` y el `goto`/re-lanza que la sigue, la de
  su llave; la entrada del `any` se anota con la línea de la sentencia, no con la del `catch`. Sin `finally`,
  el `goto` del `try/catch` lleva la línea de la llave que cierra el último `catch` (regla que faltaba del
  §71). Un `finally` que lanza no deja `goto`, y en un `void` javac tampoco escribe el `return` implícito; un
  `finally` vacío se suelta entero. En el dex no hizo falta escribir nada: `armaTries` ya agrupaba por rango
  y ya ponía el `catch_all` con el tamaño negativo. El dex de la sonda (siete métodos) sale **byte a byte** el
  de javac (1452) y el banco lleva `finalmente(5)` y `finalmente(0)`: los cinco caminos y la JVM con nuestra
  clase dan `…|306|22|7` con `rc 102`. Frontera por nombre: el valor pendiente de un `return`/`break`/`continue`
  que sale de un `try` con `finally` (medido en `Fin2`, escrito en el §76), el `throw` como última sentencia del cuerpo con
  `finally` (el rango de javac se pasa a su propio manejador) y `catch (A | B e)`.
- **El `float` y el `double` en el `.class`** (§77): la frontera era el **léxico** —partía `2.5` en `2`, `.` y
  `5`—, no el emisor. Los *tags* del pool se midieron en los bytes de la sonda (`FyD.class`): `Float` es **tag 4**
  con cuatro bytes y **una** posición; `Double` **tag 6** con ocho y **dos** (la `Long` del §74 es 5). Un
  `float` ocupa un hueco y una palabra (`resta(float a, float b)` es `fload_0; fload_1`), el `double` dos de cada
  (`suma` es `dload_0; dload_2`): el `esAncho` del §74 contaba `F` como ancho y estaba mal. Cuentas
  `fadd` 0x62..`frem` 0x72 y `dadd` 0x63..`drem` 0x73; la conversión va **en el sitio del operando** (`por` es
  `fload_0; f2d; dload_1; dmul`, `divide(double,int)` es `dload_0; iload_2; i2d; ddiv`) con la promoción
  doble > flotante > largo > entero, así que `tipoPrevisto` devuelve el tipo promocionado. `0.0f` es
  `fconst_0`, `1.0` es `dconst_1`, lo demás por pool (`ldc` / `ldc2_w`) y `-2.5` se pliega en la constante;
  `freturn` 0xae, `dreturn` 0xaf; la rejilla de conversiones es `i2f` 0x86, `i2d` 0x87, `l2f` 0x89, `l2d` 0x8a,
  `f2i` 0x8b, `f2l` 0x8c, `f2d` 0x8d, `d2i` 0x8e, `d2l` 0x8f, `d2f` 0x90 y un cast numérico **no** es
  `checkcast`. Marcos: `ITEM_Float` 2, `ITEM_Double` 3, una entrada por los dos huecos. Los trece métodos de la
  sonda salen con las mismas instrucciones, `max_stack`, huecos y filas de línea que `javac --release 8`, y
  **nuestra clase corre en la JVM con `-Xverify:all`** dando el mismo texto que la de javac (`36.39159` y
  `1.5|2.5`, `rc 0`). Frontera por nombre entonces: el traductor se paraba en `dload_0` (las formas de dalvik
  entraron midiendo `d8` en el §80),
  `faload`/`fastore`, las comparaciones sobre flotantes o dobles, `i2b`/`i2c`/`i2s` y el exponente con
  signo. La prueba del caminante cambió de byte (0x6a ya es `fmul`; es 0x94, `lcmp`).
- **El punto flotante en el dex, medido con `d8` como oráculo sin aparato** (§80): sin `rish` no hay
  `dexdump`, pero `d8 --debug` escribe el dex y `readDex` corta las palabras sin interpretarlas. Fijado:
  **`instance-of` 0x20** (en el §79), conversiones = la rejilla del `.class` menos cuatro (`int-to-double`
  0x83, `float-to-double` 0x89, `double-to-int` 0x8A, `double-to-float` 0x8C, ancladas en `int-to-long` 0x81
  y `long-to-int` 0x84 del §74), `/2addr` de `float` 0xC6..0xCA y de `double` 0xCB..0xCF (cinco posiciones
  cada bloque, porque no hay bit a bit sobre flotantes), `0.0f` es `const/4 v0,#0`, `1.0` y `-2.5` caben en
  **`const-wide/high16` 0x19** (dos unidades) y `3.14159` va en `const-wide` 0x18. El `float` usa las formas
  de una palabra (`sget`/`iget`/`move`/`return`) y el `double` las anchas del §74. Con eso el dex de `FyD`
  (trece métodos) sale **byte a byte** igual escrito sobre nuestras clases que sobre las de javac. Quedan
  rechazadas con nombre: la forma de **tres registros** de una cuenta ancha de flotante (ninguna sonda la
  escribió), `faload`/`fastore`, `aget-wide`/`aput-wide`, `l2f`/`l2d`/`f2l`/`d2l` (inferidas del mismo paso,
  sin sonda). La comprobación en ART llegó en el §82 (con `sudo` en vez de `rish`): el banco ejecuta `flotantes`
  y `dobleCon` por los cinco caminos.
- **El banco en ART después del reset, y los tres defectos que solo ve el aparato** (§82): el aparato se alcanza
  con `sudo` (`banco.sh` elige `rish` o `sudo` con `enAparato`) y la sonda del banco ya lleva `float`, `double`,
  dos `instanceof` y un `return-wide` leído por `println(D)V`; los cinco caminos dan `…|101|8|3.0` con `rc 102`.
  Los tres defectos, invisibles para `d8` y para la identidad byte a byte: (1) el `encoded_value` de un estático
  `double`/`float` sin `ConstantValue` salía `valueNull` y ART cortaba con `unexpected static field initial value
  type: 'L' vs 'D'` — ahora lleva el cero del tipo (`valueDouble|7<<5`, `valueFloat|3<<5`) y la constante real
  cuando el `.class` trae `ConstantValue`; (2) `collectCode` no seguía `instanceof` ni `checkcast`, así que la
  clase de un `instanceof CharSequence` que no se nombraba en otro sitio faltaba de `type_ids` y la instrucción
  salía `instance-of v5, v4, I` (`ART: instance-of on unexpected class Integer`) — ahora se internan y `typeIdxDe`
  rechaza con nombre cualquier tipo ausente en las cuatro instrucciones que lo llevan; (3) el reparto de pares
  anchos agotaba el marco (`it needs more wide temporaries…` y luego `register v16 does not fit a four-bit
  format`) — `tomaPar` busca el par consecutivo **más bajo** de la bolsa, la pasada de medida no tiene techo y la
  base se busca por **punto fijo**. De paso entraron `lload` 0x16 y `lstore` 0x37 (forma indexada, la que javac
  escribe con el local > 3). Tests: `javaemisor_ancho_test.go` (cuatro) y `TestRechazaLoQueNoEstaMedido` con
  `techo: true`.
- **Las comparaciones anchas, del fuente y del dex** (§81): javac mantiene la inversión del §52 y emite el
  `cmp` con el sufijo que pide la relación —`…l` para `>`, `>=`, `==`, `!=` y `…g` para `<`, `<=`, la regla
  de NaN del JVMS 2.9— dejando un entero que consume la branquia de siempre; el literal cero **no** se
  ahorra en las anchas (`if (x > 0L)` es `lload_0; lconst_0; lcmp; ifle`). En el dex son el bloque 0x2d..0x31
  en 23x (`fcmpl` 0x2d, `fcmpg` 0x2e, `dcmpl` 0x2f, `dcmpg` 0x30, `lcmp` 0x31) con la `if-*z` encima. El
  emisor promociona los dos lados con `expA` y el traductor pide un temporal para el resultado (las dos
  parejas pueden seguir vivas por un `dup`). La sonda `Ram` (ocho métodos) sale con el mismo `Code` que
  javac y su dex byte a byte el suyo (1192 bytes); ejecutado en ART por el camino «todo nuestro» da
  `1 2 1 2 …` como la JVM, y el banco lleva `Ver.compara(2)` (6). `javaemisor_compara_test.go` (dos) fija el
  par `cmp`+branquia de cada método.
- **El reparto de temporales se reintenta** (§82): la base se mide con una conjetura holgada y se escribe con
  la base = pico; si esa pasada pide más (visto con `Ver.compara`), la conjetura sube por encima del pico
  pedido y se repite el par entero. `esPresupuesto` distingue el fallo de marco (se reintenta) de un opcode o
  un tipo sin medir (se devuelve), y la conjetura crece en cada vuelta, así que el bucle termina.
- **Los campos anchos privados y su `access$`** (§83): javac baja `largo = largo + 1` en una anónima a
  `access$000` (leer: `getfield` + `lreturn`) y `access$002` (escribir: `aload_0; lload_1; dup2_x1; putfield;
  lreturn`), y el llamador tira el valor con `pop2`; el estático ancho usa `dup2`. En el dex, `dup2_x1` y el
  `dup2` **no emiten nada** (las entradas comparten registros) y el `pop2` se absorbe con la llamada, igual que
  el `pop` del §21; el `iput-wide` 0x5a ya estaba. Cuatro defectos salieron al ejecutarlo: `max_locals` del
  accesor contaba argumentos y no **huecos** (`(LD;J)J` pide 3 y quedaba 2, con `aload_0` en v-1), el número
  del `access$` se contaba en todo el proyecto y no por exterior (`D`+`E` daban `access$200` en la segunda), el
  `prof` del accesor no descontaba las dos palabras del `return` ancho, y la ordenación de `proto_ids` usaba el
  shorty: ART pide la **lista de parámetros por `type_idx`** y cortaba con `Out-of-order proto_id arguments`
  (`(LD;J)J` va antes que `(LF;)J` aunque sus shortys sean «JLJ» y «JL»). Ejecutado por los cinco caminos del
  banco (`anchoPrivado` = 7) y por la JVM con nuestra clase (`-Xverify:all`). Tests:
  `javaemisor_privada_ancha_test.go` (dos) y `dexprotos_test.go`.
- **Los arreglos de `long`, `float` y `double`** (§84): en el `.class` son `laload` 0x2f / `faload` 0x30 /
  `daload` 0x31 y `lastore` 0x50 / `fastore` 0x51 / `dastore` 0x52; en el dex, `aget-wide` **0x45** y
  `aput-wide` **0x4c** para los anchos y `aget`/`aput` para el `float`, con el par como destino/valor.
  Implementados caminante, marcos, traductor y emisor (`new T[n]`, `v[i]`, `v[i] = x`, `new T[] {…}`), y el
  camino «todo nuestro» ejecuta en ART `7 9 3 7 5 9`, como la JVM. **Defecto que solo vio ART**: la pila
  guarda solo el registro bajo de un par, así que la mitad alta se liberaba con el par vivo y `tomaPar`
  creaba pares solapados (`wide register v7 has type Double (Low Half)`); se cerró con `altos` (mitad alta
  protegida), `sueltaPar` que espera a que el par muera y `ocupado` en `toma`/`tomaPar`. Las tres cosas que
  quedaron pendientes entonces están cerradas: el plegado del literal promocionado y el `baja(3)` del
  inicializador ancho en el §85, el marco por encima de v15 y las formas `/from16` en el §86, con el test de
  la sonda (`javaemisor_arreglos_anchos_test.go`, `.class` y dex de 1496 bytes byte a byte) y el caso
  `arreglosAnchos(2)` en el banco.
- **El `instanceof` y el oráculo de `d8` sin aparato** (§79): en el `.class` es `aload_0; instanceof #7; 4: ifeq 9`
  —el índice ocupa **dos bytes** (0xc1) y la condición va **sin invertir**, al revés que las seis comparaciones
  del §52—, consume la referencia y deja un entero (el alto de pila no cambia, el marco del `else` es `same`).
  En el dex, **`instance-of` es 0x20 en formato 22c**: medido sobre el fichero que escribe `d8 --debug` y
  decodificando sus palabras con el lector `readDex` (el oráculo no comparte código con el traductor: solo
  corta el `code_item`), porque sin `rish` no hay `dexdump`. `Ins2.f(Object a, Object b)` con
  `if (b instanceof CharSequence)` sale `4128 2` = `instance-of v0, v1, type@2` ✓, lo que fija el orden de los
  nibbles y obliga a pedir un **temporal** para el destino (la referencia probada puede seguir viva). Los cinco
  métodos de `Ins` salen iguales que javac (instrucciones, `max_stack`, huecos, filas de línea), el dex que
  escribimos sobre nuestras clases es **byte a byte** el de sobre las de javac, y la JVM con `-Xverify:all`
  ejecuta nuestra clase con el mismo texto: `1|0|2|3|2|cadena|5`. La comprobación en ART llegó en el §82 (con
  el banco por `sudo`): `instance-of` corre y da el resultado esperado, y de paso destapó que la clase del
  `instanceof` no se internaba; `x instanceof T[]` y la forma negada siguen sin medirse.
- **El valor pendiente: un `return` o un `break` que cruza el `finally`** (§76): el cuerpo deja de ser un rango
  único —cada salida abrupta **cierra un trozo** cuyo fin es el pc justo detrás del `istore` que guarda el valor, y
  el trozo siguiente empieza **después** de la copia, del `iload` y del `return` (o del `goto` del `break`): medido
  en `Fin5.rama` (`0..6 → 23 any` y `12..16 → 23 any`), `Fin5.breakConFinally` (`6..11` y `18..22`) y
  `Fin6.ramaVoid` (`0..4` y `10..14`), donde la copia y el `return` intermedios quedan **sin proteger** (si no, el
  `finally` correría dos veces). El valor espera en un hueco sin nombre; un `return;` de `void` no usa hueco y
  escribe la copia antes de marcar la línea de la sentencia. El `goto` de un `break` que cruza lleva la línea del
  `break`, no la de la llave. Rechazados por nombre, con la forma medida: el `continue` que sale, un
  `return`/`break` que cruza **otro `try` anidado** (`Fin6.anidado` solapa rangos `0..6` y `0..11`, y en el dex los
  `try_item` no pueden solaparse), uno dentro del propio `finally`, el cuerpo que no deja nada protegido (javac
  escribe el manejador **muerto** y la tabla sin filas: `Fin6.soloVoid`) y el cuerpo que sale por dos trozos con
  `catch`. En el dex no se tocó nada: `armaTries` agrupa por `(inicio, fin)` y cada grupo lleva su lista. El dex de
  la sonda ampliada (doce métodos) sale **byte a byte** el de javac (2052) y el banco lleva `salidaPendiente(5)` y
  `salidaPendiente(0)`: los cinco caminos y la JVM con nuestra clase dan `…|22|7|10|101` con `rc 102`.
- **El hecho 2 está cerrado sobre el artefacto del navegador** (§55): instalado `pestanera-contador.apk` (el que
  escribe chromium, 10095 bytes; 10169 desde el §56) → `pm install -r` `Success`, `am start -W -S` `Status: ok` / `COLD` /
  `TotalTime: 316`, y dos `input tap` sobre el `com.myapp:id/pulsar` dejan `content-desc="pulsos 2"`; con cuatro,
  `"muchos 4"`. Es decir: corren las dos ramas del `if`, la suma sobre el campo de instancia capturado, el
  estático del exterior, la concatenación de `StringBuilder`, la llamada virtual y el `Toast` (capas
  `Toast#…` en `SurfaceFlinger`), con `FATAL EXCEPTION` **0 veces**. Desde el §59 el `encoded_value` de las
  cadenas, los tipos, los métodos y los arreglos también está medido y emitido: lo único que sigue sin
  medirse es la troceadura de `Signature`.
- **`apkc build --linker go --compiler go` no levanta ningún proceso** (párrafo 44): recursos en Go, Java en
  Go, dex en Go, empaquetado y firma en Go. Nativo en frío: 255 ms y `build/app.apk` de 9868 bytes, que
  `apksigner` (v1 y v2), `zipalign -c -p 4`, `aapt2 dump badging`, `aapt2 dump resources` y `zipcheck.py`
  aprueban. Dentro del hospedador con forma de navegador sale el mismo apk: **cada entrada con los mismos
  bytes** (manifiesto, `classes.dex`, `resources.arsc`, el layout y hasta `META-INF/MANIFEST.MF`). El apk
  **no es reproducible byte a byte** -dos builds nativos seguidos difieren en 301 bytes porque la hora que
  guarda el zip entra en la firma-, así que la comprobación que se escribe es entrada por entrada.
- **`apkc compile`: Java en Go** (rama `web`, párrafos 40 a 43). El analizador (`apkc/javafuente.go`) lee el
  subconjunto que necesita la página; el emisor (`apkc/javaemisor.go`) escribe el `.class` (versión 52):
  resuelve los nombres contra el `android.jar` leyendo solo las entradas que el fuente nombra, dobla las
  constantes `static final int` como javac, sintetiza el `<init>`, escribe `SourceFile`, `InnerClasses`,
  `EnclosingMethod` y `MethodParameters`, y baja una clase anonima a su campo `this$0` con el constructor que
  la captura. `apkc/compilar.go` lo expone como comando, en la lista de los que **no** sondean el SDK.
  **El oraculo es doble y paso en los dos binarios**: `javap -c -p` sobre nuestras seis clases imprime las
  mismas lineas que sobre las de javac 21 (solo difieren los numeros de pool), y `apkc dex` sobre las unas da
  **el mismo fichero byte a byte** que sobre las otras: 2696 = 2696, `cmp` mudo. Dentro del hospedador con
  forma de navegador, con el jar montado en `/sdk/android.jar`, `compile` tarda 1,16 s y sus seis ficheros son
  idénticos a los del binario nativo (§43). Suite actual: **336 PASS + 2 SKIP** nativa (342 con subpruebas) y
  **240 PASS + 98 SKIP** en el hospedador (252 con subpruebas): los tests del traductor (branquias incluidas)
  pasan dentro; los del emisor se saltan si el hospedador no lleva `android.jar` montado. El portero
  rechaza con nombre lo no medido: anónima sobre una clase o dentro de otra o en un método `static`,
  una condición que sea un booleano suelto y anotaciones que no sean `@Override` (el `long`
  entero —`.class` y dex— está desde el párrafo 74; el `float` y el `double` en el `.class` (77), en el dex
  (80), en las comparaciones (81) y en los arreglos (84); el plegado del literal promocionado y los
  inicializadores anchos son del 85, el marco por encima de v15 con las formas `/from16` del 86, el
  `char` —léxico, `caload`/`castore`, `i2c`, `aget-char`/`aput-char` y `sget-char`/`sput-char`— del 87,
  el literal `X.class` con `const-class` 0x1c y la igualdad de referencias con `if_acmp*` del 89, las
  llamadas de más de cinco palabras con `invoke-*/range` del 90, los constructores propios con
  `super`/`this`, sus inicializadores y los dos `code_item` de una sobrecarga del 91, `throws`,
  interfaces propias, abstractos e `invokeinterface` del 92, el PNG de `drawable`/`mipmap` del 93,
  `values-xx` del 94, `string-array`/`integer-array`/`plurals` del 96, `menu`/`xml`/`raw` del 97, la
  anónima en `static` y la captura de locales del 99 y 100, `Signature` del 101, el `Manifest.java` de
  `<permission>` del 102, `layout-land`/`drawable-hdpi` del 103, `fraction` del 105, `attr`/`styleable`
  del 106, `values-es-rMX` del 107, la firma v3 del 108, las lambdas y referencias del 110 al 115, la
  concatenación dinámica del 116, el keystore de release de la pestaña del 117, la firma JAR del
  `.aab` del 118, la firma v4 del 119, la rotación v3.1 con linaje del 121, las claves EC del 123,
  el `minSdk` del firmante v3 del 124, la v1 SHA-1 del 126, el `.aab` ensamblado en Go del 128,
  la caída del `switch` del 129, el `ConstantValue` ancho y la cuenta 23x del 130, el
  `format="enum"`/`"flags"` del 135, el
  `instanceof` de arreglos del 131, el multi-catch y el `continue` del 132 y las corridas en ART
  del 134, los dos fallos que destapó instalar la app del 136; el `finally` anidado sigue fuera (133)).
- **Dos trampas del hospedador con el jar**: `os.Stat` de un fichero montado responde que no existe mientras
  abrirlo funciona (los tests localizan el jar abriendolo, con `sync.Once` para no releer 26 MB, y
  `fuentesJava` lee el fichero en vez de preguntarle al Stat), y el orden
  de argumentos de `navegador-sim.js` es `--montar`/`--exportar` primero, despues el `.wasm` y despues la
  orden.
- Una apk mínima no se puede firmar en el cliente sin `R`: las 4 clases `R*` del recuento las genera
  `aapt2`, así que **2G y 3 van atadas** aunque se midan por separado.
- **Los tres mundos del editor y el cierre de la cola (§176-§184)**: la página tiene tres pieles
  seleccionables (Taller, Terminal y Azul) con firma propia en el riel y en la pestaña activa; el
  veredicto FIX de la revisión se aplicó y el detector deja 0 warnings. Entraron la instalación PWA,
  el idioma español/inglés, el panel de atajos y Trusted Types con CSP aplicado —los sumideros de
  `Worker` y `URL` solo aparecieron al probar el sitio empaquetado (§183)—. El subconjunto Java sumó
  `switch` de String, `var`, `enum`, `try-with-resources` (sin `addSuppressed`), anidadas con nombre y
  anotaciones con elementos (§179); los recursos sumaron `small`/`large`/`xlarge` y `-vN`, con
  `screenLayout` corregido a +28 (§180); el fuzzing diferencial de 20 casos pasa contra javac y d8
  (§182). El sitio quedó publicado y verificado 10/10 en el host real (§184). Fronteras escritas,
  no cerradas: ART en CI (§178) y linaje/SourceStamp en `verify` (§181).
- **Seis worktrees, una integración y dos agentes caídos (§185-§190)**: el linaje y SourceStamp
  dejaron de ser frontera (§185); los calificadores `uiMode`, touchscreen, teclado y navegación
  corrigen el offset de uiMode a +29 (§186); el `.aab` se ensambla en Go desde el arsc del enlazador,
  sin bundletool (§187); la pestaña gana `check` en vivo, tres plantillas, paleta y contraseñas
  redactadas (§188); el gate de CI añade ART y Safari informativos, bench medible y auditoría de
  seguridad, y cierra el falso verde del job WebKit (§189). De las seis piezas Java pedidas solo se
  conservaron `i2b`/`i2s` y el `ConstantValue` ancho: `addSuppressed`, la anidada privada desde fuera
  y la resolución de sobrecargas ampliada siguen pendientes, y la anónima dentro de anónima se revirtió
  porque su emisión no era la de javac. El gate integrado está en verde con 85 comprobaciones de
  pestaña y las cuatro plantillas verificadas (§190).
- **Cierre de las cuatro fronteras Java y ART en aparato (§192-§193)**: la tableta Blackview MEGA 3
  ejecutó los tres dex con `app_process64` y `dexdump`, con rc y salida idénticos a la JVM, sin
  emulador (§192). En el compilador se cerraron `try-with-resources` con `addSuppressed`, la anidada
  privada instanciada desde fuera, boxing/ensanchamiento/arreglos en sobrecargas y la anónima dentro
  de anónima, todas byte a byte contra javac 17; los varargs quedaron como frontera en §193 y se cerraron en §199. El
  gate integrado sigue en verde con 85 comprobaciones de pestaña.
- **Deuda abierta (§194), con dos puntos cerrados en §199**: varargs en sobrecargas y
  `try-with-resources` con varios recursos y `addSuppressed` ya están medidos y cerrados, igual que
  el diagnóstico/paleta versionado (§197) y el host a 10/10 (§196 y §198). Siguen abiertos los jobs
  `art`/`safari` informativos, un hallazgo del informe de seguridad sin prueba versionada
  (`wasm_exec.js`, §198) y un advisory del detector (contraste calculado; §197). Lo demás no se
  cuenta como cerrado.
- **Punto de entrada, en su día (§198)**: gate en verde con 87 comprobaciones de pestaña, sitio local y
  host real 10/10 por HTTP/2, hash del gz publicado verificado y submódulo alineado. Sirve por sus
  comandos de reproducción, no por sus cifras: el punto de entrada vigente es el recorrido de arriba
  y §202. Sigue mandando §194 (deuda) y el inventario de la Fase 5 de `docs/plan.md`.
- **Vista previa del APK: fases 0-4 cerradas (§201)** (`docs/plan-vista-previa.md`): `apkc preview`
  lee un apk ya construido y devuelve el modelo de su primera pantalla —661 bytes sin ejecutar, 897
  con el intérprete, 3 nodos en la plantilla Contador—, el intérprete corre `onCreate` y una
  interacción (43 pasos, `textoDinamico: "Pulsos: 1"` sobre `id/total`) y rechaza por su nombre un
  dex con el payload de `packed-switch` truncado, y `studio/` pinta el modelo en una tercera vista
  con canvas de solo lectura, vista dividida en el editor, modo «Vista previa» que dibuja el layout
  editado sin enseñar código XML y modo «Emulador» con tres secciones independientes (Pulsar,
  Registro, Consola). El editor de layout permite añadir y arrastrar nodos, editar sus propiedades
  y configurar la raíz; el emulador acepta clics reales tanto del patrón anónimo como de
  `android:onClick` en el XML (§203). Gate en verde con 184 comprobaciones de pestaña sobre el árbol
  reconciliado (105 al cerrar §201, 170 al cerrar §202). El wasm crece +73 884
  B por el lector y +365 037 B por el intérprete. Fronteras: aproximación declarada, sin `gravity`
  fino, imágenes ni tema, ids del framework como `@0x01030042`, e intérprete sin JNI, `.so`,
  multidex ni excepciones. Nada de WineDroid (GPL): es código propio MIT.
- **El intérprete de `preview` se queda sin avisos y el modelo se acerca a la captura del cell
  (§289, §290 y §293)**: dos stubs en `apkc/previewinterprete.go` —`checkSelfPermission` devuelve
  `int32(0)` (`PERMISSION_GRANTED`) e `invalidate` el cero de `V` sin redibujar, porque
  `pintaVistasPropias` (`apkc-emulador/previewdibujo.go:102-127`) corre el `onDraw` una sola vez con una
  instancia nueva— bajan de 1 a 0 los avisos en `chatbt` y `lienzo`, sin mover las cinco capturas
  (`Bluetooth listo - 0 vinculos - 2 mensajes`) ni las 17 operaciones (`fotograma 0`, `toques 0`).
  `--locale es` lee `values-es` y `--locale es-MX` prefiere `values-es-rMX`: `id/saludo` dice `Hola!`
  con flag y `Hello!` sin él, y el contador, sin bloque `es`, cae a la base; solo cambian valores, no
  ids, rutas ni drawables. La captura real a 213 dpi (relleno gris ≈90×40 dp, área blanca 480×776 px)
  destapó que agrandar el botón a 88 dp desplazaba su centro 12 dp: `modeloConMinimos` lo restituye
  (el botón queda en (-12, 28, 88, 40)), con `ALTO_BOTON_DP=40`, `RADIO_BOTON_DP=4`, `clip(marcoRect)`
  para que el quinto botón de `notas` no pinte sobre el editor y el panel como dueño único de
  `#vista-previa`. Frontera: modelo aproximado (sin barra de estado, tema claro), CDP sobre
  `apkc.wasm` local. El selector de idioma de la app en la pestaña quedó cerrado en §326: el control relanza `apkc preview` con `--locale`, el worker transporta ese valor a la sesión en `APKC_SESION_LOCALE` al crear la instancia y la sesión lo conserva en las órdenes sin bandera —la herencia y su falsificación las comprueba el test Go `TestLaSesionHeredaElLocaleDelEntorno`—, y `e2e.sh` falla con `pestaña omitida: falta APKC_WASM` en vez de omitirla.
- **Las diez plantillas compilan y se emulan dentro del gate (§291 y §292)**: `buildProject` de
  `studio/app.js` siembra `hola`, `contador`, `ciclo`, `menu`, `traducido`, `lienzo`, `notas`,
  `chatbt`, `tareas` y `cronometro`, y las diez pasan por `apkc build --linker go --compiler go` y
  `apkc preview` sin `error`, con huellas de `Hello World!` y `Pulsos: 1` a `cuantas:1`,
  `yo: hola`/`eco: hola` y `00:01.00`. Cuatro no salían tal cual —huecos 2 en `chatbt` y `notas`, 3
  en `tareas`, y `lienzo` sin layout para `preview`— y las cinco nuevas no estaban en `e2e.sh`;
  los contratos de emulación los fijaron commits del submódulo (`096aee7` … `b5ff4d9`). Los
  commits `5cfb5b5` y `fb69a51` ampliaron el bucle 0b y añadieron el bloque 0d: el gate siembra,
  compila y emula cada plantilla, `fixture_fresco` recompila si `app.js` es más nuevo que el APK y el
  bloque 0d exige dimensiones positivas, nodos y pasos > 0 y ausencia de `error`. Frontera: `preview`
  es un modelo aproximado, la comprobación es del guion de gate y no de la página en chromium (CDP en
  §293), sin empujar el submódulo ni publicar.
- **Dependencias pasa a vista de primer nivel sobre WISP (§294)**: el commit `3f2b0e9` del submódulo
  saca la sección del panel inferior de Compilar y la deja como `<section id="deps">` hermana de las
  demás, con dos botones `data-vista=deps` y el nombre `deps: "Dependencias"`; la prueba falsifica que
  no quede `data-panel="deps"` ni `mostrarPanel("deps")`, sin ids duplicados y con `sw.js` intacto, y
  en CDP las pestañas salen `["Inicio","Editor","Pantalla","Dependencias"]`. Al resolver,
  `asegurarDecision()` → `resolverPorWisp()` (`studio/deps.js:512-522`) cae al índice local de
  coordenadas si el núcleo WISP no está en la compilación y falla cerrado antes de abrir un socket:
  la falsificación mide `sockets:0, llamadas:0` y el gate de red sigue sin abrir websockets ajenos al
  origen. Frontera: WISP se mide con núcleo simulado en node y con el núcleo incrustado en CDP, nunca
  contra un relay real; sin push del submódulo ni publicación.
- **Hot swap del contador, pendiente (superdado por el bullet siguiente, `677af8e`)**: el `40` no se reproduce; nativo y CDP dan
  `4 -> swap -> 4 -> clic -> 9`. La firma automática sí apunta a la clase exterior, pero derivar
  `MainActivity$1` sigue **pendiente** (plan escrito, sin implementar). No se cuenta como cerrado.
- **Hot swap del contador, sobre §295**: lo que no se reproduce sigue siendo el `40` —es un reporte
  del usuario, sin comando que lo reproduzca y por eso no se registra como medido—; nativo y CDP dan
  `4 → swap → 4 → clic → 9`, y en CDP salen `navegador: todo en orden` y el timeline
  `["Pulsos: 0","1","2","3","4","4","9"]`. La firma automática ya deriva `MainActivity$1.onClick`
  (commit del submódulo `677af8e`), así que lo que el bullet anterior dejaba pendiente quedó
  corregido; el `40` sigue sin contarse como cerrado.
- **Puente `apkcWisp/1` en wasm y proxy página-worker (§295)**: el commit `f841220` pone el global
  `apkcWisp` en el wasm (`apkc/puente_wisp_js.go`, con opt-in y CAs fijadas); el proxy
  `wisp-puente.js` (`d02b2da`) se activa solo con el contrato `apkc-wisp/1`; la validación de la
  respuesta del núcleo (`de92a63`, `wisp.js:294-323`) rechaza cuatro falsificaciones y la forma de
  relay (`2146846`) rechaza tres casos sin dejar de pasar los seis relays del JSON. En CDP el puente
  informa `nucleoDisponible:true` y desaparece el mensaje de que el núcleo no está disponible.
- **Gates del puente (§295)**: `tools/entorno.sh wasm` en verde; la sonda con `apkc-wisp/2` y el relay
  ajeno quedan rechazados con `websockets=0` (log de QA), y el gate de la página da 29/29 `ok` con
  `sockets:0, llamadas:0` sin núcleo (`node prueba-wisp-gates.mjs`). Frontera: gate final, CI y
  publicación quedan fuera; el relay real solo se probó con núcleo simulado, nunca contra un relay
  externo.
- **Arreglo del AXML de los `EditText` (`da9c7de`)**: `apkc/axmlwriter.go` reserva una celda `""` al
  final del pool cuando un atributo `tipoCadena` viene vacío, para que `w.idx("")` apunte a una
  cadena vacía de verdad; antes el `android:text=""` caía en la posición 0 del pool, que en un layout
  es `orientation`, y la siembra del emulador tomaba ese texto prestado, sin mover el orden medido
  del resto del pool. Dos pruebas nuevas (`TestElTextoVacioDelEditText` y
  `TestLosDosEditTextConservanSuIdRef`) reproducen dos `EditText` con idRefs distintos
  (`0x7f010000` y `0x7f010002`) y un `Button` con `@string` «Enviar» de guarda: la siembra deja solo
  el texto del botón, cada idRef publica su texto y dos escrituras llegan a dos capturas distintas.
  Frontera: `e2e.sh` sigue **en verificación** (`docs/plan.md:60`): el gate autorizado sobre el árbol final dio `e2e: 1 problemas` (`FALLO: la pestaña con apkc.wasm`, `253 comprobaciones bien, 3 mal`, sin `TypeError` en el log del gate; §299); dos ejecuciones focales consecutivas del builder del WISP dejaron el 12c en verde con `256 comprobaciones bien, 0 mal`, rc=0, pero el gate completo no se ha repetido. Logs: `~/.cache/apkc-web/tmp/pestana-focal-final.log` y `~/.cache/apkc-web/tmp/pestana-focal-final2.log`.
- §298: puente `wisp-get` de reposo, lienzo con coordenadas y colores reales, pista del `EditText` en `notas` y descripciones de las diez plantillas; suite Go completa pendiente, sin gate final, CI ni publicación.
- §299: el wasm vuelve a compilar (`cff8013` quita el `"net"` huérfano de `apkc/puente_wisp_js.go`; `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build` sin salida, rc 0), la suite Go completa da `ok github.com/ajinasokan/apkc 184.017s` con `tcr -c 3 -m 2G -r 200M` (el guardia por defecto mató el primer intento con 137), el corredor queda centralizado en `tools/entorno.sh` con `tools/correr.sh` (`GUARDIA_MB=300`, `LD_LIBRARY_PATH=…/shimlib`, falsificación WISP rechazada) y 297 `§` se reparten en 14 ficheros con `docs/evidencia.md` como índice. Frontera: el gate autorizado dio `e2e: 1 problemas` (`FALLO: la pestaña con apkc.wasm`, `253 comprobaciones bien, 3 mal`, sin `TypeError` en el log del gate; §299); dos ejecuciones focales consecutivas del builder del WISP dejaron el 12c en verde con `256 comprobaciones bien, 0 mal`, rc=0, pero el gate completo no se ha repetido. Sin CDP final, segundo gate, push, CI ni publicación; `e2e.sh` sigue en verificación (`docs/plan.md:60`).
- §310: ApkShare compila hoy con `--compiler go --linker go`, con y sin `--inc`: 21 clases y dex de `16504 B` idéntico byte a byte en nativo y wasm (SHA-256 `69fdb658…82db9` en los cuatro dex), APK de `305501`/`305500`/`305502 B` y `apksigner verify --verbose` con `Verifies` y v1/v2/v3 `true`; la segunda vuelta con `--inc` tardó `10.935453ms` y dio `the package did not change`. Frontera: la pestaña real con chromium no se re-ejecutó (§285 es transferida), sin suite Go completa ni gate aquí; `TestSondaHeredadaFuente` de §275 sigue sin verificar.
- §312: Go queda fijado en `go1.24.0` (instalado desde el tarball oficial en `$HOME/sdk/go1.24.0`, sin sudo y sin tocar el Go del sistema, que sigue en `go1.27.4-X:nodwarf5`); `wasm_exec.js` es byte-idéntico al del Go local con SHA-256 `0c949f…`, 16992 bytes, y `tools/wasm-exec-hash.sh` valida versión y hash (rc 0; rc 1 con versión ajena o JS modificado). `tools/entorno.sh` antepone el toolchain fijado al PATH (`GOROOT=/home/leonisauro/sdk/go1.24.0`). Frontera: versión fijada, sin segunda pipeline; deudas abiertas y no verdes en `gate.yml:85` (W1 debe sustituir el `cp` directo por el verificador) y `studio/servidor.js` (cuarto sitio que sirve `wasm_exec.js` desde GOROOT); `e2e.sh` sigue en verificación, sin gate, CI ni publicación.
- §317: Apps de ejemplo: firma, alineación y ejecución en Droidloom verificadas. Los cinco APKs
  (`lienzo`, `notas`, `chatbt`, `tareas`, `cronometro`) pasan `apksigner verify --verbose` con
  `Verifies`, v1/v2/v3 `true`, v3.1/v4 y SourceStamp `false`, un firmante, y `zipalign -c -p 4` con
  rc=0 en los diez mandos (salida archivada en
  `~/.cache/apkc-web/apps-ejemplo-medicion/cmd6-salida.txt`); sin recompilar, con build-tools 36.0.0
  y Go 1.24.0 (§312). Droidloom arranca (`status --json` de `running`, `host_pid:178471`), el cell
  sale en `adb devices -l` como `10.177.0.2:5555`, a `1920x1080` y densidad `213`, con las cinco
  apps instaladas y lanzadas con `--user 0`; el workspace 3 queda configurado según
  `droidloom-launch`. Los cinco comandos del QA están en verde: `screencap -p` da PNG
  `1920 x 1080` de `10608 bytes`; `notas` y `tareas` se fuerzan y se arrancan (`pidof` 1707 y 1822),
  `cronometro` arranca (`pidof` 1869); y `dumpsys bluetooth_manager` da `State: OFF`,
  `Bluetooth Service not connected` con `ADAPTER_RC=0` real. Cierre con `droidloomctl stop`
  (`stopped`). Frontera: fidelidad píxel a píxel aparato↔preview sin medir; el adaptador Bluetooth
  está apagado (dato de la medición 5, no fallo); sin gate, chromium ni publicación; `e2e.sh` sigue
  en verificación.
- §313: la vista previa corre como **una sola sesión viva**: `go.argv=["apkc","preview","--sesion",id,apk]`
  y `APKC_SESION_ID` sostienen `apkcSesion.siguiente()` entre órdenes, `setTimeout(...,0)` y un canal
  ceden al event loop, y cada orden publica `apkc:fin-orden` con id y código sin `exit` por orden
  (`os.Exit(2)` solo en el wrapper). Siete tests nuevos con Go 1.24.0 y `-count=1` dan `--- PASS` y
  `ok github.com/ajinasokan/apkc 0.190s`; el timeline medido es
  `["Pulsos: 0","1","2","3","4","4","9"]`, con cinco líneas `onClick` (no nueve), `salir=0` y un
  `fin-orden` por orden. La sonda node da `ordenes: 1,2`, `fin-orden: [1,2]`, `instancias: 1` y
  `timeline: 0,1,2`, y con `--ocupado` falla con `TIMEOUT: sin fin-orden para la orden 2` (rc 1). El
  error pegajoso se corta: `actualizaRes()` limpia `res.Error` (`previewsesion.go:94`) y las dos sendas
  de fallo lo reasignan después (`:205`, `:227`), así que la orden mala publica `error` y la buena
  siguiente no. `TestIndiceDelJarSeReutilizaYSeInvalida` (`jarindice_test.go:151`, 416 frente a 414)
  falla igual en árbol limpio y no es de este cambio. Frontera: sin CDP ni gate; el timeline real en
  navegador y el reclamo del «40» siguen abiertos, no se da por cerrado el `40`.
- §314: medición reproducible del incremental en wasm y nativo por el QA
  `ses_defb50083ffeZC38H50IiYFd2B` sobre `718637c`. Wasm: `--- PASS: TestBuildDosVecesEnWasmMideEtapas (12.66s)`
  y `comparación entrada por entrada: 80 entradas, 0 con bytes distintos []`; cuatro builds con etapas de
  plain frío `aapt2 link 573ms / compile go 1.997s / dex go 814ms / package and sign go 277ms / total 3.782s`,
  plain caliente `108ms / 1.528s / 308ms / 123ms / 2.151s`, con `1866 de 1875 code_item reutilizados` y
  `copied 76 entries`; inc frío `427ms / 1.891s / 641ms / 211ms / 3.297s` con
  `79 resource files changed: relinking`; inc caliente `compile go 1.903s / dex go 356ms / package and sign go 172ms / total 2.591s`,
  con `1866 de 1875 reutilizados`. Sin `apkc devolvio 1`, `FAIL`, `error` ni `panic`. Nativo:
  `r1-plain-frio 993`, `r1-plain-caliente 555`, `r1-inc-frio 808`, `r1-inc-caliente 486`,
  `r1-incremental.json-bytes 35579`; `dex por clase: la vuelta caliente y el dexado completo son identicos`,
  `entradas: 80, con bytes distintos: 0`, `Verifies`, v1/v2/v3 `true` y `zipalign: correcto`, con el árbol
  limpio antes y después. Frontera: el shim no es OPFS; la capa wasm completa sigue con fallos ambientales
  (§279 15/RC=1, §365 0/871/30, `docs/evidencia.md:15-24` 32/38), así que **no** se reclama capa wasm verde,
  solo la prueba focal con jar montado; la fase sigue en verificación hasta el gate final (regla 11); `REPETICIONES=1` deja vacías las medianas de tres repeticiones, que
  es artefacto del guion, no fallo; sin gate final, chromium, red ni commits.
- §318: Fase K re-medida sobre el árbol final (F0): cuatro `--- PASS` (más subtests), `ok
  github.com/ajinasokan/apkc 1.372s`, 0 saltados, con el comando `tcr -c 2 -m 1536M -r 256M -- go
  test -count=1 -run 'TestPreviewRecursosDeAarDrawableAnimYFont|TestPreviewVeElDrawableXmlDeLaDependencia|TestDedupeDeValuesPorClave|TestDedupeDeStyleablesPorClave' -v .`.
  Quedan cerradas, re-medidas, las dos fronteras de §233 y §256/§280: tipos de recurso de §216
  (`drawable` XML, `anim`, `font` y `values`) y claves `values`/`styleable` duplicadas entre AAR.
  Frontera viva: el `R.txt` no se fusiona (`R.java` se regenera del enlace); sin gate, chromium, red
  ni publicación.
- §319: manifiesto del AAR (F1): fusión de hijos de `<manifest>`/`<application>`, prioridad proyecto
  > isla > AAR con `LogW` al colisionar, rechazo explícito de `tools:`, y `R.txt` no fusionado;
  `PASS`, `ok github.com/ajinasokan/apkc 0.764s`, con `apksigner`/`zipalign`/`unzip` presentes y rc 0.
  Frontera honesta: `versionDeExtraccionAar = "e3"` queda **incierto** para I3/I4/I5 —ningún test
  demuestra la invalidación de cachés—; sin gate, chromium, red ni publicación.
- §320: DEPS empaquetado en el sitio (F2): índice con 1 artefacto (205 B, SHA `7dfda8807e76…`),
  `tools/sitio.sh` con 70 ficheros y `VERSION` de `5c81ac704338` a `de190ccf8ee5` con el wasm exacto;
  `prueba-sitio.js` dio `13 comprobaciones bien, 0 mal` (índice 200, artefacto con SHA, cero
  peticiones ajenas) y cuatro falsaciones de traversal (`deps/../../shadow.txt`, `/etc/passwd`,
  barras invertidas y symlink) dieron rc 1 con mensaje explícito. Frontera: DEPS **no publicado**, F3
  pendiente de autorización; `e2e.sh` sigue **en verificación**; sin gate, chromium ni red.
- §348: navegación viva entre actividades en la sesión, ya integrada en el árbol principal en el
  commit `6496918` (`fix(sesion): navega entre actividades y publica el recorrido de pantallas`). El
  test focal con Go 1.24.0 (`cd apkc && env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH
  GOROOT=/home/leonisauro/sdk/go1.24.0 go test -run TestLaSesionNavegaEntreActividades -count=1 -v .`)
  da `--- PASS: TestLaSesionNavegaEntreActividades (0.02s)` y `ok github.com/ajinasokan/apkc 0.232s`;
  al restaurar `previewsesion.go` a `HEAD` falla con cinco aserciones (la actividad sigue siendo
  `MainActivity`, `pantallas:[MainActivity]`, sin `id/volver`), así que el test sí ejercita el
  arreglo. `apkc/previewsesion.go` gana `pila` y `pantallas` (`:23-28`), `estabilizaSesion()` (`:83`)
  abre `m.pendiente` sin reenviar el guion, `aplicaEvento` (`:164-176`) lo llama tras `entregaEvento`
  y `actualizaRes` (`:188`) publica `res.Pantallas = append([]string(nil), s.pantallas...)`; `finish()`
  con la pila vacía no paniquea. El CDP del builder de D7 (no ejecutado por quien escribe) cerró
  `~/.cache/apkc-web/tmp/cdp-d7.log` con `247 comprobaciones bien, 0 mal` en `:262` y cinco líneas
  `ok … (D7)` en `:127-131`; el total 247 frente a los 258 de corridas anteriores se explica porque
  esta corrida no fijó `KS_RELEASE`, `AAB_EJEMPLO` ni `APKC_WISP_EXTERNO`, y no se oculta. Frontera:
  el único `FAIL` de `go test ./...` es `TestIndiceDelJarSeReutilizaYSeInvalida`
  (`jarindice_test.go:151`, 416 frente a 414), preexistente y reproducido en `HEAD`, no se da por
  verde; `gofmt -l` limpio en los dos ficheros tocados (global lista cuatro preexistentes no
  tocados); CDP sobre el árbol integrado con las variables completas pendiente de autorización
  expresa (el usuario retiró la temperatura como bloqueo, decisión registrada en `ESTADO-SESION.md`);
  sin CDP, chromium, gate ni commits por este `§`.
- §349: las CAs oficiales de `repo1.maven.org` (GTS Root R4 self-signed) y
  `repo.maven.apache.org` (ISRG Root X1, opcionalmente X2) entran como bundle incrustado en
  `studio/cas-wisp.js`: 3494 B, sha256 fijo `c52dbce40b49e83f750f697796b24aee2dd039fe736b75bfb25aa5c18408dade`,
  verificado con `go version go1.24.0 linux/amd64` del toolchain fijado y con `x509.Verify` rc 0 en
  la medición previa (`ses_def6dfe01ffe7a5G21zMMH5eEp`). `wisp.js` lo prepara con la huella fija
  antes de `obtener`, sin `fetch`, sin MIME ni entrada en SW; un `File` local sigue como override y
  el relay nunca aporta CAs. `node --check` limpio y `cd studio && node prueba.js` → «prueba: todo
  en orden», rc 0; la falsación de un byte del bundle se rechaza por huella. Frontera: WISP **sigue
  opt-in y apagado por defecto**; la licencia de las raíces (MPL 2.0 / Mozilla CA Certificate
  Policy) **no verificada localmente**, así que no se publica ni se hace `git push` a `apkc-studio`;
  sin gate, CI, CDP ni red en esta corrida.
- §350: el intérprete sale del padre y vive en el submódulo `apkc-emulador/` sin cambiar una línea
  del compilador ni de la página. El `subtree split` directo falló con
  `could not rev-parse split hash a9092148… from commit ab4fd902…`; con `--ignore-joins` salió
  `aa78f5fbda6dae426eaeb69ad5a24584ea5a17bd`, que se importó sin red y se podó con
  `filter-branch --prune-empty` a **34 ficheros y 59 commits** en la rama `emulador-modulo`
  (el puntero es `563e991 fix(preview): hereda el locale…`). `git rm 'apkc/preview*.go'` y
  `submodule add` con `protocol.file.allow=always` dejaron el gitlink; el puntero de `studio` sigue
  en `8788604081945ed58314d333fa5b06e97eb2b7b3` (`ahead 1`, sin empujar). Actualización (§358, 2026-11-25): el push de estos rangos ya se ejecutó; ver docs/ESTADO-SESION.md y git status -sb para el estado vigente. Compilando los dos
  árboles desde la misma ruta, `cmp` da salida vacía y ambos wasm tienen sha256
  `a00e24effe90aff741a2ae63e5976985ed8dc88880073979bf5b3a707b9c9c43`; el JSON de
  `node shim/navegador-sim.js … preview /app.apk` es idéntico al de antes (`nodos: 3`,
  `pasos: 22`). Frontera: el wasm servido sigue en el checkout principal; la CI con
  `submodules: recursive` fallará hasta que se autorice el push del submódulo y del gitlink;
  deuda registrada, no hecha; sin gate, CDP, red ni publicación.
- §351: el contrato es de fuentes gobernadas, no de import Go (los campos no exportados del
  intérprete lo impiden). `sh tools/materializar-emulador.sh` → «materializados 34 ficheros
  preview*.go» y el bucle `cmp` de los 34 no da salida; seis hooks cubren todos los build
  (`entorno.sh:130-131,135,142,148,170`, `preview-local.sh:22-27`,
  `preview-automatica.sh:32-40`) y nueve guiones de `banco/` compilan con la copia materializada.
  Falsación: un byte cambiado en un clon da `cmp … differ: byte 121, line 4`, `rc=1`; tras
  materializar, el bucle `cmp` da `rc=0`. Frontera: el vigilante en vivo no se corrió en esta
  sesión; su cobertura se demostró leyendo el código y ejecutando el guion, no reconstruyendo el
  servidor.
- §352: la pestaña no cambia. Con los 34 ficheros materializados y Go 1.24.0,
  `go test -run TestPreview -v .` → `ok github.com/ajinasokan/apkc 1.337s` y
  `go test -count=1 ./...` → `ok github.com/ajinasokan/apkc 260.651s`; el wasm se construyó con
  `GOOS=js GOARCH=wasm CGO_ENABLED=0` y el hospedador devolvió el mismo JSON del §350;
  `cd studio && node prueba.js` → «prueba: todo en orden» (`fallos=0`, `prueba.js:6722`), 9/9
  reglas contra salidas reales. Frontera: no se corrieron el gate, `prueba-pestana.js` ni
  `prueba-sitio.js` (CDP), ni `surge`, ni `push`; `studio` sigue `ahead 1` y CI no puede clonar el
  submódulo hasta el push autorizado. Nada se da por verde por analogía (regla 11). Actualización (§358, 2026-11-25): el push de estos rangos ya se ejecutó; ver docs/ESTADO-SESION.md y git status -sb para el estado vigente.
- §354: los tres APK reales de `~/Downloads` (F-Droid, NewPipe y Termux arm; la variante x86_64 solo
  por SHA) arrancan con `pasos:0` y un `ejecucion.error` distinto cada uno — valor estático `0x17` en
  `L_COROUTINE/CoroutineDebuggingKt;`, 4 valores para 8 campos en `SpacerKt` y la cadena #808 que
  declara 18 unidades y decodifica 20—, y pintan el mismo `LinearLayout` de tres nodos con
  `id/action_bar_title`, que **no es** la pantalla de ninguna de las tres apps. Frontera: no se afirma
  que funcionen; la causa byte a byte de la cadena #808 sigue `incierto`, y la identidad de la
  lanzadora de F-Droid es hipótesis. Sostenido por `§354`.
- §355: las tres causas del lector de `apkc/` quedan arregladas con tuplas byte a byte de los APK:
  valor `0x17` little-endian (`_COROUTINE`), cola de `SpacerKt` rellena con `VALUE_NULL` y sustituto
  suelto `ed a0 80` convertido en un solo `U+FFFD`; el test focal y la suite pasan y el escritor de
  dex da el mismo SHA antes y después. Con el binario reconstruido los tres `preview` avanzan de
  `pasos:0` a 292/286/207 y pierden sus errores de `§354`. Frontera: **no verde**: aparece un error
  nuevo compartido, `ArchTaskExecutor.getInstance usa el opcode 0x1d, que el intérprete MVP no
  decodifica`, y los layouts siguen siendo falsos; el bloqueo es del intérprete, no del lector. Sin
  gate, CDP, red ni publicación. Sostenido por `§355`.
- §366: cuarta APK real (`com.martinmimigames.simplefileexplorer_20.apk`, sha256 `fc6c9134…`,
   38.042 B), Java llano con un solo `classes.dex`, sin `.so` y sin opcode `0x1d`, con la actividad
   lanzadora (`MainActivity`) y el layout real `res/R5.xml` de 30 nodos. El `preview` del binario
   `f241c54b…` (`vcs.revision=f59717b2c6c82f154332b7fd1958c8dd8faa8844`, `vcs.modified=false`) da `pasos:162`,
   12 avisos y `ejecucion.error` («se llamó a java.lang.Object.getClass sobre un objeto nulo»);
   `ejecucion.capturas` (`Grant`/`Deny`) son textos de `TextView.setText`, no capturas visuales.
   Frontera: línea base pre-corrección y anterior a Fase D; no se afirma que la app funciona y no se
   fusiona con `§361`. Sin gate, CDP, red ni publicación. Sostenido por `§366`.
 - §367: quinta APK real (`org.quentin_bettoum.librememorygame_9.apk`, sha256 `df049866…`,
    64.773.062 B), Godot 4.5.1 con la lógica en `libgodot_android.so` y dos ABI nativas. El `preview`
    del binario `04456d27…` (`vcs.modified=false`) da `rc=0`, `pasos:333`, `nodos=2`,
    `layout=res/layout/custom_dialog.xml` (`RelativeLayout` + `Button id/dialog_button` con texto
    `' Ok '`) y un `ejecucion.error` con `Thread.getStackTrace sobre un objeto nulo`, con 5 avisos de
    la familia «no está en el dex ni en los stubs» y sin `id/action_bar_title`. Clasificación
    fail-closed: **solo envoltorio, sin lógica Godot**; no se cuenta como app cubierta ni sustituye a
    las cuatro anteriores. Índice en `docs/evidencia.md`; medición en
    `docs/evidencia/15-apps-reales.md`. Sin gate, CDP, red ni publicación. Sostenido por `§367`.
- §359: Fase C (`98cedf1`, original `7fb6857`): `enabled` tipado con `tipoBooleano`, alias con
  `targetActivity`, prioridad `MAIN`+`LAUNCHER`+`DEFAULT`, orden `pedido` → `layoutID` →
  `activity_<Nombre>` y centinela `sin-layout-xml:` sin fallback alfabético. Siete focales en verde y
  suite `460.631s`; F-Droid da `org.fdroid.MainActivity`, `layout=''`, un `FrameLayout` con texto
  «F-Droid» y cero `IconCalculatorActivity`/`res/A1.xml`; el gestor da `res/R5.xml` de 30 nodos.
  Original en `docs/evidencia/15-apps-reales.md`; volcados en `~/.cache/apkc-web/fase-c-evidencia/`
  (709/118 líneas) y JSON en `~/.cache/apkc-web/fase-c/`. Sin CDP ni publicación.
- §360: Fase B (`28c22de`, original `9527958`): `dexDelApk` enumera `classes.dex`,
  `classes2.dex`, … en orden numérico y rechaza duplicados; `ejecutaOnCreateConEventos(dxs, …)`
  comprueba el descriptor del manifiesto **y** `met.dex == dx[1]`, sin campo JSON nuevo. Cuatro
  focales en verde y suite `210.695s`; `dexdump` sitúa las actividades en `classes2.dex` y
  `classes20.dex`. JSON en `~/.cache/apkc-web/fase-b-evidencia/`; `docs/evidencia/15-apps-reales.md`.
  `Error==""` y capturas reales quedan para D y C.
- §361: Fase D (`376def6`, original `6fa1d34`): 12 stubs (`getAction` → `android.intent.action.MAIN`,
  `getClass` → `Class` sintético, `Dialog.setContentView` sin tocar `m.layoutID`, guardián de nulo
  intacto). En el cuarto APK, avisos de la familia 12 → 0, `pasos` 162 → 1131, `error=None`,
  `res/R5.xml` de 30 nodos y SHA `f207c043…` → `28a6e68a…`; suite `438.144s`. Otros tres sin
  regresión (13/8/3 avisos). JSON en `~/.cache/apkc-web/fase-d-evidencia/preview-post.json`;
  `docs/evidencia/15-apps-reales.md`.
- §362: Fase E (`77dc8e5`/`a2a6c29`, originales `1c22cd2`/`4c5f514`, y studio `4d4dbd9`): tema por
  id de atributo (`textColorPrimary`, `colorBackground`, `windowBackground`), sin campos nuevos;
  filas vía `expandeListas` (`preview.go:1019-1071`), test negativo
  `TestElModeloNoInventaColorSinTema`, suite `505.205s` con `tcr -r 256M` y `node prueba.js` →
  «prueba: todo en orden». Comparación visual y publicación pendientes (Fase G).
  `docs/evidencia/15-apps-reales.md`.
- §368: integración de C `98cedf1`, B `28c22de`, D `376def6`, E1 `77dc8e5` y E2 `a2a6c29` en el
  emulador y `4d4dbd9`+`6cf42c1` en studio, con los cinco frentes conservados. Suite integrada
  `go test -count=1 ./...` → `ok … 196.940s`, rc 0, 0 `FAIL`. Cinco JSON en
  `~/.cache/apkc-web/integracion/`: F-Droid `org.fdroid.MainActivity`/`layout=''`/centinela,
  NewPipe `res/v9.xml`/6 nodos, Termux `TermuxActivity`/`activity_termux.xml`/13 nodos, gestor
  `error=None`/0 avisos de familia/`res/R5.xml`/30 nodos y Libre Memory Game mismo error,
  `layout=''`, 1 nodo, 6 avisos y marco «Libre Memory Game». Hecho en capa Go/node, en verificación
  CDP/gate; ninguna APK se da por funcionando. `docs/evidencia/15-apps-reales.md`.
- §369: ROM de un solo usuario con permisos por prefijo (`03b772d`/`49a5726`, en el lote `6a207cd`):
  sobre `/storage/emulated/0`, `id/list` del gestor gana 2 filas solo con
  `--permiso android.permission.READ_EXTERNAL_STORAGE`, no con el clic; SHA `28a6e68a…` →
  `e603739d…` → `88eb9f85…`; `checkSelfPermission` → `-1` y `MANAGE_EXTERNAL_STORAGE` denegado.
  Los hijos llegan de `id/drive_list` como aproximación documentada. Sin CDP ni publicación.
  `docs/evidencia/15-apps-reales.md`.
- §370: lote integrado de cuatro frentes sobre `c448442` (`99a4c3b`, `a7683be`, `157eab5`,
  `9c5ca8d`, `1fbaaa1`, `5b591ba`, `c3f1e55`, `6a207cd`; integración `1e1bb03`): suite
  `go test -count=1 ./...` → `ok … 257.828s`; cinco APK, base → lote, 468→700/12→4 en F-Droid,
  379→508/8→3 en NewPipe, 223→284 en Termux con denegación de la ROM, 1131→1137 con `error=None`
  en el gestor y 333→547 en Libre Memory Game. Ninguna app se da por funcionando.
  `docs/evidencia/15-apps-reales.md`.
- §371: colecciones, cadenas y trazas (`5676be4`/`8ef0b12`/`ec842d4`): 13 focales en verde; avisos
  integrados → deuda, F-Droid 4→4 (`forName` queda), NewPipe 3→3, Libre Memory Game 6→4, Termux
  7→6 y gestor 1→1, con `layout`/`nodos` idénticos en las cinco. `copyOfRange` cotejado con java 17
  (`2 > 1` y `arraycopy: length -2 is negative`). Sin campo JSON nuevo ni CDP.
  `docs/evidencia/15-apps-reales.md`.
- §372: recursos y preferencias de Termux (`af72d22`, `5558e02`, `4bdebeb`, `7162fdc`, `6366291`,
  **ya integrados en el checkout principal con `688a7ad`**, pin `a83ebcd…`): 223 → 64 → 408 →
  503 → 719 → **3798** pasos como registro fechado y **4784** en la corrida final
  (`~/.cache/apkc-web/integracion-final/termux.json`); desaparecen `Set.iterator` de propiedades,
  `containsKey`/`contains`, conjuntos estáticos nulos e `ImmutableBiMap.entrySet`; la frontera
  nueva es `Set.iterator` en `TerminalColorScheme.updateWith`. Actualización (esquema de colores de
  Termux, commit `84a7b90`, pin `bf7477e…`): **6599 pasos** y frontera `setTerminalToolbarView` sobre
  `ViewGroup$LayoutParams.height` nulo, sin `Set.iterator`.
  Tres APK byte-idénticas en el registro fechado y gestor solo con el aviso `preferencias-memoria:`;
  cero peticiones fuera del origen pendiente para Fase G. `docs/evidencia/15-apps-reales.md`.
- §373: relay WISP propio como opción precargada en `#wisp-url`, sin activar el módulo: DNS
  `163.192.151.24` (`getent hosts wisp.dolci-vita.link`), puertos 80/443 abiertos y persistidos en
  la VM pero `curl` → `Connection refused`; studio `ffcc49a`, `64eac8a` (guarda en `relayActual`,
  falsado: sin él `prueba.js` devolvía la URL apagada) y `deda61c`, padre `18a564b`, `d15cf3c` y
  `682c6ec`; aceptación por igualdad exacta con rechazo de variantes canónicas. `#wisp-selector`
  sigue `hidden`, los seis relays de terceros siguen en `RelaysWISP()` y no hay campo nuevo en el
  JSON del emulador. `sh tools/correr.sh wisp` rc 0, `wisp-externo` sin variable rc 2,
  `cd studio && node prueba.js` → «prueba: todo en orden», test
  `TestRelayPropioAceptadoPorComparacionExacta` → PASS y suite `205.713s`. El relay Go de
  `tools/wispd/` estaba aprobado al medir, sin petición externa con el módulo apagado, sin CDP, gate
  externo ni publicación. Actualización del 2026-11-25: el relay sí se desplegó y se verificó en
  remoto (`§374`).
  `docs/evidencia/15-apps-reales.md`.
- §374: primer relay WISP propio desplegado y verificado en remoto (nota fechada del 2026-11-25):
  VM Oracle Ubuntu 22.04.5 en `163.192.151.24`, 80/443 persistidos con iptables, binario `~/wispd`
  con SHA `0c7f334b…` desde `tools/wispd/` (commits `a7ac8d2`, `a836010`, `3cc6ee7`), certificado
  de Let's Encrypt para `wisp.dolci-vita.link` hasta `2027-02-23` con `certbot.timer` activo y
  `wispd.service` `active`/`enabled` (`MemoryMax=640M`, capacidades conservadas,
  `debug.SetMemoryLimit(512<<20)` como único mecanismo de memoria). Siete resultados Wisp v1:
  handshake de 9 bytes, dos orígenes rechazados con `403`, tres CONNECT cerrados (`0x41`, `0x41`,
  `0x48`) y `repo1.maven.org:443` sin `CLOSE` en 6 s; literal IP con `0x41` aceptado como
  comportamiento válido. Módulo WISP apagado y sin integrar en la navegación, con
  `prueba-sitio.js`/CDP pendientes de autorización y sin gate con variable externa ni publicación.
  `docs/evidencia/15-apps-reales.md`.
- §375: lote Boolean/gestor (cherry-picks `f33bfdb`, `7213e25`, `6d84fcf` y `2a42a84`, integrado en
  `c179a0b`, pin de entonces `2a42a84…`): cuatro piezas nuevas en el intérprete con la suite en verde
  (`162.890s`, 11 focales PASS, 34 ficheros byte-idénticos y `diff --check` rc 0). En el gestor, sin
  clic 1137→1330 pasos y 30→33 nodos con `Loading...` y `Access Denied`; las sondas de clic cambian
  de actividad hasta `Download` y muestran `fotos`, pero todavía no `leeme.txt`. F-Droid, NewPipe y
  Libre Memory Game siguen byte-idénticos a `integracion-color/` y Termux sin regresión (6599 pasos).
  Sin CDP, gate ni publicación; el gestor no se da por funcionando. `docs/evidencia/15-apps-reales.md`.
- §376: filas reales del gestor desde la ROM sembrada (cherry-pick `0c01986…` del commit `fd1e5ac`
  sobre `2a42a84`, integrado en `69e798c`, pin de entonces `0c01986d356c6eeb20a20809e5b96c74468d34ae`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`) (`bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, `3627870852d551d954c59039de25c6c4b89048c0`, `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, `c0e60ca39ee746abb5350fe4d6533de683d7467f` y `9a6ec572fc72dcb374e692d094b627b1960c8efc` quedan como registros históricos fechados)):
  con `--rom studio/apkc-emulador/rom.json`, `--permiso android.permission.READ_EXTERNAL_STORAGE` y
  tres pulsos (`id/menu_quick_switch`, `id/drive_list:0`, `id/list:4`), 3596 pasos, `error=None`,
  `layout=res/R5.xml` e `id/list` con `fotos` y `leeme.txt`, frente a 1330/33 sin pulsos; suite
  `197.304s`, 12 focales PASS y 34 ficheros byte-idénticos. Las cuatro APK de control siguen
  byte-idénticas a `integracion-gestor-boolean/`. Sin CDP, gate ni publicación; el gestor no se da por
  funcionando y el icono/extensión (`String.lastIndexOf`) queda sin resolver.
  `docs/evidencia/15-apps-reales.md`.
- §377: LayoutParams reales y frontera `bindService` en Termux (cherry-pick
  `c54e55114568b05947170a879f989e550b6766ee` del commit `0c17130` sobre `0c01986`, integrado en
  `acc7d44`, pin de entonces `c54e551…`; pin de entonces `9a6ec57…`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`)): sobre el árbol final, 6944 pasos, 25 avisos
  (`avisos-recortados: 40`), `layout=res/layout/activity_termux.xml` y 13 nodos, con
  `com.termux.app.TermuxActivity.onCreate: java.lang.RuntimeException: bindService() failed` en lugar
  del `LayoutParams.height` nulo de `setTerminalToolbarView` (6599 pasos en `§372`); suite `196.481s`,
  17 focales PASS y 34 ficheros byte-idénticos. El aviso de `getLayoutParams` está recortado y no
  aparece entre los 25 visibles, aunque el cambio de error confirma que el stub se ejecutó. Las otras
  cuatro APK siguen byte-idénticas a `integracion-filas/`. Sin CDP, gate ni publicación; Termux no se
  da por funcionando. `docs/evidencia/15-apps-reales.md`.
- §356: la propiedad git de `apkc-emulador` pasa al submódulo de `studio/` (gitlink `563e991`,
  commit `0f6d802`, URL https y rama `emulador-modulo`); el padre conserva su pin espejo y una
  guardia prohíbe que divergan. Un único resolvedor elige la fuente (`$2`, `APKC_EMULADOR_DIR`,
  `studio/apkc-emulador`, `apkc-emulador`), así que los nueve guiones de `banco/` no cambian y el
  `cmp` de 34 ficheros sigue intacto. Suite Go en verde (248,739 s), wasm con el mismo JSON
  (`pasos: 22`, sin `ejecucion.error`) y `node prueba.js` → «prueba: todo en orden». El sitio
  empaquetado no lleva `*.go`, `.gitmodules` ni el directorio del submódulo, y el wasm servido es
  byte a byte el compilado (`1c2f521b…`); los cinco checkouts de CI siguen con
  `submodules: recursive`. Frontera: `studio` queda `ahead 3` sin empujar, la CI remota no verá el
  gitlink anidado hasta que se autorice el push, el vigilante en vivo no se corrió (`incierto`) y
  no hubo gate, CDP, red ni publicación. Sostenido por `§356`. Actualización (2026-11-25): el push
  ya se ejecutó y el vigilante en vivo está medido (`head-construido` = HEAD, wasm servido
  byte-idéntico, COOP/COEP y procesos vivos), con lo que esa frontera histórica de `§356` quedó
  superada; no se reescribe la medición de `§352` ni la de `§356`.
- §357: el usuario acota que solo existe un emulador, el de `studio/apkc-emulador`, y se retira el
   pin espejo del padre (`git rm -f apkc-emulador` y su sección de `.gitmodules`). La regla 14 del
   `AGENTS.md` ya no compara dos gitlinks: vigila solo `git -C studio rev-parse HEAD:apkc-emulador`
   → `563e991`. El resolvedor `materializar-emulador.sh` pierde la caída al pin del padre (quedan
   argumento, `APKC_EMULADOR_DIR` y `studio/apkc-emulador`), con lo que los nueve guiones de
   `banco/` heredan la fuente única sin editarse; `preview-automatica.sh` reintenta en vez de caer
   al padre. 34 `cmp` idénticos, suite Go en verde (264,994 s), wasm con `pasos: 22` y sin
   `ejecucion.error`, y `node prueba.js` → «prueba: todo en orden»; `studio` sigue limpio, sin
   gitlink nuevo. Frontera: sin gate, CDP, red ni publicación; el vigilante en vivo sigue
   `incierto`. Sostenido por `§357`. Actualización (§358): el emulador subió a `4117a8f` y actualizó su
   gitlink en el mismo commit, así que la guardia de la regla 14 espera ahora `4117a8f` en vez de
   `563e991`, sin reescribir lo medido en `§357`.
- **Traspaso para una sesión limpia (2026-11-24)**: `docs/ESTADO-SESION.md` recoge el estado verificado
  de los tres repos (padre `65578d9`, studio `e30d3ad`, emulador `563e991`), lo hecho y verificado en
  su capa, lo que sigue en verificación (CDP, `prueba-pestana.js`, `prueba-sitio.js`, `e2e.sh`, gate y
  publicación), el frente en marcha del pin único del emulador, la vista previa viva en
  `http://127.0.0.1:8801/` (`head-construido` = HEAD, wasm servido `1d27617a…`) y las decisiones del
  usuario para no perderlas. `docs/plan-compatibilidad-apps-pausado.md` traslada el plan de apps reales
  pausado: §354 y §355 ya están medidos, Fase A no se rehace y las Fases B-G se reanudan en `§358+`.
  Ninguno de los dos ficheros añade una medición nueva: apuntan a los `§` citados, que siguen siendo
  la fuente.

### F0 (Compose), cierre

**Nota de estado (2026-11-27)**: todo lo que sigue en esta sección, hasta el bullet de §397 inclusive, es **registro histórico sin efecto**. La Fase F fue reabierta por decisión del usuario (2026-11-27, commit `636fec7`) y el estado vigente está en `docs/plan.md:84` («abierta, en curso por decisión del usuario»). En particular, el «Compose abandonado sin commit» del bullet de §397 más abajo califica un **intento histórico**, no el estado de la fase; por eso no se reescriben los bullets históricos ni la frontera CDP.

El criterio de abandono de `docs/plan-fase-f-compose.md:31` exige dos intentos sin `compose:Text:` con texto verificado en `resources.arsc`: se cumplieron cuatro frentes (`f0-transfer`, `f0-creada`, `f0-setadd`, `f0-compose`) con cero avisos `compose:Text:`. La causa es doble y está mapeada: `previewcompose.go:106-113` elige la actividad barriendo clases en busca de `onCreate` con `setContent$default` y no consulta el manifiesto (F-Droid declara `org.fdroid.MainActivity` con `MAIN`/`LEANBACK_LAUNCHER` y **tres** alias `LAUNCHER` — `org.fdroid.IconCalculatorActivity`, `org.fdroid.IconActivity` y `org.fdroid.fdroid.panic.CalculatorActivity`, los tres con `targetActivity="org.fdroid.MainActivity"`; medido con `apkanalyzer manifest print` y `aapt2 dump xmltree --file AndroidManifest.xml` sobre `~/Downloads/F-Droid.apk`); y aun alcanzando `Wrapper_androidKt.setContent` (`:183`) y `abreComposable` (`:210`), el cuerpo no llega a `stringResource`/`Text` (`:277-304`), únicos que alimentan `publicaTextoCompose` (`:68-77`). No se integra código Compose en `HEAD`: el enganche y `previewcompose.go` existen sin commitear en el worktree `f0-composer`, y ninguna ejecución posterior ha producido un aviso `compose:Text:` con texto verificado; el criterio de abandono sigue en rojo. Lo aprovechado son `and-int/lit8`/`System.arraycopy` (`e0f2f8a`) y `Set.add` (`4b0af9e`), auditados como correcciones generales; el error `Element with name 'type' is already registered in androidx.navigation.runtime.NavKey` **se midió con la sonda `DEPURACION` en `f0-instrumenta`** (`~/.cache/apkc-web/f0-instrumenta/logs/iter2-salida.txt:13-14`), mientras `java.util.Set.add` seguía «no está en el dex ni en los stubs». **Su desaparición con `Set.add` queda `incierto`: no hay medición con la misma sonda posterior al cambio** (los dos binarios instrumentados conservados siguen sin `Set.add` y siguen dando el error; los JSON posteriores de `f0-reanuda` dan otros errores y no llevan la sonda), pero el criterio F0 sigue en rojo. El riesgo es que forzar el aviso sin texto resuelto sería pantalla inventada; la única vía futura coherente es desenvolver el `Composer` (pertenencia de lambdas, `rememberedValue`/`changedInstance`/`skipToGroupEnd`) con `TestComposeSetContentPublicaTexto` como oráculo. El frente queda documentado como no probado, sin afirmar que la app funciona, con esa vía concreta indicada.

Quinto intento (`f0-composer`, abandonado sin commit): tampoco produjo `compose:Text:` —error final `ActivityComponentManager.initSavedStateHandleHolders sobre un objeto nulo`, con regresión por el corte de `onCreate` heredado de F0 en Godot (7279→699) y NewPipe (3037→1455)—, el `setContent$default` de F-Droid está en `MainActivity$$ExternalSyntheticLambda6` y no en un `onCreate` de la jerarquía, de modo que el enganche debe reconocer la pertenencia por prefijo de clase sintética de la actividad en curso sin cortar el `onCreate` real, y queda además despachar el composable de destino inicial desde `Composer` con texto del `resources.arsc`.

§389/§390: `Stream.filter` en `ServiceHelper.getSelectedService` (NewPipe, 3476 pasos) y `getDecorView` en `EdgeToEdge.enable` (Godot, 9159 pasos) quedan como aproximación documentada, con `error` vivo y criterio falsable en `docs/evidencia/15-apps-reales.md`; no se afirma que las apps funcionen y no se abre frente para forzarlas.

- §397: Oráculo visual de Droidloom resuelto por display virtual (`cmd virtualdevice`, `screencap -p -d <ID SF>`; 403/400 del Origin arreglados con `-origenes`), F-Droid/NewPipe/Termux/ApkShare medidos; gestor abre (`Displayed +99ms`) pero su captura queda en Lienzo; Compose abandonado sin commit (vía siguiente: interceptar por `proto` `(Landroidx/lifecycle/Lifecycle$State;)Z`).
- Launcher de apps instaladas integrado (`§398`, ids `#apps-*`, `VENTANA`/sessionStorage, modelo idéntico en CDP, 0 peticiones fuera del origen); persistencia real y panel junto al teléfono integrados y verificados (`§402`).
- WISP: dos avisos sin herencia (`§400`), relay con dos endpoints (`/wisp/` y `/wisp-general/`), default `maven`, ocho CIDR no enrutables, 118 CAs (`§399`, huella `69d60370…`, tope 256 KiB), intención de red del intérprete con `red-sin-respuesta:` y código 0; pin `be84e075…`.
- Clic único y API visible: la deuda de §287 queda **cerrada en navegador con el matiz** (`§401`): CDP real con chromium headless y wasm sha `e42ee478…`; el clic abre el panel, selecciona Compilar y enfoca `#compilar-debug`, y la compilación la dispara el segundo clic —no se afirma «un clic compila»—; `apksigner`/`zipalign` sobre el APK resultante quedan `incierto` y los 5 fallos de `prueba-navegador.js` son preexistentes. Sin gate ni publicación.
- Frontera explícita: **no se afirma internet general en las apps**; el túnel está medido (`§403`, handshake 101 con cuerpo de 577 bytes contra `/wisp-general/`) con cliente Go de caché, y el cuerpo real ya se obtuvo desde la pestaña en la repetición CDP (`§406`); los 10 fallos de `prueba-pestana.js` son preexistentes.
- Recuento histórico de ese punto: índice 377 entradas / 378 filas con cabecera; `AGENTS.md:11` = 377.
  El recuento vigente es 445 entradas / 446 filas con cabecera (`docs/evidencia.md:9`).
- §401: clic único verificado en navegador con CDP real, con el matiz de `pestana.js:3864-3878`
  (primer clic abre y enfoca `#compilar-debug`, segundo clic compila); `apksigner verify` y
  `zipalign -c` del APK resultante quedan `incierto`.
- §402: launcher (`§398`) con persistencia real de origen (`localStorage` y OPFS
  `/sdk/instaladas/compartido/`), panel `#lado-apps` junto al teléfono, borrados atómicos con
  reposición de bytes si falla el manifiesto; verificado en chromium con 0 peticiones fuera del
  origen; fricción de persistencia y borrado corregida antes de integrar.
- §403: túnel TCP real por `/wisp-general/` desplegado, handshake 101 con 118 CAs, cuerpo de
  `example.com` de 577 bytes con sha `25ddf2c8…` idéntico a `curl` directo, rechazo de IP local,
  puerto 80 y host inexistente. El mismo cuerpo se obtuvo después desde la pestaña en la repetición
  CDP (`§406`). Frontera: la medición con cliente Go es de caché; no se afirma que las apps funcionen.
- §405: botón de red general en la pestaña (`#vista-pedir-red`, `#vista-red-url`,
  `#vista-red-estado`), consentimiento por diálogo con testigo privado y sin escalada; sonda local
  `0/1/0/0` con cuerpo de fixture y `Content-Length`; `wisp-general-get` no anuncia núcleo vivo;
  `pestana.js:3869` corregido (`documento`→`document`) tras ReferenceError en CDP. El cuerpo del
  relay real ya se obtuvo desde la pestaña en la repetición CDP (`§406`).
- Desenlace de la medición CDP (`§406`): la primera pasada falló sin cuerpo; la repetición con
  `ruta_cas`/`prepararCASOficial` (sin `pem: CAS_WISP_PEM`) y wasm sha `5a88f390…15549` (fuente
  `824a995…`) da 0 sockets al rechazar y 1 socket a `wss://wisp.dolci-vita.link/wisp-general/` al
  aceptar, con `status: 101` en CDP y `respuesta 200 de https://example.com/: cuerpo de 577 caracteres`
  con sha `25ddf2c8…e484`, idéntico byte a byte a `curl`. Quedan escritas las salvedades: booleanos
  del conductor `handshake101: false` y `cuerpoConLongitud: false` (el evento CDP no trae
  `response.url` y el relay responde `chunked` sin `Content-Length`), `modeloCrudo` vacío sin APK
  previa en OPFS, pasada intermitente con `marco chunked cortado: EOF` y reintento con perfil nuevo
  200/577, y retirada del drop-in (`8813` → 403, `8801` → 400, `mal.example` → 403). Sin afirmar
  que las apps funcionen; sin gate ni publicación y fase sin marcar como hecha (regla 11).
- §407: fidelidad visual de apps reales medida solo sobre el framebuffer del cell por ADB en un
  display virtual (`droidloomctl status --json` → `running`, `veth 40960 0`, serial
  `10.177.0.2:5555`, ID de 64 bits `11529215047590474917`). Tres capturas válidas (Termux
  `636e4c46…`, NewPipe `ae4c44b6…`, ApkShare `3e1c104f…`) y gestor inválido (byte-idéntico a
  ApkShare, `NullPointerException` en `MainActivity.onCreate`). SSIM de recorte central: Termux
  `0,8305` engañoso porque el emulador no muestra texto, NewPipe `0,0034` falla de fidelidad y
  ApkShare `0,4297` divergencia CONFIRMADA; el emulador comparado son artefactos fechados de `§396`,
  no una corrida nueva, con `FLAG_OWN_CONTENT_ONLY` y sin parecido 1:1. Layouts: `<include>` de
  NewPipe plegados 6→12 nodos con `layout/drawer_layout` y `layout/toolbar_layout` verificados en
  `resources.arsc`, Termux 13 y ApkShare 6 sin cambio, y `preparaVistasDelLayout` aún sin plegar
  includes para ejecución (visibility y parámetros descartados). Iconos por identidad de vista
  (`0x7f020003/folder`, `0x7f020005/unknown`, `mipmap/ic_launcher` a 160), sin deducir por extensión.
  Texto: `fillText` de tres argumentos sin `maxWidth`, piso 6→12 px en 113×201 y tinta de
  `TOGGLE HIDDEN` 152→541 px, con doce estados móviles byte a byte iguales (`43c3be17…`); la
  compresión media `0,825` es contrafactual y no se aplicó. Ninguna app se da por funcionando, sin
  gate ni publicación y Fase F abierta, en curso por decisión del usuario.

### Reparación del layout móvil y del modo teléfono (2026-11-27, §408-§416)

- §408: el texto salía cortado **arriba** por medir con `textBaseline="top"` y pintar en
  `"alphabetic"` (`vista-previa.js:1270,172-186,1448-1449,1365-1366`), no por la escala: sonda en
  Chromium `fixture 88x24 y=3.84375, exceso.arriba=20.16` → `y=20,5`, con `medirTop
  sube 6,73/baja 23,27` frente a `medirAlf sube 24/baja 6` y tinta 430→445. `node prueba.js` decía
  «todo en orden» porque su ctx no devuelve métricas dependientes de la línea base. Fix `b41a5bc`,
  crítico APROBAR CON CONDICIONES y sonda CDP 5/5 PASS. Queda **PREGUNTA ABIERTA**: el piso de
  12 px (`vista-previa.js:211`) recorta «PULSAR» en horizontal; el claim es solo «recorte vertical
  por línea base corregido».
- §409: la selección fallaba porque `puntoModelo` (`previa-panel.js:5364-5369`) invertía y con
  `caja.escala` mientras la pintura usa `escalaY`: 9/9 aciertos a 340 px, 2/9 a 852 px y 1/9 a
  240 px. Arreglo `5f219d3` + `6748e98`, siete hallazgos DESCARTADOS con sonda y condición de
  `pintarDestino` cerrada por `12fe866`; casos `seleccion`, `ocultos` y `superficies` PASS. Sin
  evidencia de que `escalaPara` pueda emitir `escalaY=0` (matiz menor abierto).
- §410: el emulador **no** es la causa. Pin `32a3d511…` y 34 `cmp` byte-idénticos; `apkc-preview
  preview` del contador da `rc=0`/987 B con rects medidos y, en el gestor, «filter text» SÍ está en
  el modelo con filas de 128 dp que coinciden con el cell. El uso de `escalaTexto` de X en
  `vista-previa.js:1336,1353` explica el recorte; ningún cambio en `preview.go` ni en el gitlink.
- §411: la auditoría móvil midió `scrollWidth=innerWidth` en 390×844 y 360×640 pero
  `right=449` para «Dependencias», `htmlClass=""`/`dataTel=null`, asa 16×10 y `#botones-iconos`
  13×13. Reparación `fd319bd` (cinco `SUPERFICIES_MOVIL`, guard de `mostrar()` contra
  `#vistas > .vista`) verificada por la sonda `vistas` en los dos tamaños, sin controles fuera del
  viewport. **PREGUNTAS ABIERTAS**: tema claro, escala de texto y `reduced motion`, sin lector de
  pantalla ni escala del sistema.
- §412: C1 (un `--escribir` rechazado se reenvía, `previa-panel.js:3740-3755`) CONFIRMADO y
  arreglado en `5f219d3`; C2 RETIRADO porque el intérprete real conserva las barras del texto;
  I2/I4/I5 descartados y seis áreas sin hallazgos. **I3**: el mecanismo del Toast está medido (tres
  modelos, misma tinta, firmas `[1,1,…]`, `[2,2,…]`, `[3,3,…]` y reinicio del `setTimeout`), pero el
  síntoma visible a 0/2/4/6 s sigue sin falsar. Siguen abiertos I5b y la falsación de `launcher.js`.
- §413: cuatro defectos del gestor y el creador con comando ejecutado: nombre sin escapar
  (`ParseError: line 9, column 36`, arreglado en `ad441c6`), crear que ignora
  `borradoDelDisco:false` y `mostrar()` que acepta ids ajenos (ambos con arreglo en `fd319bd`
  verificado por diff pero **pendientes de re-falsación**), y filtro del árbol (arreglado en
  `36d06db`, sonda `filtro=true`). La Fullscreen API no se ejecutó.
- §414: siete bugs del editor; B1 (`$` en reemplazar), B5 (`contextoXml` sin comillas) y B6
  (`renombrarBajo` por prefijo) ejecutados y re-falsados en `36d06db`; B2/B3/B4/B7 confirmados en
  código con consecuencias como hipótesis. Nueve puntos CONFIRMADO, pin `32a3d511…`, veredicto
  APROBAR. **Nota no bloqueante**: la limpieza de `#storepass-firmar` al final del `finally` deja el
  campo lleno durante `verify`/`descargar`, sin impacto de seguridad probado.
- §415: sin vulnerabilidad confirmada en la página: consola escapada, `rutaSegura` rechaza `../`,
  absolutas y `\`, WISP `llamadasFetch=0` sin consentimiento y el zip con `../secreto.txt` se
  rechaza; siete falsos positivos descartados. La hipótesis de la clave en `firmar()` se cerró en
  código con `pass_firmar_finally=true`, quedando solo la nota de §414. Sin `prueba.js`, gates ni
  falsación de `launcher.js`/`wisp.js`.
- §416: oráculo real de ART en Droidloom, cell vuelto a `stopped`. Con 48 dp y «PULSAR» a 18 sp,
  ART **parte en líneas** por defecto (`PU / LS / AR` en `Button`, `PULS / AR` en `TextView`);
  `ellipsize="end"` solo no basta, `singleLine` da elipsis implícita, `maxLines="1"` recorta seco y
  `autoSizeTextType` no achicó en el caso medido. `uiautomator` da `t1` 69×66 px a dos líneas frente
  a 69×36 px con elipsis. `apkc preview` emite el texto íntegro en un rect 48×27 dp y no publica
  `singleLine`/`ellipsize`/`maxLines`/`autoSize`, así que el pintor no puede decidir hoy; el piso de
  12 px del `§408` es una decisión del pintor, no de ART. Investigación registrada en
  `~/Develop/Research/invest-apkc-web-oraculo-texto/` (fila 22 del `INDICE.md`). **La reparación está
  integrada** en el padre `08a8ae7` (gitlink de `studio` `468e7d0`) y **re-falsada por sonda CDP**
  sobre el cambio integrado: `~/.cache/apkc-web/sonda-layout.md:1,14` registra
  `[texto] PASS — la métrica se mide en alphabetic, se restaura top, la tinta no se recorta y ART parte PULSAR en PULS/AR`
  y `[sonda] 6/6 casos en PASS; capturas en /home/leonisauro/.cache/apkc-web/sonda`. Preguntas
  abiertas: `autoSize*` (caso 8 inconclusivo, faltan atributos en el AXML) y
  `ellipsize="end"` + `maxLines="1"` sin `singleLine` (noveno caso sin probar). Sin gates.
- §417: el emisor escribía `0x00` para los seis opcodes de bits y desplazamiento de `long` y el round-trip de dex abortaba con `opcode outside the table this fork measured` (`audit-emisor-java.md:33-48`, `audit-dex-round.md:13-34`). Arreglo en `75f7988`, `0441452`, `dabaa77` y `9a754cc`, que además mide el efecto de pila en los marcos. **Pendiente**: re-falsación de los tests nuevos y build real con los seis opcodes.
- §418: `aapt2` rechaza `quantity="one"` duplicado (`rc=1`) y acepta `-5%` (`rc=0`) mientras el enlazador hacía lo contrario (`audit-recursos-apkc.md:27-47`); `6b339a5` corrige `valores.go` con dos tests. Re-ejecución pendiente.
- §419: la miniatura flotante capturaba el toque en móvil — `pulsaciones 0` con la flotante sobre el botón y `1` al apagarla (`audit-clicks-movil.md:48-53`)—; arreglo `081f4e1`/`43fffe1` con sonda final `[sonda] 6/6` y `[origen] PASS` (322 peticiones). Queda el CDP de diálogos nativos.
- §420: tres evasiones de consentimiento WISP confirmadas (`foo.localhost..`, getters y `toString` mutable, `audit-wisp-2.md:23-67`), corregidas con `8faf5d3`/`809f193`; servidor en lista blanca `a445527`/`e6aada2` con MIME correcto y `.mjs` de sonda `403`. Sin sondeo en vivo de una variante permitida.
- §421: preferencia `z=100000` frente a `siguienteZ=19` y editor `z:80` por encima de la flotante `45` (`critico-historial-z.md:25-36`, `audit-zindex.md:138-152`), más tres defectos de `historial.js` (`audit-historial-2.md:13-36`); arreglo `2eb995c`/`d0f088f`. Re-falsación CDP de diálogos pendiente.
- §422: el partido de líneas multiplicaba el trabajo por 8,7× en el caso plano (93,04 ms y 17200 `measureText`), y `f8ea8b6`/`b0a6095` lo baja a 21,19 ms y 70 medidas (`perf-texto-fix/despues.txt`). Medido con 200 nodos sintéticos; app real y frecuencia de repintado sin medir.
- §423: tras sembrar `test_files/`, `id/list:3` abre la carpeta y ya no publica `fotos`/`leeme.txt` (`id/list:0` sí; con `id/list:4` la ROM canónica abre `Android`, así que la falsación anterior ya no prueba este caso); focal `TestFidelidadIconosGestor` PASS y falsación con «no se puede pulsar la fila 3 de "id/list"», pin `aedcefd…` histórico; sin suite ni gate.
- §424: `valores.go:994` anteponía los seis dígitos sin `ff` y el `dump` daba `#00eeeeee`/`#00333333`; tras anteponer `ff`, focal PASS y oráculo acotado `#ffeeeeee`/`#ff333333` (`f312619`). No se promete el `dump` completo byte a byte ni `#RRGGBB`.
- §425: el pintor de ApkShare usa el color del modelo y el respaldo solo si no se declara, con `#00RRGGBB` opacado y divisor ±12 por componente; oráculo CDP de cinco nodos con 0 píxeles de divisor por `ListView` con `alto: 0`, siete temas `OK`, `prueba: todo en orden` y `7/7` con `[origen] PASS`; sin gates.
- §426: `ejecucion.solicitudesPermisos` publica TODAS las peticiones: `paquete`, `permisos`, `resultados`, `entregada` (solo verdadero si el callback se resolvió) y `helper` en la sintética del estudio; las no entregadas salen con `entregada:false`, sin una etiqueta «pendiente», y el aviso se conserva. Dos focales PASS y ese JSON. Sin `codigo` (el parser de `previewinterprete.go:8923-8927` solo lo lee de un arreglo `[I`), pin `806f2ea…` (histórico).
- §427: el diálogo `#dialogo-peticion-permisos` lee solo el campo estructurado, deduplica SOLO las peticiones normales con `leerDecision(idPermisosApk)` —una decisión guardada no calla a un helper—, botones de 44 px, `Escape` deniega; la decisión de peticiones normales va a `localStorage` con clave `paquete|sha256` y nunca a `sessionStorage`; la petición helper se relanza en cada corrida sin deduplicar ni persistir y no conmuta los ajustes (forma real de `solicitudesPermisos` en `permisos.js:275-304` y dedupe en `:537`); `[origen] PASS` (45 observadas) y `dialogo: 53 comprobaciones, 0 fallos` sobre el árbol final; el
`dialogo: 21 comprobaciones, 0 fallos` del commit original del § queda como registro histórico
(`36-permisos-y-tema.md:147-153`), sin `e2e.sh`.
- §428: `prueba.js` coteja `rutasPermiso(nombre)` contra `rom.json` (5 reglas / 4 permisos con regla) y devuelve `reglas: 5 permisos con regla: 4 fallos: 0`; la falsación mutando `conceder` de `READ_EXTERNAL_STORAGE` da 1 problema y exit 1. `permisos.js` pasa de 19 a 38 etiquetas sin duplicar `SEND_SMS` ni `ACCESS_COARSE_LOCATION`, `RUTAS_ROM` intacto y `dialogo: 21 comprobaciones, 0 fallos` con `[origen] PASS (45 observadas)`; F3 integrada en `9c91350` (studio `2c015d2`), sin gate.
- §429: el usuario reportó «Search...» repetido y todo distorsionado; el modelo real da 23 nodos y
  671 pasos con seis `textoDinamico`, pero el CDP inicial pinta una sola región
  `{x:0,y:64,ancho:360,alto:576,texto:"Search. . ."}` y `sintesis:{filas:6,cabeceras:0}` porque
  `regionesDeLista` leía solo hijos directos y caía a la pista del `EditText`. `medirLineal` con
  `UNSPECIFIED` baja las filas de `alto:336` (y `64,400,736,1072,1408,1744`) a `alto:56`
  (`64,120,176,232,288,344`); el CDP final con `Page.reload` sin `ignoreCache` da `exports.keys:32`,
  cuatro exports presentes, `regiones:[]`, `sintesis:{filas:0,cabeceras:0}` y `nodos:23`. Ese PNG
  `final.png` es **captura histórica del modelo sin `--rom`** (modelo de 21:40, anterior a §433):
  muestra las SEIS apps sembradas, no apps reales; `aud-10-apps-reales.md:14,25` marcó
  `DESCARTADO` su uso como prueba. La captura nueva
  `/home/leonisauro/.cache/apkc-web/apkshare-actual/final-apps-reales.png`, pintada desde
  `preview-apps-reales.json` (`apkc preview --rom rom-pagina.json …/ApkShare/build/app.apk`, pin
  `0db6d96`), da CDP `{"regiones":[],"sintesis":{"filas":0,"cabeceras":0},"nodos":11}` y, leída,
  solo «Apk Share» y «Little File Explorer». La misma auditoría dio `CONFIRMADO` el flujo real
  (`:20-24`, focales `ok github.com/ajinasokan/apkc 0.036s`): sin cadenas fijas en
  `romDeManifiesto`, `--rom` en arranques y relanzada helper, `rom.apps` en `getInstalledPackages`,
  `apps: []` vacío y JSON sin `apps`. Fuera de alcance: altura de fila del device, iconos reales
  (el JSON no publica drawables) y banda negra del sistema; sin gate.
- §430: `rom.json:45-48` y `romPorDefectoJSON` ya traen `/storage/emulated/0/test_files` con
  `test_file1..3.txt` entre `Music/cancion.mp3` y `Android` (antes solo estaba en una ROM temporal);
  el Gestor publica `["Download","Documents","Music","test_files","Android"]` y luego los tres
  ficheros; tres focales PASS (`ok … 0.042s`) y la auditoría `audit-5-testfiles-ruta.md` confirma
  que es la única ruta documentada (§423).
- §431: cinco `critico` en paralelo (`audit-5-regresion-visual.md`, `audit-5-identidad-total.md`,
  `audit-5-testfiles-ruta.md`, `audit-5-evidencia-claims.md` y `audit-5-permisos-robustez.md`);
  CONFIRMADO cerrados el fondo blanco de Notas/Contador con `TEMA_APARATO` y CSS solo para divisor
  y acento, el rollback sin persistencia si `ejecutarPreviewDe` devuelve `null`, el aviso sin cajas,
  el hash real en las vías de build, la identidad `paquete|sha256` unificada y `solicitudesPermisos`
  publicando TODAS las peticiones, también las no entregadas y la sintética del helper. Oráculos
  finales: `prueba: todo en orden`, `7/7 casos en PASS` con `[origen]
  PASS`, `dialogo: 53 comprobaciones, 0 fallos` con `[origen] PASS (45 observadas)` e `identidad:
  33 comprobaciones, 0 fallos` con `[origen] PASS (121 observadas)`; sin gate.
- Hallazgo corregido por el orquestador (relacionado con §431 y §427): `solicitudesDeModelo`
  (`permisos.js`) lee ahora la forma REAL del emulador, `solicitudesPermisos[].permisos` como arreglo;
  antes devolvía `null` con la salida de `apkc preview` y el diálogo no saltaba. Además,
  `.previa-menu-item` (`style.css`) ya no recorta el texto con elipsis. Sin afirmar fidelidad 1:1 ni
  «0 pendientes».
- §432: pin vigente `0db6d9631604f3bcd4ac621885e4eb90c06e2b4a`, guardia vigente en
  `AGENTS.md:125-127`; `af40344cc4a35ce04aebaaf261d01378bc215ba4` (pin con el que se congeló la
  medición, `critico-final-cierre.md:3`), `71956cac29680799c0a8c3aa067598ca8be5e7e4` y
  `aea4de6250936be69709b839ec6764aef97ef87c` quedan como registros históricos fechados. Sobre los 35 `preview*.go` materializados y con
  `geometriafilas_test.go`, `solicitudes_permisos_entregadas_test.go`, `previewromapps_test.go` y
  `volcadoapps_test.go` aparte, once focales PASS (`ok github.com/ajinasokan/apkc 0.177s`):
  `TestLasFilasDelAdaptadorSeApilanDentroDeLaPantalla`, `TestRomElFicheroCoincideConElValorSembrado`,
  `TestPulsarFilaVisibleConHijosRetirados`, `TestAppsDelJsonAlimentanAlPackageManager`,
  `TestRomSinAppsConservaLaListaSembrada`, `TestAvisosDelGestorRegistranUnSoloHelper`,
  `TestSolicitudesPermisos`, `TestConcesionTrasPeticionConGuard`, `TestFidelidadIconosGestor`,
  `TestSolicitudesPermisosEntregadaYNoEntregada` y `TestColorCortoTraeAlfaOpaco`. Las pasadas
  anteriores de ocho (`0.133s`) y cuatro (`0.141s`) focales quedan como registro de entonces, sin
  re-medir los nuevos. La cuarta pregunta abierta del `critico` final
  (`critico-final-cierre.md:35`) quedó cerrada: `TestVolcadoConservaLasAppsDeLaRom`
  (`volcadoapps_test.go:14`) da tres subcasos PASS en §433 (`38:34-36`), con `0.115s` que no se
  confunde con los `0.177s` de los once de este §. Sin suite completa ni gate.
- Recuento de ese cierre: el índice pasó a **402 entradas / 403 filas con cabecera** y `§432`;
  `docs/evidencia.md:9` quedó actualizado a 402 en su preámbulo (`AGENTS.md:11` se actualizó a 392
  en su día y no se tocó en este frente). La reparación del partido de líneas está integrada y
  re-falsada por sonda CDP; F3 quedó integrada y verificada en `9c91350` (studio `2c015d2`), pero no
  se corrió el gate, así que no se afirma «0 pendientes» ni «terminado». Cifra histórica: el recuento
  vigente es 445 entradas / 446 filas con cabecera (`docs/evidencia.md:9`).
- §433: la ROM parcial que genera `studio/instaladas.js` (solo `apps:[{paquete,etiqueta,actividad}]`) ya no sustituye la ROM sembrada: con `--rom` se deserializa `romPorDefectoJSON` y después el fichero encima, de modo que `apps` gana y `almacenamiento.ruta` se conserva; sin `--rom` no hay cambio. Tres focales PASS (`ok github.com/ajinasokan/apkc 0.115s`), falsación sin el merge con `--- FAIL`/exit 1 y oráculo del MISMO wasm de la pestaña sin el error (ApkShare `nodos:11`/`pasos:323`, Gestor `nodos:30` y 35 con `READ_EXTERNAL_STORAGE`), pin `0db6d9631604f3bcd4ac621885e4eb90c06e2b4a`. Sin gate, suite completa ni publicación; el
`critico` del frente cerró con **APROBAR sin hallazgos `CONFIRMADO`**
(`critico-rom-parcial.md:39`), seis ataques `DESCARTADO` (`critico-rom-parcial.md:37-39`). Recuento de ese cierre: el índice pasó a **403 entradas / 404 filas con cabecera** y `§433` (`docs/evidencia.md:9` actualizado a 403); no se afirma «0 pendientes». Cifra histórica: el recuento vigente es 445 entradas / 446 filas con cabecera (`docs/evidencia.md:9`).
- Preguntas abiertas del `critico` final (`critico-final-cierre.md`), no hallazgos `CONFIRMADO`: la
  lista mixta `solicitudesPermisos` ya no está del todo abierta. Se midió un JSON con helper y
  petición real a la vez en `audit-nuevo-helper-extremo.md:14,30-35`, que dio `CONFIRMADO` (MEDIA)
  por el antiguo `some()`; hoy `permisos.js:296-299` usa `crudo.every` con el comentario «en una
  lista mixta gana la petición real», así que la conducta está cubierta y verificada por código
  (`critico-final-cierre.md:13,28`). Queda ABIERTO solo el focal de regresión que ejecute una lista
  mixta en un mismo JSON. Siguen `inciertas`, sin tratar como hallazgos, dos preguntas: si la franja
  de búsqueda se desplaza con la lista —en el Gestor real la cabecera medida `id/header` SÍ se mueve
  `y=0 → -74` (`aud-10-scroll-bandas.md:17,32`), comportamiento actual de la actividad, y la franja
  sintética no se pinta en ese modelo (`regionesLen=0`)— y qué cuenta cada número de
  `{"cerrados":0,"abiertos":5}` en la métrica del menú de `prueba.js`
  (`critico-final-cierre.md:15,30`; hipótesis en `audit-nuevo-menu-gestor.md:15,25-26,39`). No se
  corrió `sonda-layout.js` ni `prueba-identidad-panel.js` en esa ronda.
- **Nota vigente (2026-11-28, §434)**: el criterio Go de Fase F está en verde —dos focales `PASS`,
  `pasos=237477 error=""`, aviso `compose:Text:My apps`, `layout="compose:org.fdroid.MainActivity"`
  con `nodos=5`— frente al bloque histórico de arriba (`:1062-1070`) y a la fila histórica de
  `docs/plan.md:84`, que no se reescriben. Falta la cláusula de la pestaña, en curso en otro
  worktree, y la comparación visual de Fase G: sin gate, publicación ni «Fase F hecha». Recuento:
  índice en 404 entradas / 405 filas con cabecera; no se afirma «0 pendientes».
- §435 (frente B): el modelo ya publicaba `marcado` para los cinco tipos marcables y el pintor solo
  tenía cuatro líneas de prosa/rótulo (`vista-previa.js:171,406,1352,1410`); `1b1ffd4` dibuja formas
  geométricas sin drawables. Sonda CDP `xml-b/sonda-marcado.mjs`: `[sonda] 0/6` antes y `[sonda] 6/6`
  después (CheckBox 57 px, Switch 236 px, RadioButton 60 px, CheckedTextView 50 px, ToggleButton 57 px,
  TextView 0 px) dentro de `40,100,200×48`, `[origen] PASS`; capturas `canvas-despues-*.png` leídas;
  sin gate.
- §436 (frente A): `minWidth`/`minHeight` son un piso medido en ART —13→288 y 13→216, 28→173 y 28→115
  en hoja y contenedor, pero 24→24 y 48→48 bajo `EXACTLY` con peso— implementado en
  `preview.go:95,255,2720,3879,3955,4063,4108` sin campos JSON nuevos; cuatro focales PASS y cinco APK
  de control byte-idénticos. Pregunta abierta: `build --linker go` emite `android:minWidth` como
  TYPE_STRING y ART falla; el enlazador queda por arreglar. Sin gate.
- §437 (frentes E y F): 15 propiedades y 18 tipos en `layout-editor.js:35-51,90-139`, matriz sin campos
  inertes y `hint`/`textColorHint` con ida y vuelta por `EDITOR.cambiar()`; `[arnés-e] 6/6 PASS`.
  Autocompletado: `contextoDeCompletado` devolvía null con prefijo suelto, `javap` confirma
  `(I)Landroid/view/View;`, `[sonda] 12/12` y `[origen] PASS`; deuda de `v.find` (findFocus primero) y
  `this.find` como frontera distinta.
- §438 (frentes G y Compose): `png.Decode` (`preview.go:3373`) no mostraba las fotos JPG;
  `pngDeImagen()` recodifica con canvas + `toBlob("image/png")` y `avisoApkVieja()` avisa sin forzar
  compilación; sonda 5/5, `png=624 bytes`, tres píxeles dentro del ImageView, aviso persistente y argv
  sin `build`, `[origen] PASS`. Compose: `textoDelModelo` devuelve `Emulador aproximado de Compose …`,
  `res/A1.xml` sigue diciendo lo de siempre (`prueba: todo en orden`), sonda 7/7. Sin gate ni frase de
  «Fase G hecha».
- §439: la navegación de 8791 no fallaba con excepción: `visor-recurso.js`, importado por
  `pestana.js:20`, no estaba en la lista blanca de `servidor.js`, el 403 abortó el grafo ESM y
  `vistas.js` no registró sus clics. Con el módulo servido (y en el `SHELL` del SW) la sonda CDP
  pulsea las seis vistas con `body`/sección/hash correctos y cero eventos; `prueba.js` recorre los
  40 módulos del grafo y fallaría si uno vuelve a quedar fuera. `libsimdutf.so.36` quedó en `/usr/lib`
  con `pkexec`, así que chromium headless corre sin `LD_LIBRARY_PATH`. Sin gate ni publicación.
- §440: frontera visual medida en la Fase G. El JSON de F-Droid se regeneró desde el pin canónico
  `a8f184ad…` (35 `preview*.go` `cmp`-idénticos, `apkc-preview` `4fc63dac…`, `fdroid.json`
  `400539ef…`); la sonda CDP pintó con el pintor servido en 8791 (`[origen] PASS`, `ajenas:[]`,
  contador `observadas` no determinista) y terminó con `jobs vivos: 0`, sin chromium ni perfil
  huérfanos, y la sonda de layout
  dio `7/7`. Las dos PNG comparadas muestran F-Droid con tema oscuro, cabecera, iconos y barra
  inferior frente a un lienzo claro con cuatro textos amontonados en `0,0`: frontera visual, no
  fidelidad; no se afirma que F-Droid funcione ni que la Fase G esté hecha. El crítico cerró los dos
  hallazgos anteriores (pin viejo y chromium vivo) y solo faltaba registrar esta entrada; sin gate,
  publicación ni push.
- §441: el clic de fila en la sesión viva no se despachaba porque `aplicaEvento` no atendía
  `cortaFila` (que solo estaba en la pasada) y el arranque JS descartaba `--rom`. Con
  `pulsaFilaPedida` compartido y `modeloDeBytesConOpciones`, tres focales pasan, la falsación negativa
  falla, la sonda wasm da `fin-ordenes=[1:0,2:0,3:0]` con `test_file1..3.txt` y `prueba.js` está en
  orden. Crítico APROBAR sin `CONFIRMADO`; los dos fallos de la suite se reproducen en el pin sin los
  cambios y quedan como deuda del pin `a8f184ad…`. La CDP sobre 8791 confirmó después que el clic real
  publica `test_file1..3.txt` con `apkc:fin-orden codigo 0`; el `FAIL` anterior era un falso negativo
  de la sonda. Pin vigente `b6d89f5…` en ese frente; sin gate ni publicación.
- §442: `Column`/`Row` se apilan como contenedores lineales y los cuatro textos de F-Droid quedan en
  `y=0,24,48,72` (`fdroid.json` `e037fc2b…` regenerado desde el pin fusionado), con golden no Compose
  intacto y tres focales en verde. El measure pass del dex no es publicable: cero
  `placeAt`/`setMeasuredSize`/`remeasure` con `pasos=237477`, causa `composeSetContent` con
  `composerSintetico`; no se inventaron coordenadas ni se publicaron umbrales. Contigüidad sí,
  fidelidad no. El usuario eligió medir en el cell sin cambiar esquema, con procedencia en la
  evidencia; esa medición sigue en curso. Crítico APROBAR sin `CONFIRMADO`; sin gate ni publicación.
- §443: la suite volvió a `ok` por causa real. `cuentaEntera` ya no escribe la cuenta conmutativa
  sobre el índice vivo del bucle (`suma 10`, `add-int` 23x `0x290`; falsación con `/2addr` →
  `--- FAIL`; regresión §66 intacta) y la frontera inerte se estrechó a `os.LookupEnv` con asertos
  nuevos y dos falsaciones. `go test ./...` → `ok … 249.335s` y el crítico lo repitió con
  `ok … 253.716s`, 0 `FAIL`. `banco/banco.sh` sigue sin ejecutarse aquí por falta de `rish`/`sudo`/
  `dexdump`; no se afirma validez ART por analogía.
- §444: la barra inferior de Compose se coloca en centros medidos del cell (display virtual 2,
  `uiautomator dump`, remuestreo anisótropo declarado a 360×640; sin cambio de esquema ni `layout`).
  El primer diff se rechazó por recortar las etiquetas a fragmentos; el rediseño conserva el ancho
  natural y escribe solo el centro, y el crítico leyó `Discover`, `Search` y `My apps` completos y
  sin solape. `fdroid.json` `714e22f6…` con 6 hojas `rect.x`/`rect.y` cambiadas, cuatro focales en
  verde y falsación `--- FAIL`. Queda un `Discover` sobrante arriba y no hay fidelidad de tema,
  cabecera ni iconos; sin gate ni publicación.
- §445: capa de fidelidad visual de F-Droid medida en el cell (17 nodos: cabecera, secciones, siete
  iconos, pastilla y un solo `Discover`) publicada en campos ya existentes, sin esquema nuevo ni
  recorte de texto. Nueve focales `--- PASS`, suite `ok … 263.239s`, `fdroid.json` `c3d6bb9b…`.
  Crítico APROBAR: mejora real frente a §444 y sin regresión; corregido el claim del séptimo icono
  (sí se publica, faltan sus etiquetas). Queda declarada la división en dos renglones de tres cadenas
  por remuestreo anisótropo, con medición CDP pendiente; sin gate ni publicación.
- §446: el menú interno del Gestor pulsaba la fila sintética `id/list:N` por profundidad. El cambio
  en `previa-panel.js` prioriza los nodos `id/menu_*` por prefijo y formato de idRef, sin literales de
  la Gestor; la CDP con marcador pasa de `id/list:0/1` a `0x7f03000c/0x7f030007`, con regresiones
  verdes y crítico APROBAR. Queda incierto que la etiqueta de tema no cambie; la flecha superior es
  otro frente (`getParentFile`). Sin gate ni publicación.
- §447: la consola del emulador conserva el registro de la sesión (`println`, avisos y errores) con
  niveles y tiempo relativo, y el aviso de fin de carga expira solo salvo error reciente. Sonda CDP
  5/5, `prueba.js` en orden y `sonda-layout.js` 7/7 sobre el árbol integrado, conservando el menú de
  §446. ANSI y enlaces intactos. `prueba-pestana.js` sigue rojo con los mismos 35 fallos del prístino:
  cero regresiones, no verde. Crítico APROBAR; sin gate ni publicación.
- §448: el `403` de `registro-sesion.js` era operativo —servidor PID 5889 con la lista blanca
  anterior al fichero nuevo—, no del código ni del SW. Reiniciado como PID 44241: módulo 200, CDP con
  cero 403 y cero errores de carga, wasm y vigilante intactos. Queda abierta la deuda de `SHELL`
  precaché y de vigilancia de `servidor.js`. Sin gate ni publicación.
- §449: la flecha del Gestor es `id/back_button` y en el cell vuelve al padre; en el web fallaba
  porque `File.getParentFile()` no estaba modelado. Stub genérico `objetoDeRuta(ruta[:i])`, Fase 0 con
  canje y restauración verificada, seis criterios en verde, falsación `--- FAIL` y suite
  `ok … 252.918s`. CDP final con capturas de vuelta a la raíz. Crítico APROBAR; queda fuera
  `File.isHidden()`. Sin gate ni publicación.
- §450: el SW de desarrollo de 8791 precachea los 41 módulos del grafo. 13 entradas nuevas en el
  `SHELL` de `servidor.js` y guard en `prueba.js` que conserva el de §439; falsificación rc 1/rc 0 y
  offline con red cortada en el target SW (módulo 200 `fromServiceWorker`, contraejemplo HTML rc 1).
  `sw.js` publicado no se tocó. Servidor relanzado desde `studio/` (PID 60337). Quedan fuera la
  paridad del `sw.js` publicado y la vigilancia de `servidor.js`.
- §451: el `404` de `android-stub.json` era operativo —servidor servido desde un worktree sin el
  JSON ni el jar—, no un bug de página: `pestana.js:3468-3497` ya cae al SDK local. Relanzado desde
  `studio/` (PID 60337): endpoint 200 y CDP con dos respuestas 200, cero 404 y cero mensajes de
  recurso fallido. Sin gate ni publicación.
- §453: J5 quedó cerrada el 2026-11-29 con el stub full de AOSP publicado en el sitio:
  empaquetado `76 ficheros, version d294de1febc4` (zip 11672544 bytes), `surge . publish` con
  `Success`, 76 files, 26.1 MB y `prueba-sitio.js` con `18 comprobaciones bien, 0 mal` (stub.json
  y jar en 200, jar de 2916833 B con sha `e2ddfb55…`, `apksigner v1/v2/v3`, 0 peticiones fuera
  del origen); CDP con perfil limpio sin errores ni 4xx y `verificar-publicacion.sh` en
  `e80031c3…`. Sin gate ni push; cierre de J5, no «0 pendientes».
- Recuento de ese cierre: el índice pasó a 423 entradas / 424 filas con cabecera y `§453`
  (`docs/evidencia.md:9` actualizado); no se afirma «0 pendientes». Cifra histórica: el recuento
  vigente es 445 entradas / 446 filas con cabecera (`docs/evidencia.md:9`).

## §516 — ejecución de decodificación WebP real

El 2026-12-02, `libglide-webp.so` extraída de `watch-base-runtime.apk` decodificó una imagen WebP
de 2×2 recibida por JNI como `byte[]`; la Bitmap retornó al DEX, cuyos getters verificaron sus
dimensiones, stride y primer píxel; los 16 bytes RGBA coincidieron con cuatro píxeles rojos opacos.
El caso pasa en Go nativo y Go/WASM/Node. En Chromium, Studio terminó 270 comprobaciones con cero
fallos; el worker WASM cargó la DSO, ejecutó el DEX de fixture y publicó `DECODE_OK`. `nativearm64`
pasa en ambos targets y el ejecutable WASM mide 19.759.145 bytes (SHA `dbd2cc6f…`). La suite Go
amplia pasó en 122.490 s con seis pruebas externas omitidas. Esto cierra una ruta de
decodificación concreta, no la ejecución de una app completa ni la cobertura general de Glide,
Bionic, ART o JNI. La suite amplia completa sigue dependiendo de seis fixtures externos. Detalle,
comandos y límites: [`docs/evidencia/117-glide-webp-real-decode.md`](evidencia/117-glide-webp-real-decode.md).

## §517 — Bitmap nativa visible en ImageView

El 2026-12-02, extendí la APK fixture de Glide para que `onCreate` infle un XML, encuentre un
`ImageView` y le asigne la Bitmap que retorna la DSO real. El modelo recibe la misma imagen de 2×2
con los cuatro píxeles RGBA exactos. La prueba focal pasa en Go nativo y Go/WASM/Node; Chromium
ejecutó esa APK en el worker y verificó el `idRef`, dimensiones, píxeles y `DECODE_OK`. La prueba de
pestaña terminó 270 comprobaciones con 0 fallos; el canvas contenía 128.880 píxeles rojos, hubo 547
peticiones del origen y 0 WebSockets. `setImageBitmap(null)`, `setImageResource(0)` y un Drawable
opaco limpian la imagen XML anterior. La suite Go amplia pasó en 128.094 s con seis pruebas externas
omitidas. APK fixture: 158.972 bytes, SHA `ecadfbf1…`; WASM: 19.798.666 bytes, SHA `58c2834b…`.
Esto conecta una ruta real de Glide con la salida del preview; todavía es una APK mínima, no la
aplicación Watch completa ni soporte general de bitmap. Comandos y límites:
[`docs/evidencia/118-glide-bitmap-imageview-preview.md`](evidencia/118-glide-bitmap-imageview-preview.md).

## §518 — funciones JNI para strings

El 2026-12-02, el guest ARM64 representa strings Java en UTF-16 e implementa `NewString`,
`NewStringUTF`, las dos longitudes JNI y las dos parejas `GetString*Chars`/`ReleaseString*Chars`.
El codec modified UTF-8 maneja NUL como `C0 80`, caracteres suplementarios mediante pares sustitutos
y rechaza entradas mal formadas; las vistas se copian al heap guest y exigen liberación explícita.
El puente conserva la identidad de un String Dalvik durante la llamada nativa y convierte un String
retornado por JNI de vuelta a Dalvik. Una APK fixture con `libnative_string_length.so` consulta el
slot 168 de `JNIEnv` y produce `7` y `0` para `Hola ñ` y null. La prueba focal pasa en Go nativo y
Go/WASM/Node; Chromium completa 270 comprobaciones, 0 fallos, 573 peticiones del mismo origen y
0 WebSockets. La suite Go amplia pasa en 127.315 s con seis pruebas externas omitidas. WASM mide
19.833.194 bytes; APK fixture SHA `0172849e…`, WASM SHA `d52203cf…`. No implementa regiones,
`GetStringCritical`, campos JNI, callbacks ni ART/Bionic general; el retorno de sustitutos aislados
se reemplaza al convertir UTF-16 a texto Dalvik. Detalle, comandos y límites:
[`docs/evidencia/119-jni-string-apis-go-wasm.md`](evidencia/119-jni-string-apis-go-wasm.md).
El índice contiene 488 entradas (489 filas con cabecera).

## §519 — strings JNI: regiones y acceso crítico

El 2026-12-02, añadí slots JNI 220/221 para `GetStringRegion` y `GetStringUTFRegion`, y 224/225
para `GetStringCritical`/`ReleaseStringCritical`. Las regiones validan inicio y longitud antes de
escribir; UTF-16 conserva unidades sustitutas y modified UTF-8 no añade terminador. El acceso crítico
es una copia guest acotada que debe liberarse con la misma referencia. La prueba lee los slots reales
de `JNIEnv`, compara bytes y prueba que un rango fuera de límites falla sin copiar. Pasa en Go nativo
y Go/WASM/Node. La suite amplia pasa en 138.154 s con seis fixtures externos omitidos. La batería
Chromium pasa 270/0 con la APK JNI de §518, 580 solicitudes del mismo origen y cero WebSockets; esa
APK ejercita `GetStringUTFLength`, no las funciones nuevas de §519. WASM mide 19.837.285 bytes,
SHA `4b4b93f7…`; APK fixture SHA `0172849e…`. No se implementa el manejo de excepciones JNI como
ART, y las regiones/string-critical de arreglos quedan aparte. Evidencia:
[`docs/evidencia/120-jni-critical-y-regiones.md`](evidencia/120-jni-critical-y-regiones.md). El
índice actual contiene 490 entradas (491 filas con cabecera).

## §520 — campos de instancia JNI `int` y `long`

El 2026-12-02, `GetFieldID` dejó de devolver el ID fijo y cachea handles por clase, nombre y firma.
JNI lee y escribe campos de instancia `int` y `long` mediante la identidad del objeto Dalvik; el
`long` conserva 64 bits con signo. Una APK fixture con DEX y dos `.so` ARM64 invoca ambas parejas
`Get/Set*Field`, incrementa cada campo dos veces y produce `7, 0, 1, 2, 1, 2`. El caso pasa en Go
nativo y WASM/Node; Chromium/WASM termina 270/0, con 595 solicitudes del mismo origen y cero
WebSockets. La suite amplia Go pasó en 139.427 s excluyendo seis pruebas que requieren fixtures
locales ausentes. APK: 3.069 bytes, SHA `40e34877…`; WASM: 19.839.584 bytes, SHA `4a1cde93…`.
La corrida completa sin exclusiones falló en tres pruebas al no encontrar `APK_FDROID` y
`preview-post.json`. No cubre campos estáticos, otros tipos, JNI completo ni ART/Bionic; las dos
DSO de campos son ARM64 sintéticas. Evidencia y comandos:
[`docs/evidencia/121-jni-campos-instancia-int-long.md`](evidencia/121-jni-campos-instancia-int-long.md).

## §521 — campos JNI de referencia con identidad Dalvik

`GetObjectField` y `SetObjectField` (`JNIEnv` slots 95/104) ahora resuelven IDs cacheados de campos
con descriptor `L...;`. El guest crea handles locales del objeto referenciado y compara su identidad
con `IsSameObject`; al escribir, el objeto vuelve al mapa de campos del objeto Dalvik sin copiarlo.
El adaptador mantiene también la identidad de strings y bitmaps que pasan por JNI. La prueba de
integración ejecuta una cuarta DSO ARM64 sintética desde una APK fixture: la native compara el
objeto leído con el argumento que escribió y el código DEX comprueba la misma identidad en el heap.
La salida amplía la fixture anterior de `7, 0, 1, 2, 1, 2` a
`7, 0, 1, 2, 1, 2, 1, 1`.

Pasan las pruebas focales en Go nativo y WASM/Node; la suite amplia Go terminó en 138.013 s con seis
pruebas que dependen de fixtures externos ausentes excluidas. Chromium ejecutó la APK dentro del
worker Go/WASM: 270 comprobaciones, cero fallos, 595 solicitudes del mismo origen y cero WebSockets.
La APK mide 3.720 bytes (`3f26f0e6…`) y el WASM 19.858.792 bytes (`b74d2beb…`). Los campos de
array, los estáticos, la validación de tipo y las excepciones JNI siguen fuera; la DSO es sintética,
así que no implica soporte general de bibliotecas nativas. Evidencia:
[`docs/evidencia/122-jni-campos-referencia-instancia.md`](evidencia/122-jni-campos-referencia-instancia.md).

## §522 — campos estáticos JNI compartidos con DEX

El guest implementa `GetStaticFieldID` y `Get/SetStaticObjectField`, `Get/SetStaticIntField` y
`Get/SetStaticLongField`. Los IDs de campo distinguen si son estáticos y conservan la caché por
clase/nombre/firma; el adaptador de la máquina lee y escribe `claseDalvik.estaticos`. La APK fixture
incluye dos DSO ARM64 que incrementan campos `int` y `long` dos veces. El DEX imprime los resultados
de JNI y vuelve a leer ambos campos, confirmando que los dos lados comparten almacenamiento; la
salida de catorce valores es `7, 0, 1, 2, 1, 2, 1, 1, 1, 2, 2, 1, 2, 2`. Los tests de slots además
cubren campos estáticos de objeto, identidad, `null` y rechazo cruzado entre IDs estáticos y de
instancia.

La APK pasa en Go nativo, WASM/Node y Chromium. `prueba-pestana.js` termina 270/0 con 600 solicitudes
locales y cero WebSockets; la suite Go amplia terminó en 144.239 s con seis pruebas que requieren
fixtures ausentes excluidas. APK: 4.916 bytes (`a7da268e…`); WASM: 19.886.047 bytes (`2d327041…`).
La ruta solo cubre estáticos `int`, `long` y clase `L...;`. La consulta nativa no ejecuta `<clinit>`;
los arrays, otros primitivos y la semántica ART de asignabilidad/acceso/excepciones siguen abiertos.
Evidencia: [`docs/evidencia/123-jni-campos-estaticos.md`](evidencia/123-jni-campos-estaticos.md).

## §523 — campos JNI con arreglos de referencias

Los getters y setters JNI de campos ahora aceptan firmas de arrays DEX tanto de instancia como
estáticos. `GetArrayLength`, `GetObjectArrayElement` y `SetObjectArrayElement` consultan y mutan el
`arregloDalvik` manteniendo handles e identidad. La APK fixture usa una DSO ARM64 sintética para
cambiar `Object[] items`; luego el DEX confirma que el elemento escrito es el mismo objeto y emite
`2, 1`. Los slots prueban también un campo estático `Object[]` directamente.

El APK pasa en Go nativo y Go/WASM/Node; Chromium pasa 270/0, con 602 solicitudes locales y cero
WebSockets. La suite Go amplia con seis fixtures externas ausentes excluidas terminó en 138.053 s;
sin exclusiones faltaron `APK_FDROID` y `preview-post.json`, por lo que esa corrida completa no se
marca verde. El APK mide 5.625 bytes (`cec80697…`), y el WASM mide 19.907.976 bytes
(`f8fe6d6c…`). El acceso de elemento cubre arrays de referencias; no se implementan aquí los accesos
tipados para arrays primitivos, asignabilidad/`ArrayStoreException` ni excepciones JNI pendientes.
La inicialización de clase ante campos estáticos se mide en §524, sin equivalencia general con ART.
Evidencia: [`docs/evidencia/124-jni-campos-arrays.md`](evidencia/124-jni-campos-arrays.md).

## §524 — JNI inicializa la clase antes del acceso estático

El guest llama al hook de inicialización en `GetStaticFieldID` y antes de leer o escribir el campo.
`maquinaDalvik` lo conecta con el estado DEX de `<clinit>`, inicializa la jerarquía de clases y
reconoce un estático restaurado que ya cambió frente al valor inicial. La APK fixture tiene una
clase que calcula `initialized=39` desde un método DEX y cuenta `runs`; la DSO usa `FindClass`,
`GetStaticFieldID` y `GetStaticIntField`. Dos llamadas nativas y la lectura DEX final muestran
`39, 39, 39, 1`, con una sola ejecución del inicializador.

Pasa en Go nativo, WASM/Node y Chromium; `prueba-pestana.js` termina 270/0, con 602 solicitudes
locales y cero WebSockets. La suite Go amplia pasa en 146.922 s con seis pruebas de artefactos
externos ausentes excluidas. El WASM mide 19.915.024 bytes (`f3212a6e…`); la APK mide 6.362 bytes
(`d98609b6…`). La inicialización cubierta depende de que el DEX y las APIs invocadas sean
interpretables; concurrencia, verificación/acceso ART y la cadena completa de errores de
inicializador siguen fuera. Evidencia: [`docs/evidencia/125-jni-inicializacion-clase.md`](evidencia/125-jni-inicializacion-clase.md).

## §525 — accesores JNI de campos primitivos

Los slots de `Get/SetBooleanField`, `ByteField`, `CharField`, `ShortField`, `FloatField` y
`DoubleField` ya están instalados para campos de instancia y estáticos. El guest normaliza boolean,
recorta byte/char/short con su signo correspondiente y transfiere `float`/`double` por `s0`/`d0`.
Los tests directos verifican los seis tipos en ambos modos. Una APK DEX con una DSO ARM64 sintética
incrementa el campo byte desde 126; dos llamadas producen `127, -128` y el DEX observa el wrap.

Go nativo y WASM/Node pasan los slots y la APK fixture. Chromium pasa 270/0 con 632 solicitudes
locales y cero WebSockets; la APK mide 6.964 bytes (`0ce6dbcb…`) y el WASM de producción
19.939.644 bytes (`93b3fcf1…`). La fixture Chromium carga `libnative_byte_field_fixture.so` y
produce 22 líneas iguales a Go/WASM. La suite Go amplia no se repitió para este slice. Los accesores
de campo primitivo están cubiertos, pero las APIs de arreglos primitivos, llamadas JNI generales,
excepciones ART y compatibilidad general de ELF/Bionic siguen pendientes. Evidencia:
[`docs/evidencia/126-jni-campos-primitivos.md`](evidencia/126-jni-campos-primitivos.md).

## §526 — intercambio JNI de `int[]` entre DEX y ARM64

El guest implementa `NewIntArray`, `Get/ReleaseIntArrayElements`, las regiones de lectura/escritura
y el acceso crítico para `int[]`. El puente DEX crea el arreglo dentro del guest, lo entrega como
argumento nativo y copia el contenido modificado de regreso al arreglo Dalvik. Una APK fixture
contiene una DSO ARM64 que suma 7 al índice 1 de `{4,10,2}`; DEX recibe `17` como retorno y vuelve a
leer `17` en el mismo elemento.

La prueba directa verifica longitud, `isCopy`, commit/abort, regiones, acceso crítico y rango
inválido. Pasa en Go nativo y WASM/Node; Chromium/WASM termina 270/0, con 575 solicitudes locales y
cero WebSockets. APK: 7.581 bytes (`96a6c263…`); WASM: 19.981.038 bytes (`9baf95aa…`). La
integración cubre solo `int[]`: faltan los otros arreglos primitivos, arrays creados/devueltos por
JNI y excepciones ART. La DSO es sintética, por lo que no demuestra compatibilidad general con
Bionic ni con apps completas. Evidencia: [`docs/evidencia/127-jni-int-arrays.md`](evidencia/127-jni-int-arrays.md).

## §527 — JNI conserva `long[]` de 64 bits entre DEX y ARM64

El guest añade creación, elementos, regiones y acceso crítico para `long[]`; el puente DEX conserva
la identidad y sincroniza los cambios al volver de la DSO. La prueba directa cubre valores por
encima de 32 bits, negativos, regiones, commit/abort, acceso crítico, referencias local/global y
rechaza longitudes/regiones inválidas y arreglos de tipo incorrecto.

La APK de prueba envía `{4,1099511627786,2}` a una DSO ARM64; las instrucciones de 64 bits suman 7
al elemento 1. El método JNI devuelve `1099511627793` y el mismo valor se vuelve a leer desde el DEX.
Las pruebas focales pasan en Go nativo y WASM/Node. Chromium pasa 270/0 con 588 solicitudes locales
y cero WebSockets. APK: 8.208 bytes (`1412e24c…`); WASM: 20.026.189 bytes (`998a3b87…`). La
integración todavía no cubre `boolean[]`, `char[]`, `short[]` ni `double[]`; tampoco arrays creados o
devueltos por JNI ni excepciones ART. La DSO sintética no demuestra Bionic general ni una app real
completa. Evidencia: [`docs/evidencia/128-jni-long-arrays.md`](evidencia/128-jni-long-arrays.md).

## §528 — JNI normaliza `boolean[]` y devuelve cambios al DEX

El guest añade creación, elementos, regiones y acceso crítico para el descriptor `[Z`, que distingue
`boolean[]` de `byte[]` aunque ambos usen un byte por elemento. Cualquier valor JNI distinto de
cero se normaliza a `JNI_TRUE`; cero permanece en `JNI_FALSE`. La prueba directa verifica
`JNI_ABORT`, `JNI_COMMIT`, lectura/escritura de regiones, acceso crítico, referencias local/global,
longitud inválida y rechazo cruzado entre `boolean[]` y `byte[]`.

Una APK fixture crea `{false,false,true}` y llama una DSO ARM64 que lee el tercer elemento, lo copia
al primero y devuelve `1`. DEX imprime el retorno y confirma que el primer elemento quedó en
`true`. La suite `nativearm64` pasa completa en Go nativo y WASM/Node; la APK integrada también pasa
en ambos. Chromium termina 270/0 con 602 solicitudes locales y cero WebSockets, con la APK JNI en el worker. APK: 8.843 bytes (`acd8ec1a…`); WASM:
20.049.778 bytes (`74b14156…`). Siguen pendientes `char[]`, `short[]`, `double[]`, arrays creados o
devueltos por JNI y excepciones ART. La DSO sintética no prueba Bionic general. Evidencia:
[`docs/evidencia/129-jni-boolean-arrays.md`](evidencia/129-jni-boolean-arrays.md).

## §529 — JNI conserva signo y ancho de `char[]` y `short[]`

El guest comparte almacenamiento de 16 bits, pero aplica los descriptores `[C` y `[S` por separado.
La ruta JNI implementa creación, elementos, regiones y acceso crítico; el puente DEX pasa valores
`char` como UTF-16 sin signo y valores `short` con signo. Tests directos cubren elementos, abort,
commit, regiones, referencias local/global, tipos cruzados y límites.

La APK DEX/DSO suma 7 al `char` 65530: JNI devuelve `65537` y DEX lee el valor almacenado `1`.
La DSO usa extensión de signo para el `short` -32760, suma 10 y DEX observa `-32750` tanto en el
retorno como en el arreglo. `nativearm64` completo y la APK focal pasan en Go nativo y WASM/Node;
Chromium ejecuta el fixture con 270/0, 632 solicitudes locales y cero WebSockets. APK: 10.075 bytes
(`eb397294…`); WASM: 19.833.632 bytes (`bac11c68…`). Evidencia:
[`docs/evidencia/130-jni-char-short-arrays.md`](evidencia/130-jni-char-short-arrays.md).

La suite completa de raíz en Go nativo termina `ok github.com/ajinasokan/apkc 133.661s` al excluir
las seis pruebas que requieren `android-stub-34-full.jar`, `APK_FDROID` o `preview-post.json`.
Sin exclusiones, la suite falla por esos artefactos ausentes. Bajo WASM, la suite de raíz también
incluye pruebas host-only que fallan al abrir pipes de `os/exec`; el paquete `nativearm64` y la
prueba DEX focal sí pasan en ese target. Siguen pendientes `double[]`, arrays creados/devueltos por
JNI y excepciones ART.

## §530 — JNI crea y modifica `double[]` entre DEX y ARM64

El guest Go añade `NewDoubleArray`, elementos, regiones y acceso crítico, con descriptor `[D`,
aliases locales/globales y transferencia de bits IEEE-754 de 64 bits. Una APK DEX/DSO ARM64 entrega
`{1.0, 4.0, 8.0}`; el `.so` obtiene el buffer por los slots JNI 190/198, modifica `4.0` a `2.0` con
operaciones sobre sus bits y lo libera. DEX verifica retorno `1` y el elemento actualizado `2.0`.

La prueba directa cubre abort/commit, regiones, acceso crítico, referencias, actualización de alias
y rechazo de longitud/rango inválidos. `nativearm64` completo pasa en Go nativo; la prueba directa y
la APK integrada pasan también en WASM/Node. La suite de raíz termina `ok github.com/ajinasokan/apkc
146.749s` con las seis pruebas dependientes de `android-stub-34-full.jar`, `APK_FDROID` y
`preview-post.json` excluidas. Chromium, con SDK 34, termina **270 comprobaciones bien, 0 mal**, 648
solicitudes del mismo origen y cero WebSockets; el worker carga `libnative_double_array_fixture.so`
y DEX recupera el valor modificado. APK: 10.722 bytes (`cb616645…`); DSO: 4.928 bytes
(`d3010b66…`); WASM: 19.880.287 bytes (`8f70a478…`). Evidencia:
[`docs/evidencia/131-jni-double-arrays.md`](evidencia/131-jni-double-arrays.md).

## §531 — JNI crea y devuelve arrays primitivos al DEX

Los ocho slots `New*Array` (boolean, byte, char, short, int, long, float y double) ahora registran
sus handles como referencias locales. `Guest.PrimitiveArray` copia los valores hacia Dalvik con el
descriptor y las reglas de ancho/signo correctas; al retornar de un método JNI, el intérprete
comprueba el tipo declarado y cierra el frame nativo para liberar el handle.

El test directo crea todos los tipos y confirma su descriptor y datos. Una APK DEX/DSO crea `[D`,
escribe `{0.0, 2.0}` con `GetDoubleArrayElements` y lo devuelve; DEX comprueba longitud y ambos
valores. `nativearm64` completo pasa en Go y WASM/Node, la prueba integrada pasa en ambos, y la suite
raíz termina `ok github.com/ajinasokan/apkc 150.133s` con seis exclusiones por fixtures externas.
Chromium ejecuta la APK con 270/0, 632 solicitudes locales y cero WebSockets. WASM de producción:
19.898.926 bytes (`4625a0cd…`); APK: 11.368 bytes (`dd7ce906…`); DSO: 4.928 bytes
(`e2fdaa5f…`). Evidencia: [`docs/evidencia/132-jni-primitivas-creadas-retornadas.md`](evidencia/132-jni-primitivas-creadas-retornadas.md).

Siguen pendientes `NewObjectArray` y arrays de referencias creados/devueltos por JNI, llamadas JNI
con argumentos o retorno escalar `double`, asignabilidad y `ArrayStoreException`, errores/callbacks
ART y compatibilidad general de Bionic. Esta APK fixture verifica una ruta, no compatibilidad de
todas las apps.

## §532 — JNI crea y devuelve arrays de referencias

`JNIEnv.NewObjectArray` (slot 172) crea una referencia local con el descriptor de componente, la
longitud pedida y el elemento inicial en cada posición. El guest permite consultar longitud y
elementos o reemplazarlos. Al volver de JNI, el preview copia el array como `arregloDalvik`, valida
el descriptor declarado y conserva la identidad de los elementos repetidos al envolver Strings y
Bitmaps.

El test directo comprueba creación de `String[2]`, identidad JNI, cambio de un elemento a `null`,
longitud negativa, tipo inicial incompatible y limpieza del frame. La APK DEX/DSO obtiene
`java/lang/String` con `GetObjectClass`, llama a `NewObjectArray` y devuelve el resultado; DEX
observa longitud 2 y que los dos slots son la misma referencia. `nativearm64` completo pasa en Go y
WASM/Node; la suite raíz termina `ok github.com/ajinasokan/apkc 147.086s` con seis exclusiones por
fixtures ausentes. Chromium: 270/0, 602 solicitudes locales, cero WebSockets. WASM: 19.919.169 bytes
(`f0bc6854…`); APK: 11.967 bytes (`489299cc…`); DSO: 4.928 bytes (`f4cc4218…`). Evidencia:
[`docs/evidencia/133-jni-object-arrays-newobjectarray.md`](evidencia/133-jni-object-arrays-newobjectarray.md).

Siguen pendientes asignabilidad general de clases/interfaces, covarianza de retorno, arrays
anidados creados en JNI, `ArrayStoreException`, excepciones JNI y semántica ART completa. La
integración solo verifica una ruta `String[]` y no afirma compatibilidad general de apps.


## §533 — JNI transporta argumentos y retornos escalares `double`

El guest Go acepta argumentos `float` y `double` mezclados en V0–V7 de AAPCS64 y devuelve el
valor escalar desde los 64 bits inferiores de V0. El puente JNI asigna `D` a los registros FP,
acepta `D` como descriptor de retorno y lo copia a DEX.

Una APK DEX/DSO comprueba `NativeBridge.mixDouble(float, double)`: `1.5f + 2.625` devuelve `4.125`.
La prueba de CPU ejecuta instrucciones ARM64 con S0, D1 y D0. `nativearm64`, la APK y la suite raíz
(con seis exclusiones por fixtures ausentes) pasan en Go nativo; la ruta integrada también pasa en
WASM/Node. WASM de producción: 19.922.115 bytes (`49cd4558…`). Chromium termina 270/0, con 597
solicitudes locales y cero WebSockets. APK: 12.505 bytes (`380665f9…`); DSO: 4.928 bytes
(`a801e2b8…`). Evidencia: [`docs/evidencia/134-jni-double-escalar.md`](evidencia/134-jni-double-escalar.md).

Esto cubre argumentos y retornos escalares `float`/`double` en la ruta medida, no las restantes
operaciones JNI, callbacks, excepciones ART ni compatibilidad general de Bionic o de aplicaciones.
F0 sigue abierto.


## §534 — JNI valida asignabilidad dinámica de arrays de referencias

El guest conserva el descriptor de runtime de cada elemento en arrays creados por JNI, y consulta
la jerarquía de clases e interfaces del DEX antes de inicializar o mutar `Object[]`. También aplica
covarianza recursiva de arrays, y reconoce `Object`, `Cloneable` y `Serializable` como padres de
arrays. Si la metadata externa no alcanza para decidir, rechaza el store sin tocar el valor anterior.

Una APK DEX/DSO ARM64 almacena `Child` en `Base[]` y en `Marker[]`; DEX confirma ambas escrituras.
La misma prueba invoca JNI con `String[]` y un `Object`, y verifica error estable y slot intacto.
`nativearm64` focal pasa en Go y WASM/Node; la APK DEX/DSO y la suite raíz (143.542 s, seis fixtures
externas excluidas) pasan. WASM: 19.931.999 bytes (`7fc0fbba…`); APK: 13.245 bytes (`e2a65818…`);
DSO: 4.928 bytes (`db8fce49…`). Chromium termina 270/0 con 602 solicitudes locales y cero
WebSockets; el worker ejecuta la fixture sin error. Evidencia:
[`docs/evidencia/135-jni-arrays-asignabilidad-runtime.md`](evidencia/135-jni-arrays-asignabilidad-runtime.md).

El guest aún convierte un store inválido en error de ejecución en lugar de dejar una
`ArrayStoreException` pendiente que DEX pueda capturar. Las relaciones que dependan de metadata
externa incompleta se rechazan; ART/Bionic general y compatibilidad total permanecen pendientes.

## §535 — JNI propaga `ArrayStoreException` hasta los handlers DEX

Una escritura incompatible desde la DSO crea una excepción pendiente con clase/mensaje. JNI puede
consultarla con `ExceptionCheck`/`ExceptionOccurred` y limpiarla con `ExceptionClear`; `Throw` y
`ThrowNew` tienen cobertura focal. Al regresar de ARM64, el puente Go entrega la excepción al DEX,
donde el `catch (ArrayStoreException)` la captura. La APK fixture y las pruebas focales pasan en Go,
WASM/Node y Chromium. La prueba de pestaña termina 270/0, 597 solicitudes locales y cero WebSockets, y valida el marcador final del `catch` DEX;
WASM mide 20.253.945 bytes (`3ace9414…`) y APK 14.032 bytes (`7eece404…`). La suite raíz con seis
exclusiones de fixtures externas termina `ok github.com/ajinasokan/apkc 137.487s`. La semántica
general de excepciones JNI/ART y la política para seguir usando JNI mientras hay una excepción
pendiente siguen abiertas. Evidencia:
[`docs/evidencia/136-jni-excepciones-pendientes-arraystore.md`](evidencia/136-jni-excepciones-pendientes-arraystore.md).

## §536 — una DSO ARM64 llama métodos Java DEX por `jmethodID`

Se implementan `CallVoidMethodA` y `CallIntMethodA` con `GetMethodID`. La APK fixture invoca
`recordNative(int)` desde la DSO, modifica el objeto DEX y consulta el campo con una segunda llamada;
DEX recibe `37` en el retorno y `37` en el campo. La salida termina también con el marcador de captura
`ArrayStoreException caught by DEX`. Go nativo y WASM/Node pasan las pruebas focales; Chromium
termina 270/0 con 571 solicitudes locales y cero WebSockets. WASM mide 20.277.138 bytes
(`f8a8d555…`), APK 14.790 bytes (`928017b9…`), DSO 4.928 bytes (`8f9a143b…`). La suite raíz con
seis exclusiones externas termina `ok github.com/ajinasokan/apkc 138.477s`. No están cubiertas las
demás familias `Call*Method`, sus variantes `V`, llamadas a APIs Java externas ni la resolución
general de callbacks. Evidencia:
[`docs/evidencia/137-jni-callbacks-java-desde-dso.md`](evidencia/137-jni-callbacks-java-desde-dso.md).

## §536 — una DSO ARM64 llama métodos Java DEX por `jmethodID`

Se implementan `CallVoidMethodA` y `CallIntMethodA` con `GetMethodID`. La APK fixture invoca
`recordNative(int)` desde la DSO, modifica el objeto DEX y consulta el campo con una segunda llamada;
DEX recibe `37` en el retorno y `37` en el campo. La salida termina también con el marcador de captura
`ArrayStoreException caught by DEX`. Go nativo y WASM/Node pasan las pruebas focales; Chromium
termina 270/0 con 571 solicitudes locales y cero WebSockets. WASM mide 20.277.138 bytes
(`f8a8d555…`), APK 14.790 bytes (`928017b9…`), DSO 4.928 bytes (`8f9a143b…`). La suite raíz con
seis exclusiones externas termina `ok github.com/ajinasokan/apkc 138.477s`. No están cubiertas las
demás familias `Call*Method`, sus variantes `V`, llamadas a APIs Java externas ni la resolución
general de callbacks. Evidencia:
[`docs/evidencia/137-jni-callbacks-java-desde-dso.md`](evidencia/137-jni-callbacks-java-desde-dso.md).

## §537 — una DSO ARM64 retorna un objeto de un callback DEX

`CallObjectMethodA` ejecuta `readPayload()Ljava/lang/Object;` y crea un handle local para el objeto
retornado por DEX. La DSO devuelve ese `jobject` al método nativo y la APK compara la referencia con
la instancia original; imprime `1`. Pasa en Go nativo, WASM/Node y Chromium; Chromium termina 270/0,
595 solicitudes locales y cero WebSockets. WASM mide 20.281.274 bytes (`9469e2e4…`), APK 15.446
bytes (`c77fa51b…`) y la nueva DSO 4.928 bytes (`9be4ac97…`). La suite raíz con seis exclusiones
termina `ok github.com/ajinasokan/apkc 136.678s`. Las demás familias y variantes de callbacks JNI,
APIs Java externas y resolución completa de IDs siguen pendientes. Evidencia:
[`docs/evidencia/138-jni-object-callbacks.md`](evidencia/138-jni-object-callbacks.md).

## §538 — una DSO ARM64 invoca un callback DEX con retorno booleano

`CallBooleanMethodA` ejecuta `isPositive(int)` desde la DSO, transporta `jvalue.i` y normaliza a
`JNI_TRUE`/`JNI_FALSE`. La APK prueba `isPositive(5)` y `isPositive(0)`, con salida `1, 0`. Go
nativo, WASM/Node y Chromium pasan; Chromium termina 270/0 con 603 solicitudes locales y cero
WebSockets. WASM: 20.283.193 bytes (`0f404451…`); APK: 16.096 bytes (`86d1b95b…`); DSO: 4.928
bytes (`036b3974…`). Suite raíz: 141.420 s con seis exclusiones externas. Evidencia:
[`docs/evidencia/139-jni-boolean-callbacks.md`](evidencia/139-jni-boolean-callbacks.md).

## §539 — una DSO ARM64 pasa argumentos y retorna `long` por callback DEX

`CallLongMethodA` pasa `1099511627786` como `jvalue.j`; `addSeven(long)` en DEX suma 7 y la DSO
retorna `1099511627793`, sin truncamiento de 32 bits. Go nativo, WASM/Node y Chromium pasan;
Chromium termina 270/0, 588 solicitudes locales y cero WebSockets. WASM: 20.284.943 bytes
(`0c4ea5c9…`); APK: 16.739 bytes (`e6b4ebeb…`); DSO: 4.928 bytes (`f36d179c…`). La suite raíz
con seis exclusiones termina en 142.059 s. Evidencia:
[`docs/evidencia/140-jni-long-callbacks.md`](evidencia/140-jni-long-callbacks.md).

## §540 — una DSO ARM64 recibe un `double` desde callback DEX

`CallDoubleMethodA` (slot 60) invoca `readCallbackDouble()D`, lee `return-wide` como bits IEEE-754 y
entrega `3.125` en `D0`. El test directo comprueba los 64 bits y la APK valida el cruce completo con
una DSO ARM64. Go nativo, WASM/Node y Chromium pasan; Chromium termina 270/0 con 583 solicitudes
locales y cero WebSockets. WASM: 20.288.673 bytes (`016d8616…`); APK: 17.389 bytes (`9946e254…`);
DSO: 4.928 bytes (`43ce93b8…`). La suite raíz con seis exclusiones termina en 150.317 s. Evidencia:
[`docs/evidencia/141-jni-double-callbacks.md`](evidencia/141-jni-double-callbacks.md).

## §541 — una DSO ARM64 recibe un `float` desde callback DEX

`CallFloatMethodA` (slot 57) invoca `readCallbackFloat()F`, interpreta `return` como bits IEEE-754 y
entrega `1.625` en `S0`. El test directo confirma los 32 bits y la APK valida el cruce completo con
una DSO ARM64. Go nativo, WASM/Node y Chromium pasan; Chromium termina 270/0 con 610 solicitudes
locales y cero WebSockets. WASM: 20.291.735 bytes (`24b22b77…`); APK: 18.048 bytes (`75b2ced6…`);
DSO: 4.928 bytes (`9d661489…`). La suite raíz con seis exclusiones termina en 155.725 s. Evidencia:
[`docs/evidencia/142-jni-float-callbacks.md`](evidencia/142-jni-float-callbacks.md).

## §542 — una DSO ARM64 recibe `byte`, `char` y `short` desde callbacks DEX

Se añaden `CallByteMethodA` (slot 42), `CallCharMethodA` (slot 45) y `CallShortMethodA` (slot 48),
con descriptor exacto y extensión correcta: `byte`/`short` con signo, `char` sin signo. La APK
fixture confirma `-128`, `65535` y `-32768` entre DEX y tres DSOs ARM64. Go nativo, WASM/Node y
Chromium pasan; Chromium termina 270/0 con 602 solicitudes locales y cero WebSockets. WASM:
20.296.507 bytes (`8a2ff2f9…`); APK: 19.951 bytes (`5e80bd0c…`); las DSOs son de 4.928 bytes.
Suite raíz con seis exclusiones: 155.133 s. Evidencia:
[`docs/evidencia/143-jni-byte-char-short-callbacks.md`](evidencia/143-jni-byte-char-short-callbacks.md).

## §543 — una DSO ARM64 invoca un método estático DEX con retorno `int`

`GetStaticMethodID` (slot 113) y `CallStaticIntMethodA` (slot 131) conectan una llamada desde la
DSO con `sumStatic(II)I` del DEX. Los valores `11,31` viajan en `jvalue[]` y el método devuelve
`42`. Go nativo, WASM/Node y Chromium pasan; Chromium termina 270/0 con 602 solicitudes locales y
cero WebSockets. WASM: 20.311.303 bytes (`341b249d…`); APK: 20.637 bytes (`407d11c9…`); DSO:
4.928 bytes (`3734a3cc…`). Suite raíz con seis exclusiones: 167.264 s. Evidencia:
[`docs/evidencia/144-jni-static-int-callback.md`](evidencia/144-jni-static-int-callback.md).

## §544 — callbacks estáticos JNI para los nueve retornos primitivos

`GetStaticMethodID` se amplía con las variantes `A` de retorno `boolean`, `byte`, `char`, `short`,
`int`, `long`, `float`, `double` y `void`, en los slots JNI 119, 122, 125, 128, 131, 134, 137, 140
y 143. Cada llamada valida que el descriptor del método coincida con la familia y devuelve enteros
en X0, `float` en S0 y `double` en D0; normaliza boolean, extiende byte/short con signo y char sin
signo, y decodifica los bits raw de DEX para F/D.

La APK fixture incluye tres DSOs ARM64 que llaman métodos estáticos DEX reales. La booleana retorna
`1`, la doble retorna `2.875` y la llamada `void` cambia un campo estático a `9`. Las pruebas directas
cubren los nueve tipos y comprueban que un descriptor incompatible no llega al host DEX. El corte
pasa en Go nativo y WASM/Node; Chromium termina **270/0** con 602 solicitudes locales y cero
WebSockets. WASM: 20.298.253 bytes (`bb581451…`); APK: 22.610 bytes (`3d1dcfbd…`); cada DSO:
4.928 bytes. Evidencia:
[`docs/evidencia/145-jni-static-primitive-callbacks.md`](evidencia/145-jni-static-primitive-callbacks.md).

## §545 — una DSO recupera un objeto estático DEX por `CallStaticObjectMethodA`

`CallStaticObjectMethodA` (slot 116) mantiene el tratamiento existente de `Bitmap.createBitmap` y
ahora ejecuta métodos estáticos disponibles en DEX con retorno de referencia. El puente valida el
`jclass`, decodifica `jvalue[]` y devuelve un handle JNI con la identidad y clase del objeto; null
vuelve como cero. La APK fixture llama `readStaticCallbackObject()Ljava/lang/Object;` desde una DSO,
devuelve el `jobject` al método nativo y DEX confirma `==` con el campo estático original. La prueba
directa cubre argumento `jvalue.l`, identidad, null y la regresión del Bitmap 3×2. Go nativo,
WASM/Node y Chromium pasan; Chromium termina 270/0, 602 solicitudes locales, cero WebSockets. Suite
raíz con seis exclusiones: 145.813 s. WASM: 20.305.592 bytes (`b98ba5f4…`); APK: 23.303 bytes
(`ebf726ae…`); DSO: 4.928 bytes (`8c77056d…`). Evidencia:
[`docs/evidencia/146-jni-static-object-callbacks.md`](evidencia/146-jni-static-object-callbacks.md).

## §546 — las llamadas estáticas JNI primitivas cubren `Method`, `MethodV` y `MethodA`

Las nueve familias estáticas de retorno primitivo admiten las tres formas JNI en los slots 117–143.
La llamada base lee `x3–x7` y `v0–v7` como bancos separados, decodifica `float` desde la promoción
C a `double` y lee los argumentos que desbordan en la pila. La variante `V` consume `va_list` de
AArch64; `A` conserva `jvalue[]`. Las pruebas directas cubren mezcla `(FDI)D`, `va_list`, registros,
`jvalue.f`, spills y los 27 slots. Dos DSOs llaman `sumStatic(II)I` por `CallStaticIntMethod` y
`CallStaticIntMethodV`; DEX recibe `42` en ambos casos.

Go nativo y WASM/Node pasan. Chromium termina **270/0**, con 610 solicitudes locales y cero
WebSockets; el sufijo de la APK es `42, 42, 42, 1, 1, 2.875, 9, ArrayStoreException caught by DEX`.
La suite raíz con seis exclusiones termina en 152.690 s y `nativearm64` en 0.123 s. WASM:
20.024.106 bytes (`c7931276…`); APK: 24.594 bytes (`f07575a3…`); las dos DSOs: 4.928 bytes cada
una. Evidencia: [`docs/evidencia/147-jni-static-primitive-variadic.md`](evidencia/147-jni-static-primitive-variadic.md).

## §547 — los callbacks estáticos DEX de objeto cubren `Method`, `MethodV` y `MethodA`

`CallStaticObjectMethod`, `CallStaticObjectMethodV` y `CallStaticObjectMethodA` llaman métodos DEX
con retorno de objeto. La ruta base lee registros variádicos; `V` decodifica el `va_list` AArch64 y
`A` conserva `jvalue[]`. Las tres rutas mantienen identidad JNI, y el retorno null sigue siendo cero.
La prueba directa pasa el mismo objeto como argumento por las tres formas y verifica identidad; el
caso especializado de `Bitmap.createBitmap` conserva el Bitmap 3×2.

La APK añade dos DSOs ARM64 y recupera el mismo objeto estático por `CallStaticObjectMethod` y
`CallStaticObjectMethodV`; DEX confirma `==` en esas dos rutas y la ruta `A` anterior. Go nativo y
WASM/Node pasan. Chromium termina **270/0**, con 581 solicitudes locales y cero WebSockets. El
sufijo de la APK es `42, 42, 42, 1, 1, 1, 1, 2.875, 9, ArrayStoreException caught by DEX`. La
suite raíz con seis exclusiones termina en 148.075 s y `nativearm64` en 0.167 s. WASM: 20.025.648
bytes (`7708c63d…`); APK: 25.953 bytes (`867a7181…`); las dos DSOs: 4.928 bytes cada una.
Evidencia: [`docs/evidencia/148-jni-static-object-variadic.md`](evidencia/148-jni-static-object-variadic.md).

## §548 — las llamadas JNI de objeto de instancia cubren `Method`, `MethodV` y `MethodA`

El guest ejecuta callbacks de instancia DEX de retorno objeto por `CallObjectMethod` (slot 34),
`CallObjectMethodV` (35) y `CallObjectMethodA` (36). Valida `jmethodID`, receptor y descriptor,
decodifica registros variádicos, `va_list` AArch64 o `jvalue[]`, conserva la identidad JNI y libera
la referencia local al cerrar el frame. La prueba directa envía un objeto por las tres formas y DEX
devuelve la misma instancia.

La APK añade dos DSOs ARM64 para las variantes base y `V`; DEX compara sus resultados con el
argumento original y confirma `==` junto con la variante `A`. Go nativo y WASM/Node pasan. Chromium
termina **270/0**, con 592 solicitudes del mismo origen y cero WebSockets. El sufijo de la APK es
`42, 42, 42, 1, 1, 1, 1, 2.875, 9, ArrayStoreException caught by DEX`; los round trips de objeto de
instancia ocurren antes de `1099511627793`. La suite raíz con seis exclusiones termina en 146.081 s
y `nativearm64` en 0.390 s. WASM: 20.024.654 bytes (`19b787f0…`); APK: 27.251 bytes (`8d8c3955…`).
Evidencia: [`docs/evidencia/149-jni-instance-object-variadic.md`](evidencia/149-jni-instance-object-variadic.md).

## §549 — las llamadas JNI primitivas de instancia cubren `Method`, `MethodV` y `MethodA`

Las nueve familias primitivas de instancia ejecutan métodos DEX por las variantes base, `V` y `A`.
El guest separa los bancos ARM64, decodifica el `va_list` AArch64 con promociones C y conserva los
valores crudos de `jvalue[]`; valida el descriptor y normaliza `boolean`, `byte`, `char` y `short`.
Los retornos `long`, `float`, `double` y `void` conservan el ancho y los registros JNI.

Las pruebas directas cubren 27 slots y `(FDI)D` por las tres formas. La APK añade dos DSOs ARM64 que
invocan `readNativeValue()I` por slots 49/50; DEX recupera `37` por `CallIntMethod` y
`CallIntMethodV`, además del callback `A` anterior. Go nativo y WASM/Node pasan. Chromium termina
**270/0**, con 575 solicitudes locales y cero WebSockets. La APK confirma
`37, 37, 1, 0` tras los tres retornos objeto de instancia y las dos llamadas enteras. La suite raíz
con seis exclusiones termina en 142.062 s y `nativearm64` en 0.122 s. WASM: 20.017.144 bytes
(`38c6e47b…`); APK: 28.501 bytes (`26d73bb3…`); ambas DSOs: 4.928 bytes. Evidencia:
[`docs/evidencia/150-jni-instance-primitives-variadic.md`](evidencia/150-jni-instance-primitives-variadic.md).

## §550 — `NewObjectA` ejecuta constructores DEX desde una DSO

El guest implementa el slot JNI 30: valida el dueño del método, `<init>` no estático y retorno `V`,
decodifica los argumentos de `jvalue[]` y entrega al intérprete la clase para asignar la instancia y
ejecutar el constructor. La referencia vuelve local al marco nativo. El puente inicializa la
jerarquía DEX y conserva una excepción del constructor como pendiente JNI. La prueba directa cubre
el argumento `73`, identidad, vida local, IDs incompatibles y excepción pendiente.

La APK fixture incluye `NativePayload(int)` y una DSO ARM64 que llama `FindClass`, `GetMethodID` y
`NewObjectA`; DEX lee `73` desde el campo que escribió el constructor. Pasa en Go nativo,
WASM/Node y Chromium. Chromium termina **270/0**, con 602 solicitudes locales y cero WebSockets.
La suite raíz con seis exclusiones termina en 145.862 s y `nativearm64` en 0.139 s. WASM:
20.037.875 bytes (`227ca933…`); APK: 29.170 bytes (`6e6a7f03…`); DSO: 4.928 bytes
(`6b79ae20…`). En este corte, `NewObject` y `NewObjectV` estaban pendientes; §551 completa ambas
variantes. ART completo y JNI general siguen fuera de alcance.
Evidencia: [`docs/evidencia/151-jni-new-object-a.md`](evidencia/151-jni-new-object-a.md).

## §551 — las tres formas `NewObject*` crean instancias DEX

Se añadieron los slots 28 y 29, `NewObject` y `NewObjectV`, al puente del constructor JNI ya usado
por `NewObjectA` (slot 30). La ruta base lee registros ARM64; `V` interpreta la `va_list` AArch64;
`A` lee `jvalue[]`. Tres DSOs ARM64 de la APK ejecutan el mismo `<init>(I)V`, y DEX recupera `73`
de cada objeto. El fixture `V` sitúa el argumento en el banco GP salvado de x3. Pruebas focales Go y
WASM/Node pasan; la suite raíz con seis exclusiones termina en 134.879 s. Chromium termina **270/0**,
582 solicitudes locales y cero WebSockets. WASM: 20.041.963 bytes (`7b194c8f…`); APK: 30.432
bytes (`01762a03…`); tres DSOs de 4.928 bytes. `NewObjectA` conserva las validaciones y el retorno
local de §550. Faltan ART/Bionic general y firmas más amplias de constructores. Evidencia:
[`docs/evidencia/152-jni-new-object-variadic.md`](evidencia/152-jni-new-object-variadic.md).

## §552 — llamadas JNI acotadas con una excepción pendiente

El guest conserva la primera excepción JNI y, mientras está pendiente, rechaza los imports
`JNIEnv` ordinarios. Deja pasar las operaciones de recuperación ya implementadas: `ExceptionCheck`,
`ExceptionOccurred`, `ExceptionClear`, borrado de referencias locales/globales y liberaciones de
buffers de strings y arrays. Una prueba directa verifica que `GetVersion` se rechaza sin modificar
la excepción y vuelve a funcionar tras limpiarla. La APK fixture provoca `ArrayStoreException` en
una DSO ARM64; la DSO consulta y limpia el estado y DEX captura la excepción.

Las pruebas focales pasan en Go nativo y WASM/Node; la APK/DSO termina en 0.032 s. La suite amplia
con seis exclusiones termina en 135.721 s y `nativearm64` en 0.104 s. Chromium termina **270/0**, con
596 solicitudes locales y cero WebSockets. WASM: 20.046.591 bytes (`7b17a2ce…`); APK: 30.432 bytes
(`01762a03…`). La prueba cubre la lista de recovery implementada; no simula la política completa de
ART ni añade las funciones JNI aún ausentes. Evidencia:
[`docs/evidencia/153-jni-pending-exception-policy.md`](evidencia/153-jni-pending-exception-policy.md).

## §553 — retornos JNI de objeto compatibles con el descriptor

Los callbacks de objeto de instancia y estáticos validan la clase dinámica del resultado frente al
tipo de retorno declarado por el `jmethodID`. `referenceAssignable` permite subtipos y covarianza de
arrays; una incompatibilidad o una jerarquía incompleta produce un error explícito y elimina la
referencia local provisional. `null` sigue siendo válido.

Las pruebas directas pasan en Go nativo (0.016 s) y WASM/Node (0.502 s), cubriendo subtipo,
incompatibilidad, jerarquía desconocida, `null` y ausencia de fuga de handles. La APK fixture ejecuta
dos DSOs ARM64: una invoca el método de instancia y otra el estático; ambos declaran retorno
`CovariantBase` y reciben `CovariantChild`. DEX lee el campo heredado `91` y despacha `marker()` al
override de la subclase, que devuelve `2`. APK/DSO: 0.030 s. La suite amplia con seis exclusiones
termina en 130.769 s y `nativearm64` en 0.097 s. Chromium termina **270/0**, 583 solicitudes locales
y cero WebSockets. WASM: 20.052.841 bytes (`fe15299b…`); APK: 31.961 bytes (`3f146d32…`). La
comprobación es contra jerarquía DEX disponible; no suplanta resolución completa de ART ni clases
externas ausentes. Evidencia:
[`docs/evidencia/154-jni-object-return-assignability.md`](evidencia/154-jni-object-return-assignability.md).

## §554 — cadena de fallo de `<clinit>` a través de JNI

El primer fallo Java de `<clinit>` se convierte en `ExceptionInInitializerError` con la excepción
original como causa. La clase queda marcada como errónea y los siguientes accesos producen
`NoClassDefFoundError`, también con la causa inicial. La jerarquía modelada coloca ambos bajo
`LinkageError`. El guest ARM64 conserva el objeto throwable al convertir un error del host en una
excepción JNI pendiente; el estado serializado de WASM mantiene la referencia y su cadena de causas.
El flujo también se usa en accesos estáticos y callbacks JNI estáticos, `sget`/`sput` y subclases de
un inicializador fallido cuando el error ya es un `Throwable` Java.

La prueba directa verifica primera y segunda activación, inicialización fallida de superclase,
`sget`/`sput`, identidad de causas y snapshot JSON. Una APK generada con DEX Go y una DSO ARM64 hace
que `<clinit>` divida por cero; DEX captura `ExceptionInInitializerError`, lee como causa
`java.lang.ArithmeticException` y luego captura `NoClassDefFoundError`. Pasan pruebas focales Go,
WASM/Node y Compose Navigation, y la suite amplia (124.101 s) con seis exclusiones por fixtures
externos ausentes. Chromium termina **270/0**, con 599 solicitudes locales y cero WebSockets. WASM:
20.064.569 bytes (`1dc4909151ae0ce98ac2668bead618f5f90ae34e6caf426549f0870693acbbfd`); APK: 2.348
bytes (`60af732fb4a62b794a2ea1d81dde3997aea3249d766bc58e591a5ac3b75e6f07`).

El alcance es explícito: errores Java lanzados por `<clinit>` respetan esta secuencia; un error
interno del intérprete sin objeto `Throwable` Java conserva el fallback tolerante del preview porque
puede provenir de una API de framework aún no modelada. No se afirma equivalencia completa con ART,
ni cobertura de clases externas ausentes. Comandos, fixture y hashes completos:
[`docs/evidencia/155-jni-clinit-error-chain.md`](evidencia/155-jni-clinit-error-chain.md).

## §555 — callbacks JNI a métodos modelados de `String`

El callback de instancia JNI adapta un receptor `jstring` al objeto de cadena del intérprete y
despacha por los stubs de `String` ya modelados. La prueba end to end cubre `String.length()I`:
una DSO ARM64 ejecuta `GetObjectClass`, `GetMethodID` y `CallIntMethodA` para `"Hola ñ"` y `"A😀"`;
DEX observa `6` y `3`, las longitudes UTF-16 correctas.

La focal Go y la suite amplia pasan (`132.734s`, con seis exclusiones de fixtures externos); el build
WASM de producción termina bien. Chromium termina **270/0**, 570 solicitudes locales y cero
WebSockets. APK: 2.027 bytes (`3ef4a23b…`); DSO: 4.928 bytes (`79dfed3a…`); WASM:
20.069.625 bytes (`ae906682…`). La fixture prueba una llamada `length()` concreta. Los otros métodos
de `String` solo quedan disponibles en la medida en que ya tengan stub compatible; la resolución de
APIs externas en general sigue pendiente. Evidencia:
[`docs/evidencia/156-jni-string-method-callback.md`](evidencia/156-jni-string-method-callback.md).

## §556 — callback JNI a `String.charAt()`

Una DSO ARM64 usa `GetObjectClass`/`GetMethodID` y `CallCharMethodA` para invocar `String.charAt(I)C`.
DEX comprueba la `ñ` de `"Hola ñ"` y los sustitutos `\ud83d`/`\ude00` de `"A😀"`; las tres
comparaciones pasan. La focal Go pasa en 0.010 s y WASM/Node en 1.139 s. La suite amplia con seis
exclusiones termina en 122.545 s (`nativearm64` 0.179 s); Chromium da **270/0**, 586 solicitudes
locales y cero WebSockets. APK: 2.110 B (`cf06b3e1…`); DSO: 4.928 B (`66550999…`); WASM:
20.069.625 B (`96178f7a…`). Solo se confirma `charAt`; métodos externos generales siguen pendientes.
Evidencia: [`docs/evidencia/157-jni-string-charat-callback.md`](evidencia/157-jni-string-charat-callback.md).

## §557 — callback JNI a `String.equals(Object)`

Una DSO ARM64 despacha `String.equals(Object)Z` con `CallBooleanMethodA`; DEX observa `1,0,1,0`
para cadenas iguales, distintas, iguales con emoji y argumento nulo. La focal nativa y WASM/Node
pasan; suite Go amplia 131.787 s con seis exclusiones documentadas. Chromium termina **270/0**, 593
solicitudes locales y cero WebSockets. APK 2.101 B (`fd1b7c16…`), DSO 4.928 B (`0ab143b7…`) y WASM
20.069.625 B (`74635783…`); gzip servido 4.959.806 B (`c3a882ae…`). El límite sigue siendo el
callback a stubs de `String`; no se afirma resolución general de APIs. Evidencia:
[`docs/evidencia/158-jni-string-equals-callback.md`](evidencia/158-jni-string-equals-callback.md).

## §558 — callback JNI a `String.startsWith(String)`

Se añadió `String.startsWith(String)Z` al stub de `String`; la comparación opera sobre unidades
UTF-16 y lanza `NullPointerException` si el prefijo es null. Una DSO ARM64 resuelve el método con
`GetMethodID`, pasa el argumento `jstring` en `jvalue.l` y usa `CallBooleanMethodA`. DEX/DSO imprime
`1,0,1,0` para prefijos presentes, ausentes, con emoji y emoji desde una posición incorrecta; el
test directo también comprueba prefijo vacío y null. Focales Go 0.036 s y WASM/Node 1.600 s; suite
amplia 117.628 s con seis exclusiones; Chromium **270/0**, 587 solicitudes locales y cero
WebSockets. APK 2.127 B (`d0f37789…`), DSO 4.928 B (`51aff8fd…`) y WASM 20.072.125 B
(`2cd0b73b…`); gzip servido 4.959.730 B (`8b2c2bad…`). Evidencia:
[`docs/evidencia/159-jni-string-startswith-callback.md`](evidencia/159-jni-string-startswith-callback.md).

## §559 — callback JNI a `String.indexOf(String)`

El stub Java añade la sobrecarga `indexOf(String)I`, conserva `indexOf(String,int)` y busca por
unidades UTF-16. Null lanza `NullPointerException`; el prefijo vacío retorna 0 o el `fromIndex`
acotado. Una DSO ARM64 llama por `CallIntMethodA`; DEX valida `ñ` en el índice 5, emoji en el
índice 1, búsqueda ausente y cadena vacía (`1,1,1,1`). Focales Go 0.040 s y WASM/Node 1.731 s;
suite amplia 130.722 s con seis exclusiones; Chromium **270/0**, 580 solicitudes locales y cero
WebSockets. APK 2.162 B (`e124d447…`), DSO 4.928 B (`8fe388c1…`) y WASM 20.073.051 B
(`771aaec7…`); gzip servido 4.960.656 B (`336406eb…`). Evidencia:
[`docs/evidencia/160-jni-string-indexof-callback.md`](evidencia/160-jni-string-indexof-callback.md).

## §560 — retorno de objeto `String` por callback JNI

El adaptador de callbacks convierte el resultado String del stub DEX en una cadena host; el guest
JNI crea la referencia `GuestString` que vuelve como objeto a DEX. Una DSO ARM64 ejecuta
`GetMethodID`/`CallObjectMethodA` para `String.substring(I)String`. DEX valida mediante `equals` el
resultado `ñ`, el par sustituto del emoji y la cadena vacía (`1,1,1`). La focal nativa y el conjunto
de callbacks String pasan en WASM/Node (1.595 s); suite amplia 131.828 s con seis exclusiones;
Chromium **270/0**, 602 solicitudes locales y cero WebSockets. APK 2.143 B (`68efdff4…`), DSO
4.928 B (`9aedf7ae…`) y WASM 20.073.871 B (`77bd2d20…`); gzip servido 4.960.284 B (`6cdd6ad1…`).
Evidencia: [`docs/evidencia/161-jni-string-substring-object-callback.md`](evidencia/161-jni-string-substring-object-callback.md).

## §561 — callback JNI a `String.concat(String)` con retorno de objeto

El stub Java concatena el receptor y el argumento String; null lanza `NullPointerException`. Una
DSO ARM64 ejecuta `GetMethodID`/`CallObjectMethodA`, pasa el segundo `jstring` en `jvalue.l` y
devuelve el resultado como referencia `GuestString` que vuelve a DEX. `equals` valida `Hola ñ`,
`A😀` y concatenación con receptor vacío (`1,1,1`). Focal nativa 0.029 s y WASM/Node 2.088 s;
suite amplia 129.664 s con seis exclusiones; Chromium **270/0**, 596 solicitudes locales y cero
WebSockets. APK 2.154 B (`8931f46a…`), DSO 4.928 B (`983439e1…`) y WASM 20.076.370 B
(`7ae72f49…`); gzip servido 4.961.153 B (`172ceff2…`). Evidencia:
[`docs/evidencia/162-jni-string-concat-callback.md`](evidencia/162-jni-string-concat-callback.md).

## §562 — callback JNI a `String.compareTo(String)`

El stub compara unidades UTF-16 y devuelve la diferencia de la primera unidad distinta o de las
longitudes; null produce `NullPointerException`. Una DSO ARM64 obtiene el método con `GetMethodID` y
llama por `CallIntMethodA`; DEX verifica ambos órdenes, igualdad y pares sustitutos (`1,1,1,1`). La
prueba directa cubre también prefijos y las representaciones `nil`/cero de null. Focal nativa
0.032 s, grupo JNI WASM/Node 1.760 s, suite amplia 131.149 s con seis exclusiones por fixtures
externas ausentes; Chromium **270/0**, 601 solicitudes locales y cero WebSockets. APK 2.145 B
(`7fca005a…`), DSO 4.928 B (`194315b4…`), WASM 20.078.993 B (`73cdc9de…`) y gzip 4.961.195 B
(`dbd31dd6…`). Evidencia:
[`docs/evidencia/163-jni-string-compareto-callback.md`](evidencia/163-jni-string-compareto-callback.md).

## §563 — callback JNI a `String.contains(CharSequence)`

Se corrigió el fallback que convertía null a texto vacío: ahora lanza `NullPointerException`. La
búsqueda usa unidades UTF-16 y extrae texto de String o `StringBuilder`. Una DSO ARM64 obtiene el
prototipo `contains(Ljava/lang/CharSequence;)Z` y llama `CallBooleanMethodA`; DEX valida emoji
presente/ausente, vacío y sufijo (`1,0,1,1`). Focal nativa 0.043 s, grupo JNI WASM/Node 2.003 s,
suite amplia 133.520 s con seis exclusiones externas; Chromium **270/0**, 603 solicitudes locales y
cero WebSockets. APK 2.114 B (`1144b368…`), DSO 4.928 B (`0d5f9e40…`), WASM 20.081.037 B
(`0fbc1746…`) y gzip 4.961.850 B (`05966577…`). Evidencia:
[`docs/evidencia/164-jni-string-contains-callback.md`](evidencia/164-jni-string-contains-callback.md).

## §564 — callback JNI a `String.lastIndexOf(String)`

El stub agrega `lastIndexOf(String)I` y `lastIndexOf(String,int)I` al `lastIndexOf(int)` existente.
Busca por unidades UTF-16, limita la posición con `fromIndex`, maneja aguja vacía y lanza NPE para
null. Una DSO ARM64 llama `CallIntMethodA`; DEX verifica el último emoji de `a😀b😀` (índice 4),
el punto de `leeme.txt` (índice 5), no encontrado y aguja vacía (`1,1,1,1`). Focal nativa 0.027 s,
grupo JNI WASM/Node 1.653 s, suite amplia 132.281 s con seis exclusiones; Chromium **270/0**, 574
solicitudes locales y cero WebSockets. APK 2.159 B (`3c364ca3…`), DSO 4.928 B (`3417f9bf…`),
WASM 20.084.374 B (`d5204cb1…`) y gzip 4.962.114 B (`173822d2…`). Evidencia:
[`docs/evidencia/165-jni-string-lastindexof-callback.md`](evidencia/165-jni-string-lastindexof-callback.md).

## §565 — callback JNI a `String.endsWith(String)`

Se agregó `String.endsWith(String)Z`: compara el sufijo en unidades UTF-16, el sufijo vacío coincide,
null lanza NPE y un sufijo más largo que la cadena no coincide. Una DSO ARM64 ejecuta
`CallBooleanMethodA`; DEX valida emoji igual/distinto, cadena completa y prefijo (`1,0,1,0`). La
focal integrada fallaba primero por método externo sin stub. Focal nativa 0.028 s, grupo JNI
WASM/Node 1.612 s, suite amplia 132.892 s con seis exclusiones; Chromium **270/0**, 600 solicitudes
locales y cero WebSockets. APK 2.104 B (`a3899606…`), DSO 4.928 B (`7b48e9c3…`), WASM 20.086.814 B
(`f197a2f2…`) y gzip 4.962.950 B (`8918e3f3…`). Evidencia:
[`docs/evidencia/166-jni-string-endswith-callback.md`](evidencia/166-jni-string-endswith-callback.md).
## §568 — conversión base-only de AAB en Go/WASM

El selector y los tres canvas de preview aceptan `.aab`; Studio ejecuta el comando Go/WASM
`aab-apk` y abre una APK temporal sin firma. Para el AAB generado por la build Go de Studio,
`apkc preview --sin-ejecutar` devuelve el mismo JSON que la APK universal de bundletool 1.18.3.
El conversor detecta y rechaza módulos adicionales: en dos bundles públicos enumera `runtime` y
`assets, initialInstall, java`. Suite Go amplia y pruebas de Chromium pasan con las exclusiones
externas descritas en [§568](evidencia/169-aab-base-go-wasm-preview.md). Siguen pendientes la
selección/fusión de splits y features, firma de la salida, instalación ART y el soporte de recursos
fuera del subconjunto actual.

## §569 — metadatos de entrega de módulos AAB en Go/WASM

Go lee los manifests protobuf de los módulos adicionales antes de rechazar la conversión. El error
clasifica feature o asset pack, modalidad de entrega, condiciones con sus valores, `fusing` y
dependencias `uses-split`. El bundle Watch público declara `runtime` install-time con `max-sdk=32`
y `fusing=false`; el bundle de módulos permanentes declara `assets` on-demand, `initialInstall`
install-time y `java` on-demand. Los cuatro módulos siguen rechazados, sin extraer su contenido.
La prueba Go/WASM usa límites de 8 MiB por manifest y 64 MiB acumulados; los AAB reales y el
manifest decodificado por bundletool 1.18.3 confirman las clasificaciones. La suite amplia repetida
pasó en `apkc` 117.439 s y `nativearm64` 0.108 s con seis exclusiones por artefactos ausentes; Chromium y
`node prueba.js` pasan. El WASM de producción mide 20.312.894 bytes (SHA-256
`a8f4f0b58241021dc858c5df523666b24f5020af0dc63c02912803c319aa1357`). Evidencia:
[`docs/evidencia/170-aab-module-delivery-metadata.md`](evidencia/170-aab-module-delivery-metadata.md).

## §570 — plan Go/WASM de selección de módulos AAB

`apkc aab-plan --sdk N [--incluir modulo,...] app.aab` devuelve JSON versión 1 con los módulos,
su delivery, `fusing`, condiciones, dependencias, decisión y razón. En el AAB Watch real selecciona
`runtime` en SDK 32 y lo excluye en SDK 33 por `max-sdk=32`, igual que `bundletool extract-apks`;
en el otro AAB selecciona `initialInstall` y solo incorpora el módulo `java` on-demand cuando se
solicita. Cierra `uses-split`, detecta dependencias ausentes y ciclos, y deja fuera con una razón
las condiciones de dispositivo que no evalúa. Build Go/WASM: 20.368.475 bytes, SHA-256
`d01ea799cac5a9ce158db6dccaf5449ee4b0e3bfcf1362805968a1997bd683ae`; los tres perfiles reales
devuelven la misma selección en el shim WASM. Suite amplia `apkc` 121.827 s y `nativearm64` 0.163 s,
con seis exclusiones por fixtures externas ausentes. No extrae ni combina el contenido, no hay UI
de selección en Studio y `aab-apk` aún rechaza módulos extra. Evidencia:
[`docs/evidencia/171-aab-module-selection-plan.md`](evidencia/171-aab-module-selection-plan.md).

## §571 — fusión Go de tablas de recursos AAB por módulo

Go convierte `resources.pb` de varios módulos en una sola tabla ARSC multipaquete. Para el AAB
público `install-time-permanent-modules.aab`, fusiona los cuatro paquetes y coincide con bundletool
y `aapt2` en nombre, configuración y valores para los 1.998 recursos comunes; la única entrada
adicional del APK universal, `xml/splits0`, la sintetiza bundletool. Se preservan valores complejos
`attr`, `style`, arrays y plurals, y se validan IDs de paquete y referencias cruzadas. La fixture
Watch pasa por la misma ruta Go. Suite amplia: `apkc` 120.712 s y `nativearm64` 0.139 s, con seis
exclusiones por fixtures externos ausentes; build WASM de producción: 20.442.116 bytes, SHA-256
`55f89198cbac4add28ffc322f11b0c3ec91ce5f4cedfb3a3058ebf4ca5aa1a8a`. La fusión aún no está
conectada a `aab-apk`: no se combinan manifests ni se incluyen DEX, assets o `.so` de módulos
seleccionados. Evidencia: [`docs/evidencia/172-aab-resource-table-module-fusion.md`](evidencia/172-aab-resource-table-module-fusion.md).

## §572 — conversión Go/WASM de módulos AAB seleccionados

`aab-apk --sdk N [--incluir modulo,...]` ya conecta el planificador y la fusión ARSC al conversor:
combina manifests, recursos, DEX, assets y `.so` de features seleccionadas, y rechaza colisiones o
modalidades no admitidas. Para el AAB install-time, SDK 35 convierte `base + initialInstall`; una
selección explícita incorpora `java`, mientras que `assets` se rechaza antes de escribir. Para el
AAB Watch, SDK 32 convierte `base + runtime` y conserva 3 DEX y cinco `.so`. Go/WASM produce los
mismos bytes en las tres selecciones; `aapt2` abre los manifests y tablas, y el preview inspecciona
las cinco ABI sin ejecutar las bibliotecas. Suite amplia `apkc` 121.231 s y `nativearm64` 0.177 s,
con seis exclusiones por fixtures externos ausentes. WASM de producción: 20.931.997 bytes, SHA-256
`fa2e6b07dc2256e9e1bd924a5ccdc69c39ea6ec1f804c62bb4214487a7b444e4`. La salida queda sin firma;
Studio aún no expone selector de módulos y asset packs/condiciones hardware-país siguen fuera.
Evidencia: [`docs/evidencia/173-aab-selected-modules-conversion.md`](evidencia/173-aab-selected-modules-conversion.md).

## §573 — DSO real Glide WebP en el preview Go/WASM

La DSO `libglide-webp.so` ARM64 extraída de la APK Watch de §572 pasó por `JNI_OnLoad` (10 métodos
registrados) y decodificó un WebP real como `Bitmap` 2×2 con cuatro píxeles rojos. Una APK fixture
con `Activity.onCreate` y `ImageView` ejecutó el mismo flujo por `modeloVistaDeAPK`: sin error,
`DECODE_OK`, intento nativo `cargada` y los píxeles publicados en el árbol visual. Las pruebas
focales pasaron con Go nativo y con `GOOS=js GOARCH=wasm` bajo Node. La DSO mide 321.880 bytes,
SHA-256 `5b25b645a55841e9b8193e2a160568235316daee0864ce21d4d44211a72d6cad`. Esto cubre esa DSO y
esa ruta WebP, no el proceso de la app Watch: su `onCreate` sigue fallando a los 6.103 pasos por
doble completación de `Job t7.l1`. Evidencia: [`docs/evidencia/174-real-glide-webp-jni-preview.md`](evidencia/174-real-glide-webp-jni-preview.md).

## §574 — selector de perfil y módulos AAB en Studio

El diálogo de importación AAB expone SDK, módulos install-time y selección de features on-demand.
Chromium importó el AAB base del proyecto y el bundle público multi-módulo; seleccionar `java`
incorporó `res/layout/activity_feature_java.xml` al APK preview. `node prueba.js` y la prueba de
navegador pasan con el Go/WASM actual (20.949.101 bytes, SHA-256
`31bd31693709e0829eb5bb42807f83d466109fd0990ceece606029b45ecaba9e`). Asset packs siguen
deshabilitados; condiciones hardware/país y firma/verificación desde el diálogo siguen pendientes.
Evidencia: [`docs/evidencia/175-aab-profile-picker-studio.md`](evidencia/175-aab-profile-picker-studio.md).

## §575 — inspección ELF de la ABI legado `armeabi`

`armeabi` ahora se compara como ELF32 little-endian `EM_ARM` (40), junto con `armeabi-v7a`. La
prueba sintética del inventario y la conversión del AAB Watch real verifican que las cinco variantes
de Glide (`arm64-v8a`, `armeabi-v7a`, `armeabi`, `x86`, `x86_64`) reporten cabeceras compatibles.
Esto corrige la inspección del archivo; no ejecuta ARM32. Evidencia:
[`docs/evidencia/176-legacy-armeabi-elf.md`](evidencia/176-legacy-armeabi-elf.md).

## §576 — JobSupport minificado por R8 en el arranque Watch

El emulador reconoce la transición de `JobSupport` por sus campos y firmas DEX aunque R8 haya
renombrado las clases y el método. También modela `Context.getMainExecutor()` sobre la cola lógica.
El AAB Watch real completa `onCreate` sin error a los 5.847 pasos, frente al error previo de doble
completación en 6.103 pasos. Todavía publica un nodo sin layout XML y no solicita `System.loadLibrary`;
la `.so` sigue inventariada, no ejecutada. La suite amplia pasó: `apkc` 122.894 s y `nativearm64`
0.119 s, con seis exclusiones documentadas por fixtures externos. Build Go/WASM: 20.950.483 bytes,
SHA-256 `62235e454e2b31a840d2497b19c967ee274470d83e83db051d1b2d4190898630`. Evidencia:
[`docs/evidencia/177-watch-r8-coroutines.md`](evidencia/177-watch-r8-coroutines.md).

## §577 — perfil de features de dispositivo y pantalla de configuración Watch

El preview Go ahora acepta `--caracteristica nombre` repetible y publica la lista elegida en
`configuracion.caracteristicas`. `PackageManager.hasSystemFeature(String)` responde solo con las
funciones configuradas. Studio muestra el campo en las dos barras del emulador y reinicia `onCreate`
al cambiarlo; Chromium verificó el flujo de UI a Go/WASM tras importar el AAB base.

El Watch público consulta `com.samsung.android.watch.watchface.config.vi.launching`. Sin ella, el
preview terminaba `onCreate` a 5.847 pasos y publicaba el marco sin layout. Con la feature activa,
termina a 5.872 pasos y muestra `res/layout/config_activity_main.xml` con cuatro nodos. La pantalla
real avanza; no solicita `System.loadLibrary` y ninguna de las cinco `.so` se ejecuta en esa app.
El corte añade modelos acotados para `Boolean.parseBoolean`, `System.getProperty` con fallback,
`Logger.getLogger`, registro de callbacks de ciclo de vida de Activity, transiciones de entrada y
`View.setTag(id, value)`/`getTag(id)`. Los callbacks y transiciones no generan eventos ART.

La suite Go amplia pasó: `apkc` 126.254 s y `nativearm64` 0.133 s, seis exclusiones por fixtures
externas. Las pruebas Glide reales pasan en WASM/Node, con diez natives registradas y píxeles RGBA
rojos en el bitmap 2×2. `node prueba.js` y Chromium terminan `todo en orden`, incluido el selector AAB
base/multi-módulo y el control del perfil. Build Go/WASM: 20.969.739 bytes, SHA-256
`7a747c02644d8afee3eee4a31bb86cf14a86883ebd0f4b43ca05cb462386452c`. Evidencia:
[`docs/evidencia/178-device-features-watch.md`](evidencia/178-device-features-watch.md).

Límite: las features son una lista explícita, no una imagen de sistema Android. La sobrecarga
`hasSystemFeature(String,int)`, un perfil de pantalla/densidad/API completo, JNI solicitado desde la
app y firma del APK importado siguen pendientes.

## §578 — identidad de Activity e inicialización estática con Glide del AAB Watch

La auditoría encontró que `check-cast` podía dejar en `actividad.clase` el tipo estático de un cast,
aunque `claseConcreta` conserva el tipo runtime. El ciclo de vida, el resultado, los diagnósticos y
los callbacks de permiso ahora despachan y publican la clase runtime. También se corrige
`invoke-static`: antes de ejecutar el cuerpo, inicializa la clase que declara el método y su jerarquía.
La prueba con el AAB Watch real conserva `EditorActivity`, termina sin error y muestra
`res/layout/config_activity_main.xml` con cuatro nodos a 6.502 pasos.

La misma auditoría encontró un bloqueo real en la fixture Compose Navigation: el `<clinit>` de
`LocalLifecycleOwnerKt` usa `ClassLoader.loadClass`, `Class.getMethod`, `Method.getAnnotations` e
`Method.invoke` para elegir el `CompositionLocal` compatible. Go resuelve la clase solo si aparece en
los DEX, obtiene el método público declarado allí y ejecuta su cuerpo estático. La
`TestComposeNavigationFixtureReal` pasa: publica la portada, actualiza `Pulsos: 0` a `Pulsos: 1` al
pulsar y navega a `Detalle 7` con `Volver`.

Una fixture de integración usa los tres DEX reales extraídos del AAB, la clase
`WebpBitmapFactory` original y la DSO ARM64 `libglide-webp.so` original. El `<clinit>` real carga la
DSO, `JNI_OnLoad` registra diez natives y `nativeDecodeByteArray` convierte un WebP 2×2 en una
Bitmap que conserva sus cuatro píxeles rojos en `ImageView`. La misma APK fixture pasa en el worker
Go/WASM de Chromium: 270 comprobaciones, cero fallos, OPFS activo y `crossOriginIsolated: true`.
WASM: 20.992.484 bytes, SHA-256
`81c582a98e8ec95b097f692eebf22899da9558cf43b860cccb956c6b369a0dc8`; el gzip servido en Chromium
mide 5.175.972 bytes, SHA-256
`7fbcac010d7efce05a1c5ca66407462349b57f79e26cb65c5bede2ef8701c336`.

La Activity Watch real no solicita Glide en el recorrido medido; la llamada JNI se inicia desde una
Activity fixture, no desde el servicio Watch Face. La suite amplia terminó verde: `apkc` 138.220 s y
`nativearm64` 0.246 s, excluyendo con `-skip` las dos pruebas que requieren el JAR personalizado
`android-stub-34-full.jar`, ausente del entorno. Tres pruebas se omiten solo si faltan `APK_FDROID` o
`preview-post.json`; si están montados se ejecutan sus aserciones. Las tres pruebas focales AAB/JNI,
`TestComposeNavigationFixtureReal`, `node prueba.js` y Chromium 270/0 pasaron. Detalle, comandos y
límites: [`docs/evidencia/179-watch-glide-real-dex-invoke-static.md`](evidencia/179-watch-glide-real-dex-invoke-static.md).

## §579 — entrada WallpaperService y frame del Watch real

La inspección del AAB Watch corrigió el supuesto de que `EditorActivity` enlaza
`WatchFaceStudioRuntime` con `bindService`: el servicio declara la acción
`android.service.wallpaper.WallpaperService`. La prueba de `TestAABConversionRuntimeConBibliotecasNativasReales`
convierte ese AAB a SDK 32, ejecuta el constructor DEX del servicio y `onCreateEngine()`, que devuelve
`Lg1/q0$c;`. `Engine.onCreate(SurfaceHolder)` registra el callback DEX real `Lg1/q0$c$r;`; se corren
`surfaceCreated` y `surfaceChanged`. La prueba solicita un frame con el método DEX `Engine.e()` y el
callback DEX de `Choreographer.doFrame(J)` termina: `callbacks=1`, `frames=1`. Es ejecución del
callback, no una prueba de pixels ni de una carátula renderizada.

El error anterior de coroutine (`t7.c has completed normally`) reveló que `instance-of` solo seguía
superclases. El estado `Empty` activo de JobSupport implementa la interfaz DEX `Lt7/v0;`; al no
consultarla, el intérprete lo confundía con un Job completado. `esCadenaDe` ahora evalúa interfaces y
superclases transitivas. `TestCargaProgramaConservaInterfacesYJerarquiaDEX` verifica el caso de una
clase que hereda la implementación de una interfaz de su superclase.

El perfil de preview permite fijar visibilidad, Keyguard desbloqueado y un WakeLock lógico;
no simula ventana, Surface, ServiceManager, hardware de energía ni threads concurrentes. El servicio
real sigue sin solicitar Glide: el registro de esta ejecución es `intentos JNI=[]`. La carga de
`libglide-webp.so` permanece medida en la Activity de integración de §578, no en el Watch real.
Cinco pruebas focales pasaron (`apkc` 0.345 s): el recorrido AAB/Engine, la asignabilidad de
interfaces DEX, la visibilidad del perfil, Keyguard y WakeLock. Evidencia y comando:
[`docs/evidencia/180-watchface-wallpaper-service-entry.md`](evidencia/180-watchface-wallpaper-service-entry.md).

La suite amplia pasó: `apkc` 132.476 s y `nativearm64` 0.077 s. Se excluyeron con `-skip` las dos
pruebas que requieren el JAR personalizado `android-stub-34-full.jar`; las fixtures opcionales
`APK_FDROID` y `preview-post.json` no están montadas. Las cinco pruebas focales también pasaron bajo
WASM/Node (`GOOS=js GOARCH=wasm`, 4.594 s). El WASM mide 21.014.629 bytes, SHA-256
`60f457535c4d69513e8eea2f8f9be1ba125d329598e9b884adfdca41023aa46c`; Chromium terminó 270/0 con
OPFS y JNI Glide real de la fixture §578. Gzip: 5.182.150 bytes, SHA-256
`8484e6513206257b88b535b4254e1a5df9f7c1608fb3c20dd26ef5035235c8ed`. La prueba nativa del
servicio sigue con cero intentos JNI. El gate Chromium completo no ejecuta el callback de servicio
Watch; verifica el build de Studio/WASM y la fixture de DSO registrada en §578.

## §580 — parser SAX del XML raw Watch

El AAB real conserva `res/raw/watchface.xml`. Go lo lee desde el ZIP y despacha al handler DEX los
eventos de `encoding/xml`; la prueba registra 15 elementos y 32 callbacks SAX DEX, además de un
callback de superficie y un frame DEX. Pasa en Go nativo (0.394 s) y Go/WASM/Node (0.390 s). El
recorrido aún registra `intentos JNI=[]`; no mide pixels ni un administrador Android de servicio,
ventanas o superficies. Evidencia: [`docs/evidencia/181-watchface-xml-sax-parser.md`](evidencia/181-watchface-xml-sax-parser.md).

## §581 — loader ELF con PT_DYNAMIC sin section headers

El loader ARM64 ahora obtiene símbolos/relocaciones de `PT_DYNAMIC`, con límites por `DT_HASH` o
`DT_GNU_HASH`, y aplica `DT_RELA`/`DT_JMPREL`. Una copia de la DSO AndroidX real pierde solo los
campos de la tabla de secciones; Go ejecuta su `JNI_OnLoad` y el conic callback devuelve `2` y
`[2, 3, 1.6, 2.4, 0.8, 1.2]` en Go nativo y WASM/Node. En esta medición APS2 y RELR seguían
pendientes; §592 añade RELR dinámico acotado con un ELF sintético. APS2, TLS general, versiones de
símbolos, Bionic general y otras ABI siguen pendientes. Evidencia:
[`docs/evidencia/182-elf-sectionless-androidx.md`](evidencia/182-elf-sectionless-androidx.md).
La misma fixture corre en Chromium desde el worker Go/WASM y devuelve `2` y `1.6`; el gate completo
terminó 270/0, con 602 solicitudes locales, cero WebSockets, OPFS y `crossOriginIsolated`.

## §582 — DSO JNI de Termux y PTY virtual Bionic

La APK ARM64 oficial Termux 0.118.3 tiene SHA-256 `72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`.
El guest carga su `libtermux.so` real de 9.008 bytes (SHA-256
`41fad4b73caa033dc4b3de113f743efbd0039af6889ae7dd40ecb739fef17242`), aplica 3 RELATIVE, un
GLOB_DAT `stderr` y 32 JUMP_SLOT; los cinco símbolos JNI quedan resolubles en Go nativo y
WASM/Node. `JNI_close` ejecuta seis instrucciones ARM64 y cierra el descriptor virtual 64 en la
tabla Go del guest. Un segundo cierre devuelve `-1`/`EBADF` por `__errno` en TLS invitado, sin I/O
ni descriptores del host. `JNI_setPtyWindowSize` cambia dimensiones mediante `TIOCSWINSZ`; `TIOCGWINSZ`
devuelve el struct desde la PTY virtual Go. `JNI_setPtyUTF8Mode(I)V` lee `c_iflag` con `TCGETS` y
activa `IUTF8` con `TCSETS`; el resto de `termios` sigue sin modelo. No se transmite `SIGWINCH` ni
se implementan I/O, shell o procesos. La APK completa se modela con 13 nodos; el clic sobre
`id/new_session_button` llega a 8.075 pasos, pero registra las `.so` como
no ejecutadas. Seis Termux/AndroidX Go/WASM/Node pasan en 0,506 s; suite amplia pasa en `apkc`
128,969 s y `nativearm64` 0,106 s, con dos exclusiones del test de stub sin su fixture exacta y tres
pruebas que omiten aserciones por APK/JSON externos ausentes. Chromium pasa 284/0, 607 peticiones
locales, cero WebSockets; su caso JNI carga AndroidX, no Termux. WASM: 21.214.036 bytes, SHA-256
`458bfecddfea1ca14fd78540c438ae4d3fb9a4ea740b259dd62c93d05b06f24c`. Evidencia:
[`docs/evidencia/183-termux-bionic-stdio-jni.md`](evidencia/183-termux-bionic-stdio-jni.md).

## §584 — DEX real de Termux, JNI ARM64 y waitpid virtual

La prueba abre la APK oficial ARM64 Termux 0.118.3 y ejecuta su `classes14.dex`: el inicializador
real de `com.termux.terminal.JNI` llama `System.loadLibrary("termux")` y carga el `libtermux.so`
extraído de esa misma APK. Tres métodos nativos reales se despachan desde DEX: `setPtyWindowSize`
configura 113×37 celdas (904×592 píxeles), `waitFor` obtiene el código 37 de un hijo invitado que
Go registró como ya terminado, y `close` cierra un descriptor virtual. El estado de salida atraviesa
DEX→JNI→ARM64→Bionic `waitpid`→guest Go. Esto prueba el reapado de un hijo completado, no la creación,
ejecución o espera de un proceso activo; el proceso y la PTY siguen siendo fixtures explícitas de
test. La Activity Termux todavía no carga la DSO por su recorrido normal.

La prueba DEX/JNI pasa en Go nativo y WASM/Node. La suite amplia termina `apkc` en 103,353 s y
`nativearm64` en 0,097 s, con dos exclusiones por `android-stub-34-full.jar` ausente y tres
aserciones opcionales sin fixtures. Chromium pasa 270/0, con 600 solicitudes del mismo origen y
cero WebSockets; su JNI carga AndroidX y devuelve `2`/`1.6`, no ejecuta Termux. WASM mide
21.225.758 bytes, SHA-256 `356c6fd903574e6a31ef9fc2f4b7f360f0c79193bd1247634014caf4af598e1a`.
Comandos y límites: [`docs/evidencia/185-termux-real-dex-jni-waitpid.md`](evidencia/185-termux-real-dex-jni-waitpid.md).

## §585 — `createSubprocess` real de Termux con shell Go y PTY virtual

La APK Termux oficial ejecuta `createSubprocess` desde su DEX real y su `libtermux.so` ARM64 real.
El comando `/system/bin/sh -c 'printf Termux'` produce `Termux` en la cola de salida del maestro
PTY invitado; la llamada retorna fd `64`/PID `1000`, `setPtyWindowSize` configura ese fd,
`waitFor(1000)` devuelve 0 y `close(64)` lo cierra. `fork` consume el contexto de Java y corre un
shell Go síncrono; no abre ni ejecuta un proceso del host ni entra en la rama hija del DSO. El shell
solo cubre unos pocos builtins y una sintaxis pequeña. La ruta normal de `TermuxActivity`, sesiones
interactivas, entrada desde teclado, señales, disciplina de terminal, filesystem Termux y canvas
siguen pendientes.

La prueba pasa en Go nativo y Go/WASM/Node. Todo `nativearm64` pasa también en ambos targets
(0,119 s nativo, 0,691 s WASM/Node). La suite Go amplia pasa: `apkc` 137,637 s y `nativearm64`
0,151 s, con tres pruebas excluidas por faltar `android-stub-34-full.jar`. WASM de producción: 21.284.086 bytes, SHA-256
`4f1a02e9c4ee31c9a1cf3a3b1c8b7a5fc7ef7c1acca0bb30efbe4306053dc217`; gzip: 5.312.846 bytes.
Evidencia y hashes: [§585](evidencia/186-termux-virtual-create-subprocess.md).

## §586 — Sesión interactiva Go con DEX/DSO reales de Termux

El DEX real ejecuta `createSubprocess` con `/system/bin/sh -l`; el guest mantiene el proceso vivo
con fd 64/PID 1000 y una PTY. La API Go recibe `printf Termux\r`, conserva el cwd/sesión, hace eco
y devuelve `Termux$ `. `exit 7\r` termina el hijo; el DEX llama el `waitFor` JNI real y recibe 7.
Una prueba de Bionic confirma que `waitpid(WNOHANG)` no reapeará ni alterará el buffer mientras el
shell sigue activo. La sesión queda en Go y corre también bajo WASM/Node.

Pasan la prueba real APK/DEX/DSO y la batería `nativearm64` en Go nativo y WASM/Node. La suite Go
amplia termina `apkc` en 135,985 s y `nativearm64` en 0,144 s, con tres pruebas excluidas por faltar
`android-stub-34-full.jar`. WASM de producción mide 21.310.242 bytes, SHA-256
`a6700bc59303aa859df9d3db141b82e0c0805686efc0d19ab732307b0ea7ed87`; gzip: 5.313.386 bytes.
Studio todavía no conecta la entrada ni pinta esa PTY, y el flujo normal de `TermuxActivity` no
alcanza `createSubprocess`. Comandos y límites: [`docs/evidencia/187-termux-interactive-pty-session.md`](evidencia/187-termux-interactive-pty-session.md).

## §589 — Termux alcanza el script real de segunda etapa

La APK ARM64 oficial supera el inicializador DEX de HiddenApiBypass con metadatos invitados, crea y
enlaza `TermuxService`, entrega su binder a `TermuxActivity.onServiceConnected` y ejecuta el
`Runtime.exec` real hacia el backend de proceso Go. Este backend lee el script de segunda etapa
desde la ROM privada siguiendo su shebang; no consulta el filesystem ni ejecuta procesos del host.
El parser detiene la ejecución en `2>&1` con status 2 y Termux limpia `usr`/`usr-staging`, por lo que
la APK no queda instalada. La DSO `libtermux-bootstrap.so` devuelve por JNI un ZIP válido de
29.388.903 bytes/3.490 entradas. Los focos nativos, WASM/Node y el resto de la suite salvo 111
pruebas que requieren JDK 17 o `android-stub-34-full.jar` pasan. WASM de producción mide
21.460.503 bytes (gzip 5.354.553), SHA-256
`98f1249322faf584b17b2e96a958266d50f879f03bd2137808e613c7ff41c98e`. Comandos y límites:
[`docs/evidencia/190-termux-bootstrap-shell-runtime.md`](evidencia/190-termux-bootstrap-shell-runtime.md).

## §590 — Studio presenta sesiones PTY y permite enviar entrada por línea

El panel del editor y la vista Pantalla incluyen una pestaña Terminal. La superficie muestra sesiones
PTY publicadas por Go, salida acotada y una entrada de texto UTF-8 que añade retorno de carro y envía
por FD/PID. La UI limita cada envío a 64 KiB y la salida visible a 131.072 unidades; no es un terminal
de teclado byte a byte ni salida en streaming. `node prueba.js` valida el protocolo/modelo y Chromium
prueba la alternancia de pestañas, pero ninguno envía texto desde el DOM a una PTY Termux real. El
bootstrap de Termux aún se detiene en `2>&1` y limpia su prefijo.

Evidencia: [`docs/evidencia/191-studio-terminal-pty.md`](evidencia/191-studio-terminal-pty.md).

## §591 — Termux ejecuta postinst Go y resuelve el primer ELF ARM64 del PATH

La prueba de la APK Termux oficial ejecuta el script bootstrap real de 17.225 bytes por AST Go,
con UID 10000, `ln -s`, `dpkg --version | head | sed`, glob ROM, `chmod u+x`, raíz sintética y el
`nano.postinst` real como hijo Go. El hijo resuelve `update-alternatives` solo dentro del `PATH` ROM:
ELF AArch64 modo `0700`, 42.480 bytes, SHA-256
`48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`, `PT_INTERP=/system/bin/linker64`.
El proceso devuelve 126 explícito sin dispatcher ELF/host; Termux limpia `usr` y `usr-staging` y
no queda instalado. La misma prueba APK/DSO pasa en Go nativo (4.189 s) y WASM/Node (14.159 s), y
los focales shell pasan en 0.072 s. El build Go/WASM mide 22.336.117 bytes y 5.462.742 gzip `-9`.
Studio integrado pasa el suite Node y Chromium 95/0 con AAB Watch en OPFS/launcher y JNI AndroidX;
no es una prueba de ejecución Termux en Chromium. Comandos y límites:
[`docs/evidencia/192-termux-rom-path-elf-frontier.md`](evidencia/192-termux-rom-path-elf-frontier.md).

## §583 — Canales de bytes entre extremos de una PTY virtual

El guest implementa `read`/`write` Bionic para descriptores PTY y ofrece `OpenVirtualPTYPair()` para
crear en Go sus extremos maestro/esclavo. Los bytes escritos por el maestro se leen desde el
esclavo; la respuesta del esclavo vuelve al maestro. Cada dirección retiene hasta 1 MiB. Cuando la
cola llega al tope, `write` admite un prefijo y devuelve cuántos bytes aceptó; si no cabe ninguno,
devuelve `EAGAIN`. `read` en una cola vacía también devuelve `EAGAIN`; `EFAULT` y `EBADF` cubren
punteros y descriptores inválidos. No se bloquea ni se ejecuta una shell.

La prueba sintética intercambia `ls -la\r` y `Termux virtual\r\n` y mide errores/límites. La prueba
con `libtermux.so` real conserva en esa pareja winsize e `IUTF8`, y transfiere `pwd\r`. La pareja la
crea directamente el helper Go; Termux no llama aún `createSubprocess`, la APK no carga la DSO y el
transporte no se muestra en el canvas. Tres pruebas focales nativas 0,013 s, siete pruebas Go/WASM/Node 0,551 s, y
suite amplia `apkc` 92,098 s/`nativearm64` 0,098 s con dos exclusiones por el JAR defectuoso
ausente y tres aserciones opcionales por APK/JSON no disponibles. Chromium termina 270/0, 598
peticiones locales y cero WebSockets; su caso JNI AndroidX devuelve `2` y `1.6`. WASM mide
21.222.294 bytes, SHA-256 `532a47f4446dcc4b1735c34be6c3c46f480633c97c9e041773ce2b5b3fcd7926`.
Comandos, hashes de fixtures y límites: [`docs/evidencia/184-termux-virtual-pty-streams.md`](evidencia/184-termux-virtual-pty-streams.md).

## §592 — RELR dinámico acotado en el loader ELF Go

El guest lee `DT_RELR`/`DT_RELRSZ`/`DT_RELRENT` desde `PT_DYNAMIC`, valida las etiquetas y aplica
entradas directas y bitmaps de 64 bits con límites, alineación y overflow comprobados. Una fixture
`ET_DYN` sintética sin section headers verifica carga completa y suma de la base invitada; los
errores de metadata, tabla y destino también pasan. Las suites `nativearm64` nativas y Go/WASM/Node
pasaron con las DSO reales AndroidX y Termux inyectadas. Esas dos usan RELA, así que RELR todavía
no tiene una fixture de tercero; APS2, `SHT_RELR` sin `PT_DYNAMIC`, TLS general, ejecutables con
`PT_INTERP`, Bionic general y otros ABI siguen abiertos. Evidencia:
[`docs/evidencia/193-elf-relr-go.md`](evidencia/193-elf-relr-go.md).

## §593 — Termux completa la segunda etapa con applets Go acotados

La APK oficial ARM64 Termux 0.118.3 alcanza el bootstrap real y procesa `nano.postinst` y
`termux-exec.postinst` bajo el AST Go. `update-alternatives --install` crea los dos enlaces `editor`
y su ficha; `mkdir -p`, `rm -f` y `cp -a` operan solo sobre la ROM invitada. El test real termina
con estado 0 y `The termux bootstrap second stage completed successfully`; `usr` persiste,
`usr-staging` desaparece y el DSO `libtermux-exec-ld-preload.so` queda copiado byte a byte
(53.432 bytes, SHA-256 `d5b6b3c481f3a818487ed18d6ae2defaade2b1164b699f023a0a54eb9a717353`).
No se ejecuta el ELF de `update-alternatives` ni el preload. El pseudoarchivo SELinux explícito está
vacío, y Termux registra `system_linker_exec_enabled=false`; el segundo stage no prueba una
instalación completa o una terminal conectada a la UI. Evidencia:
[`docs/evidencia/194-termux-second-stage-go-applets.md`](evidencia/194-termux-second-stage-go-applets.md).

El WASM de producción también se ejecutó contra esa APK montada en `shim/navegador-sim.js` y
devolvió el contrato de vista previa v2, 13 nodos y metadatos de ambas `.so`. Fue `--sin-ejecutar`:
no ejecuta el DEX ni código nativo y no sustituye las pruebas Go nativas del bootstrap.

## §594 — `update-alternatives` real requiere el linker Android

El test JNI exporta `bin/update-alternatives` desde el ZIP ARM64 real a una fixture bajo demanda.
`readelf` confirma un PIE ELF64 little-endian AArch64 (`ET_DYN`), entry `0x5b50`,
`PT_INTERP=/system/bin/linker64`, dependencia única `libc.so` y 84 relocaciones RELA: 20
`RELATIVE`, cuatro `GLOB_DAT` y 60 `JUMP_SLOT`. El archivo mide 42.480 bytes, SHA-256
`48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`. Sus imports incluyen
`fork`, `waitpid` y `execvp`, así que el runner inicial `write`/`exit` no completará por sí mismo
este postinst. No se intentó ejecutar el binario. §595 cubre el PIE sintético sin imports ni
`PT_INTERP`; falta integrar el linker que solicita el ELF real. Evidencia y comando de extracción:
[`docs/evidencia/195-termux-update-alternatives-elf.md`](evidencia/195-termux-update-alternatives-elf.md).

## §595 — Primer runner PIE de proceso ARM64 en Go

El guest carga un PIE sintético estático sin `PT_INTERP`, construye la pila Linux inicial con
`argc/argv/envp/auxv` y atiende `SVC #0` mediante un dispatcher Go. El fixture ARM64 de ocho
instrucciones escribe `guest\n` y sale con código 7; la salida está limitada a 1 MiB y cada
`write` a 64 KiB. `nativearm64` pasa en Go nativo y WASM/Node con las DSO AndroidX y Termux reales y
el `update-alternatives` real como fixture de metadatos. La prueba del binario oficial confirma
entry `0x5b50`, `PT_INTERP=/system/bin/linker64`, `libc.so` y tabla dinámica; el runner lo rechaza
antes de ejecución; conserva el `DT_NEEDED` al quitar section headers. No se conectó a `Runtime.exec`,
Termux, filesystem, Chromium ni ART. WASM 22.822.014 bytes, gzip `-n -9` 5.571.290, SHA-256
`f7539333cbef7b473a7ca1f6043c7f8a8ffa55cd912785896d39f7adce26deb1`. Vista previa del APK real
por navegador simulado v2, 13 nodos, `--sin-ejecutar`. Evidencia:
[`docs/evidencia/196-elf-static-pie-process-go.md`](evidencia/196-elf-static-pie-process-go.md).

## §596 — `LoadAt` aplica las relocaciones del PIE Termux real

El test usa el ELF real de §594 y asigna sus imports a 64 direcciones guest inertes. `LoadAt` en
`0x50000000` aplica 20 relocaciones `RELATIVE`, cuatro `GLOB_DAT` y 60 `JUMP_SLOT`; nativo y
WASM/Node pasan con las DSO AndroidX y Termux reales. No se carga linker64, no hay funciones Bionic
semánticas ni se ejecuta el entry del binario. Sigue el trabajo del linker invitado, binding de
símbolos/versiones, syscalls `fork`/`waitpid`/`execvp` y conexión al proceso Termux real. Evidencia:
[`docs/evidencia/197-termux-pie-real-relocations-go.md`](evidencia/197-termux-pie-real-relocations-go.md).

## §597 — El loader exige versión y proveedor para imports ELF

`LoadAtVersioned` lee `DT_VERSYM`, `DT_VERNEED` y `DT_VERDEF` desde segmentos `PT_LOAD`, sin section
headers; `Image.DynamicSymbols` conserva exports externos por nombre, versión, índice, bit `hidden`,
tipo, binding y visibilidad.
El PIE Termux oficial declara 64 imports con versión `LIBC` del proveedor `libc.so`. La
prueba mapea el ELF sin secciones, liga solo esos requisitos a direcciones guest inertes y rechaza
un proveedor incorrecto; el fixture sintético cubre las tablas de imports/exports e índices ausentes.
Las suites `nativearm64` nativa y Go/WASM/Node pasan con las DSO AndroidX/Termux y el ejecutable real.
Build WASM: 22.887.017 bytes, SHA-256
`057b1a1eb73214cc1aea6af3078f2678a428eacae753cc92f6587ecc058f9031`; gzip `-n -9` 5.579.797 bytes.
El entry no se ejecuta y linker64/libc no se cargan; esto no completa el proceso Android. Evidencia:
[`docs/evidencia/198-termux-symbol-version-go.md`](evidencia/198-termux-symbol-version-go.md).

## §598 — El CPU Go ejecuta funciones de una libc Bionic real

El test carga la `libc.so` AArch64/API 26 de RenderScript en Android SDK Build Tools 34, hash
`dba9e91341c1ac3213f939e8ea796c2ef08e8ceb8c46a2c33919902b7bdf66f6`, y reubica 1.848 entradas:
1.313 `RELATIVE`, 37 `GLOB_DAT`, 479 `JUMP_SLOT` y 19 `ABS64`. El archivo ofrece 1.313 símbolos
externos versionados y cinco imports `libdl.so`, que reciben direcciones guest inertes. El CPU Go
ejecuta código de `strlen` (9 y 20 instrucciones), `strcmp` (0 para igualdad y -16 para el caso
distinto) y `strcpy` (10 bytes incluidos NUL). Se corrigió `BICS` y se añadieron `REV`/`CLZ`; las
regresiones y el fixture Bionic pasan en suites nativa y Go/WASM/Node junto a AndroidX y Termux.
WASM de producción 22.890.601 bytes, SHA-256
`26193b4cdd793be201849fc5735426a82df192e92366665d68b233c51eea60b8`, gzip `-n -9` 5.583.344.
El PIE `update-alternatives` sigue sin ejecutarse: esta prueba no incorpora libc/libdl al runner de
proceso ni inicializa TLS, syscalls o constructores. Evidencia:
[`docs/evidencia/199-termux-bionic-string-functions-go.md`](evidencia/199-termux-bionic-string-functions-go.md).

## §599 — `update-alternatives` enlaza sus imports contra una libc Bionic real

El mapper conserva `SONAME`, `DT_NEEDED` repetidos, `DT_RUNPATH` y `DT_RPATH` desde la tabla dinámica,
incluso en ELF sin section headers. `ResolveDynamicImport` comprueba SONAME, nombre de versión,
tipo y binding. La prueba mapea libc Android 26 real del SDK a `0x20000000`, con 1.313 exports
versionados; después liga el PIE Termux `update-alternatives` real, sin secciones, a `0x50000000`.
Sus 64 imports `LIBC` de `libc.so` coinciden con los exports reales y las 84 relocaciones se aplican
(20 `RELATIVE`, 4 `GLOB_DAT`, 60 `JUMP_SLOT`). El binario tiene `DT_NEEDED=libc.so` y RUNPATH
`/data/data/com.termux/files/usr/lib`. `nativearm64` nativo y WASM/Node pasan con las cuatro fixtures
reales. WASM de producción 22.900.854 bytes, SHA-256
`f4f8a4b6cdb36bee9d3a21561ab4aedbb5555e84534a8258dd27022f52d76620`, gzip `-n -9` 5.586.224 bytes.
No se ejecuta el entry ni se carga `linker64` o `libdl` real; aún no hay proceso Termux. Evidencia:
[`docs/evidencia/200-termux-bionic-export-linker-go.md`](evidencia/200-termux-bionic-export-linker-go.md).

## §600 — La CPU Go ejecuta primitivas de memoria Bionic ARM64 reales

Con la misma `libc.so` API 26 del SDK se ejecutan, en vez de sustituirse por funciones Go, las rutinas
ARM64 `memcpy`, `memmove`, `memset` y `memcmp`, además de `strlen`/`strcmp`/`strcpy` de §598. Las
pruebas verifican 34 bytes copiados, un solapamiento de `memmove`, 16 bytes llenados con `0xa5` y
comparaciones iguales/distintas desde memoria guest. `memcmp` devuelve `-64` para el caso desigual y
se comprueba el signo ABI. El código real de `memcpy` encontró que `PRFM` con base e inmediato se
estaba decodificando como carga; la CPU ahora lo ignora como hint en todos sus addressing modes.

Pasan `nativearm64` nativo y WASM/Node con AndroidX, `libtermux.so`, `update-alternatives` y la libc
del SDK. Build WASM de producción 22.901.072 bytes, SHA-256
`c78ac081423bae11393936d20e70acfa58d34c93d82c9cb237d0d0ccc6f84d25`, gzip `-n -9` 5.586.611.
Sigue siendo ejecución de funciones individuales: no se arranca el PIE Termux ni se resuelven aún
`PT_INTERP`/todo el grafo `DT_NEEDED`, `libdl`, TLS, constructores y syscalls de procesos. Evidencia:
[`docs/evidencia/201-termux-bionic-memory-functions-go.md`](evidencia/201-termux-bionic-memory-functions-go.md).


## §601 — El linker Go inicia el PIE real `update-alternatives` de Termux

Se amplía el runner de proceso para cargar el grafo dinámico de Termux, mapear la libc Android
ARM64/API 26, aplicar imports versionados, preparar stack/auxv y un TLS mínimo de un solo hilo. El
`bin/update-alternatives` real ejecuta `--help`: 39.628 instrucciones ARM64, salida de uso de 2.429
bytes, `ExitCode=0` y stderr vacío. La ruta usa un proveedor Go para los cinco exports de `libdl.so`;
si se invocan sus callbacks, fallan explícitamente. No se ejecutó `/system/bin/linker64`, constructores
ni `--install`; `openat` consulta una namespace vacía y rechaza escrituras con `EROFS`.

La prueba real obligó a implementar `UMULH`/`SMULH`, `SHL`/`ADD`/lógica SIMD, extracción `UMOV` y
`RBIT` que usa Bionic, además de contabilidad de mapas activos tras `munmap`/`MAP_FIXED`. Suites
`nativearm64` nativa y WASM/Node pasan con fixtures AndroidX, Termux, el PIE y libc reales. El WASM de
producción mide 22.922.675 bytes, SHA-256
`69ae204631a1e2c483eef075ff80b67bea578dc484e25ce56dae3e6dadf47e59`, gzip `-n -9` 5.590.097 bytes.
La suite `nativearm64` pasa nativa y WASM/Node. `go test -C apkc ./... -count=1`, con temporales en
`.cache`, deja el paquete `nativearm64` en verde; el paquete raíz tiene cuatro fallos de entorno:
tres por ausencia de `android-stub-34-full.jar` y uno por VCS stamping en `TestElBinarioDexa`. Esa
prueba focal pasa con `GOFLAGS=-buildvcs=false`. La evidencia reproducible y los límites están en
[`docs/evidencia/202-termux-process-entry-go.md`](evidencia/202-termux-process-entry-go.md).

## §603 — El runner ARM64 modifica archivos de la ROM invitada

El contrato del runner incorpora una capability opcional de escritura: los filesystems de solo
lectura conservan `EROFS`. `openat` acepta `O_WRONLY`/`O_RDWR`, creación exclusiva, truncado y append;
aplica `umask`, conserva modos existentes, y `write` actualiza el offset solo después de confirmar
los bytes en la VFS. Cada llamada acepta hasta 64 KiB; cada archivo y la caché de descriptores tienen
límites de 128 MiB, con hasta 256 archivos abiertos. El adaptador de Studio restringe cambios a la
ROM privada activa, permite symlinks internos, rechaza escapes y no crea directorios padres.

Un PIE dinámico sintético enlazado por Go crea `written.txt`, escribe `hello write` y sale 0; el test
verifica once bytes y modo `0600`. Se cubren también truncado, append, `O_RDWR`, `O_EXCL`, `umask`,
`EBADF`, `EISDIR`, `EROFS` y el límite de rutas privadas. Las suites `nativearm64` pasan en Go nativo y
WASM/Node; los focos del adaptador pasan. El WASM de producción mide 24.859.320 bytes, SHA-256
`bfeadc5f32e1e23b8870887c53f8a887116fd523201d932b60b084b49bcd7f44`; gzip `-n -9` mide 6.132.942
bytes, SHA-256 `31a4142e7abc78368438b79522d93863079b0090ab1180efa45a80d6be115231`.

La suite amplia termina en 118.674 s con tres pruebas del paquete raíz bloqueadas por la ausencia de
`android-stub-34-full.jar`; `nativearm64` pasa. El intento `--install` con argumentos intactos retorna
`Usage` tras 39.615 instrucciones sin tocar la VFS de prueba. Falta alcanzar esa ruta del binario antes
de probar la ROM privada real. Tampoco hay `mmap` file-backed, lectura de directorios, conexión a
`Runtime.exec`/PTY ni persistencia de la ROM en el editor. Evidencia:
[`docs/evidencia/204-termux-process-vfs-write-go.md`](evidencia/204-termux-process-vfs-write-go.md).

## §604 — Termux real instala una alternativa dentro de la VFS ARM64

La fixture Termux 0.118.3 ahora completa `update-alternatives --install` con libc Bionic ARM64/API 26
del SDK. Tras verificar los seis argumentos guest, el proceso ejecuta 142.910 instrucciones y sale
0; escribe 94 bytes de estado, 290 bytes de log y crea los dos symlinks esperados. Se amplió el
dispatcher con `getdents64`, `getrandom`, `unlinkat`, `symlinkat` y `renameat`; la enumeración de
directorios y las mutaciones del adaptador quedan confinadas a la VFS privada. Una operación interna
de Bionic marca con bit 55 un puntero de heap; el guest lo resuelve solo cuando quitar ese bit deja
un rango ya mapeado.

Las suites completas `nativearm64` pasan en Go nativo y WASM/Node, y pasan los focos Studio de
escritura y renombrado. El WASM de producción mide 24.869.357 bytes, SHA-256
`e17384a676155e86f4c9f8d5f5b1a029cf0d6e19c8e2ab36cd08fc0d246ec73a`; gzip mide 6.134.473 bytes,
SHA-256 `a3a75cfe5c4e34f002a3e2b0c0e963dd8678f111aec4b4150126d4dbf235e6fc`.

La prueba usa una VFS pequeña preparada con directorios y `nano`; no instala la APK Termux ni
persiste una ROM en Studio. El proceso `Runtime.exec` normal todavía no arranca este PIE y la PTY no
recibe esta salida. No ejecuta el linker Android, no tiene Bionic completo ni un scheduler de hijos.
Próxima frontera: conectar el runner al proceso invitado y a la PTY, y repetirlo desde la ruta normal
de Termux. Evidencia: [§604](evidencia/205-termux-process-install-go.md).

## §602 — El runner ARM64 lee y consulta archivos de la ROM invitada

`ProcessLinkOptions` acepta la VFS privada y el directorio de trabajo; el `LinkedProcess` los conserva
para sus syscalls. Un PIE ARM64 dinámico sintético abre una ruta relativa de la VFS, lee `hello guest`,
escribe el resultado a stdout, cierra el descriptor y sale 0. El dispatcher implementa además
`lseek`, `fstat` y `newfstatat`; la consulta de ruta lee tamaño, tipo y permisos del adaptador ROM.
Los archivos de proceso tienen un límite de 128 MiB, el caché agregado de descriptores 128 MiB,
256 archivos abiertos y 64 KiB por lectura. La lectura de shell conserva el límite de 1 MiB.

Las suites `nativearm64` nativa y WASM/Node y los focos del filesystem pasan. El PIE real de Termux
sigue pasando `--help` en 39.628 instrucciones, pero esa ayuda no abre archivos y el test no adjuntó
la VFS. La suite Go amplia terminó con tres fallos por falta de `android-stub-34-full.jar`; el
registro está en `docs/evidencia/203-termux-process-vfs-go.md`. Todavía no hay escritura de archivos,
`mmap` file-backed, `getdents64`, `libdl` completa, constructores, procesos hijos ni conexión del runner
a `Runtime.exec`/PTY. `--install` no está probado.

## §605 — El ELF Termux entra por `Runtime.exec` y conserva cambios en la ROM

El dispatcher Go ejecuta ELFs ARM64 desde el shell y el puente de Studio; `Runtime.exec` y
`ProcessBuilder.start` usan el mismo runner. La prueba Studio corre el PIE `update-alternatives`
real y la `libc.so` Bionic ARM64/API 26 del SDK depositada en la ruta guest declarada por RUNPATH.
`--help` devuelve la ayuda esperada; `ProcessBuilder.start` repite el recorrido; `Runtime.exec
--install` ejecuta 142.910 instrucciones y deja el archivo de estado (94 bytes), el log (290 bytes)
y dos symlinks en `m.rom`. La prueba de enlace por PATH desde Bash también pasa. Go nativo y
WASM/Node ejecutan las suites `nativearm64`; la prueba Runtime Java pasa en ambos.

El WASM de producción mide 22.832.813 bytes, SHA-256
`72e5164b438b6fdb7ecf18babfdf7ce1b9bd08df36de05e9b243b1b1fa4410a5`; gzip `-n -9` mide 5.569.570
bytes, SHA-256 `00a9d36129843b59129f384ef7135f25235306d956ac3e983a689585ca1f9be0`.

Esto aún no instala el bootstrap Termux ni entrega la salida del ELF a la PTY interactiva. La
fixture inyecta libc en una ROM temporal; el perfil Android todavía necesita una fuente guest para
las bibliotecas Bionic del sistema. `libdl` enlaza imports, pero las llamadas que necesitan
`dlopen`/`dlsym`, constructores y handles fallan explícitamente; tampoco hay linker64 ni procesos
hijos. Evidencia: [§605](evidencia/206-termux-process-runtime-exec-go.md).

## §606 — El PIE Termux real escribe por la PTY DEX/JNI

La sesión `sh -l` creada por el DEX/DSO ARM64 real de Termux ahora conserva la VFS y el perfil ELF.
Desde la PTY ejecuta el `update-alternatives` PIE: `--help` retorna por el maestro y `--install`
escribe el estado de 94 bytes, el log de 290 bytes y el enlace `editor` en la misma ROM invitada. La
orden final `exit 7` llega a `waitFor` por JNI. El recorrido focal pasa en Go nativo y WASM/Node; las
pruebas completas `nativearm64` pasan en ambos. `apkc` completo pasa con tres pruebas omitidas porque
no está `android-stub-34-full.jar`. El WASM de producción mide 22.837.814 bytes (gzip 5.570.526).

El test usa una ROM privada mínima y coloca en ella la libc Bionic ARM64/API 26 de la SDK. No inicia
`TermuxActivity`; el perfil Android todavía no suministra Bionic del sistema automáticamente. El ELF
corre síncrono: la PTY no entrega stdin y concatena stdout antes que stderr cuando termina. Tampoco
hay `execve`/hijos, `mmap` file-backed ni compatibilidad general de shell. Detalle histórico y
reproducción de aquella medición: [§606](evidencia/207-termux-process-pty-elf-go.md). §607 añade el
perfil de sistema Go separado de la ROM.

## §607 — Bionic sale de la ROM privada

`AndroidGuestSystemProfile` valida y conserva bibliotecas ARM64 ET_DYN en memoria Go bajo una
identidad API/ABI. El linker resuelve allí los SONAME de Android antes de consultar rutas de la app;
los DSO privados siguen viniendo de la ROM. Cuando se configura, la máquina Dalvik pasa el perfil
por `Runtime.exec`, `ProcessBuilder.start` y el `createSubprocess` JNI de Termux. Con la libc Bionic API 26 del SDK, el
PIE real de Termux ejecuta `--help` y `--install` desde la PTY DEX/JNI; quedan salida, estado, log y
enlace en la ROM, y la ROM no contiene `libc.so`. Go nativo y WASM/Node pasan; el WASM de producción
mide 22.848.100 bytes (gzip 5.574.193). El bootstrap sin perfil conserva su fallback Go.

La prueba de §607 cargaba los bytes desde una fixture del SDK al iniciar; §608 añade el selector de
perfil ZIP de usuario, su persistencia en OPFS y el paso del archivo al preview Go/WASM. El nivel API
modelado ahora sigue el perfil seleccionado. El sitio no incluye ni descarga un perfil. El fixture
API 26 sigue teniendo una sola biblioteca (`libc.so`) y `libdl` Go parcial. No prueba el linker
Android real ni compatibilidad general. Detalle: [§607](evidencia/208-android-system-profile-go.md).

## §608 — Perfil Android ZIP en el preview Go/WASM

Studio acepta un ZIP con `profile.json` versionado y bibliotecas ELF ARM64 declaradas, lo guarda en
OPFS y lo pasa a `apkc preview` clásico o `preview --sesion`. El loader aplica límites de tamaño,
rechaza rutas/entradas duplicadas o no declaradas y valida API, ABI, ELF y SONAME. API 26 llega a
`configuracion.nivelApi`, `Build.VERSION.SDK_INT`, `Build.VERSION.RELEASE` y
`ro.build.version.sdk`; la máquina conserva el perfil al recrearse.

Go nativo y WASM/Node pasan la carga y la prueba del PIE real de Termux: salida 0, 39.634
instrucciones, 2.429 bytes; la libc Bionic del perfil se prefiere a la libc señuelo de la ROM. En
Chromium, Studio importa el ZIP de 421.602 bytes y el worker informa API 26. `prueba-pestana.js`
terminó con 95 comprobaciones y cero fallos; en la misma corrida la fixture AndroidX JNI devolvió
`2` y `1.6`. Esto comprueba transporte y configuración del preview, no arranque de Termux desde la
UI. El perfil solo contiene `libc.so` API 26 y no forma parte del sitio. Faltan perfiles completos,
TermuxActivity, ART y el resto de Bionic. Evidencia y reproducción: [§608](evidencia/209-android-system-profile-preview-go-wasm.md).

## §609 — La APK real de Termux carga su DSO en Chromium

La prueba de pestaña importa el ZIP Android API 26 a OPFS y abre la APK oficial Termux 0.118.3
ARM64 desde «Abrir APK/AAB». El preview del worker Go/WASM informa `com.termux.app.TermuxActivity`,
`nivelApi=26` y ningún error. La llamada `System.loadLibrary("termux-bootstrap")` de
`TermuxInstaller.loadZipBytes()[B` carga la DSO real `libtermux-bootstrap.so` (29.392.992 bytes).
`prueba-pestana.js` terminó con 97 comprobaciones bien y cero fallos; la corrida vio 390 solicitudes
del mismo origen y cero WebSockets. No se configuró `ANDROID_JAR`, así que no se probó el build
completo dentro de la pestaña.

El modelo no publica terminales: la carga de la Activity y de su DSO no prueba que el servicio cree
`createSubprocess` en Chromium ni ejecuta el PIE Termux desde la terminal UI. La fixture API 26
contiene solo `libc.so`, no es un sistema completo y no se distribuye con Studio. Evidencia:
[§609](evidencia/210-termux-apk-bionic-dso-chromium.md).

## §610 — El segundo stage Termux ejecuta coreutils ARM64 en Go/WASM

La prueba `TestTermuxAPKIniciaYEnlazaSuServicio` usa la APK oficial v0.118.3 ARM64 y un perfil
API 26 con `libc.so` real. La Activity enlaza el servicio y crea `TerminalSession` FD 64/PID 1000.
El bootstrap de segunda etapa termina con código 0: `update-alternatives --install`, `mkdir`,
`rm` y `cp` se ejecutan como ELFs ARM64 invitados bajo el linker Go y dejan los cambios en la ROM
privada. `cp -a` conserva el DSO real `libtermux-exec-direct-ld-preload.so` de 53.432 bytes, modo
`0644`, SHA-256 `d5b6b3c481f3a818487ed18d6ae2defaade2b1164b699f023a0a54eb9a717353`.

La inicialización de Bionic pidió un `mmap` anónimo de 4 GiB. La memoria Go ahora reserva rangos
virtuales sparse y crea páginas de 4 KiB al escribir, con límite residente de 256 MiB por proceso;
se valida escritura al final de los 4 GiB y liberación por `munmap`. La prueba nativa tarda 1,9 s y
la prueba del APK bajo Go/WASM/Node, 7,3 s. `go test -count=1 ./nativearm64` y los focos WASM de
memoria, syscalls y JNI pasan.

En §610 el proceso `login` todavía salía 127. La reproducción posterior §611 ahora llega al prompt
con código 0 en Go nativo y WASM/Node, aunque deja `bash: /.bash_profile: Permission denied` y un
intento Bash con código 126 antes de otro con 0. Se creó `TerminalSession` FD 64/PID 1000, pero no
se envió stdin desde el DOM. El perfil solo contiene `libc.so`; el resultado no prueba instalación
completa, DSO preload ejecutado, `libdl` general, ART ni otras ABI. Evidencia histórica del segundo
stage: [§610](evidencia/211-termux-coreutils-elf-go-wasm.md); estado actual: [§611](evidencia/212-termux-pselect6-resume.md).


## §611 — ELF reanudable tras espera PTY

`pselect6` puede ceder un ELF ARM64 que espera entrada PTY y `LinkedProcessExecution.Resume` continúa
el mismo CPU, registros, memoria y descriptores. Las pruebas cubren pausa/entrada/reanudación,
`clone(SIGCHLD)`/`wait4` limitado y overrides Go para `time`, `localtime_r` y directivas comunes de
`strftime`. El PIE Termux `update-alternatives` con Bionic API 26 pasa desde
`Runtime.exec`/`ProcessBuilder.start` en Go nativo y WASM/Node: `--help` entrega 2.429 bytes;
`--install` ejecuta 130.031 instrucciones y persiste estado, log y dos enlaces. La APK real también
crea Activity, servicio y `TerminalSession` FD 64/PID 1000; `login` termina 0 y publica el prompt en
Go y WASM/Node. Quedan el aviso `/.bash_profile: Permission denied`, un Bash secundario con código
126 y el transporte interactivo de stdin al DOM. El test de Activity no recorre la reanudación
`pselect6`, medida aparte.

El WASM de producción mide 24.076.240 bytes, SHA-256
`6c72aae353a573f8a6d3c6669c63c5203ef75731d342a0837dbda933b8482a59` y gzip `-9 -n` de 5.861.050
bytes. La suite Go amplia pasó con seis exclusiones por `android-stub-34-full.jar`, `APK_FDROID` o
`preview-post.json` ausentes. El perfil solo trae `libc.so`. `clone`/`wait4`/`execve` y `strftime`
son subconjuntos acotados. No implica soporte general de Termux, ART, JNI completo, AAB, Godot ni
Compose. Reproducción y límites: [§611](evidencia/212-termux-pselect6-resume.md).

## §612 — La PTY entrega input; el allocator Bionic aborta Bash

`pselect6` ahora conserva la espera de Bash con timeout finito y stdin de PTY; el poll con timeout
cero sigue venciendo inmediatamente. `gettid`, `tgkill(SIGABRT)` y creación/conexión AF_UNIX tienen
modelos guest limitados. Los cinco tests focales pasan en Go nativo y WASM/Node.

La APK Termux vuelve a alcanzar el prompt `$` con su Activity, servicio y sesión FD 64/PID 1000. Al
enviar `printf APKC_PTY_RESUMED\r`, la PTY acepta y hace eco del texto, pero Bash termina con 134.
Bionic reporta `Invalid address 0x72c27800 passed to free: value not allocated`; el backtrace cae
en `ifree`/`je_free`. `exit\r` reproduce el mismo error, así que el comando no se considera
ejecutado. La misma medición pasa por Go nativo y WASM/Node. Se probó y retiró una alineación mmap
de 2 MiB: solo movía la dirección del error. Evidencia: [§612](evidencia/213-termux-pty-bionic-heap-abort.md).

## §613 — AT_RANDOM y frontera de malloc/free Bionic

La pila inicial ya incluye 16 bytes `AT_RANDOM`, comprobados en Go nativo y WASM/Node. Un test
construye el `KernelArgumentBlock` desde argv/envp/auxv y ejecuta las tres entradas reales de
`DT_INIT_ARRAY` de Bionic con SP Linux. La prueba devuelve `NULL` para el `dlopen` del DSO opcional
`libnetd_client.so`, ausente del perfil; en producción `dlopen` sigue sin implementación. El syscall
guest ahora responde a `FUTEX_WAKE_PRIVATE` en el modelo de un hilo (cero waiters); `FUTEX_WAIT` con
valor distinto da `EAGAIN` y una espera real aún devuelve `ENOSYS`. Tras esos inicializadores, libera
bloques hasta 65.536 bytes; la medición histórica de `free` de 1 MiB fallaba en
`arena_run_heap_remove` (`libc.so+0x88654`, `x10=0`). La suite actualizada inicializa libc y libera
1 MiB en Go nativo y WASM/Node (§633). `RunLinkedProcess` aún entra al ELF sin arranque de hilo
Bionic completo. Evidencia histórica: [§613](evidencia/214-termux-bionic-allocator-startup.md);
estado actual: [§633](evidencia/234-guest-jni-dlopen-apk.md).

## §614 — TLS stack guard Bionic

`TLS+40` era el puntero del hilo, pero en Bionic AArch64 API 26 es `TLS_SLOT_STACK_GUARD`; el hilo
está en `TLS+8`. El linker Go ahora copia a TLS el primer `uint64` de `AT_RANDOM` después de formar
la pila Linux. La prueba de la APK Termux volvió a pasar Activity/bootstrap en Go y WASM/Node, y
confirmó el mismo abort Bash 134 en `free`. Es una corrección ABI necesaria, no el arreglo del heap.
Evidencia: [§614](evidencia/215-bionic-tls-stack-guard.md).

## §615 — Estructura TLS del hilo principal Bionic

En Bionic API 26, la tabla `tls[]` está dentro de `pthread_internal_t` en `+0xa8`. El runner
apuntaba el TLS a una región aparte y dejaba vacíos `tid` y `cached_pid`. Ahora TLS apunta dentro
del hilo, el slot 0 es autorreferente, el slot 1 apunta a `pthread_internal_t`, ambos PID se
inicializan con el PID invitado y el puntero `bionic_tls` está en `+0xb00`. Una llamada a
`pthread_self()` del `libc.so` real devuelve `0x71100000`. La suite `nativearm64` pasa en Go nativo
y WASM/Node; las tres entradas `DT_INIT_ARRAY` de libc siguen pasando. Al clonar procesos, el TID
y PID cacheado se actualizan en la copia del hijo y el padre conserva los suyos.

`LinkDynamicProcess` ahora construye el `KernelArgumentBlock` de 40 bytes a partir de la pila
Linux y deja su puntero en `TLS_SLOT_BIONIC_PREINIT`; la prueba de `DT_INIT_ARRAY` consume ese
bloque generado y comprueba sus cinco campos sin escribirlos manualmente. El syscall `set_tid_address` devuelve el TID invitado y borra la palabra registrada al salir
por `exit` o señal; el arranque Bionic todavía no lo invoca automáticamente.

La APK Termux se repitió en ambos entornos: Activity, bootstrap y prompt pasan, pero Bash vuelve a
hacer eco de `printf APKC_PTY_RESUMED` y aborta con estado 134 al liberar `0x72c27800`. No se
ejecutó la orden. Se modeló el bloque ABI inicial; aún no se ejecutan `__libc_init_main_thread`,
`__set_tid_address`, el registro del hilo, la pila alternativa de señales ni TLS dinámico general.
El WASM de producción mide 24.099.429 bytes, SHA-256
`488f6f2a2d02398c6ef870b7673a5092d39acbcbb8eb09d13750b56b7203aae7`, gzip de 5.864.487 bytes.
Evidencia: [§615](evidencia/216-bionic-pthread-internal-main-thread.md).

## §616 — `RunLinkedProcess` ejecuta constructores ELF y resuelve `libdl` precargado

El linker recoge `DT_PREINIT_ARRAY`, `DT_INIT` y `DT_INIT_ARRAY` desde `PT_DYNAMIC`, incluidos ELF
sin section headers; el runner ejecuta preinit primero y después las dependencias antes del objeto
principal. El `libdl` Go resuelve handles del grafo precargado, `RTLD_DEFAULT`/`RTLD_NEXT` y errores
de `dlerror`; `dlclose` conserva los objetos cargados. En el corte de §616 `dlopen` no incorporaba
DSOs nuevas; §632 añade esa ruta a `LinkedProcess` y §633 a la carga DEX/JNI desde APK. La libc
Bionic API 26 sectionless entrega sus tres constructores. `update-alternatives --help` termina con
0 en 41.276 instrucciones; `--install` termina con 0 en 145.866, escribe estado/log y crea dos
enlaces. Ambas pruebas y la suite completa `nativearm64` pasan en Go nativo y WASM/Node. WASM de
producción: 24.171.622 bytes, SHA-256 `cd1991e82b4287a99b8808acd37d2f1a6250cc29ce601b8354d361a678a6eb43`,
gzip `-9 -n`: 5.882.101 bytes.

La APK Termux de Activity no pasa hoy `TestTermuxAPKIniciaYEnlazaSuServicio`: falla antes de crear
`TerminalSession`; el diagnóstico puntual muestra `error=""`, advertencias de ExtraKeys/ViewPager y
cero ejecuciones de procesos invitados. Bash abortaba con 134 en el corte histórico de §612.
`dlopen` de APKs ya pasa en el linker de proceso (§632) y en el guest JNI (§633); faltan
`linker64`, inicialización Bionic completa, `DT_FINI`, TLS general y el recorrido de Activity/PTY.
Evidencia histórica: [§616](evidencia/217-termux-bionic-process-init-libdl.md).

## §617 — El CRT Bionic recibe el `DT_INIT_ARRAY` del ejecutable

El entrypoint Android llama `__libc_init` con la metadata del ejecutable; Bionic ejecuta allí el
array principal. `RunLinkedProcess` ya ejecutaba ese array antes de entrar, con riesgo de duplicar
constructores de la app. Ahora corre preinit, constructores de DSO en orden de dependencia y el
`DT_INIT` principal, pero deja el `DT_INIT_ARRAY` principal al CRT Bionic. La prueba sintética
invoca ese callback desde el entrypoint y comprueba que ocurre una sola vez; una prueba separada
lee el array real de 24 bytes de libc API 26 desde `PT_DYNAMIC` y verifica que se identifica como
principal. El PIE Termux `update-alternatives --help`/`--install` y las suites `nativearm64` completas
pasan en Go nativo y WASM/Node. WASM de producción: 24.171.779 bytes,
SHA-256 `e1e15ee85bf26fd749dc35456fc8205543128eaecca0c063993d450ab032fafc`, gzip `-9 -n`
5.881.259 bytes.

En esa medición la prueba superior de Activity fallaba antes de crear `TerminalSession`; la siguiente
medición (§618) documenta cómo `statfs` permite superar ese bloqueo. Evidencia:
[§617](evidencia/218-bionic-main-init-array-handoff.md).

## §618 — Termux supera `statfs` y crea su sesión

Se implementan `statfs`/`fstatfs` AArch64 sobre la VFS del invitado, con struct de 120 bytes,
comprobación de rutas y capacidades deterministas; no consulta el filesystem del host. También se
modelan `getsockname` para el socket AF_UNIX sin nombre y `getpeername` con los errores Linux de
descriptor inválido, descriptor no socket y peer inexistente. Las pruebas nativa y WASM de
`nativearm64` pasan completas.

La APK Termux real completa el bootstrap, infla `TerminalView` y crea `TerminalSession` FD 64/PID
1000 en Go nativo y WASM/Node. La prueba de Activity sigue fallando antes de inyectar input: Bash
busca `=oreutils`, una ejecución secundaria sale 127 y Bionic termina `login` con 134 al liberar
`0x72c27870`. Esta dirección cae en la frontera de allocator de 1 MiB de §613; no se afirma que
exista ejecución interactiva. El WASM de producción mide 24.185.498 bytes, SHA-256
`6c0a4967baff6c2032ccc65dbe221fc45df78b3423f8de6118a4544a3eadd85e`, gzip `-9 -n` 5.883.429
bytes. Evidencia, comandos y límites: [§618](evidencia/219-termux-statfs-sockname.md).

## §619 — Bionic configura la pila alternativa del hilo principal

Bionic API 26 guarda `pthread_internal_t.alternate_signal_stack` en `+0x78` y prepara una reserva
de 20 KiB con guardia de 4 KiB y 16 KiB de pila. El runner Go ahora inicializa ese puntero, deja la
guardia sin mapear, entrega el `stack_t` inicial al `ProcessResult` e implementa `sigaltstack(132)`
para consultar, reemplazar o desactivar la pila. El estado se hereda al clonar. `RunLinkedProcess`
registra el TID principal para limpiarlo al salir, como hace Bionic con `set_tid_address`. Se valida
el tamaño mínimo AArch64 de 5120 bytes, el rango invitado, flags permitidos y punteros inválidos. No se
implementa entrega de señales ni `SS_AUTODISARM`.

Las suites completas de `nativearm64` pasan en Go nativo y WASM/Node. La APK real Termux crea
`TerminalSession` FD 64/PID 1000, pero el test sigue rojo: Bionic aborta `login` con 134 al liberar
`0x72c27870`; el Bash secundario busca `=oreutils` y termina con 127. No llega input por PTY ni se
afirma que el allocator esté corregido. El WASM de producción mide 24.190.993 bytes, SHA-256
`ed321facf8e1b56edb3fa28713938c71a198a9f3842d33cecf026e88c483faa6`, gzip `-9 -n` 5.884.426
bytes. Evidencia y comandos: [§619](evidencia/220-bionic-sigaltstack-main-thread.md).

## §620 — El mapa de jemalloc no marca el bloque de Termux

La traza del Bash de Termux 0.118.3 muestra `malloc(6)` → `0x72c27870` y después `free` del mismo
puntero en el mismo proceso; la entrada de mapa de la página `0x27` permanece en cero y no se vio
escritura invitada a esa entrada. El test se repitió en el árbol limpio: sigue abortando con 134
antes de la entrada PTY; el paquete `nativearm64` pasa. La referencia de jemalloc AOSP
`android-8.0.0_r1` recorre cada página del run y fija `CHUNK_MAP_ALLOCATED`, pero no se probó que
la libc fixture sea idéntica a ese build. La causa del mapbit sigue abierta; no se atribuye a una
instrucción sin una traza de escrituras con PC. §621 corrige un desplazamiento real de TPIDR_EL0,
pero no se demostró que causara este mapbit. Evidencia y comandos: [§620](evidencia/221-termux-bionic-jemalloc-mapbits.md).

## §621 — El TPIDR_EL0 estaba desplazado 16 bytes en Bionic API 26

La fuente AOSP `android-8.0.0_r1` y el `libc.so` del perfil API 26 ubican los nueve slots TLS en
`pthread_internal_t+0x98..+0xd8`; `pthread_key_data_t` comienza en `+0xe0`, como confirma la
instrucción de `pthread_getspecific` en `libc.so+0x7d7a4`. El enlazador ARM64 usaba `+0xa8`. Se
cambió el offset y se añadió una aserción para que los slots no invadan `key_data`.

`go test -count=1 ./nativearm64` pasa. La prueba real Termux sigue abortando con 134 en
`free(0x72c27870)` y el Bash secundario termina 127 en `=oreutils`; el cambio TLS es un defecto de
ABI corregido, no una causa demostrada del mapbit cero. El siguiente paso es inspeccionar el bin de
tcache de 8 bytes y el run del que entrega el puntero. Evidencia: [§621](evidencia/222-termux-bionic-tls-slot-offset.md).

## §622 — El objeto salió del tcache de 8 bytes

La clave pthread 1 de Bash apunta al wrapper TSD `0x7320d000`; su campo `tcache` contiene
`0x7260d000`. En el bin de 8 bytes, `avail=0x7260d608` y `ncached=4`. Jemalloc escribe el puntero
`0x72c27870` en `0x7260d5e8`, lo devuelve desde ese slot y baja el contador a 3. En el mismo proceso,
la consulta del mapbit `0x72c00148` sigue leyendo cero. El `STR` que inserta el puntero está en
`je_arena_tcache_fill_small+0x104` de `libc.so`. Aunque el fallback de `0x8193c` llama a
`arena_bin_malloc_hard`, la traza dinámica lo omite y muestra la búsqueda `RBIT`/`CLZ` en el bitmap
del run antes de insertar el objeto. En el mismo chunk, los stores de mapbits registrados escriben
las páginas 13–15 (`0x72c00078..0x72c00088`), pero no la entrada de página 39 `0x72c00148`; el run
seleccionado calcula el índice de página `0x27` al formar el puntero. Sigue sin probarse por qué el
camino del run conduce a esa página sin mapbit asignado. La reproducción vuelve a fallar en el mismo
`free`
134 antes del input PTY; Bash secundario sigue buscando `=oreutils` y termina 127. Evidencia:
[§622](evidencia/223-termux-bionic-tcache-origin.md).

## §623 — El alias ARM64 MNEG desplazaba metadata de jemalloc

El free(0x72c27870) se originaba en un MNEG ejecutado por arena_dalloc_bin_locked_impl. El emulador
trataba el acumulador XZR como producto simple y omitía la negación. Para la página 14, jemalloc
debía calcular el metadata del run de la página 13 en 0x72c01010; el resultado incorrecto apuntaba
a 0x72c019d0, correspondiente a la página 39. MNEG W/X quedó corregido y cubierto en
TestAArch64MultiplyAccumulateAndMulAlias.

La prueba de la APK Termux pasa en Go nativo y WASM/Node: printf se ejecuta a través de la PTY y
Bash sigue vivo tras recibir el comando. La búsqueda secundaria de =oreutils aún termina 127 y la
interfaz Studio/Chromium todavía no controla esta PTY. Evidencia: [§623](evidencia/224-termux-bionic-mneg-run-pointer.md).

## §624 — Termux carga `LD_PRELOAD` desde el filesystem invitado

El linker de procesos ARM64 ahora interpreta `LD_PRELOAD` sin salir del filesystem invitado:
acepta listas separadas por `:`/espacios, expande `$ORIGIN` y `${ORIGIN}`, limita la entrada a
64 KiB y 16 bibliotecas, valida cada ELF `ET_DYN` con `PT_DYNAMIC` y carga sus dependencias en el
grafo. Los símbolos de los preloads preceden dependencias y builtins Go; un símbolo sin versión
puede interponer una importación versionada de Bionic. Sus constructores también entran en el orden
de inicialización.

Un ELF sintético demuestra que el interposer invitado gana sobre un builtin: devuelve 7 y el builtin
no se invoca. En la APK Termux real se carga/enlaza `libtermux-exec-ld-preload.so` en Go nativo y
WASM/Node, y el test conserva el Bash interactivo tras ejecutar `printf` por PTY. El probe opcional
de `coreutils --coreutils-prog=true` aún termina 127 buscando `./=oreutils`; esta medición no prueba
que la interposición `execve` haya arreglado el probe real. La suite completa `nativearm64` pasa en
ambos targets y el build WASM de producción pasa (24.215.958 bytes). Evidencia y comandos:
[§624](evidencia/225-termux-ld-preload-go-wasm.md).

En el corte de §624 quedaba localizar por qué el proceso secundario no resolvía `=oreutils`; §625
identificó y corrigió el `ASR` que hacía que Bionic pasara `argv` como `envp`. Sigue pendiente
conectar la PTY a la UI Studio/Chromium. El linker Android completo, descarga dinámica,
`mmap` file-backed, señales y `termios` siguen incompletos.

## §625 — Bionic `ASR` de 64 bits entregaba `argv` como entorno a Bash

La instrucción `ADD X8, X20, X8, ASR #29` de `__libc_init` recibía `argc << 32`; el intérprete
truncaba el operando a 32 bits antes del desplazamiento y calculaba cero. Bionic pasaba entonces
`argv[1]` como `envp`. Bash procesaba el texto `-c` como variable de entorno y reemplazaba su
primer carácter por `=`, lo que producía `=oreutils`. Ahora el `ASR` de 64 bits usa el registro
completo; el test de CPU fija el patrón de Bionic y el resultado `argv + argc + 1`.

La integración con Termux 0.118.3 vuelve a pasar en nativo y WASM/Node: `login` valida el DSO
`LD_PRELOAD`, ejecuta `coreutils --coreutils-prog=true` con código 0 y deja Bash vivo en la PTY tras
recibir `printf`. Pasan la suite completa `nativearm64` en ambos targets y el build WASM de
producción (23.858.420 bytes). La ejecución de APK/Activity/PTY usó el harness local ignorado
`apkc/previewvisual_test.go`; la regresión de CPU sí está versionada. La PTY aún no se controla
desde Studio/Chromium; linker Android completo, carga/descarga dinámica, `mmap` file-backed,
señales/`termios`, AAB/splits y otras ABI siguen pendientes. Evidencia:
[§625](evidencia/226-termux-bionic-asr64-envp.md).

## §626 — Studio inicia la PTY de Termux real desde Chromium

La vista previa de una pasada cerraba su instancia Go/WASM al publicar el primer modelo; por eso la
APK Termux aparecía con `terminales=[]` y la interfaz no tenía a qué enviar entrada. Studio muestra
ahora **Iniciar sesión interactiva** en la pestaña Terminal. `preview --sesion <id>` vuelve a iniciar
la APK, ROM y perfil seleccionados dentro de una instancia Go/WASM persistente, publica la PTY de
Termux y mantiene vivo Bash. El formulario DOM manda la entrada a fd 64/pid 1000.

La salida de Termux incluye bytes C1 no válidos como UTF-8. Go preserva la secuencia en Base64 y
Studio la decodifica con reemplazo para que el prompt, el eco y la salida de Bash se lean en pantalla.
La prueba Chromium de la APK oficial termina **276 comprobaciones, cero fallos**: carga Bionic API
26, inicia la PTY, envía `printf 'APKC_TERMUX_BROWSER_PTY_OK\\n'` desde el formulario y confirma el
marcador de salida con Bash todavía activo. `node prueba.js` y `node prueba-navegador.js` también pasan.

La consola es aún una salida de texto acotada: no interpreta VT/ANSI, no acepta entrada por tecla,
no redimensiona la PTY ni entrega señales/`SIGWINCH`; `termios` completo y las demás limitaciones de
Bionic/linker continúan. Evidencia: [§626](evidencia/227-termux-studio-pty-chromium.md).

## §627 — Termux recibe teclado desde la terminal flotante de Studio

Se corrige la inicialización de `apkPackage`: las consultas `java.io.File` durante `onCreate`
ocurrían antes del callback que prepara el layout, y `baseDatosPrivados()` caía al primer paquete
DEX. Termux consulta archivos bajo `/data/data/com.termux`; el emulador los confundía con
almacenamiento externo y mostraba una petición helper READ que Android no hace. El paquete del
manifiesto ahora está fijado antes de `onCreate` y se conserva al navegar y recrear actividades.
La APK real deja `solicitudesPermisos=[]`.

Studio envía el texto UTF-8, composición IME, pegado y teclas comunes al PTY; agrupa bytes por 20 ms,
serializa escrituras Go/WASM, limita la cola a 64 KiB y restaura el foco tras repintar. El inspector
flotante deja que Terminal reciba clics sin bloquear los clics al canvas en el resto del panel.
Chromium con Termux 0.118.3 ARM64 y perfil API 26 pasó **278 comprobaciones, cero fallos**. CDP
hizo clic en el campo, insertó `echo APKC_TERMUX_BROWSER_PTY_OK` y pulsó Enter; Bash devolvió el
marcador y siguió activo en fd 64/pid 1000. El foco se conservó después de la respuesta.

La prueba Go `TestTermuxPrivateFilesDoNotRaiseStorageHelper`, `node prueba.js` y el build de
producción Go/WASM pasan. El wasm mide 24.216.513 bytes, SHA-256
`ca8bbf4abe3baba37ca1d20b7e805a408c7a77bece5687b810b2ef4c885e774d`. Esto no añade parser
VT/ANSI, edición completa, resize, señales/`SIGWINCH` ni `termios`; el linker Bionic general,
otras ABI, ART y Godot continúan pendientes. Evidencia: [§627](evidencia/228-termux-studio-pty-keyboard.md).

## §628 — Studio redimensiona la PTY de Termux desde el panel visible

`ResizeObserver` mide el área del terminal y calcula filas, columnas y píxeles con las métricas de
la fuente. La interfaz manda `preview --sesion --pty-redimensionar FD:PID:filas:columnas:píxelesX:píxelesY`;
Go comprueba que el descriptor siga asociado al mismo proceso y actualiza la PTY virtual. El guest
lee los valores nuevos con `ioctl(TIOCGWINSZ)`. Escrituras de teclado y resize pasan por la misma cola
serial para preservar el orden; cambios contiguos se agrupan 100 ms y dimensiones repetidas no
generan otra orden.

La prueba nativa confirma que el setter de frontend y `TIOCGWINSZ` comparten el mismo estado. La
prueba integrada usa la APK real Termux para cambiar la PTY desde `37×113` a `31×97`, y publica el
resultado de vuelta en la sesión. Chromium fuerza el panel a otra medida y verifica **59 columnas ×
11 filas (`432×202 px`)** en el modelo Go/WASM; luego escribe una orden y Bash mantiene la sesión
activa. La suite completa pasó **279 comprobaciones, cero fallos**. El build WASM mide 24.223.100
bytes; SHA-256 `64a461a46887d5e4193c2f123e92c850f9742c5964a8b01f5bf04f669f310785`.

El cambio todavía no envía `SIGWINCH`, así que un programa que espera esa señal no se repinta aún.
Faltan parser VT/ANSI, cursor/selección, señales generales y `termios` completo. Evidencia:
[`docs/evidencia/229-termux-pty-resize-chromium.md`](evidencia/229-termux-pty-resize-chromium.md).

## §629 — El proceso ARM64 suspendido observa el nuevo winsize

El setter de resize actualizaba la PTY virtual, pero una ejecución enlazada ya suspendida mantenía
su copia inicial de filas y columnas. Ahora `Guest.SetVirtualPTYWindowSize` también actualiza el
`ProcessResult` vivo y las opciones del proceso enlazado. El siguiente `ioctl(TIOCGWINSZ)` devuelve
la nueva medida y los `exec` futuros la heredan.

`TestHostPTYResizeUpdatesSuspendedLinkedProcessWinsize`, `TestBionicPTYWindowSizeIoctlsUseGuestMemory`
y toda la suite `nativearm64` pasan. La integración con la APK Termux oficial, su DSO, el bootstrap y
la libc API 26 también pasa. El WASM de producción de 23.865.572 bytes ejecutó la suite de
Chromium: **279 comprobaciones, cero fallos**. El panel dejó la PTY en 59×11 (`432×202 px`) y el
teclado conservó la sesión activa.

La lectura del proceso ARM64 suspendido se verifica con la prueba Go focal de `TIOCGWINSZ`; la
corrida Chromium prueba el resize y la entrada en la sesión Termux, no una llamada de `ioctl` hecha
por Bash. En esta medición todavía no se entregaba `SIGWINCH`; §630 añade esa ruta para procesos
suspendidos, con frame ARM64 y retorno por `rt_sigreturn`. Scheduler general, señales POSIX
completas, VT/ANSI y `termios` completo siguen pendientes. Detalle: [`docs/evidencia/230-termux-live-process-winsize.md`](evidencia/230-termux-live-process-winsize.md)
y [`docs/evidencia/231-termux-pty-sigwinch.md`](evidencia/231-termux-pty-sigwinch.md).

## §631 — `dlsym` respeta el ámbito global de `LD_PRELOAD`

`dlsym(RTLD_DEFAULT, nombre)` buscaba el ejecutable antes de las bibliotecas precargadas, aunque
las relocaciones ELF ya respetaban `LD_PRELOAD`. Ahora el runtime conserva los SONAME de los
preloads y los busca antes del ejecutable; `RTLD_NEXT` desde un preload empieza justo después de
ese objeto. El ámbito también incorpora todos los builtins Go registrados, no solo `libdl.so` y
`liblog.so`, para que `dlsym(handle, nombre)` pueda resolver sus exportaciones.

`TestGuestProcessLibdlUsesPreloadScopeAndAllBuiltinLibraries` fija el orden con tres definiciones
del mismo símbolo, verifica la continuación de `RTLD_NEXT` y resuelve un export de `libandroid.so`.
La suite `nativearm64`, esas pruebas bajo WASM/Node y la integración de la APK Termux real pasan.
WASM de producción: 23.907.118 bytes, SHA-256
`4d8b222cadc8bcd5b3d6aa650626f91e3d1b75b595fa71476bc2c809dca69f0c`.

La verificación de `dlsym` es sintética; Termux no invoca esta ruta en su prueba integrada. En
§631 todavía no se cargaban DSOs nuevos por `dlopen`, ni se descargaban objetos con `dlclose`.
Evidencia y comandos: [§631](evidencia/232-libdl-global-symbol-scope.md).

## §632 — `dlopen` carga grafos de bibliotecas ARM64 en el proceso Go

Se añadió carga dinámica acotada al runtime de proceso: abre DSOs desde el proveedor invitado,
recorre `DT_NEEDED` con deduplicación y ciclos, valida SONAME/ELF ARM64 `ET_DYN`, asigna direcciones,
reloca y ejecuta `DT_INIT`/`DT_INIT_ARRAY`. El scope de `dlsym(handle, ...)` sigue dependencias;
`RTLD_LOCAL`, `RTLD_GLOBAL`, `RTLD_NOLOAD` y `dlerror` tienen estado por proceso. El constructor
ejecuta sobre la misma memoria invitada y el CPU restaura los registros del caller. `dlclose` acepta
handles válidos pero conserva mapeadas las bibliotecas.

`TestGuestProcessLibdlLoadsNewDSOAndRunsConstructors` pasa en Go nativo y WASM/Node: construye dos
ELF sectionless, aplica `R_AARCH64_RELATIVE`, comprueba ambos constructores, ejecuta una función
exportada de la dependencia y verifica carga fallida y ciclo. `TestGuestProcessLibdlLoadsRealAndroidXDSO`
carga la `.so` AndroidX real con `libm.so` y `libc.so` Bionic, aplica 48 `RELATIVE` y 7 `JUMP_SLOT`,
y resuelve `JNI_OnLoad` tanto nativo como WASM/Node; no ejecuta el cuerpo de JNI_OnLoad. Toda la suite
`nativearm64` pasa. El PIE ARM64 real de Termux `update-alternatives --help` también termina con código 0 y 36.161 pasos;
es una comprobación de no regresión y no invoca `dlopen`. La suite general `apkc` termina `ok` en
94,433 s con SDK y JDK 17, con `-skip` para tres pruebas que dependen del artefacto ausente
`android-stub-34-full.jar`. El WASM de producción mide 24.001.549 bytes, SHA-256
`e88763ed9776bfba7c0e456e83d1b35eb895818683d58c06de961de88816fb9a`.

La prueba de carga de la `.so` AndroidX usa un harness de proceso y no demuestra que una APK real
invoque `dlopen` ni ejecuta `JNI_OnLoad`. Siguen pendientes un perfil Bionic completo y linker64,
todas las variantes de relocación y namespace,
refcounts/`DT_FINI`, TLS y concurrencia, ejecución desde Studio/Chromium y carga de DSOs reales en
una app. Evidencia y comandos: [§632](evidencia/233-libdl-dlopen-guest-dso.md).

## §634 — El guest JNI ejecuta una función Bionic del perfil del sistema

El guest JNI ya puede recibir un perfil Android API 26/arm64 antes de cargar la primera DSO. El
perfil mapea libc.so Bionic del sistema fuera de la APK, prepara TLS/KAB del hilo principal y
atiende syscalls virtuales durante la inicialización. Una APK fixture con DEX y una DSO ARM64
importa y ejecuta el strnlen real de esa libc; DEX recibe 9 para la cadena bionic-ok. La prueba
pasa en Go nativo y WASM/Node, igual que toda la suite nativearm64 y go vet. El WASM de producción
mide 24.056.653 bytes, SHA-256
e52d61839403d510125f675b849831eb53ce36206882f167f4c2510887ed83f4.

El alcance sigue limitado a API 26/arm64 y libc.so. Los imports cubiertos por stubs Go conservan
esos stubs; no se probó Chromium, una APK externa ni la carga JNI de otras bibliotecas del sistema.
El siguiente paso es probar dlopen/dlsym de libc Bionic desde JNI y ampliar la matriz de funciones
reales que una APK requiere. Evidencia: [§634](evidencia/235-jni-guest-bionic-system-profile.md).

## §635 — JNI hace dlopen/dlsym de libc Bionic desde el perfil

Una APK fixture ejecuta dos métodos nativos: el primero abre libc.so del perfil con la operación
dlopen del guest; el segundo obtiene strnlen con dlsym y llama el código ARM64 Bionic real. La DEX
recibe 9 para bionic-ok en Go nativo y WASM/Node. Toda la suite nativearm64 y go vet pasan en ambos
targets; el WASM de producción conserva 24.056.653 bytes y SHA-256
e52d61839403d510125f675b849831eb53ce36206882f167f4c2510887ed83f4.

El DEX y las dos DSOs son sintéticos y dlopen/dlsym se resuelven a stubs Go. Esto prueba la carga
de libc.so real desde el perfil y la llamada de su símbolo, no el libdl.so Android ni una APK
externa. API 26/arm64 y libc.so siguen siendo el único perfil conectado al guest JNI. Evidencia:
[§635](evidencia/236-jni-libdl-bionic-profile.md).

## §636 — Termux oficial carga su DSO JNI con libc Bionic del perfil

La prueba de Termux v0.118.3 ahora entrega el perfil API 26/arm64 tanto al guest JNI como al
runner de procesos. El DEX `classes14.dex` carga su `libtermux.so` real, crea la PTY y llama los
métodos nativos de resize, escritura, cierre y espera. `update-alternatives --help` y `--install`
se ejecutan en la PTY: quedan 94 bytes de estado, 274 de log y el enlace `editor`; `exit 7` llega
a `waitFor`. La libc del perfil nunca entra en la ROM privada. El test pasa en Go nativo y
WASM/Node; también pasan la suite `nativearm64` y `go vet`. WASM: 24.056.653 bytes,
SHA-256 `e52d61839403d510125f675b849831eb53ce36206882f167f4c2510887ed83f4`.

La prueba no inicia `TermuxActivity` en Chromium ni cubre todo Termux. El perfil sigue limitado a
libc Bionic API 26/arm64; libdl/libm reales, otras API/ABI y APKs externas siguen pendientes.
Evidencia: [§636](evidencia/237-termux-jni-bionic-profile.md).

## §637 — El perfil JNI incluye `libm.so` Bionic

El perfil API 26/arm64 ahora admite simultáneamente la `libc.so` y la `libm.so` reales del SDK.
Una DEX fixture carga una DSO ARM64 fixture que importa `sqrtf` de la libm del perfil; el código
Bionic recibe 4.0 y devuelve 2.0, verificado desde DEX. La prueba pasa en Go nativo y WASM/Node.

La APK oficial de Termux también pasa en ambos targets con ambas bibliotecas en el perfil: su DEX
`classes14.dex` y su `libtermux.so` crean la PTY, ejecutan `update-alternatives --help/--install`,
persisten 94 bytes de estado, 274 de log y el enlace `editor`, y entregan `exit 7` a `waitFor`.
Las suites `nativearm64` y `go vet` siguen en verde; el WASM de producción no cambia. La prueba no
arranca TermuxActivity en Chromium ni ejecuta el `libdl.so` real. El perfil continúa limitado a
API 26/arm64; ampliar APIs, ABIs y símbolos es la siguiente frontera.

Evidencia: [§637](evidencia/238-jni-bionic-libm-profile.md).

## §638 — DEX/JNI ejecuta `dlopen` de `libdl.so` Bionic real

El perfil API 26/arm64 ahora incluye `libc.so`, `libm.so` y `libdl.so` extraídas de la misma imagen
Google APIs arm64 r03 de Android 8.0.0. Una APK fixture carga su DSO JNI desde DEX; la ranura
`JUMP_SLOT` de `dlopen` apunta exactamente a la exportación de la `libdl.so` Bionic mapeada. El
wrapper real llama `__loader_dlopen`, que enlaza con el loader Go y carga un plugin ARM64 empaquetado
en la APK. La prueba pasa en Go nativo y WASM/Node. El wrapper no cae al stub Go de `dlopen`.

La APK oficial Termux mantiene su flujo JNI/PTy con libc+libm en ambos targets. También corregí la
aserción antigua de `TestTermuxAPKIniciaYEnlazaSuServicio`: el Activity real escribe el resultado
de `printf APKC_PTY_RESUMED` por la PTY y Bash sigue vivo al volver al prompt. El siguiente input
encuentra `fchownat` (syscall 54), aún no modelado, así que la edición deja claro dónde se detiene
la sesión interactiva.

La suite nativa amplia pasa en 101,722 s con tres exclusiones por `android-stub-34-full.jar` ausente;
la suite WASM/Node pasa en 80,227 s con las mismas exclusiones y omite además el test de arranque
integral del Activity que supera el límite de memoria de Node/WASM (~4,24 GB). Toda `nativearm64`,
`go vet . ./nativearm64` y el build WASM de producción pasan. El artefacto mide 24.064.853 bytes,
SHA-256 `dca250e389af9c3df3ff826153a37f9e038fee99702cce549b5f18564b12e092`.

El linker64 no se ejecuta; `__loader_dlopen` es un puente al loader Go y los imports internos no
implementados quedan en stubs explícitos. Solo se midió API 26/arm64 y una APK fixture; faltan
`dlsym`/`dlerror`/`dlclose` Bionic reales, namespaces, refcounts, otras API/ABI y APKs externas que
importen `dlopen`. Evidencia: [§638](evidencia/239-jni-real-bionic-libdl-wrapper.md).

## §639 — DEX/JNI ejecuta `dlsym` de Bionic `libdl.so`

La DEX fixture ahora carga una segunda DSO JNI. Tras abrir el plugin por el wrapper Bionic real
`dlopen`, llama al wrapper Bionic real `dlsym` para resolver `plugin_answer` con el handle. La
prueba compara el `JUMP_SLOT` de `dlsym` con la exportación de `libdl.so` y recibe la dirección
`0x1010b000` en Go nativo y WASM/Node. Tiempos: 0,019 s nativo y 4,330 s WASM/Node.

`__loader_dlsym` sigue conectado al resolver Go. El caso medido es una búsqueda exitosa en una
fixture; no ejecuta linker64 ni verifica búsquedas fallidas por `dlsym`. §640 amplía el mismo flujo
con `dlerror` y `dlclose`. Evidencia: [§639](evidencia/240-jni-real-bionic-dlsym-wrapper.md).

## §640 — DEX/JNI ejecuta dlerror y dlclose reales de Bionic

La APK fixture usa la libdl.so Bionic API 26 real para abrir un plugin, resolver un símbolo,
consultar el error tras pedir una biblioteca ausente y cerrar el handle. La DEX confirma que
dlerror devuelve un puntero no nulo una vez y luego NULL; dlclose devuelve 0. Las cuatro ranuras
JUMP_SLOT comparan con las exportaciones reales de libdl.so. Pasa en Go nativo y WASM/Node:
0,018 s y 4,781 s respectivamente.

__loader_dlerror y __loader_dlclose siguen conectados a los puentes Go. §640 no comprobó la
liberación del mapeo ni DT_FINI; esas propiedades se miden con fixtures en §641. El texto del
error tampoco se compara. Evidencia: [§640](evidencia/241-jni-real-bionic-dlerror-dlclose-wrappers.md).

## §641 — dlclose libera grafos DSO y ejecuta finalizadores

El linker Go cuenta referencias por grafo. RTLD_NOLOAD también retiene el grafo; solo el último
dlclose ejecuta DT_FINI_ARRAY en orden inverso, después DT_FINI, retira símbolos globales y
desmapea DSOs dinámicas. Cerrar un handle dos veces informa error. RTLD_NODELETE, bibliotecas del
sistema y el grafo cargado mediante System.loadLibrary se conservan. Fixtures ARM64 validan los
contadores, el orden de los marcadores, las dependencias y la retirada de símbolos.

La APK fixture de §§638-640 vuelve a pasar en nativo y WASM/Node y ahora registra que su plugin se
descargó tras el wrapper Bionic dlclose. nativearm64 pasa en nativo (0,128 s) y WASM/Node
(0,615 s); la suite Go amplia termina en 101,895 s con tres exclusiones por el jar de stubs ausente;
go vet . ./nativearm64 pasa. WASM de producción: 24.094.497 bytes, SHA-256
ccb172f547110b0d8067083c13c8bddcf6b7229f25c38177e984e86376eb526c.

Los finalizadores se prueban con ELF sintéticos; el perfil Bionic es API 26/arm64 y linker64 no se
ejecuta. JNI mantiene fijadas las bibliotecas para la vida del guest. TLS de DSO descargables,
concurrencia, otras ABI, cierre durante ejecución y una APK externa siguen pendientes. La segunda
línea Bash de Termux aún se detiene en fchownat (syscall 54). Evidencia y comandos:
[§641](evidencia/242-dlclose-dso-fini-unload.md).

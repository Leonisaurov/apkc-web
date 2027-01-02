# Evidencia

Los registros históricos iniciales se midieron en este teléfono (Termux/Android aarch64, Chromium y
node 26 locales); cada sección posterior identifica su entorno cuando difiere.
Las mediciones del 2026-10-26 se hicieron contra `../apkc`; desde 2026-10-27 el código de la
herramienta es un fork en `apkc/` de este repo (rama `web`), así que los `cd ../apkc` que aparecen
abajo son el recordatorio de cómo se obtuvo cada número, no la ruta de hoy.
Cada bloque lleva el comando que lo produce. Fecha de las mediciones originales: **2026-10-26**; las posteriores llevan su fecha en cada §.

**Numeración de este registro.** La tabla contiene 612 entradas indexadas, de `§1` a `§641`, con los bloques `§334-339` y `§346-347` incorporados fuera de orden; la secuencia tiene un
hueco y un desorden históricos: **no existe un `§78`** y, en la zona del 77 al 81, el `§80` se escribió
después del `§81`; junto a los 212-215, el `§213` se escribió después del `§215`. Las cabeceras se
dejan como se publicaron para no romper las citas cruzadas; el número del encabezado es la etiqueta de
la entrada, no su orden en el fichero.

**Estado de la capa `wasm` (2026-11-23).**
**Bloque histórico:** el estado medido de este árbol está en `§365`; lo que sigue se conserva tal como se publicó.
Las cifras `PASS` y `rc 0` de los primeros `§` —`§1`
(88 tests, `:47`), `§8` (`:217`, 98) y el recuento de `:444-445` (105)— **están desfasadas**: son el
registro de cuando se midieron, no el estado de este árbol. Se dejan como se publicaron. Lo medido
hoy por el QA de la capa `wasm`, con `TMPDIR=… GOTMPDIR=… tcr -- sh tools/entorno.sh wasm`, es que
la compilación a wasm pasa y **la ejecución en el hospedador simulado falla**: su salida, resumida,
da 32 tests y 38 líneas `--- FAIL`, sin `rc 0`. El shim no propaga el código de salida —hubo que
matar `node` con SIGTERM— y otro frente lo corrige; no se da por cerrado. Las causas son
ambientales y preexistentes al último cambio: 25 por «sin android.jar que abrir: exporta
APKC_ANDROID_JAR» (`apkc/dependencias_test.go:32`, el guard de `8d6ee67`; el fs simulado no tiene
`/android`), 5 por `pipe: not implemented on js`, 2 por salida de hijo vacía, 1 por
`testdata/vista-propia/main.xml` sin montar, 1 por permisos `644` y 1 por
`apkc/wisp_endurecimiento_test.go:283` (bajo `GOOS=js`, `AbrirWebSocketWISP` sí funciona y el test
espera que falle). Ese desglose del informe del QA suma 35 entradas y no cuadra con las 38 líneas
`--- FAIL` anunciadas ni con los 32 tests: discrepancia **sin resolver**, no se da por cuadrada
hasta repetir la capa con la salida completa guardada. Los 8 tests nuevos de `45ec24a`, `445f7fb` y
`f064e5f` **no aparecen entre los fallos**: pasaron en el hospedador. Se reproduce con

```sh
sed -n '47p;217p;444,445p' docs/evidencia.md
grep -n 'APKC_ANDROID_JAR' apkc/dependencias_test.go
sed -n '280,286p' apkc/wisp_endurecimiento_test.go
git log --oneline -1 8d6ee67
TMPDIR=… GOTMPDIR=… tcr -- sh tools/entorno.sh wasm
```

## Índice de mediciones

| § | Medición | Fichero |
| --- | --- | --- |
| §1 | El código puro de apkc corre en un hospedador con forma de navegador | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §2 | `apkc create` entero, del lado del cliente | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §3 | Lo que se rompió al montar el hospedador, y por qué no era de apkc | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §4 | El límite duro: `build` no puede existir del lado del cliente hoy | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §5 | Fricción del entorno (Termux), para no perder tiempo dos veces | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §6 | Cuánto cuesta hoy cada etapa (para saber qué merecería la pena portar) | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §7 | `apkc sign`: la firma como comando suelto, con los tres oráculos (apkc `a909214`) | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §8 | La firma dentro de wasm, en el hospedador con forma de navegador | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §9 | Dos reglas de formato que se leyeron de un oráculo en vez de adivinarse | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §10 | Un fallo del hospedador que parecía de apkc | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §11 | El hospedador de navegador DE VERDAD: chromium, OPFS y worker (no node) | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §12 | Cuatro cosas del navegador que se rompieron antes de funcionar | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §13 | Cuánto hay que emitir: el `classes.dex` de un proyecto real, despiezado | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §14 | El subconjunto que hay que emitir, enumerado con `javap` (Fase 2G.1 y 1G.1) | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §15 | La pestaña no habla con ningún sitio que no sea su propio origen | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §16 | El lector de `classes.dex`, con el dex de `d8` como fixture (Fase 2G, primera pieza) | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §17 | La tabla de opcodes JVM, medida contra `javap` en vez de recordada | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §18 | Otro fallo del hospedador, este lo destapó el timing | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §19 | Las tablas de índices que `d8` deriva de las mismas clases: tres reglas que se aprendieron midiendo | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §20 | La cabecera del `code_item`, palabra por palabra, casada con `javap` y con el `map_list` | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §21 | Las palabras dalvik, una por una: qué formato tiene cada instrucción y con qué criterio lo eligió `d8` | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §22 | El `classes.dex` completo, escrito en Go: cuatro cosas que se arreglaron leyendo los bytes, y un oráculo que lo acepta | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §23 | `apkc dex`: la etapa, como comando, corriendo dentro de wasm | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §24 | Fase 3 medida antes de escribir un byte: qué produce `aapt2` sobre el proyecto del studio | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §25 | Las clases del disco real producen el mismo dex que las fijadas en base64 | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §26 | Lector Go del AXML y de la tabla de recursos, con los ficheros de `aapt2` de fixture | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §27 | El valor complejo de un estilo, medido con variantes; y la discrepancia que abrí y se cerró | [02-dexer-y-formato.md](evidencia/02-dexer-y-formato.md) |
| §28 | El escritor de tablas de cadenas de recursos, byte a byte contra `aapt2`, y lo que separa | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §29 | El cuerpo del `resources.arsc`, escrito en Go: byte a byte con `aapt2` salvo donde aapt2 abre | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §30 | El AXML del layout y el del manifiesto, escritos en Go: byte a byte con `aapt2` en los dos | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §31 | La `R` sale de nuestra propia tabla, y el texto es el mismo que escribe `aapt2 link --java` | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §32 | Un apk hecho enteramente en Go: firma v1 y v2, alineado, y `aapt2 dump badging` lo entiende | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §33 | La tabla de ids del framework, leída de `android.jar` con nuestro propio lector | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §34 | Cómo define el framework un atributo: los `enum` y `flags` se guardan como recursos de tipo `id` | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §35 | Del `res/values/styles.xml` en texto a la misma tabla y a la misma `R` | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §36 | El árbol en texto: las líneas que anota aapt2 no son las que da el decodificador de Go | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §37 | Enlazado: de los tres ficheros de texto a los tres binarios de aapt2, byte a byte | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §38 | `apkc build --linker go`: un apk real sin ejecutar aapt2, y sus productos comparados | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §39 | `apkc link` dentro del hospedador con forma de navegador: los recursos, compilados del lado del cliente | [03-recursos-y-build-go.md](evidencia/03-recursos-y-build-go.md) |
| §40 | El `.class` que hay que escribir: la plantilla de `apkc create`, medida con `javap -v -p` | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §41 | El `.class` escrito en Go: `javap` lo lee igual que el de javac, y el dex sale byte a byte idéntico | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §42 | La clase anónima: `this$0`, `EnclosingMethod`, `invokeinterface` y el dex idéntico de las seis clases | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §43 | `apkc compile`: el `.class` sin `javac`, medido en el binario y dentro del hospedador con forma de navegador | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §44 | `apkc build --linker go --compiler go`: un apk completo sin levantar ningún proceso, también en el hospedador con forma de navegador | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §45 | La página compila dentro de chromium: el apk entero, y byte a byte igual que el build nativo | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §46 | También el proyecto que la página *genera*: la clase anónima, el `@+id` y el `style`, dentro de chromium | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §47 | `apkc verify`: la pestaña dictamina su propio apk, cotejado con `apksigner` caso por caso | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §48 | Lo más cerca de `pm install` que hay sin teléfono: la clase que el manifiesto promete está en el dex del navegador | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §49 | Escribir de verdad: campos, `static {}`, variables locales y aritmética, medidos contra `javap -v -c -l` | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §50 | El traductor DEX aprende las cuentas y los campos: un proyecto con variables propias ya llega al apk | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §51 | El fuente se escribe en la página: campos, cadena de llamadas y cuentas, compilados y verificados en chromium | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §52 | El `if`, medido dos veces: la inversión de javac en el `.class` y las tres formas de rama en el dex | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §53 | Concatenar cadenas y plegar constantes: la versión 52 pega con `StringBuilder`, y `1 / 0` no se dobla | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §54 | La app del contador: anónima, campo del exterior, `if` y concatenación en el mismo cuerpo | [04-clase-java-y-pagina.md](evidencia/04-clase-java-y-pagina.md) |
| §55 | El teléfono dice la última palabra: tres defectos de `map_list` y de áreas que ni `d8` ni nuestros tests veían | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §56 | El `debug_info_item`: lo que faltaba del 2G.3, medido con `dexdump -d` y una traza en el teléfono | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §57 | La frame: los argumentos van al final, y eso solo lo sabía ART | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §58 | El bloque de anotaciones, medido byte a byte (y por qué es la diferencia del 2G.4, no el 2G.3) | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §59 | El bloque de anotaciones **se emite**, y `dexdump -a` ya no distingue el nuestro del de `d8` | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §60 | Las dos diferencias que quedaban: la marca de `d8` se descarta a propósito y el `type_list` sobrante era un bug | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §61 | Ejecutar en vez de instalar: `app_process` corre el dex en el terminal y destapó tres cosas | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §62 | Con el banco ejecutando de verdad: estáticos de referencia, sobrecargas y un temporal que se perdía | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §63 | Los bucles: el `goto` de vuelta medido, y el `.class` del `while` idéntico al de javac | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §64 | El `switch`: `packed-switch` y `sparse-switch` medidos, y el `<clinit>` que ART exigía | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §65 | El `StackMapTable`: la JVM real ya verifica nuestro `.class`, y los marcos coinciden con los de javac | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §66 | Arreglos: el `main(String[])` compilado y dexado solo por nosotros corre en ART | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §67 | `i++` y `--i`: `iinc` en el `.class`, `add-int/lit8` en el dex | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §68 | `+=` y `-=`: `iinc` si el literal cabe, lectura-cuenta-escritura si no | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §69 | El `do-while`: el cuerpo primero y la condición directa | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §70 | `break` y `continue`: el destino de cada uno, medido | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §71 | `try/catch` y `throw`: la tabla de excepciones, y el defecto de locales que destapó ART | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §72 | `private`/`protected` y los `access$NNN` de javac, por los dos dexers | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §73 | El inicializador `new T[] {…}`, y una clase llamada `B` que se leía como el primitivo | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §74 | El `long`: dos huecos, dos palabras, la constante `Long` del pool y el `const-wide` del dex | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §75 | El `finally` y los dos `catch` en el mismo `try`: la copia en cada camino y el `any` que re-lanza | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §76 | El valor pendiente: un `return` o un `break` que cruza el `finally` | [05-dex-art-banco.md](evidencia/05-dex-art-banco.md) |
| §77 | El `float` y el `double` en el `.class`: un hueco contra dos, y los tags 4 y 6 del pool | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §79 | El `instanceof`, y el oráculo de `d8` sin aparato: `instance-of` es 0x20 en forma 22c | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §81 | Las comparaciones anchas: `lcmp`, `fcmpl`/`fcmpg`, `dcmpl`/`dcmpg`, medidas las cinco | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §80 | Las formas dalvik del `float` y el `double`, medidas sobre el fichero de `d8` —y ya implementadas | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §82 | El banco en ART sin `rish`: `float`, `double` e `instanceof` ejecutados, y los tres defectos que salieron | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §83 | Los campos anchos privados: `dup2_x1`, `dup2`, `pop2`, y el orden de los `proto_ids` que ART exige | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §84 | Los arreglos de `long`, `float` y `double`, y el defecto de pares que solo ve ART | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §85 | El literal se promociona **sobre la constante**, antes de elegir su forma | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §86 | Un marco por encima de v15: las formas `/from16` que escribe `d8`, medidas sin aparato | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §87 | El `char`: viaja como entero, se estrecha con `i2c` y tiene opcodes propios en los dos mundos | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §88 | El entorno del shell y el banco por `sudo` sin `rish` | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §89 | El literal `X.class`: `ldc` de CONSTANT_Class, `getstatic` del primitivo y `if_acmp*` | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §90 | Las llamadas de más de cinco palabras: `invoke-*/range` (3rc) | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §91 | Constructores escritos a mano: `super`/`this`, los inicializadores de campo y dos `code_item` | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §92 | `throws`, interfaces propias, métodos abstractos y `invokeinterface` | [06-subconjunto-ancho.md](evidencia/06-subconjunto-ancho.md) |
| §93 | Recursos binarios: `res/drawable` y `mipmap` con PNG, `roundIcon` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §94 | `values-es`: language, `spec_map`, offset ausente y orden del pool | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §95 | La app del criterio de cierre, compilada y firmada sin `aapt2` ni `javac` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §96 | `string-array`, `integer-array` y `plurals` en un `values` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §97 | `menu`, `xml` y `raw`: AXML de raíz libre y fichero literal | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §98 | La versión de platform: API → versión de Android en la cabecera AXML | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §99 | Una anónima dentro de un método `static` sin captura | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §100 | La captura de locales effectively-final: `val$x`, el ctor y `MethodParameters` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §101 | `Signature` genérica en el dex: el troceado de `d8` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §102 | El `<permission>` del manifiesto y su `Manifest.java` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §103 | `layout-land` y `drawable-hdpi`: orientación y densidad | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §104 | Estado de 5.21 (`v3`) y 5.22 (`invokedynamic`) | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §105 | `fraction`: radix, 1.0 y el bit de `%p` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §106 | `attr` y `declare-styleable` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §107 | `values-es-rMX`: país dentro de la configuración | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §108 | APK Signature Scheme v3, escrito y verificado por `apksigner` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §109 | `invokedynamic`: el coste medido de la desugración y por qué queda fuera | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §110 | `invokedynamic` de una lambda estática sin capturas, desugrado y ejecutado | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §111 | Lambdas con capturas: un campo por valor y el receptor de `this::m` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §112 | Referencia a un método de instancia sin receptor (`Tipo::m`) | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §113 | SAM genérico: descriptor borrado y `checkcast` al tipo instanciado | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §114 | Borrado a una cota (`T extends Number`) y el orden del `annotation_set` | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §115 | `altMetafactory`: lambda serializable y marcadores de una intersección | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §116 | `makeConcatWithConstants`: la concatenación dinámica de JDK 9 | [07-recursos-lambdas.md](evidencia/07-recursos-lambdas.md) |
| §117 | Un keystore de release en la pestaña: contraseña, alias y certificado | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §118 | Un `.aab` en la pestaña: firma JAR v1, sin bloque de apk | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §119 | Firma v4 (`.idsig`): árbol de verity y la firma que va al lado del apk | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §120 | Rotación v3.1: el linaje y el bloque que escribe `apksigner` | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §121 | Rotación v3.1 escrita en Go: linaje, v3.0, v3.1 y v4 de dos firmantes | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §122 | EC en el firmante: los algoritmos medidos (5.32, aún abierto) | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §123 | EC en el firmante: RSA, P-256 y P-384 en el mismo camino | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §124 | El `minSdk` del proyecto no cambia el firmante v3 de un apk sin rotación | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §125 | La v1 con SHA-1 para `minSdk < 18`: el formato medido (5.34, aún abierto) | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §126 | La v1 con SHA-1, escrita y verificada | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §127 | El `.aab`: qué es lo que `bundletool` añade al `bundle.zip` (5.33, en marcha) | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §128 | El `.aab` ensamblado y firmado en Go, sin `bundletool` ni `jarsigner` | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §129 | La caída de un brazo del `switch` al siguiente | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §130 | `ConstantValue` ancho y la cuenta de `float`/`double` en tres registros | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §131 | `instanceof T[]` y la forma negada | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §132 | `catch (A \| B e)` y el `continue` que sale de un `try` con `finally` | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §133 | Los dos `finally` anidados con salida pendiente: sigue fuera, y por qué | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §134 | Las piezas nuevas ejecutadas en ART | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §135 | `format="enum"` y `format="flags"` con hijos | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §136 | Instalar la app de cierre destapó dos fallos del emisor | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §137 | Más densidades y la orientación `port` | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §138 | Los atributos de `<permission>`: `flags` se escribe en hexadecimal | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §139 | El `finally` anidado con salida pendiente: copias y manejadores como javac | [08-firma-subconjunto.md](evidencia/08-firma-subconjunto.md) |
| §140 | Abrir la pestaña en Brave Nightly desde Termux: el `BOOTCLASSPATH` que `am` no trae | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §141 | El scroll del editor: tres capas con scroll propio, no un `transform` | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §142 | El `android.jar` sale del SDK local o del paquete oficial de Google; el repo no lo versiona | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §143 | Compilar dos veces seguidas ya no deja huérfano `build/res` | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §144 | Compilar debug sin keystore: la clave típica se genera dentro del propio apkc | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §145 | La consola pinta ANSI y las descargas se ven sin abrir Compilar | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §146 | Menú de mantener pulsado y velo de carga para OPFS | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §147 | La clave de release se crea en la pestaña y la barra se puede dejar en iconos | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §148 | Propiedad de los datos, ajustes y una consola que se puede seguir | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §149 | Plantillas, buscar/reemplazar, aviso de targetSdk y el gate que ya se paga solo | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §150 | Tamaño del editor, iconos por tipo y `consola.js` fuera del orquestador | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §151 | G cerrada: el gate entero en verde y la segunda pestaña sin carreras | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §152 | E cerrada: el gate pesado pasa en Ubuntu y el release espera al gate | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §153 | Surge no fija cabeceras: las pone el service worker y la página se recarga una vez | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §154 | El gate completo en un escritorio Linux, sin Termux | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §155 | Publicado en apkc-studio.surge.sh y verificado desde el host | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §156 | `++`/`--` como valor: prefijo y postfijo, local y campo | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §157 | Asignaciones de desplazamiento y bits: `<<=`, `>>=`, `>>>=`, `&=`, `\|=`, `^=` | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §158 | `protectionLevel` compuesto en `<permission>` | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §159 | `nodpi`, `tvdpi` y `sw600dp`: los tres calificadores que faltaban | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §160 | Los oráculos que faltaban: `zipcheck.py` y `bundletool` | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §161 | Firefox: el service worker también aísla fuera de Chromium | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §162 | Sin destello en la primera carga | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §163 | Un solo comando para publicar y verificar | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §164 | `apkc verify` comprueba v3 y v3.1 | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §165 | Sal en la firma v4 y el estado de los firmantes alternativos | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §166 | Más oráculos en CI: `dexdump` sí, ART en dispositivo no | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §167 | `try` con `catch` que cruza una salida | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §168 | `arraycopy` y arreglos de dos dimensiones | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §169 | `goto_w` y `goto/16` | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §170 | Clase anidada estática y anotaciones más allá de `@Override` | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §171 | `layout-v1`, la copia automática de aapt2 | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §172 | CSP con hashes, PWA instalable y el `wasm-unsafe-eval` | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §173 | Tamaño del wasm: qué reduce y qué no | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §174 | Accesibilidad y teclado: enlace de salto y foco visible | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §175 | Informe agregado de fricción, sin red | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §176 | Tres mundos visuales para el editor, sin clonar VS Code | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §177 | Instalación PWA, idioma, atajos y Trusted Types | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §178 | ART en CI: frontera justificada | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §179 | Subconjunto Java: switch de String, var, enum, TWR, anidadas y anotaciones | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §180 | Recursos: small/large/xlarge y -vN | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §181 | Linaje y SourceStamp: frontera medida | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §182 | Gate final sobre el árbol integrado | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §183 | Trusted Types: los otros sumideros aparecieron al probar el sitio | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §184 | Publicación del sitio integrado | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §185 | Linaje v3.1 y SourceStamp: de frontera a pieza cerrada | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §186 | Recursos: uiMode, touchscreen, teclado y navegación | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §187 | El .aab nace en Go, también desde el enlazador y el compilador Go | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §188 | Editor: check en vivo, plantillas, paleta y contraseñas redactadas | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §189 | Infraestructura: ART y Safari informativos, bench y auditoría | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §190 | Gate final, dos agentes caídos y lección de orquestación | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §191 | Verificación del host publicado: transporte HTTP/2 truncado, no falso verde | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §192 | ART en la Blackview, no en emulador | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §193 | Las cuatro fronteras Java que quedaban, cerradas | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §194 | Deuda abierta al cierre de esta ronda | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §195 | Diagnóstico en vivo y copias truncadas del wasm | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §196 | Causa del wasm truncado y recuperación | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §197 | Carga, respaldo de caché y pruebas versionadas | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §198 | Estado final para una sesión limpia | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §199 | Cierre de la deuda Java: varargs y `try-with-resources` múltiple | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §200 | El falso error de `R.layout.main` en el diagnóstico en vivo | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §201 | Vista previa del APK: fases 1 a 3 | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §202 | El producto entero: gate final, editor de layout y recorrido de punta a punta | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §203 | El emulador enlaza `android:onClick` y separa sus tres secciones | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §204 | Árbol reconciliado: estado real del gate y del `android.jar` | [10-fronteras-deuda.md](evidencia/10-fronteras-deuda.md) |
| §205 | E1 del plan de emulación: ciclo de vida y navegación entre actividades propias | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §206 | E1.1: correcciones de la auditoría del emulador, con su crítica | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §207 | E3: estado, recreación y persistencia local, con su crítica | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §208 | E4: fidelidad visual del modelo, con su crítica | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §209 | E2: listas con adaptador del proyecto, su merge y su crítica | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §210 | E5: entrada de usuario, cerrada con su medición | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §211 | E7: diálogos propios y el `which` de sus botones, con su crítica | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §212 | E6: reloj lógico, cerrado con la aprobación de la ronda 3 | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §214 | I4: dexado por clase, sin cambiar un byte del `classes.dex` | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §215 | I4: los dos `INCIERTO` del crítico, cerrados | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §213 | El intérprete de la vista previa ejecuta la tabla de excepciones del dex | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §216 | Dependencias: recursos `res/__deps/` y `lib/<abi>/` en el enlazador | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §217 | Dependencias: importador local sin red | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §218 | Dependencias: clases de `jar/` en el compilador Go | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §219 | Dependencias: fixture nativo y su rechazo clasificado | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §220 | Dependencias: dex en Go, sin d8, y caché por bucket | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §221 | Apps de ejemplo: cinco builds reproducibles y la comparación no archivada | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §222 | El colector de la tabla sigue el operando de `ldc_w` | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §223 | Reparto de un bucket grande en varios dex | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §224 | Clase duplicada entre dependencias | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §225 | El frente `jar/` cierra: inventario a cero y el APK del jar real verificado | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §226 | Promoción a `goto/32` de las ramas largas | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §227 | `check` compila todos los fuentes del proyecto | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §228 | El dex de la app también se reparte | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §229 | El `.aab` multi-dex, derivado por bundletool | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §230 | El gate final, en verde | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §231 | Genéricos en `extends` y en el campo: los dos bugs del usuario | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §232 | El marco de recursos se cachea entre pasadas de `check` | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §233 | Recursos de AAR, dibujo de vista propia y un APK arrastrado | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §234 | `check` con varios fuentes: colisiones y hermanos inválidos | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §235 | `goto_w` en el emisor de `.class`, y el rechazo nombrado de `invokedynamic` y `condy` | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §236 | La verificación de ART, ampliada a ocho casos | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §237 | Inyección de shell y «zip bombs»: los dos arreglos de seguridad | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §238 | Hot swap en el intérprete: identidad, estado y despacho | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §239 | Los records: `invokedynamic` desugrado a métodos directos | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §240 | Los puntos de unión: el reparto de registros reconciliado | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §317 | Apps de ejemplo: firma, alineación y ejecución en Droidloom verificadas | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §241 | ApkShare desde el zip: diamante, `for` con dos puntos y comodines | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §242 | El gate final sobre el árbol final, en verde | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §243 | Las dos fronteras que quedan: `condy` y API < 21 | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §244 | Los campos de locales y el null de un arreglo: las dos falsificaciones | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §245 | El condicional promovido no duplica su frontera de unión | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §246 | El `final` de una declaración local | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §247 | La firma de `--intercambiar` con tipos de referencia en el proto | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §248 | El swap por nombre sin proto, y el proto obligatorio si hay sobrecargas | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §249 | La interfaz del intercambio de métodos en el emulador | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §250 | Las condiciones cerradas del main-dex pre-21 | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §251 | La lambda de un parámetro en la fuente | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §252 | La asignación como expresión, y la declaración sin inicializador | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §253 | El cierre de la ronda de auditorías: firmas, cotas, `check`, pestaña y compilador | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §254 | WISP: la spec, el TLS que no llega en JS y los relays que responden | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §255 | ART verifica y ejecuta el `check-cast` de `AppAdapter`, y destapa el dexer ancho | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §256 | El dex de las 6 clases de ApkShare, byte a byte, y el dedupe de los `styleables` | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §257 | El avance de ApkShare hasta la anónima anidada, y WISP entre el contrato y el núcleo | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §258 | La numeración de anónimas cerrada, la interfaz implícita y el endurecimiento de WISP | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §259 | La allowlist de WISP y el cierre del vigilante de la preview | [12-wisp-emisor.md](evidencia/12-wisp-emisor.md) |
| §260 | Los cierres del emisor, el AAR con `jni/` y los dos gates de WISP | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §261 | El receptor heredado y los cierres finales de WISP | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §262 | El genérico del local, la sobrecarga por tipo y el gate de red con workers | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §263 | La concatenación como argumento de `File` (`f064e5f`) | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §264 | El aviso «ni PKCS#12 ni JKS» salta también si el keystore no existe | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §265 | Las constantes `String` del classpath se doblan como su literal (`98dd864`) | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §266 | El keystore ausente ya no se anuncia como formato ilegible (`0e65ac1`) | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §267 | Sin sondeo de SDK, el keystore por defecto queda vacío y el build aborta antes de firmar | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §268 | La estática calificada por el nombre de tipo se estima sin emitir el receptor | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §269 | `ldc_w` cierra la compilación completa de ApkShare | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §270 | El gate de red suelta los workers con la red ya encendida | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §271 | El hospedador de wasm propaga el código de salida sin cortar la salida | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §272 | La capa wasm monta el jar y el fixture, y captura sin tubería (`e3c7259`) | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §273 | El oráculo javac 17 no escribe `MethodParameters` en las anónimas | [13-wasm-cierre.md](evidencia/13-wasm-cierre.md) |
| §274 | El banco no es verificable en este escritorio; su mitad local sí | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §275 | La constante `String` heredada se dobla con su literal, no como entero (`c56c51f`) | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §276 | La constante suelta en un hueco largo se dobla como javac (`6e42499`) | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §277 | El shim respeta el modo de creación de `open` (`e907433`) | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §278 | El fs simulado deja de dejar huérfanos y las pruebas ajenas a la pestaña salen por tag | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §279 | La capa wasm llega al final sin aborto y deja 15 fallos ambientales | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §280 | Un método de `Object` sobre interfaz, el hueco del `try` y la captura del dedupe | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §281 | Los dos gates WISP pasan con el núcleo inerte y sin contactar relays | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §282 | El implementador de la lambda se emite al cerrar la clase, no en el sitio | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §283 | Los oráculos que exigen javac 17 salen del binario de la pestaña por build tag | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §284 | La capa wasm deja de saltarse oráculos y queda sin fallos | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §285 | La página permite activar o desactivar la compilación incremental | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §286 | La última fila de `LineNumberTable` y el `getAdapter` del stub | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §287 | Emulador con medidas reales, hot swap sin selector y compilación en un clic | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §288 | Consola acoplable y teclado en los `EditText` del emulador | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §289 | Los dos avisos del intérprete de `preview`: permiso concedido e `invalidate` sin redibujado | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §290 | `apkc preview --locale`: idioma en los valores, sin cambiar la identidad de los recursos | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §291 | Las diez plantillas compilan y se emulan con `apkc preview` | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §292 | `e2e.sh` compila y emula las diez plantillas en un solo gate | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §293 | Fidelidad del emulador web frente a la captura real de Droidloom | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §294 | La sección de Dependencias pasa a primer nivel sobre WISP | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §295 | Hot swap, puente WISP y gates | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §296 | Arreglo del AXML, latch del puente, destino canónico y validación | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §297 | Content-Length menor que el cuerpo en el puente WISP | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §298 | Cierre del puente de reposo, lienzo, pista y descripciones | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §299 | El wasm vuelve a compilar, el corredor se centraliza y el gate falla sin `TypeError` en su log | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §310 | ApkShare compila con `--compiler go --linker go` y con `--inc` en nativo y en el hospedador wasm | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §312 | Go 1.24.0 fijado y wasm_exec.js verificado por hash | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §313 | Sesión viva de preview: una instancia, sin replay y sin error pegajoso | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §314 | Medición reproducible del incremental en wasm y nativo | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §326 | Selector de idioma de la app en la pestaña | [01-hospedador-y-pestaña.md](evidencia/01-hospedador-y-pestaña.md) |
| §334 | F0: el diff de la reserva vacía `§311` (no medición), nunca integrado, aplica limpio sobre `035744f` | [21-emulador-fiel.md](evidencia/21-emulador-fiel.md) |
| §335 | F1: la lista de notas enseña N filas en la sesión viva, sin el aviso del `getCount` | [21-emulador-fiel.md](evidencia/21-emulador-fiel.md) |
| §336 | F2: cinco botones dentro de 360 dp y no-intersección separada con huecos de 64 dp | [21-emulador-fiel.md](evidencia/21-emulador-fiel.md) |
| §337 | F3: el `clip` sigue y la capa del EditText se recorta al canvas | [21-emulador-fiel.md](evidencia/21-emulador-fiel.md) |
| §338 | F4: el EditText del emulador toma el tema del aparato, no el del editor | [21-emulador-fiel.md](evidencia/21-emulador-fiel.md) |
| §339 | Cierre del frente de fidelidad: pruebas focales, falsaciones y frontera CDP | [21-emulador-fiel.md](evidencia/21-emulador-fiel.md) |
| §348 | Navegación viva entre actividades en la sesión | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §349 | CAs oficiales del propio origen para WISP, bundle de 3487 B extraído del `cacert.pem` de curl con huella fija; se usan solo al activar WISP, MPL 2.0 / Mozilla Root Store Policy v3.1 confirmadas por escrito sobre ese fichero, publicación autorizada | [23-wisp-cas-oficiales.md](evidencia/23-wisp-cas-oficiales.md) |
| §350 | Emulador separado en el submódulo `apkc-emulador/`: 59 commits importados, 34 ficheros y el mismo JSON de `preview` (`pasos: 22`) | [23-emulador-modulo.md](evidencia/23-emulador-modulo.md) |
| §351 | Copia gobernada de los 34 `preview*.go` con `cmp` byte a byte en los seis puntos de build y detección de deriva (falla en el byte 121) | [23-emulador-modulo.md](evidencia/23-emulador-modulo.md) |
| §352 | Pestaña intacta: `go test ./...` en verde y `node prueba.js` → «prueba: todo en orden» sobre el wasm separado, sin CDP | [23-emulador-modulo.md](evidencia/23-emulador-modulo.md) |
| §356 | El gitlink de `apkc-emulador` pasa a `studio/`, con el pin espejo del padre: fuente única, 34 `cmp`, wasm y sitio sin fuentes Go, sin push | [24-studio-emulador-submodulo.md](evidencia/24-studio-emulador-submodulo.md) |
| §357 | Se retira el pin espejo del padre: `studio/apkc-emulador` es el único emulador, 34 `cmp`, suite Go, wasm (`pasos: 22`) y pestaña en orden | [25-un-solo-emulador.md](evidencia/25-un-solo-emulador.md) |
| §354 | Apps reales en `~/Downloads`: los tres arrancan con `pasos:0` y una pantalla falsa; SHA de los cuatro APK | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §355 | Fase A: el lector acepta los dex reales sin tocar el escritor; los tres avanzan, pero aparece el opcode 0x1d del intérprete | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §358 | El intérprete decodifica `monitor-enter`/`monitor-exit` (`0x1d`/`0x1e`): oráculo ART, paridad del escritor, corrida pareada de avisos y los tres APK avanzan sin `0x1d` | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §366 | Cuarta APK real (`com.martinmimigames.simplefileexplorer_20.apk`): línea base previa a Fase D, `pasos:162`, 12 avisos y `ejecucion.error`; `layout` real `res/R5.xml` de 30 nodos | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §367 | Quinta APK real (`org.quentin_bettoum.librememorygame_9.apk`): caso negativo fail-closed, `pasos:333`, `nodos=2`, `layout=res/layout/custom_dialog.xml`, 5 avisos; solo envoltorio, sin lógica Godot | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §359 | Fase C: lanzadora y layout leídos del manifiesto (`enabled` tipado, alias con `targetActivity`, centinela `sin-layout-xml:` sin fallback alfabético), sin pantalla inventada | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §360 | Fase B: `dexDelApk` descubre los `classes*.dex` en orden numérico y el `onCreate` se ejecuta en `classes2.dex`, con el descriptor derivado del manifiesto | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §361 | Fase D: 12 stubs bajan a 0 los avisos de la familia en el cuarto APK (`pasos` 162 → 1131), sin regresión en las otras tres | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §362 | Fase E: el tema se resuelve por id de atributo, sin campos nuevos en el JSON; suite `505.205s` y `prueba: todo en orden` | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §368 | Integración de C, B, D y E: suite `go test -count=1 ./...` en verde (`196.940s`, rc 0, 0 `FAIL`; sin recuento de funciones) y cinco JSON en `~/.cache/apkc-web/integracion/` | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §365 | La capa `wasm` se re-ejecuta sobre el árbol final: 0 `FAIL`, 871 `PASS`, 30 `SKIP` (901 `=== RUN`), rc 0 | [14-banco-wisp-lienzo.md](evidencia/14-banco-wisp-lienzo.md) |
| §318 | Fase K re-medida sobre el árbol final: recursos de AAR y dedupe de claves | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §319 | Manifiesto del AAR: fusión de hijos, prioridad proyecto > isla > AAR y rechazo de `tools:` | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §320 | DEPS empaquetado en el sitio: índice validado, versión del SW y cero peticiones ajenas, sin publicar | [09-editor-gate-sitio.md](evidencia/09-editor-gate-sitio.md) |
| §329 | Coste real de `check`: medianas en nativo y en la pestaña por CDP | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §330 | Asignación cualificada: receptor `this` y receptor con tipo | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §331 | La columna del parser apunta al token, no a una línea inventada | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §332 | Overhead de arranque: decisión incierta, sin sesión persistente | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §333 | Matriz de cobertura Java/XML con estado medido | [11-emulador-check.md](evidencia/11-emulador-check.md) |
| §346 | Persistencia versionada de paneles, migración de claves antiguas y z-order al conectar | [22-panels-flotantes.md](evidencia/22-panels-flotantes.md) |
| §347 | Paneles flotantes para todos los módulos: geometría y persistencia en node; CDP, Droidloom, gate y publicación en verificación | [22-panels-flotantes.md](evidencia/22-panels-flotantes.md) |
| §369 | ROM con permisos: `id/list` del gestor gana 2 filas con `/storage/emulated/0` solo con `READ` concedido; `checkSelfPermission` → `-1` y `MANAGE_EXTERNAL_STORAGE` denegado | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §370 | Lote integrado de cuatro frentes sobre `c448442`: suite `go test -count=1 ./...` → `ok … 257.828s` y cinco APK con `pasos` 700/508/284/1137/547, sin CDP ni gate | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §371 | Colecciones, cadenas y trazas: 13 focales en verde y avisos integrados → deuda (F-Droid 4→4 con `forName`, Libre Memory Game 6→4, Termux 7→6), sin campo JSON nuevo | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §372 | Recursos y preferencias de Termux, integrados en `688a7ad`: 223 → 64 → 408 → 503 → 719 → 3798 pasos (registro fechado) y 4784 en la integración final, con `Set.iterator` en `TerminalColorScheme.updateWith` | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §373 | Relay WISP propio como opción configurada, sin activar el módulo: DNS `163.192.151.24`, `wisp` rc 0, `wisp-externo` sin variable rc 2, aceptación por igualdad exacta; relay Go aprobado, con despliegue y verificación remota en `§374` | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §374 | Primer relay WISP propio desplegado y verificado en remoto: VM Ubuntu 22.04.5 en `163.192.151.24`, SHA `0c7f334b…`, certificado LE hasta 2027-02-23, servicio `wispd.service` activo, handshake de 9 bytes y siete resultados, con la discrepancia `0x41`/`0x48` aceptada | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §375 | Boolean, opcode `0xd5` y primeras filas reales del gestor: cuatro cherry-picks sobre `bf7477e` (pin de entonces `2a42a84…`), suite `162.890s`, 11 focales PASS y 34 ficheros byte-idénticos; sin clic 1137→1330 pasos y 30→33 nodos, y las sondas de clic cambian de actividad hasta `Download` sin mostrar todavía `leeme.txt`; sin CDP, gate ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §376 | Gestor de archivos: navegación y filas reales desde la ROM sembrada, con tres pulsos (cherry-pick `0c01986…` del commit `fd1e5ac` sobre `2a42a84`, gitlink de studio `a7e5ec8…`, padre `69e798c`, pin de entonces `0c01986d356c6eeb20a20809e5b96c74468d34ae`; pin vigente entonces `996ca07…`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`) (`bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, `3627870852d551d954c59039de25c6c4b89048c0`, `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, `c0e60ca39ee746abb5350fe4d6533de683d7467f` y `9a6ec572fc72dcb374e692d094b627b1960c8efc` quedan como registros históricos fechados)): 3596 pasos, `error=None`, `layout=res/R5.xml` e `id/list` con `fotos` y `leeme.txt`, frente a 1330/33 sin pulsos; suite `197.304s`, 12 focales PASS, 34 ficheros byte-idénticos y `diff --check` rc 0; sin CDP, gate ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §377 | Termux: LayoutParams reales y frontera `bindService` (cherry-pick `c54e55114568b05947170a879f989e550b6766ee` del commit `0c17130` sobre `0c01986`, gitlink de studio `b54a0b43…`, padre `acc7d44`, pin de entonces `c54e551…`; pin vigente entonces `996ca07…`; pin de entonces `9a6ec57…`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`)): 6944 pasos, 25 avisos (`avisos-recortados: 40`), `layout=res/layout/activity_termux.xml` y 13 nodos, con `bindService() failed` en lugar del `LayoutParams.height` nulo de los 6599 pasos anteriores; suite `196.481s`, 17 focales PASS, 34 ficheros byte-idénticos y `diff --check` rc 0; las otras cuatro APK byte-idénticas a `integracion-filas/`; sin CDP, gate ni publicación y sin afirmar que Termux funciona | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §378 | Termux: `queryBroadcastReceivers` integrado en `ed53d88` (pin `f6bc0ba`): 6950 → 7072 pasos, desaparece `List.iterator` y aparece `addOnGlobalLayoutListener` sobre un objeto nulo; 28 PASS, suite `162.481s`, 25 avisos visibles con `avisos-recortados: 42` y el aviso `queryBroadcastReceivers-inerte` recortado; sin CDP, gate ni publicación y sin afirmar que Termux arranca | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §379 | `and-int/lit8` y `System.arraycopy`: commit `e0f2f8a…` integrado en `90d77d7` (pin `d722e47`), focales `TestAndIntLit8LeeElRegistroDeUnByte` y `TestArraycopyCopiaYRango` desde `apkc/`, 29 PASS y suite `211.672s`; cinco APK en `integracion-general-f0/` (Termux 7072, NewPipe 517, gestor 3595, F-Droid 758, Godot 1688), con el JSON de Termux idéntico en pasos, error, avisos y raíz al de `§378` y distinto solo en `avisos-recortados` (41 frente a 42), divergencia previa al commit con el build de 6950 pasos; sin CDP, gate ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §380 | Reglas relativas del layout del gestor: commit `d8d09e84…` integrado en `9783389`, 3595 pasos, `error=None`, `layout=res/R5.xml`, 37 nodos y 0 fuera de 360×640; `id/menu_button` x 0→265, `title` `(80, 0, 185, 30)`, `ScrollView` `(0, 68, 360, 572)` y siete paneles con `id` recolocados sobre `gestor-geometria/gestor-antes.json` y `gestor-despues.json`; focal `TestGeometriaReglasRelativasDelLayout`; son rects del JSON, no semejanza visual, sin CDP, gate ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §381 | Colores del tema del gestor desde el APK: commit `19b5236d…` integrado en `ae9347d`, 3595/37/`error=None`, 45 campos cambiados todos `color`/`fondo` (`raiz.fondo=#2c2c2c`, `id/header.fondo=#3c3c3c`, texto `#ededed`, botones `#5f5f5f`); tema confirmado con `apkanalyzer manifest print` (`a:theme="@ref/0x7f050000"`), focal `TestTemaColoresPropiosDelGestor`; barra elegida por heurística geométrica, sin fidelidad cromática ni parecido visual sin CDP, gate ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §382 | Iconos y visibilidad del gestor desde el APK: 3595 pasos, `error=None`, `layout=res/R5.xml` y 37 nodos en dos artefactos byte-idénticos; `fotos` → `0x7f020003`, `leeme.txt` → `0x7f020002` y siete paneles con `visibilidad: gone`; guardia de entonces `b89691c…` y SHAs de procedencia citados sin re-medir; sin parecido visual, CDP, gate ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §383 | Vistas transitorias del gestor descartadas por estado medido: 37 → 32 nodos con 3595 pasos, `error=None` y `res/R5.xml` sin cambio; desaparecen `Loading...`, tres paneles de corte, copia y borrado y tres vacíos, y quedan `fotos` y `leeme.txt`; tres focales PASS; sin CDP, gate ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §384 | `Set.add` sin duplicar elementos: 3595 pasos, 37 nodos, `error=None` y cero campos cambiados en `despues-setadd/`; focal `TestSetAddDevuelveTrueSoloSiEsNuevo` PASS con la secuencia `1,0,1`; sin causa atribuida al delta 6950/7072 de Termux ni al error `NavKey`; sin CDP, gate ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §385 | ViewTreeObserver y builders de audio y accesibilidad para Termux: cuatro commits del submódulo auditados sobre `0c15357…`; mediciones 7072/7126/7130/7418 del frente, con los cuatro stubs ausentes de `8156934e…` e integrados después sobre `b7854d6…` (verificado en el blob); se retiran tres métodos del error sin afirmar que haya audio ni que Termux arranque; sin gate, CDP, red ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §386 | Observadores vacíos y fusión de `getDeclaredMethods`: artefactos de `integracion-fusion/despues/`, seis commits auditados y 36 líneas `--- PASS` en el volcado de la fusión; F-Droid sigue en 1472 pasos con `Lifecycle.addObserver sobre un objeto nulo`; sin afirmar que las tres APK funcionen, sin gate, CDP, red ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §387 | `getLifecycle` del registry existente para NewPipe: 26 PASS de la suite citados como procedencia y no re-medidos aquí; NewPipe pasa de 1472 a 2151 pasos con `layout=res/v9.xml` y 6 nodos, y aparece `getSavedStateProvider sobre un objeto nulo`; tres focales PASS; integración en curso con pin pendiente, sin gate, CDP, red ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §388 | Registry de saved state del dex para F-Droid, Godot y NewPipe: commit `31ce4566…` auditado APROBADO e integrado como `996ca07…` (pin `008394a…`, padre `83eddb4…`, guardia `e4eff86…`), suite `194.716s` y 41 focales (transmitidas, no verificadas localmente); F-Droid 2656 → 7272 (`ServiceLoader.iterator` sobre nulo), Godot 7229 → 7279 (`Lifecycle.addObserver` sobre nulo) y NewPipe 2151 → 3037 (`LocaleListCompat.forLanguageTags: array-length` sobre no-arreglo), con `aproximado=true` en los tres, `layout=''`/1 nodo en F-Droid y Godot y `res/v9.xml`/6 nodos en NewPipe; Termux 7072 y gestor 3595/32 nodos byte-idénticos (`cmp`); el avance se atribuye a `getSavedStateRegistry` y `datosDelMapa` con `LinkedHashMap`, **no** a `initSavedStateConDex`; no se afirma que F-Droid, Godot ni NewPipe funcionen, sin gate, CDP, red ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §389 | Desreferencia de recursos para NewPipe: commit `4bbfec9` auditado con `split` ya en su base; NewPipe 3093 → 3476 pasos con `res/v9.xml` y 6 nodos, desaparecen `getString(2131951849)` y `la tabla no resuelve ese id como una cadena`, nueva frontera `Stream.filter sobre un objeto nulo`; `aapt2` resuelve `0x7f1300e9` como `string/default_theme_value` que apunta a `@string/auto_device_theme_key`, pero `auto_device_theme` no aparece en los avisos de ninguna corrida; cuatro regresiones byte-idénticas (`cmp` rc 0 y `sha256sum` coincidente); 21 focales transmitidos y no re-medidos; sin afirmar que NewPipe funcione, sin gate, CDP, red ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §390 | Tema sintético de SplashScreen para Godot: commit `e633ae75…` auditado y aún no integrado; Godot 8980 → 9159 pasos con `layout=''` y 1 nodo, desaparece `Resources$Theme.resolveAttribute sobre un objeto nulo` y aparece el tema sintético enlazado a la tabla del APK, nueva frontera `Window.getDecorView sobre un objeto nulo`; `resolveAttribute` sobre la APK real no se marca CONFIRMADO porque el rastro instrumentado no es re-medible; cuatro controles byte-idénticos con `integracion-savedstate/` y dos focales conservadas; sin afirmar que el juego funcione, sin gate, CDP, red ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §391 | ServiceLoader desde `META-INF/services` para F-Droid: commit `d163a028…` auditado y aún no integrado; F-Droid 7272 → 7530 pasos con `layout=''` y 1 nodo, desaparece `ServiceLoader.iterator sobre un objeto nulo`, nueva frontera `String.startsWith sobre un objeto nulo`; el proveedor `org.slf4j.impl.LoggerServiceProvider` se lee del zip y se entregan nombres, no instancias; probado solo en Node (en wasm el iterador sale vacío); 17 focales transmitidos y no re-medidos, cuatro controles byte-idénticos; sin afirmar que F-Droid funcione, sin gate, CDP, red ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §392 | Construcción reproducible del wasm del preview: `-trimpath` en los tres puntos que compilan wasm; dos builds desde temporales distintos y dos caminos de auditoría dan la misma suma (`cmp` rc 0), prueba funcional en el hospedador de Node transferida de la auditoría, sin gate, CDP, red ni publicación | [26-wasm-reproducible.md](evidencia/26-wasm-reproducible.md) |
| §393 | Integración final de `-trimpath`, servicios del zip y tema sintético de SplashScreen: dos builds del mismo árbol desde temporales distintos con la suma `89f8738e…`, 34 ficheros materializados y `rc node create = 0` con cinco ficheros en la memoria simulada; el proveedor `org.slf4j.impl.LoggerServiceProvider` sale de `META-INF/services` de la APK, F-Droid 7272 → 7530 y Godot 8980 → 9159 con desaparición de `ServiceLoader.iterator` y `Resources$Theme.resolveAttribute` sobre nulo y nuevas fronteras `String.startsWith` y `Window.getDecorView`; el id `0x01010031` es del framework y no se inventa color; las cinco APK finales dan 7530/3476/9159/7072/3595 pasos, todas `aproximado=true` y cuatro con `error`; suite verde `195.144s` del pin `8156934e…` sin los cuatro stubs del §385, suite sobre `b7854d6…` `197.081s`; sin afirmar que funcionen, sin gate, CDP, red ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §394 | Seis familias ausentes del pin canónico reconciliadas sobre `b7854d6…`: el pin anterior `8156934e…` no contenía `viewtreeobserver`, `audioattributes`, `setusage`, `soundpool`, `accessibilitymanager` ni `findInsertIndex` (`grep` sin salida, rc 1) y los cuatro SHAs del §385 no existen como objetos en el repo canónico; tres diffs conservados aplicados con `git apply --3way` (282, 6 y 569 inserciones) y blob final con 11 `viewTreeObserver`, 16 `AudioAttributes`, 2 `setUsage`, 18 `SoundPool`, 4 `AccessibilityManager` y 2 `findInsertIndex`, sin duplicar `getInterfaces` ni `getDeclaredMethods` y con `lit8` en la línea 4080; suite `197.081s` y 15 focales citadas como transmitidas, no re-medidas; las cinco APK dan 7418/7530/3476/9159/3595 pasos, todas `aproximado=true` y tres con `error`; Termux sin error y 13 nodos, sin afirmar arranque ni audio real; sin gate, CDP, red, `git push` ni publicación | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §395 | Oráculo visual de Droidloom por display virtual: kernel `7.3.6-arch1-1`, `veth` cargado por el usuario, cell `running` y ADB `10.177.0.2:5555` (`model:Droidloom`); display 0 `FLAG_SECURE` con `screencap -p` que da PNG 1920×1080 de 10608 bytes negro; `cmd virtualdevice create-device oraculo` → 1 y `create-display 1` → 2, ID de SurfaceFlinger de 64 bits volátil (`11529215048583460199` en esa corrida) vía `dumpsys SurfaceFlinger --display-id`; `am force-stop` antes de `am start --display 2` para evitar `NO_SURFACE` y `exec-out screencap -p -d <ID_SF>` → PNG 960×640 RGBA con UI real; F-Droid con cabecera, iconos Vynody/YooFree/PillMate/Hoverboard Remote/Héméra/Hadith Searcher/StepPony, «Recently updated» y barra Discover/Search/My apps, tap a Search con chips; lienzo «fotograma 0/toques 0», siete círculos azules, seis rayos naranjas y círculo verde, tap → «fotograma 1/toques 1»; Termux y NewPipe pintan, el gestor abre por `droidloomctl launch` pero su captura queda en el lienzo (`Displayed ... +99ms`) pero pasa a `TO_BACK` a los ~7 s, ApkShare no abre (`VerifyError` en `FileProvider.buildPath`); sin root, sin captura del escritorio, sin CDP y sin validar DMA-BUF→Wayland | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §396 | Verificación visual CDP y del fix de ApkShare en la pestaña: CDP crudo con Node 26 (`WebSocket`) y chromium `--headless=new` sin puppeteer sobre `http://127.0.0.1:8801/` con COOP/COEP, APK inyectada en OPFS con `hospedador.escribir` como ArrayBuffer de bytes (el bug de base64 daba `pasos=0`); cuatro APK: gestor `res/R5.xml` 32 nodos/1330 pasos (`onCreate`) con menú sin filas, Termux `activity_termux.xml` 13 nodos/7418 pasos y lienzo casi negro, NewPipe `res/v9.xml` 6 nodos/3476 pasos con rectángulo blanco y aviso `Stream.filter`, ApkShare `main.xml` 5 nodos/153 pasos con campo y botón sobre área vacía; modelos de la pestaña = `reconcilia-final/` en layout y nodos; tras integrar el pin `6e85f44`, wasm servido `280a60f7…b7216b13`: ApkShare da 6 nodos, `id/apps.rect={x:0,y:64,ancho:360,alto:24}` e `id/label` = «Cargando paquetes. . .» visible en el canvas, pero el cuerpo sigue siendo un área gris casi vacía; capturas en `~/.cache/apkc-web/cdp-visual/`; Lienzo real vs emulador: colores `#12161e/#46beff/#ffb43c/#78f096/#f0f0f0`, siete círculos más el verde, seis rayos y toque `0→1` idénticos, viewport 960×640 frente a canvas 199×355 (escala 0,555) y tipografía y cabecera del cell distintas, sin imagen superponible; sin gate, red externa, publicación ni captura del escritorio, sin afirmar que las apps funcionen | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §397 | Oráculo real de ApkShare y divergencia de la lista de paquetes: `~/Downloads/ApkShare.apk` (`d5f6f2db…c332`) daba `VerifyError` por `0012: return-object v3` sin inicializar en `FileProvider.buildPath`; desinstalada (`pm uninstall` → `Success`) e instalada `/home/leonisauro/Develop/Android/ApkShare/build/app.apk` (`282cafd9…5a23`, `move-object v4,v3` / `return-object v4`) con firma debug distinta `0c59d431…`; `droidloomctl launch` fija `android_display=0` y abre sin error (`Displayed +145ms`, `mDrawState=HAS_DRAWN`) pero la captura sale Lienzo y el display 0 negro, mientras `adb -s <serial> shell am force-stop share.apps.util` + `am start --display 2 -n share.apps.util/share.apps.util.MainActivity` deja la task #197 en `d=2` (`Displayed +103ms`, `HAS_DRAWN`); captura válida `apkshare-virtual.png` PNG 960×640 RGBA SHA-256 `3e1c104f1de6c70e273a5dfc581b1fac64b32ea8765e78bdcaf41a489c1d0f9e`, campo «Search...», botón `SEARCH` y seis paquetes (`com.android.cts.priv.ctsshim`, `System UWB Resources`, `Corner cutout`, `Ad Privacy`, `Double cutout`, `Phone and Messaging Storage`); en el emulador del pin `6e85f44` 6 nodos, `error=None`, 153 pasos, `layout=res/layout/main.xml`, `id/apps.rect={x:0,y:64,ancho:360,alto:24}`, «Cargando paquetes. . .» visible y cuerpo gris vacío, con `getInstalledPackages` devolviendo lista vacía en `previewinterprete.go:5854-5860`; sin captura del escritorio, CDP, gate, red ni publicación, sin afirmar que la app funcione ni que el emulador sea fiel | [15-apps-reales.md](evidencia/15-apps-reales.md) |
| §398 | Launcher de aplicaciones instaladas en la pestaña: Fase II integrada y auditada en `cb6f916` (`studio` `d490551`); `env CHROME_BIN=/usr/bin/chromium LD_LIBRARY_PATH=<shimlib> node studio/prueba-launcher.js` en verde (salida literal en el Oráculo) y cero peticiones fuera del origen; ids `#apps`, `#apps-sesion`, `#apps-estado`, `#apps-vacias`, `#apps-lista` y `#apps-abrir-N` con `data-indice/paquete/sha`, registro en OPFS `/sdk/instaladas/<sesion>/` desde Fase I (`82c93c2`), apertura con re-verificación SHA-256 y `registrarFicha:false`; `VENTANA`/sessionStorage no persiste entre pestañas (decisión abierta), `getInstalledPackages` sigue vacío (`previewinterprete.go:5854-5860`) y el launcher es cosmético desde la app; `resultadoEjecucion` (`previewinterprete.go:216-259`) sin campos de reloj de pared ni sesión y dos JSON reales con `ejecucion` idéntico; sin afirmar que las apps funcionen, sin gate ni publicación | [27-launcher-y-apps-instaladas.md](evidencia/27-launcher-y-apps-instaladas.md) |
| §399 | Bundle de 118 CAs del `cacert.pem` de curl para el modo general de WISP: crudo `427c0642…7285` con 118 certificados y normalizado `69d60370…350b` con 178255 bytes y 118 bloques, fijado en `studio/cas-wisp.js:2534` frente al viejo `c2b67c…19a2c` de 3487 bytes y 3 raíces; template literal en el propio origen, sin `fetch` ni CDN, huella comprobada en JS (`wisp.js:434-438`) y en Go (`puente_wisp_js.go:185-188` -> `depswisp.go:327-330`), tope `MAX_CAS_BYTES = 256 * 1024` con 83889 bytes de margen; `node prueba.js` y `node prueba-wisp-gates.mjs` en verde, tres focales PASS (`ok … 0.020s`) y suite `215.800s` con 0 FAIL; el handshake positivo añade la CA de prueba, el relay con `-origenes http://127.0.0.1:8801` da `101 Switching Protocols` sobre `/wisp/` y `403` a origen ajeno, pero `/wisp-general/` sigue sin desplegar: internet general queda incierto, sin gate, CDP, red externa ni publicación | [28-cas-wisp-118.md](evidencia/28-cas-wisp-118.md) |
| §400 | Dos niveles de acceso WISP: `/wisp/` con política Maven por defecto y `/wisp-general/` solo con `-destinos general` y `-origenes-generales` propios, sin herencia de consentimientos; F1 (`821c19e` -> `dd7c572`) da 404 sin bandera, 403 sin la clave general, 8 CIDR no enrutables denegados, `ok wispd 1.362s` y `go vet` rc 0; F2 (`6de1fc9`) añade `relayPropioGeneralWISP` con doble igualdad por `EscapedPath()`, 4 `--- PASS` en `0.083s` y suite `213.101s`; F3 (`6a65faf`) separa dos claves en la página con CDP propio: `la pestaña no pide nada fuera de su origen (385 peticiones, 0 websockets)` y `falsificación: los dos gates rechazan lo que tienen que rechazar`; intención de red (`be84e075`) con tres `--- PASS` en `0.026s`, NewPipe 3627 pasos y suite `249.261s`; relay desplegado con Origin permitido → `HTTP/2 400` + `sec-websocket-version: 13`, Origin ajeno → `403 origen no autorizado`, ruta inexistente → 404, binario sha `1e90114c…4cc00bfa1b`; pin `be84e075…`. El handshake real con body sigue sin medir: no se afirma internet general, sin gate, red externa ni publicación | [29-dos-niveles-wisp.md](evidencia/29-dos-niveles-wisp.md) |
| §401 | Clic único y API visible verificados en navegador con CDP real (`prueba-navegador.js`, chromium headless, wasm sha `e42ee4784dd6e87042e5a2988e9b89900b9a55cfb7695ebcaf849efea698991e`): salida literal en el Oráculo; matiz (`studio/pestana.js:3864-3878`) de que el clic abre el panel, selecciona Compilar y enfoca `#compilar-debug`, y la compilación la dispara el segundo clic —no se afirma «un clic compila»—; `apksigner verify`/`zipalign -c` sobre el APK resultante quedan `incierto` (la prueba solo lee bytes de OPFS), 5 fallos preexistentes y ajenos (pestañas 5 vs 4, dos `swap`, canvas del inspector), sin gate ni publicación | [29-clic-unico-navegador.md](evidencia/29-clic-unico-navegador.md) |
| §402 | Panel de apps instaladas junto al teléfono con persistencia real | [30-panel-apps-instaladas.md](evidencia/30-panel-apps-instaladas.md) |
| §403 | Túnel TCP real por `/wisp-general/` medido con cliente Go de caché (formato de `cliente_prueba_test.go:78` y `tramas.go:69`), relay con binario sha `1e90114c…4cc00bfa1b`: handshake 101, CONNECT `example.com:443`, TLS 1.3 `TLS_AES_128_GCM_SHA256`, HTTP 200, cuerpo 577 bytes sha `25ddf2c8…e484` idéntico byte a byte al directo Go (`true`); tres negativos con CLOSE `0x41`/`0x42`, sin DATA y `negativos sin CLOSE limpio: 0 de 3`. No medido desde la pestaña (el botón de red general aún no está cableado); `apksigner`/`zipalign` no aplican; la causa del truncamiento con `Connection: close` queda `incierto`; sin gate ni publicación | [30-tunel-wisp-general.md](evidencia/30-tunel-wisp-general.md) |
| §404 | Reparación del layout móvil y del modo teléfono: doce casos dentro y fuera igual a cero, sin peticiones ajenas; base con `t=744` y `t=700` fuera de pantalla; tres problemas preexistentes en `prueba-navegador.js`, sin gate ni publicación | [31-reparacion-movil.md](evidencia/31-reparacion-movil.md) |
| §405 | Botón de red general con consentimiento sin escalada: ids `#vista-pedir-red`, `#vista-red-url` y `#vista-red-estado`, diálogo `#wisp-general-aviso` con testigo privado, módulo `studio/red-general.js` y `wisp-general-get` en `apkc/wisp_get_general.go`; commits `df0fd19` y `8c61a6f` integrados en `b7eef9d`; `node sonda-red-general.mjs` da `contadores 0/1/0/0` y `sonda: todo en orden`, rechazo con `codigo:0` y `red-sin-respuesta:` y aceptado con cuerpo real de fixture y `Content-Length`; condición corregida `anunciaNucleo = argv[0] !== "wisp-get" && argv[0] !== "wisp-general-get"`. Fixture local, sin `chunked`, cuerpo del relay real y apps sin afirmar, sin gate ni publicación | [32-boton-red-general.md](evidencia/32-boton-red-general.md) |
| §406 | Medición CDP del botón de red general contra el relay real: la primera pasada falló sin cuerpo; la repetición con wasm sha `5a88f390…15549` (17.102.770 bytes, fuente `824a995…`, `ruta_cas`/`prepararCASOficial` y sin `pem: CAS_WISP_PEM`) da 0 sockets al rechazar y 1 socket a `wss://wisp.dolci-vita.link/wisp-general/` al aceptar, evento CDP `webSocketCreated` con esa URL y `status: 101`, y `respuesta 200 de https://example.com/: cuerpo de 577 caracteres` con sha `25ddf2c8…e484`, byte a byte idéntico a `curl -sS https://example.com/`. Salvedades: booleanos del conductor `handshake101: false` y `cuerpoConLongitud: false` (el evento CDP no trae `response.url` y el relay responde `chunked` sin `Content-Length`), `modeloCrudo` vacío sin APK previa en OPFS, pasada intermitente con `marco chunked cortado: EOF` y reintento con perfil nuevo 200/577, drop-in retirado (`8813` → 403, `8801` → 400, `mal.example` → 403). Sin afirmar que las apps funcionen, sin gate ni publicación y fase sin marcar como hecha (regla 11) | [cdp-boton-406.md](evidencia/cdp-boton-406.md) |
| §407 | Fidelidad visual de apps reales por framebuffer del cell en display virtual: `running`, `veth 40960 0`, ADB `10.177.0.2:5555` e ID de 64 bits `11529215047590474917`; tres capturas válidas (Termux `636e4c46…`, NewPipe `ae4c44b6…`, ApkShare `3e1c104f…`) y gestor inválido (idéntico a ApkShare, `NullPointerException` en `MainActivity.onCreate`); SSIM Termux `0,8305` engañoso (sin texto en el emulador), NewPipe `0,0034` falla y ApkShare `0,4297` divergencia CONFIRMADA, sobre artefactos fechados de `§396` y con `FLAG_OWN_CONTENT_ONLY`, sin parecido 1:1; includes de NewPipe plegados 6→12 nodos con `layout/drawer_layout` y `layout/toolbar_layout` en `resources.arsc`, sin plegado en `preparaVistasDelLayout`; iconos por identidad de vista (`0x7f020003/folder`, `0x7f020005/unknown`, `mipmap/ic_launcher` a 160); `fillText` sin `maxWidth`, piso 6→12 px y tinta 152→541 px con doce estados móviles byte a byte iguales (`43c3be17…`), compresión `0,825` contrafactual no aplicada. Sin gate ni publicación, ninguna app dada por funcionando y Fase F abierta | [33-fidelidad-visual.md](evidencia/33-fidelidad-visual.md) |
| §408 | Texto recortado: la causa es medir con `textBaseline="top"` y pintar en `"alphabetic"` (`vista-previa.js:1270,172-186,1448-1449,1365-1366`); sonda Chromium `y=3.84375`, `exceso.arriba=20.16` → `y=20,5`, `medirTop sube 6,73/baja 23,27` frente a `medirAlf sube 24/baja 6`, tinta 430→445; `node prueba.js` ciego (`prueba: todo en orden`); fix `b41a5bc` con crítico APROBAR CON CONDICIONES y sonda CDP 5/5 PASS; hipótesis de escala y doble `modeloConMinimos` descartadas. PREGUNTA ABIERTA: piso de 12 px recorta «PULSAR» horizontalmente (`vista-previa.js:211`) | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §409 | Selección en el canvas editable: `puntoModelo` invierte y con `caja.escala` (`previa-panel.js:5364-5369`) mientras pinta con `escalaY`; 9/9 a 340 px, 2/9 a 852 px, 1/9 a 240 px; arreglo `5f219d3` + `6748e98` con siete hallazgos DESCARTADOS y condición de `pintarDestino` cerrada por `12fe866`; sondas `seleccion`/`ocultos`/`superficies` PASS con 5/5. PREGUNTA ABIERTA: divergencia `escalaY=0` sin evidencia | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §410 | El emulador NO causa el recorte: pin `32a3d511…` y 34 `cmp` byte-idénticos; `apkc-preview preview` del contador da `rc=0`, 987 B con `TextView "Pulsos: 0" rect(136,284,88,24)` y `Button "Pulsar" rect(148,308,64,48)`; en el gestor «filter text» SÍ está en el modelo y las filas de 128 dp coinciden con el cell; la fuente usa `escalaTexto` de X en `vista-previa.js:1336,1353`. Sin arreglo en `preview.go` ni en el gitlink | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §411 | Auditoría web móvil: `scrollWidth=innerWidth` en 390×844 y 360×640 pero `right=449` para «Dependencias», `htmlClass=""`/`dataTel=null`, asa 16×10 y `#botones-iconos` 13×13; falsaciones descartadas del viewport; reparación `fd319bd` con `SUPERFICIES_MOVIL` y sonda `vistas` PASS en los dos tamaños. PREGUNTAS ABIERTAS: tema claro, escala de texto y `reduced motion`, sin lector de pantalla ni escala del sistema | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §412 | Interacción del emulador: C1 (`--escribir` rechazado reenviado, `previa-panel.js:3740-3755`) CONFIRMADO y arreglado en `5f219d3`; C2 RETIRADO (intérprete real conserva barras); I2/I4/I5 descartados y seis áreas sin hallazgos; PREGUNTA ABIERTA I3: firma del Toast cambia con cada modelo (`[1,1,…]`→`[3,3,…]`) y reinicia el `setTimeout`, pero el síntoma visible a 0/2/4/6 s sigue sin falsar; I5b y `launcher.js` pendientes | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §413 | Gestor y creador: B1 nombre sin escapar (`ParseError: line 9, column 36`) arreglado en `ad441c6`; B2 crear ignora `borradoDelDisco:false` y B4 `mostrar()` acepta ids ajenos, ambos con commit `fd319bd` verificado por diff pero PENDIENTES de re-falsación; B3 filtro arreglado en `36d06db` (`filtro=true`); B5 estructura del `<aside>` fuera de `#vistas`; Fullscreen API sin ejecutar | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §414 | Editor: B1 `$` en reemplazar (`fooBAR X fooY $...`), B5 `ctx` XML sin comillas y B6 `renombrarBajo` por prefijo, ejecutados y re-falsados en `36d06db`; B2/B3/B4/B7 confirmados en código con efectos como hipótesis; nueve puntos CONFIRMADO, pin `32a3d511…`, veredicto APROBAR. PREGUNTA ABIERTA: limpieza de `#storepass-firmar` al final del `finally` lo deja lleno durante `verify`/`descargar` | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §415 | Seguridad: sin vulnerabilidad confirmada; consola escapa `<script>`, `rutaSegura` rechaza `../`/absolutas/`\`, WISP `activo= false llamadasFetch= 0`, zip con `../secreto.txt` rechazado; siete falsos positivos descartados; hipótesis de la clave en `firmar()` cerrada en código por `36d06db` (`pass_firmar_finally=true`). Sin `prueba.js`, gates ni falsación de `launcher.js`/`wisp.js` | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §416 | Oráculo real de ART en Droidloom: con 48 dp y «PULSAR» a 18 sp parte en líneas por defecto (`PU / LS / AR`, `PULS / AR`), elipsiza solo con `singleLine` o `ellipsize="end"` + una línea, `maxLines="1"` recorta seco y nunca achica la fuente; `uiautomator` da `t1` 69×66 px (dos líneas) frente a 69×36 con elipsis; `apkc preview` emite el texto íntegro en un rect 48×27 dp y no publica esos atributos; el piso de 12 px no existe en ART. Investigación en `~/Develop/Research/invest-apkc-web-oraculo-texto/`. Reparación integrada en el padre `08a8ae7` (gitlink de `studio` `468e7d0`) y re-falsada por sonda CDP sobre el cambio integrado (`~/.cache/apkc-web/sonda-layout.md:1,14`: `[texto] PASS … PULS/AR`, `[sonda] 6/6 casos en PASS`); PREGUNTAS ABIERTAS: `autoSize*` y `ellipsize="end"` + `maxLines="1"` sin `singleLine` | [34-reparacion-layout-movil.md](evidencia/34-reparacion-layout-movil.md) |
| §417 | Opcodes largos de bits y desplazamiento (`0x79/0x7b/0x7d/0x7f/0x81/0x83`): el emisor escribía `0x00` y el round-trip de dex fallaba; corregido con `75f7988`, `0441452`, `dabaa77` y `9a754cc`, que también mide el efecto de pila de los seis en los marcos; re-falsación de los tests nuevos y build real pendientes | [35-fixes-recientes.md](evidencia/35-fixes-recientes.md) |
| §418 | Plurales con `quantity` duplicado y fracciones negativas: `aapt2` rechaza el duplicado (`rc=1`) y acepta `-5%` (`rc=0`); corregido en `valores.go` con `6b339a5` y sus dos tests; re-ejecución pendiente | [35-fixes-recientes.md](evidencia/35-fixes-recientes.md) |
| §419 | Vista previa flotante: el envoltorio `.previa-flotante-lienzo` capturaba el toque en móvil (falsación CDP `pulsaciones 0`), corregido con `081f4e1`/`43fffe1`; sonda final `[sonda] 6/6`, `[origen] PASS` (322 peticiones); CDP de diálogos nativos pendiente | [35-fixes-recientes.md](evidencia/35-fixes-recientes.md) |
| §420 | WISP: tres evasiones de consentimiento (`foo.localhost..`, getters, `toString` mutable) corregidas con `8faf5d3`/`809f193`; servidor en lista blanca `a445527`/`e6aada2` con MIME correcto y `.mjs` de sonda `403`; variante permitida en vivo sin sondear | [35-fixes-recientes.md](evidencia/35-fixes-recientes.md) |
| §421 | Apilamiento: preferencia `z=100000` frente a `siguienteZ=19` y editor `z:80` sobre la flotante `45`, corregidos con `2eb995c`/`d0f088f` junto con tres defectos de `historial.js`; re-falsación CDP de diálogos pendiente | [35-fixes-recientes.md](evidencia/35-fixes-recientes.md) |
| §422 | Rendimiento del pintor: 17200 `measureText` y 93,04 ms antes del arreglo frente a 70 y 21,19 ms después (`f8ea8b6`/`b0a6095`); medición con modelo sintético de 200 nodos, app real y frecuencia de repintado sin medir | [35-fixes-recientes.md](evidencia/35-fixes-recientes.md) |
| §423 | Fila correcta en la fidelidad de iconos del Gestor: `id/list:3` abre `test_files` y ya no publica `fotos`/`leeme.txt` (`id/list:0` sí; `id/list:4` abre `Android` con la ROM canónica); focal PASS y falsación con «no se puede pulsar la fila 3 de "id/list"», pin `aedcefd…` histórico; sin suite ni gate | [36-permisos-y-tema.md](evidencia/36-permisos-y-tema.md) |
| §424 | Alfa opaco en el color corto `#RGB`: `valores.go:994` anteponía sin `ff` y el `dump` daba `#00eeeeee`/`#00333333`; focal PASS y oráculo acotado `#ffeeeeee`/`#ff333333`, commit `f312619`; `#RRGGBB` y el `dump` completo fuera | [36-permisos-y-tema.md](evidencia/36-permisos-y-tema.md) |
| §425 | Tema efectivo del pintor de ApkShare: `colorParaPintar` opaca `#00RRGGBB`, `temaEfectivo` usa el color del modelo y el respaldo solo si falta, `divisorDe` aplica ±12; oráculo CDP de cinco nodos con 0 píxeles de divisor por `ListView` con `alto: 0`, siete temas `OK`, `prueba: todo en orden` y `7/7` con `[origen] PASS`; sin gates | [36-permisos-y-tema.md](evidencia/36-permisos-y-tema.md) |
| §426 | Campo estructurado `solicitudesPermisos`: aviso resuelto y callback síncrono cuando la actividad lo declara; todas las peticiones, con `entregada:false`/`helper:true` en la sintética del estudio; sin etiqueta «pendiente»; dos focales PASS y JSON con `paquete`/`permisos`/`resultados`/`entregada`/`helper`, sin `codigo` (el parser de `previewinterprete.go:8923-8927` solo lee `[I`), pin `806f2ea…` histórico | [36-permisos-y-tema.md](evidencia/36-permisos-y-tema.md) |
| §427 | Diálogo de permisos en la página: `#dialogo-peticion-permisos` lee solo el campo estructurado, deduplica SOLO las peticiones normales con `leerDecision`, botones de 44 px, `Escape` deniega, `localStorage` SOLO de peticiones normales con clave `paquete|sha256` y nunca `sessionStorage`; la petición helper se relanza sin deduplicar ni persistir y no conmuta ajustes; `[origen] PASS` (45 observadas); `dialogo: 21 comprobaciones, 0 fallos` es el recuento **histórico** del commit original del § (`6008ece`/`9e2e9d3`), frente a las `53 comprobaciones, 0 fallos` del árbol final (§431), sin `e2e.sh` | [36-permisos-y-tema.md](evidencia/36-permisos-y-tema.md) |
| §428 | Paridad ROM→UI y ampliación de etiquetas: `prueba.js` lee `rom.json` (5 reglas / 4 permisos con regla) y exige `rutasPermiso(nombre)` = `{prefijo, conceder}`; `prueba: todo en orden` y `reglas: 5 permisos con regla: 4 fallos: 0`, falsación con divergencia de `READ_EXTERNAL_STORAGE` (exit 1); `permisos.js` de 19 a 38 etiquetas sin duplicados, `RUTAS_ROM` intacto, `dialogo: 21 comprobaciones, 0 fallos` y `[origen] PASS (45 observadas)`, sin gate | [36-permisos-y-tema.md](evidencia/36-permisos-y-tema.md) |
| §429 | UI real de ApkShare: el modelo da 23 nodos y 671 pasos con seis `textoDinamico`, el CDP inicial dice `regiones:[{x:0,y:64,ancho:360,alto:576,texto:"Search. . .",fondo:""}]` y `sintesis:{filas:6,cabeceras:0}` por `regionesDeLista` leyendo solo hijos directos; `medirLineal` con `UNSPECIFIED` baja la fila de 336 a 56 y el CDP final da `exports.keys:32`, `regiones:[]` y `nodos:23`; `final.png` es captura HISTÓRICA del modelo sin `--rom` (seis apps sembradas, `DESCARTADO` como prueba por `aud-10-apps-reales.md:14,25`) y `final-apps-reales.png` pinta desde `--rom` solo «Apk Share» y «Little File Explorer»; sin gate | [37-ui-apkshare-y-permisos.md](evidencia/37-ui-apkshare-y-permisos.md) |
| §430 | `test_files` en la ROM canónica: `rom.json:45-48` y `romPorDefectoJSON` traen `/storage/emulated/0/test_files` con `test_file1..3.txt` entre `Music/cancion.mp3` y `Android`, el Gestor publica `["Download","Documents","Music","test_files","Android"]` y luego los tres ficheros, tres focales PASS (`ok … 0.042s`) y la auditoría de ruta confirma la ubicación (§423) | [37-ui-apkshare-y-permisos.md](evidencia/37-ui-apkshare-y-permisos.md) |
| §431 | Cinco `critico` en paralelo (`audit-5-regresion-visual.md`, `audit-5-identidad-total.md`, `audit-5-testfiles-ruta.md`, `audit-5-evidencia-claims.md` y `audit-5-permisos-robustez.md`): CONFIRMADO cerrados el fondo blanco con `TEMA_APARATO`, el rollback sin persistencia si `ejecutarPreviewDe` devuelve `null`, el aviso sin cajas, el hash real, la identidad `paquete|sha256` y `solicitudesPermisos` publicando todas, con `entregada:false`/`helper:true` del helper; oráculos finales `prueba: todo en orden`, `7/7` con `[origen] PASS`, `dialogo: 53 comprobaciones, 0 fallos` e `identidad: 33 comprobaciones, 0 fallos` | [37-ui-apkshare-y-permisos.md](evidencia/37-ui-apkshare-y-permisos.md) |
| §432 | Verificación Go del pin vigente `0db6d9631604f3bcd4ac621885e4eb90c06e2b4a` (guardia vigente en `AGENTS.md:125-127`; `af40344…`, pin de la medición, `71956ca…` y `aea4de6…`, históricos): once focales PASS (`ok github.com/ajinasokan/apkc 0.177s`) sobre los 35 `preview*.go` y los cuatro ficheros de test copiados aparte; pasadas anteriores de ocho y cuatro PASS como registro histórico; la cuarta pregunta del `critico` final queda cerrada con `TestVolcadoConservaLasAppsDeLaRom` (tres subcasos PASS en §433, `0.115s`, no contado entre los once); sin suite completa ni gate | [37-ui-apkshare-y-permisos.md](evidencia/37-ui-apkshare-y-permisos.md) |
| §433 | ROM parcial de Apps instaladas: `studio/instaladas.js` emite solo `apps:[{paquete,etiqueta,actividad}]` y `cargaRom` (`preview.go:563-577`) sustituía la ROM sembrada y exigía `almacenamiento.ruta`; con `--rom` se deserializa `romPorDefectoJSON` y después el fichero encima, sin cambiar el caso sin `--rom`; tres focales PASS (`ok github.com/ajinasokan/apkc 0.115s`), falsación sin el merge con `--- FAIL`/exit 1 y oráculo del MISMO wasm de la pestaña sin el error (ApkShare `nodos:11`/`pasos:323`, Gestor `nodos:30` y 35 con `READ_EXTERNAL_STORAGE`), pin `0db6d9631604f3bcd4ac621885e4eb90c06e2b4a`; sin suite completa, gate ni publicación | [38-rom-parcial-instaladas.md](evidencia/38-rom-parcial-instaladas.md) |
| §434 | Compose F0: el criterio Go está verde hoy (`pasos=237477 error=""`, aviso `compose:Text:My apps`, `layout="compose:org.fdroid.MainActivity"`, `nodos=5`, dos `--- PASS` y `ok github.com/ajinasokan/apkc 3.534s`), frente al registro histórico sin efecto de `docs/situacion.md:1062-1070` y `docs/plan.md:84`, que no se reescribe; nota vigente fechada 2026-11-28. Cadena medida del §2 del plan: `newUpdater`/`get`/`set` sobre `StateFlowImpl` con actualizador atómico en el intérprete (`previewinterprete.go:5596,5644,5838,947,8175`), enganche por identidad del `Function2` (`:7876,7420`), sin `previewcompose.go` y sin cortar el `onCreate`. Sigue pendiente la cláusula de la pestaña (`textoDelModelo`/`layoutDelModelo`/`prueba.js`), en curso en otro worktree, y la comparación visual de Fase G; sin gate, suite completa, publicación ni frase de «Fase F hecha» o «0 pendientes» | [39-compose-f0.md](evidencia/39-compose-f0.md) |
| §435 | Estado marcado en el pintor (frente B): el modelo ya publicaba `marcado` para CheckBox/RadioButton/Switch/ToggleButton/CheckedTextView y el pintor solo tenía cuatro líneas de prosa/rótulo (`vista-previa.js:171,406,1352,1410`); `1b1ffd4` dibuja formas geométricas sin drawables (`pintarMarca`/`pintarGancho`, `:116,126,130,133,142,149,154`). Sonda CDP `xml-b/sonda-marcado.mjs`: antes `[sonda] 0/6` (canvas no cambiaba), después `[sonda] 6/6` (CheckBox 57 px, Switch 236 px, RadioButton 60 px, CheckedTextView 50 px, ToggleButton 57 px, TextView 0 px) dentro del rect `40,100,200×48`, `[origen] PASS`; capturas `canvas-despues-*.png` leídas; sin gate | [40-emulador-xml-y-widgets.md](evidencia/40-emulador-xml-y-widgets.md) |
| §436 | `minWidth`/`minHeight` medidos en ART (frente A): dos fixtures (200/120 y 150/80 dp) compilados con `apkc build --compiler go` + `aapt2`, lanzados en el cell y volcados con `adb shell uiautomator dump`; el piso se aplica en hoja y contenedor (13→288 y 13→216; 28→173 y 28→115) pero ART lo ignora bajo `EXACTLY` con peso (24→24, 48→48). Implementado en `preview.go:95,255,2720,3879,3955,4063,4108` sin campos JSON nuevos; cuatro focales PASS (`tcr -c 2 -m 1G -r 128 … go test -count=1 -run 'TestPreviewMinWidthEsPisoDeUnaHoja|…' -v .`) y cinco APK de control byte-idénticos. Pregunta abierta: `build --linker go` emite `android:minWidth` como TYPE_STRING y ART falla (`Can't convert value … to dimension: type=0x3`); el modelo lee ambas formas, el enlazador queda por arreglar | [40-emulador-xml-y-widgets.md](evidencia/40-emulador-xml-y-widgets.md) |
| §437 | Fichas y autocompletado (frentes E y F): `PROPIEDADES` (`layout-editor.js:35-51`) 15 entradas y `TIPOS` (`:90-139`) 18 tipos; matriz tipo×propiedad sin campos inertes (`contentDescription`/`enabled` se leen y escriben pero no se ofrecen) y `hint`/`textColorHint` añadidos con ida y vuelta por `EDITOR.cambiar()`; arnés `xml-e/arnes-fichas.mjs` `[arnés-e] 6/6 PASS`. Autocompletado: causa confirmada `contextoDeCompletado` (`autocompletado-datos.js:568-589`) devolvía null con prefijo suelto, `javap -s … android.view.View | grep -A2 findViewById` da `descriptor: (I)Landroid/view/View;`, sonda `[sonda] 12/12` y `[origen] PASS`. Deuda: `v.find` pone primero `findFocus` (findViewById está en la lista) y `this.find` queda como frontera distinta; sin gate | [40-emulador-xml-y-widgets.md](evidencia/40-emulador-xml-y-widgets.md) |
| §438 | Foto importada y Compose en la pestaña (frentes G y Compose): el emulador solo hacía `png.Decode` (`preview.go:3373`) y «Usar última APK» ejecutaba la copia vieja sin avisar; `pngDeImagen()` (`previa-panel.js:5606`) recodifica con canvas + `toBlob("image/png")` antes de escribir (`:5677`) y `avisoApkVieja()` (`:3305,3313,3341,3616`) avisa sin forzar compilación. Sonda `sonda-imagen.js --directorio=. --cache=…/xml-g`: 5/5 PASS, JPG importado `png=624 bytes`, píxeles `[218,30,39]`, `[23,187,60]`, `[33,61,199]` dentro del ImageView, aviso persistente y argv sin `build`, `[origen] PASS`. Compose: el criterio Go ya estaba verde (§434); `textoDelModelo` (`vista-previa.js:2464,2472-2477`) devuelve `Emulador aproximado de Compose …` y `prueba.js:2037-2046` falsifica que `res/A1.xml` sigue diciendo lo de siempre; `node prueba.js` → `prueba: todo en orden`, sonda 7/7; sin gate | [40-emulador-xml-y-widgets.md](evidencia/40-emulador-xml-y-widgets.md) |
| §439 | Navegación de 8791: `pestana.js:20` importa `visor-recurso.js` y la lista blanca de `servidor.js:108-120` no lo contenía; el 403 abortó el grafo ESM y el IIFE de `vistas.js:107-338` no registró sus `click`, sin excepción visible. Sonda CDP antes: los cinco `[data-vista]` encontrados, `body=crear`, hash vacío, `LOG error: 403`; después (con `Runtime` activo antes de navegar): seis clics con `body`/sección/hash correctos y `EVENTOS: []`. `e165f43`/`43da156` añaden el módulo a la lista blanca y al `SHELL` del SW y un guard en `prueba.js` que recorre el grafo ESM (`40 módulos`, `prueba: todo en orden`). `libsimdutf.so.36` instalado en `/usr/lib` con `pkexec`; la sonda corre sin `LD_LIBRARY_PATH`. Sin gate ni push | [41-navegacion-8791.md](evidencia/41-navegacion-8791.md) |
| §440 | Frontera visual de Compose en la Fase G: el JSON de F-Droid se regeneró desde el pin canónico `a8f184ad…` (35 `preview*.go` `cmp`-idénticos, `apkc-preview` `4fc63dac…`, `fdroid.json` `400539ef…`); la sonda CDP pintó con el pintor servido en 8791 (`[origen] PASS`, `ajenas:[]`, contador `observadas` no determinista) y dejó `jobs vivos: 0` sin chromium ni perfil huérfanos, y `sonda-layout.js` dio `7/7`. Las dos PNG leídas muestran F-Droid real con tema oscuro, cabecera, iconos y barra inferior frente a un lienzo claro con cuatro textos amontonados en `0,0`: frontera visual medida, no fidelidad; no se afirma que F-Droid funcione. Sin gate ni push | [42-compose-g-frontera-visual.md](evidencia/42-compose-g-frontera-visual.md) |
| §441 | Clic de fila en la sesión viva: `aplicaEvento` no atendía `id/X:N` (`cortaFila` solo estaba en la pasada) y el arranque JS descartaba `--rom`; `pulsaFilaPedida` comparte el cuerpo y `modeloDeBytesConOpciones` entrega la ROM. Tres focales `--- PASS`, falsación negativa `--- FAIL`, sonda wasm `fin-ordenes=[1:0,2:0,3:0]` con `id/list=["test_file1.txt","test_file2.txt","test_file3.txt"]`, `prueba: todo en orden`. Crítico APROBAR sin `CONFIRMADO`. Dos fallos de `go test ./...` reproducidos en el pin sin los cambios: deuda del pin, no regresión. CDP sobre 8791 en verde: el clic real publica `test_file1..3.txt`, `apkc:fin-orden codigo 0` a los 590 ms; el `FAIL` anterior era un falso negativo de la sonda. Sin gate ni publicación | [43-clic-sesion-viva.md](evidencia/43-clic-sesion-viva.md) |
| §442 | Geometría de Compose: `tipoDeContenedor` no reconocía `Column`/`Row` y `colocar` dejaba los cuatro `Text` en el origen; el commit `23fd208` los trata como lineales con orientación vertical. Tres focales `--- PASS` y falsación con rects repetidos/solapados; JSON de F-Droid regenerado desde el pin fusionado SHA `e037fc2b…` con los hijos en `y=0,24,48,72`; golden no Compose byte a byte. Nivel 2 medido como no publicable: cero `placeAt`/`setMeasuredSize`/`remeasure` con `pasos=237477`, causa `composeSetContent` con `composerSintetico`; sin coordenadas inventadas ni umbrales en el JSON. Contigüidad sí, fidelidad no | [44-geometria-compose.md](evidencia/44-geometria-compose.md) |
| §443 | Suite verde por causa real: `cuentaEntera` (`dexinstr.go:2174-2247`) pisaba el índice vivo con `/2addr` y daba `suma 7`; guardia con `vivoTrasSaltoAtras` y forma 23x `0x290`, falsación `--- FAIL` al revertirlo, regresión §66 intacta. La frontera inerte se estrechó a `os.LookupEnv` con nuevos asertos y test con `HOME` inexistente, con dos falsaciones `--- FAIL`. `go test ./...` → `ok … 249.335s` y el crítico lo repitió con `ok … 253.716s`, 0 `FAIL`. `banco/banco.sh` no ejecutado: sin `rish`/`sudo`/`dexdump` en este escritorio | [45-suite-verde.md](evidencia/45-suite-verde.md) |
| §444 | Barra inferior de Compose en centros medidos del cell: `uiautomator dump` en display virtual 960×640 a 240 dpi y remuestreo anisótropo declarado a 360×640; el primer diff recortaba las etiquetas a `cov`/`arc`/`app` y fue RECHAZADO por regresión visible, el rediseño conserva el ancho natural y escribe solo el centro (`X=centro−ancho/2`, `Y=570`). Cuatro focales `--- PASS`, falsación `--- FAIL`, golden no Compose byte a byte, `fdroid.json` `714e22f6…` con 6 hojas `rect.x`/`rect.y` cambiadas. Crítico APROBAR en reentrada: `Discover`, `Search` y `My apps` completos y sin solape; queda un `Discover` sobrante como limitación declarada. Sin fidelidad de tema, cabecera ni iconos | [46-barra-compose-medida.md](evidencia/46-barra-compose-medida.md) |
| §445 | Fidelidad visual de F-Droid con capa medida del cell: 17 nodos (cabecera, secciones, siete iconos recortados, pastilla, un solo `Discover`) publicados en campos ya existentes, sin esquema nuevo ni recorte de texto; nueve focales `--- PASS`, suite `ok … 263.239s`, `fdroid.json` `c3d6bb9b…`. Crítico APROBAR: mejora real frente a §444, sin regresión; corregido el claim erróneo del séptimo icono (sí se publica, faltan sus etiquetas). Queda declarada la división en dos renglones de tres cadenas por remuestreo anisótropo, con medición CDP pendiente. Sin gate ni publicación | [47-fidelidad-cel-medida.md](evidencia/47-fidelidad-cel-medida.md) |
| §446 | Menú interno del Gestor: `oyenteEnPunto` daba prioridad a la fila sintética `id/list:N` por profundidad, así que «New folder» y «Theme: System» pulsaban otra cosa. Commit `c7b4624` (integrado en `studio/` como `3b2a864`) prioriza los nodos `id/menu_*` por prefijo y formato de idRef, sin literales de la Gestor ni cambio del intérprete. CDP con marcador: antes `id/list:0`/`id/list:1`, después `0x7f03000c`/`0x7f030007`; regresiones verdes (`prueba.js`, `sonda-layout.js` 7/7, tres focales §441, suite `ok … 225.501s`). Crítico APROBAR. Queda incierto que la etiqueta de tema no cambie; la flecha es otro frente | [48-menu-gestor.md](evidencia/48-menu-gestor.md) |
| §447 | Consola tipo LogCat: buffer de sesión con niveles, tiempo relativo, retención de `println` y errores y auto-expiración del aviso de fin (4500 ms, 12 s si hay error reciente, nunca en `error`). Commit `05737bf` integrado en `studio/` como `430db3c`, conservando el menú de §446. Sonda CDP 5/5, `prueba.js` en orden, `sonda-layout.js` 7/7; ANSI y `ruta:línea` intactos. `prueba-pestana.js` sigue rojo con los mismos 35 fallos que el prístino (cero regresiones, no verde). Crítico APROBAR | [49-consola-logcat.md](evidencia/49-consola-logcat.md) |
| §448 | El 403 de `/registro-sesion.js` era operativo: el servidor PID 5889 arrancó antes de que §447 escribiera el fichero y tenía la lista blanca congelada; no era el SW ni §439. Reiniciado como PID 44241: módulo 200, `/` 200 con COOP/COEP y wasm `75250111…`; sonda CDP repetida con cero 403, cero `Failed to load resource` y cero `ERR_ABORTED`. Queda abierta la deuda de `SHELL`/vigilancia de `servidor.js`, declarada | [50-403-registro-sesion.md](evidencia/50-403-registro-sesion.md) |
| §449 | La flecha del Gestor (`id/back_button`, verificado en `resources.arsc`) volvía al padre en el cell pero no en el web: `File.getParentFile()` no estaba modelado (`previewinterprete.go:6583-6587`) y `m()` retornaba falso. Stub genérico `objetoDeRuta(ruta[:i])` en `:11665`; Fase 0 con canje atómico y seis criterios en verde, falsación con stubs apagados `--- FAIL`, suite `ok … 252.918s` y CDP final con capturas de vuelta a la raíz. Crítico APROBAR tras corregir el literal del test. Sin gate ni publicación | [51-flecha-gestor.md](evidencia/51-flecha-gestor.md) |
| §450 | El SW de desarrollo de 8791 precachea el grafo ESM completo: 13 módulos añadidos al `SHELL` de `servidor.js` (entre ellos `registro-sesion.js`) y guard nuevo en `prueba.js` que conserva el de §439. Falsación rc 1/rc 0 con SHELL falso/bueno; offline con red cortada en el target SW, módulo 200 `fromServiceWorker` y contraejemplo falso con MIME HTML rc 1. `sw.js` publicado no se tocó. Servidor relanzado desde `studio/` (PID 60337), módulo 200, SHELL presente y wasm `2d2e2274…`. Crítico APROBAR | [52-shell-precache.md](evidencia/52-shell-precache.md) |
| §451 | El 404 de `/android-stub.json` era operativo: el servidor 8791 servía desde un worktree sin el JSON ni el jar y sin `ANDROID_STUB_JAR`; la página ya maneja el 404 y cae al SDK local. Relanzado desde `studio/` (PID 60337): endpoint 200, `/android-jar-info` 200, wasm `2d2e2274…`; CDP con dos respuestas 200, cero 404 y cero `Failed to load resource`. Sin gate ni publicación | [53-404-android-stub.md](evidencia/53-404-android-stub.md) |
| §452 | Auditorías y gate de cierre del 2026-11-28: primero dos corridas rojas del gate (`FALLO: pestaña omitida: falta APK_FIXTURE` y `e2e: 1 problemas` con `228 comprobaciones bien, 41 mal`), suite Go con `APK_FDROID` en `222.337s`, falsificación WISP, navegador suelto en verde y los 12 frentes `aud12-*` con su recuento de hallazgos; solo se aplican los confirmados. **Después, sobre el árbol integrado `1fad569`, el gate final está en verde** (`pestaña: 269 comprobaciones`, apk de 10262 B verificada, `e2e: todo en orden`); y el sitio publicado con `surge . publish` da `Success! - Published to apkc-studio.surge.sh` (versión `243ba75925fe`, 76 ficheros) con `prueba-sitio.js` en `16 comprobaciones bien, 0 mal`, `103 peticiones, 0 fuera` y apk de 9187 B verificada v1/v2/v3 (`:149-168` del fichero). La corrida con fixture traducida para `--locale` sigue en verificación; el gate verde corrió sin esa fixture | [52-auditorias-y-gate-20261128.md](evidencia/52-auditorias-y-gate-20261128.md) |
| §453 | J5 cerrada el 2026-11-29: el stub full de AOSP se empaqueta (`76 ficheros, version d294de1febc4`, zip 11672544 bytes) y se publica (`Success`, 76 files, 26.1 MB); `prueba-sitio.js` da `18 comprobaciones bien, 0 mal`, con `/android-stub.json` y `/android-stub-34.jar` en 200, el jar servido de 2916833 B con sha `e2ddfb55…`, `apksigner v1/v2/v3`, 0 peticiones fuera del origen y `verificar-publicacion.sh` en `e80031c3…`; CDP con perfil limpio sin errores ni 4xx. Sin gate ni push | [54-j5-publicacion-stub.md](evidencia/54-j5-publicacion-stub.md) |
| §454 | Organización de módulos medida por CDP el 2026-11-29: el tirador sur del panel inferior estaba tapado por `#hotswap-ayuda`, el tirador oeste movía la arista de enfrente (right 308→248), el asa sacaba el explorador del viewport (bottom 808 en 800) y `max-height` recortaba la altura a 272 px. Corregido con `z-index:1` en `.modulo-tiradores`, `left`/`top` acumulativos en el tirador, recorte del arrastre, `max-height` en línea y persistencia versionada de solo los campos cambiados; quinto defecto (340×240 al soltar sin redimensionar) cerrado con `tieneGeometriaGuardada()`. Sonda 7/7, `prueba.js` en orden, flotante 71/71, navegador en orden; sin gate, e2e ni publicación | [55-organizacion-modulos.md](evidencia/55-organizacion-modulos.md) |
| §455 | Segunda pasada de la misma zona: diez decisiones mal tomadas o configuración muerta, corregidas. Los módulos nacían en z 40 (z-index 80, banda de diálogos) y el primer clic los bajaba a 19; `anchoPref`/`altoPref` del registro se ignoraban; `height` y `max-height` del panel se contradecían; `#marco-previa` repetía ocho tiradores genéricos bajo los de ARIA; `siguienteZFlotante` y `claves`/`esperarCaja` eran código/config muertos; el modo `en-vez` estaba documentado y persistido sin control; `data-modo` se escribía en cinco módulos pero CSS solo lo implementa en tres; el asa dejaba tres listeners vivos; las capas flotantes escribían dos series de claves frente a una de los módulos. Corregido con CDP 7/7, `prueba.js`/flotante/navegador en orden; sin gate, e2e ni publicación | [56-configuracion-modulos.md](evidencia/56-configuracion-modulos.md) |
| §456 | Separador y secciones del emulador: un solo filtro de nivel para cuatro consolas, `aria-controls` apuntando a dos niveles distintos, preferencia `arriba` escrita sin alto propio y valores ARIA repetidos en el HTML que el JS recalcula. Corregido con cuatro claves de filtro y `grupoDeFiltro`, seis pestañas que controlan su sección exterior con `aria-labelledby`, borrado de `alto`/`arriba` sin alto propio y retirada de los valores dinámicos del HTML. Sonda CDP: 1 de 4 chips ERROR pulsado, 4 claves, `arriba:null`, 6/6 ARIA; `prueba.js`/flotante/navegador en orden; sin gate, e2e ni publicación | [57-separador-y-secciones.md](evidencia/57-separador-y-secciones.md) |
| §457 | Fase H de paridad: el clic del Gestor caía en `id/list:0` porque el hit-test no restaba los 38 px que el pintor baja por la banda del sistema; corregido publicando `__bajada`/`__modeloPintado` y usando la geometría pintada, con sonda 5/5 y `--escribir 0x7f030002/hola`. Las tres etiquetas de la portada Compose de F-Droid se partían en dos líneas (67,2 px en 38 dp); `ancho:wrap_content` en esos tres nodos medidos las deja en una línea, verificado con `sonda-compose-g.mjs` y 9 focales Go PASS. NewPipe pasa de 4861 a 5453 pasos al devolver 0 en `String.hashCode` nulo; Termux y ApkShare sin error, Libre Memory Game frontera nativa. Cierre de los criterios 2-3: siete etiquetas de iconos declaradas frontera (el cell no las publica) y tres destinos de la barra Compose pulsables con `Function0` real (`0xfd000001..3`, `error=""`, 22 nodos). NewPipe canonicaliza `Object.AZ`→toString y pasa a 5457 pasos; cinco apps de ejemplo sin error y captura real de `notas` en el cell. Menú abierto del Gestor capturado en el cell tras lanzar con `android.intent.action.MAIN` (el crash era `getAction()` nulo); el pintor pasó de cajas grises en mayúsculas a panel continuo, minúsculas, derecha y una línea. Las cinco apps de ejemplo del banco tienen captura real (lienzo, notas, chatbt, tareas, cronometro) frente a su lienzo; diferencia común: el modelo no publica la barra de título del tema. NewPipe cierra el error de `performRestore` con `Enum.compareTo` por ordinales y el reset de `isRestored` desde el controlador; queda un corte en `Iterator.hasNext`. Suite Go `ok 305.672s`; sin gate, e2e ni publicación | [58-paridad-compose-y-gestor.md](evidencia/58-paridad-compose-y-gestor.md) |
| §458 | Tema y color de las cinco apps de ejemplo medidos el 2026-11-29 en las capturas reales del cell (960×640 a 240 dpi) con Pillow/`Counter`: fondo `#1a1b20` a 117 px = 78 dp en lienzo, notas, tareas y cronometro, `#0a0b0d` a 83 px = 55 dp en chatbt, tinta del título `(225,225,226)` = `#e1e1e2` en las cuatro de fondo claro. Revoca la frontera de `58-paridad-compose-y-gestor.md:193-197`: la cabecera se sintetiza con la altura y el color medidos, en la pasada única y en las tres salidas de la sesión viva; el título sigue viniendo del `android:label` del manifiesto. Corrige la cita `§457.7` y la tinta `#e1e2e9` de `preview.go`. Tres golden byte a byte en verde; sin gate, e2e ni publicación | [59-tema-barras-ejemplo.md](evidencia/59-tema-barras-ejemplo.md) |
| §459 | Geometría isotrópica bloqueada en el cell: ni `wm size`/`wm density` sobre el display virtual 6 ni la política `windowed` logran 360×640/160 dpi; la anisotropía de §444 sigue siendo aproximación necesaria | [60-geometria-isotropica-bloqueo.md](evidencia/60-geometria-isotropica-bloqueo.md) |
| §460 | NewPipe sobre `cb95f313…`: `dispatchOnContextAvailable` no existe como `method_id` en el dex (R8 lo inlinó) y el registro de tres `OnContextAvailableListener` en un `ContextAwareHelper` nunca se dispara; servicios genéricos de contexto, colecciones y `Resources` en copia temporal llevan de 5713 a 6137, 6455 y 6462 pasos; `error==''` no alcanzable, frontera declarada en `Fragment`/`Lifecycle`/`ViewModel` (6137 pasos), resto como aproximaciones declaradas; sin gate, e2e ni publicación | [61-frontera-newpipe-contextavailable.md](evidencia/61-frontera-newpipe-contextavailable.md) |
| §461 | F0 del plan `.so`: coste de `io.Copy(sha256.New(), …)` sobre 69.790.576 B medido en nativo (0,060–0,077 s) y en wasm (0,684–0,834 s sostenido, 5,06 s en la primera ejecución), con 208 B/op y 3 allocs/op en ambos. Dos ABI no caben en 1 s en wasm (1,37–1,67 s); la vía es no hashear `.so` grandes dentro de wasm. Benchmark temporal en `previewfirma_test.go`, sin commitear en el submódulo; sin gate, e2e, publicación ni push | [62-hash-nativo-coste.md](evidencia/62-hash-nativo-coste.md) |
| §462 | Reauditoría del corte de 6137 de NewPipe en copia temporal con instrumentación en `previewinterprete.go:6458`: el símbolo ausente es `Collection.removeAll` (`owner=Ljava/util/Collection;`, `proto=(Ljava/util/Collection;)Z`, receptor nulo), invocado desde `FragmentManagerImpl.execPendingActions`; no es ofuscación, la tabla `parchesInvocacion` no se extiende. El servicio de colecciones lo resuelve (6455, corte en `Resources.getResourceName`) y con los tres servicios 6462 con NPE de `MainActivity.onCreate`; `error==''` no alcanzable, se mantiene la frontera de §460 corrigiendo su etiqueta: el corte inmediato es de colecciones, no un `method_id` Fragment; tests focales en `zz_auditoria_test.go`; sin gate, e2e ni publicación | [63-recorte-newpipe-collection-removeall.md](evidencia/63-recorte-newpipe-collection-removeall.md) |
| §463 | F0 de geometría del menú del Gestor en el cell vivo: `create-device fase-h-f0` → 6, `create-display 6` → 7, SF `11529215048842541667`; `am start -a android.intent.action.MAIN --display 7` y `input -d 7 tap 912 108` abren el menú; el PNG de 960×640 es idéntico en píxeles al de §58. Medido: primer `#5f5f5f` en y=200 a x=742, panel hasta x=959, `#3c3c3c` en x=500 a y=48..89 y 131..133, `#2c2c2c` a y=134..615; con umbral 60, `filas con tinta: 156 412` y `min x por banda` 771/779/764/798/758 (`777` no se reproduce, sí `764` y `798`). Conversión a dp y canvas con X=3,3803, Y=1,2598 y scala 0,789 como aproximación heredada de §444/§459; sin gate, e2e, publicación ni push | [64-geometria-menu-f0.md](evidencia/64-geometria-menu-f0.md) |
| §464 | Intento fallido y revertido de igualar el fondo del cell cambiando `TEMA_APARATO.fondo` (`vista-previa.js:28`) de `#ffffff` a `#ededf6`: las ocho cifras de `metricas.py` quedan idénticas antes y después (lienzo 0.2423, notas 0.787, chatbt 0.4767, tareas 0.7731, cronometro 0.8336, menú pantalla 0.7348, menú 0.5765, título 0.3903; ninguna subió) y `prueba.js` da `PRUEBA FALLA: 16 problemas` (salida 1) porque `temaEfectivo`, `colorCampoDe` y `temaDelModelo` leen ese valor y `prueba.js:1906-1907,1944,1992` exigen `#ffffff`; revertido sin commit, `prueba: todo en orden` y tres golden Go PASS (`ok … 0.042-0.043s`); `git status` limpio, gitlink y pin intactos. Vía siguiente: localizar el pintor/valor que alimenta `metricas.py` antes de repetir la medición; sin gate, e2e, publicación ni push | [65-intento-fondo-cell-revertido.md](evidencia/65-intento-fondo-cell-revertido.md) |
| §465 | Cabecera del Gestor con `textSize` medido de ART: hook fail-closed `ajustaCabeceraGestor` (`vista-previa.js:1082-1127`) guardado por paquete `com.martinmimigames.simplefileexplorer`, actividad `.MainActivity` y rect `id/header {0,0,360,68}`; reescribe `alto 86`, `atras {0,0,33,86}`, `menu {327,0,33,86}`, `titulo {x33,ancho294}` con `tamTexto="11.25dp"` y `filtro {33,42,294,41}` con `"9dp"`, y baja +18 los rects posteriores. Cell vivo (display 7): `header 0,0-960,86`, `back 0,0-84,86`, `menu 877,0-960,86`, `title 84,0-877,39` con `20sp`, `EditText 87,42-874,83`, tema `app_theme.default` → `16sp`, `960x640 240dpi`. Conversión X `960/284*284/360=2.6667` → `11.25dp`/`9dp`; la de Y (30.18/24.15) se probó y dio peor SSIM 0.6454. `DX=70 node …/render-x.mjs` + `metricas.py`: título 0.3903→0.7668, pantalla 0.7348→0.7959, menú 0.5765→0.5885, crop pagina 0.9097; cinco apps sin bajada (lienzo 0.2423, notas 0.787, chatbt 0.4767, tareas 0.7731, cronometro 0.8336). `node --check` + `prueba: todo en orden` y tres golden Go PASS (`ok … 0.044s`). Commits `studio 72ffa49…` y padre `d76e86b…`; pin `f8a44768…`, gitlink `72ffa49…`, `ahead 22`; sin gate, e2e ni push | [66-cabecera-gestor-textsize.md](evidencia/66-cabecera-gestor-textsize.md) |
| §466 | Paridad de F-Droid en pantalla completa contra el cell: SSIM 0,7952, 13,48 % de píxeles sucios (umbral 32) y MAE 21,76; franjas título 0,9493, lista 0,7088 e inferior 0,8881; veredicto «frontera» en la lista de apps | [67-paridad-fdroid.md](evidencia/67-paridad-fdroid.md) |
| §467 | Refutación de la vía de `mActive` en NewPipe en copia temporal: sembrar un fragmento real del dex antes de `execPendingActions` no reabre la frontera de §462 (`frontera_reabierta: no`); el campo `mActive` existe y es un `HashMap` vacío, no nulo, y la línea base y la siembra dan el mismo corte en `Collection.removeAll` (6137 → 6145 pasos, 25 avisos); `NP_VALORES=1` no movió la medición y sus tres sondas no imprimieron, causa incierta | [68-mactive-newpipe-refutado.md](evidencia/68-mactive-newpipe-refutado.md) |
| §468 | Regresión y reparación de la tinta de botones sin color declarado en Termux: `studio/53b9456` cambió `#30323a` sobre `#d6d7d7` por `#ffffff` sobre gris claro; parche en `aparienciaDe` (`vista-previa.js:645-650`) que elige `TEMA_APARATO.texto` cuando `boton && !fondo`; franja y=25..83 `blanco=96 gris=1890 oscuro=18370`, `node medir.mjs` `viejo=#30323a nuevo53=#ffffff actual=#ffffff`; `prueba: todo en orden` (24 reglas, 9/9), tres golden Go PASS, métricas sin bajada; segundo defecto del `alto: 0` medido y no implementado | [69-regresion-termux-tinta.md](evidencia/69-regresion-termux-tinta.md) |
| §469 | Diálogos publicados por el intérprete pintados en la vista previa: `vista-previa.js` no leía `ejecucion.dialogos` y CDP daba `pixelesIguales:true`; `dialogoDeModelo()` copia título/mensaje/botones del último diálogo, `modeloConEjecucion()` publica `dialogoVista` sin mutar y `pintarDialogo()` centra el rect y pinta los textos del modelo; falsación CDP `pixelesIguales:false`, 140949 píxeles y 563796 bytes cambiados, `textoConDialogo:true`; `prueba: todo en orden` (24 reglas, 9/9) y ocho cifras sin bajada; ApkShare sigue sin diálogo (`ListView.getAdapter()` no modelado) | [70-dialogos-pintados.md](evidencia/70-dialogos-pintados.md) |
| §470 | Altura de fila del menú del Gestor a 60 dp: el `+18` de `bajar` era correcto (primera fila ART y=134 frente a pintada 135, menos 48 px de barra de estado); lo que faltaba era alto de fila, 48 dp en el pintor frente a 59,20 dp en ART (`numpy.polyfit` sobre cinco centros de tinta, umbral 60). Diff en `vista-previa.js` tras el bucle `bajar`, dentro de `ajustaCabeceraGestor`: `:1124` comentario, `:1141` `id/menu_list` → `{y:90,alto:300}`, `:1148` cinco ítems → `{y:90+60*i,alto:60}`, con **incertidumbre abierta** (repetir con umbral 40). Métricas menú 0.5885→0.7023, pantalla 0.7959→0.807, título 0.7668→0.7671, `sucio` 0.316→0.1275 y MAE 24.76→12.73; cinco apps sin bajada. Hit-test 120/180/240/300/360 → `menu_toggle_theme`/`menu_toggle_hidden`/`menu_sorter`/`menu_create_new_directory`/`menu_quick_switch`; verificación en orden y tres golden PASS; auditoría sin hallazgos; sin gate, e2e, publicación ni push | [71-menu-altura-fila-60dp.md](evidencia/71-menu-altura-fila-60dp.md) |
| §471 | Piso de altura anclado de los botones de Termux: los 37 avisos de consola eran ruido (quitar 14 no movió un solo rect); la causa era `alto=0`/`alto=1` (`new_session` crudo `{x:123,y:0,ancho:120,alto:0}` → escalado `{x:328,y:0,ancho:320,alto:1}`) y el piso centrado de `modeloConMinimos` (`y=-20`). `anclarPisoBoton` (`vista-previa.js:1520-1539`, invocada en `:1628-1634` dentro de `rectsEscalados`, antes de escalar) ancla `y` con 40 dp solo para botones; `prueba.js` y el contrato página↔Go intactos. Sonda: crudo `y=0,alto=1`, mínimos `y=-20,alto=40`, `HEAD` `y=0,alto=40`; tres golden PASS y ocho SSIM sin bajada, con la salvedad de `metricas.py`. Evidencia corregida: la pristine no era `vista-previa.mine.js`, SHA-256 `666d1778…` | [72-piso-botones-termux.md](evidencia/72-piso-botones-termux.md) |
| §472 | Texto tecleado en el EditText del filtro conservado y repintado: el intérprete ya publicaba `textoDinamico` (`preview --escribir 0x7f030002/hola`, pasos 1440), el fallo era de la pestaña (`escribirAhora()` sin `await` y `modeloDelEmulador()` borrando el texto, más una captura `TextView.setText` vieja reaplicada); oráculo real: «hola» y lista vacía al teclear, «hola» y menú de desbordamiento con Enter, sin `onEditorAction`. Diff en `previa-panel.js` (`:4344`, `:4353`, `:4436`, `:4443`, `:4791`, `:4802`, `:4810-4825`), con `prueba.js:2797` intacto; falsación CDP con wasm real `VEREDICTO PASS textoDinamico=hola fillText_hola=2`; ocho SSIM sin bajada, tres golden PASS y deuda intermitente en `abrirApkSoltada` | [73-texto-edittext-filtro.md](evidencia/73-texto-edittext-filtro.md) |
| §473 | `getAdapter` genérico y aviso de nativos no ejecutados: `previewinterprete.go:9898-9905` devuelve el objeto real del dex para `ListView`/`AdapterView` sin adaptador declarado (antes aviso de `getAdapter` y `onItemClick` nulo, sin diálogo); `preview.go:2964-2994` publica una sola vez la cadena `nativos-no-ejecutados` sin abrir los `.so`. Seis tests `--- PASS`, suite `ok … 238.065s` con `APK_FDROID`, ocho SSIM sin bajada, contrato página↔Go con puertos 8851/9421 y ApkShare sin aviso de `getAdapter`; tres incertidumbres no afirmadas | [74-getadapter-y-aviso-nativos.md](evidencia/74-getadapter-y-aviso-nativos.md) |
| §474 | Oráculo de diff visual versionado en `tools/metricas-visual.py` desde `~/.cache/apkc-web/fase-h/menu-diff/metricas.py`: rutas por `argv`/entorno (`APKC_METRICAS_DIR`/`APKC_METRICAS_SALIDA`), bloque F-Droid sobre `fdroid-real.png` frente a `fdroid-emu-960.png` en cuatro regiones que escribe `metricas-fdroid.json`. SHA vigente del oráculo `f13d8146…` (procedencia `2758e4fc…`); insumos congelados `fdroid-real.png` `13de1665…` y `fdroid-vivo.xml` `d68a8056…`, XML de 77 nodos de `org.fdroid.fdroid` volcado en display 7; `metricas-fdroid.json` `734a614e…` antes y tras la ejecución, byte a byte idéntico. Factores `3,3803`/`1,2598` como aproximación heredada de §463. Sin gate, `e2e.sh`, publicación ni push | [75-oraculo-visual-versionado.md](evidencia/75-oraculo-visual-versionado.md) |
| §475 | Frontera de las etiquetas del carrusel de F-Droid: cuatro intentos revertidos sin commits. Fuente medida con `uiautomator dump --compressed` (display 7, 77 nodos de `org.fdroid.fdroid`): siete etiquetas en y ART 344..386, iconos `[x,223][x+115,386]` con x=23/161/299/437/575/713/851, ausentes en `pm list packages -3` (24 paquetes), con anchos naturales de 58,53/44,69/133,22/104,91/49,59/115,06/147,00 dp frente a 10,75 dp de holgura, escala 0,7889 y `partirTextoEnLineas` que rompe por caracteres. `wrap_content` 0,6664, anchos fijos 0,6932 con tinta fragmentada, capa `fillText` en bordes 0,6716 y en centros 0,6720, todos frente a 0,7088 de partida; verificación verde en los dos últimos (CDP con una `fillText` por cadena y `maxWidth=null`, suite `ok … 208.413s`, `node prueba.js`, launcher en orden, golden y ocho cifras sin bajada). Frontera: no acercar la lista sin inventar el índice o romper la geometría; vía siguiente, alimentarla desde un índice F-Droid real dentro del modelo, sin conexión | [76-frontera-etiquetas-fdroid.md](evidencia/76-frontera-etiquetas-fdroid.md) |

| §476 | El preview publica `dexCargados` en orden numérico y Studio muestra el total y los nombres en Registro; prueba focal con `classes.dex`, `classes2.dex`, `classes10.dex`, `node prueba.js` y Chromium con `264 comprobaciones bien, 0 mal` | [77-dex-cargados.md](evidencia/77-dex-cargados.md) |
| §477 | Studio muestra cada `.so` del inventario con ruta, ABI y tamaño del directorio ZIP, y la marca “nativa no ejecutada”; `node prueba.js` y Chromium con `264 comprobaciones bien, 0 mal` | [78-nativas-registro.md](evidencia/78-nativas-registro.md) |
| §478 | `ejecucion.cortes` distingue límite de pasos, tareas del reloj y navegación; Studio muestra el motivo y el contexto, y el límite de pasos deja de contar el intento 256001; Chromium `265 comprobaciones bien, 0 mal` | [79-causa-corte-estructurada.md](evidencia/79-causa-corte-estructurada.md) |
| §479 | El fallback de API sin stub conserva actividad, caller y firma destino en `ejecucion.diagnosticos`; Studio agrupa callers sin duplicar el aviso legacy; cortes y diagnósticos sobreviven a sesiones/instantáneas; Go focal y Chromium `265 comprobaciones bien, 0 mal` | [80-diagnosticos-api-tipado.md](evidencia/80-diagnosticos-api-tipado.md) |
| §480 | `System.loadLibrary` y `System.load` publican nombre y caller con estado `no_cargada`; Registro los relaciona con rutas y ABI por metadatos ZIP; snapshot/sesión conservan llamadas; Go focal, WASM y Chromium `265 comprobaciones bien, 0 mal` | [81-intentos-jni.md](evidencia/81-intentos-jni.md) |
| §481 | Los rechazos explícitos vía `rechaza` publican categoría `api-rechazada`, código, destino y caller; Studio los distingue de APIs sin stub; Go focal, WASM y Chromium `266 comprobaciones bien, 0 mal` | [82-rechazos-api-tipados.md](evidencia/82-rechazos-api-tipados.md) |
| §482 | `Throwable.getStackTrace`, `Class.getInterfaces` y `Class.getDeclaredMethods` tipan sus aproximaciones con código, destino y caller; Go focal, WASM y dos corridas Chromium `267 comprobaciones bien, 0 mal`; una corrida intermedia no reproducida marcó `264/3` | [83-apis-aproximadas-runtime.md](evidencia/83-apis-aproximadas-runtime.md) |
| §483 | `SavedStateRegistryController`, `LifecycleOwner`, `SavedStateRegistryOwner` y `Lifecycling` tipan sus aproximaciones con destino/caller; Go focal, WASM, node y Chromium `267 comprobaciones bien, 0 mal` | [84-lifecycle-aproximaciones-tipadas.md](evidencia/84-lifecycle-aproximaciones-tipadas.md) |
| §484 | ServiceLoader valida proveedores DEX y constructor antes de instanciar, aplica inicialización JVM y conserva `ServiceConfigurationError`/causa; snapshots, hot swap y límites del parser cubiertos. Suite Go filtrada, WASM, node y Chromium `267 comprobaciones bien, 0 mal` | [85-serviceloader-proveedores.md](evidencia/85-serviceloader-proveedores.md) |
| §485 | Studio emite una APK compañera opcional junto al AAB Go; DEX coincide y manifest/resources se derivan de las mismas entradas compiladas, la APK estable se conserva, se verifica la compañera y se abre en preview. Suite Go filtrada y Chromium `269 comprobaciones bien, 0 mal` | [86-aab-apk-companera.md](evidencia/86-aab-apk-companera.md) |
| §486 | Preview publica `contractVersion: 1`; Studio reconoce el JSON v1, conserva el formato histórico como v0 y rechaza una versión desconocida. Go focal, WASM, node y Chromium `269 comprobaciones bien, 0 mal` | [87-preview-contrato-versionado.md](evidencia/87-preview-contrato-versionado.md) |
| §487 | `RelativeLayout` resuelve `layout_alignParentBottom` restando padding del padre y margen del hijo; fixture sintético comprueba `y=607`, tests de geometría y build WASM correctos. No hay comparación con ART/captura real | [88-relative-align-parent-bottom.md](evidencia/88-relative-align-parent-bottom.md) |
| §488 | El preview publica el `<shape>` del item sin `state_*` de un selector XML; ignora items condicionados y conserva shapes de raíz. JSON sintético, control negativo, Go focal y WASM correctos. Sin captura ART | [89-selector-shape-default.md](evidencia/89-selector-shape-default.md) |
| §489 | Contrato preview v2 declara perfil 360×640 mdpi, locale y `nivelApi: null`; Studio conserva v0/v1, valida v2 y rechaza versiones futuras. Go focal, WASM y `node prueba.js` pasan. Sin Chromium/ART | [90-preview-configuracion-v2.md](evidencia/90-preview-configuracion-v2.md) |
| §490 | Los diagnósticos de API usan el owner del `method_id` en el DEX, aunque el stub se encuentre buscando desde la clase del receptor. La prueba reprodujo el origen erróneo, Go focal y WASM pasan | [91-diagnostico-owner-api.md](evidencia/91-diagnostico-owner-api.md) |
| §491 | Studio agrupa diagnósticos por texto de aviso en una pasada y busca cortes por `Set`; conserva categoría y callers distintos. Node prueba 24.576 entradas. Sin Chromium | [92-index-diagnosticos-panel.md](evidencia/92-index-diagnosticos-panel.md) |
| §492 | El inventario inspecciona hasta 64 bytes ELF y compara clase, endian, `ET_DYN` y máquina con la ABI de ruta; ZIP sintético valida estados y cuerpo corrupto después de la cabecera. Go focal, build WASM y Node pasan; no carga JNI | [93-cabecera-elf-abi.md](evidencia/93-cabecera-elf-abi.md) |
| §493 | Una `.so` C real: el parser obtiene `DT_NEEDED=libc.so.6`, `JNI_OnLoad` y `Java_org_example_Native_ping`, concordando con `readelf`/`nm`; lectura limitada a 1 MiB por archivo y 4 MiB por APK. Go, WASM y Node pasan | [94-elf-dependencias-simbolos.md](evidencia/94-elf-dependencias-simbolos.md) |
| §494 | `dlopen`/`dlsym` en Linux x86-64 cargan la biblioteca de §493; las llamadas devuelven la versión JNI y 42. Control del host, no ART/Bionic; ARM64 y Android siguen pendientes | [95-spike-dlopen-host.md](evidencia/95-spike-dlopen-host.md) |
| §495 | Benchmark de la `.so` real de 15 KB: 35.9–40.3 µs nativo, 132–240 µs WASM, 194 allocs y ~76 KB por análisis. Intento de instalar ART local detenido tras 9 min sin progreso ni paquetes | [96-benchmark-elf-native-wasm.md](evidencia/96-benchmark-elf-native-wasm.md) |
| §496 | APK creado y firmado con la `.so` C real; `verify` confirma v1–v4, preview publica ABI/DT_NEEDED/JNI_OnLoad/Java_* y el SHA extraído coincide con el original. No se instaló ni ejecutó en ART | [97-apk-real-con-lib-nativa.md](evidencia/97-apk-real-con-lib-nativa.md) |
| §497 | El mismo APK devuelve metadatos ELF idénticos en preview nativo y WASM por el shim Node; 91,39 ms para la operación completa. No se abrió Chromium ni se ejecutó bajo ART | [98-wasm-preview-apk-real-nativa.md](evidencia/98-wasm-preview-apk-real-nativa.md) |
| §498 | AAB externo validado por bundletool; universal y splits firmados seleccionan ABI/locale/densidad. El preview Go/WASM acepta su ARSC multi-paquete y conserva la biblioteca ELF; sin importación directa de AAB ni ART | [99-aab-externo-multipaq.md](evidencia/99-aab-externo-multipaq.md) |
| §499 | Un APK Compose real publica título y ocho filas `LazyColumn`; el botón incrementa `rememberSaveable`, y Navigation abre `details/7` con `itemId=7`, `Detalle 7` y `Volver`. Cuatro pruebas focales y builds nativo/WASM pasan; sin ART ni layout pixel-perfect | [100-compose-navigation-lazycolumn-apk-real.md](evidencia/100-compose-navigation-lazycolumn-apk-real.md) |
| §500 | Se restaura `pcActual` al salir de un método para mantener estable el callsite de `LazyColumn`; el compilador reconoce `@interface` y anotaciones abreviadas, y el intérprete devuelve `rank() default 2`; el APK real sigue la navegación con `Detalle 7` y `Volver` | [101-compose-callsite-anotaciones.md](evidencia/101-compose-callsite-anotaciones.md) |
| §501 | `Class.getSuperclass` y `getInterfaces` consultan `class_def` del DEX, incluidas interfaces y arrays; el APK real conserva las dos navegaciones y elimina ambos avisos de reflexión | [102-class-hierarchy-from-dex.md](evidencia/102-class-hierarchy-from-dex.md) |
| §502 | `Class.isAssignableFrom`, `Map.putAll`, lifecycle con `FragmentManager` sintético y utilidades `Float`/`Double`; la misma APK Compose termina con cero diagnósticos de API sin soporte | [103-compose-runtime-apis.md](evidencia/103-compose-runtime-apis.md) |
| §503 | DEX conserva signo y `value_arg`; AppCompat hereda estilos, usa `AttributeSet` y getters XML comunes, respeta defaults y temas de alias, y completa preview multidex de On Demand | [104-dex-signed-values-appcompat.md](evidencia/104-dex-signed-values-appcompat.md) |
| §504 | Watch avanza más allá del campo Fragment nulo; quedan una falla de doble finalización de coroutine y una pantalla sin representar. Compose Navigation y On Demand mantienen sus regresiones reales | [105-watch-runtime-y-regresion.md](evidencia/105-watch-runtime-y-regresion.md) |
| §505 | Atomic field updaters conservan tipo y dueño del field_id, y modelan operaciones de `int`/`long`; Compose y On Demand no regresan, pero Watch mantiene el mismo error de coroutine | [106-atomic-field-updaters-coroutines.md](evidencia/106-atomic-field-updaters-coroutines.md) |
| §506 | `Handler.post` y `postDelayed` informan aceptación al encolar; el executor conserva su retorno `void`. Watch mantiene el mismo error; Compose y On Demand no regresan | [107-handler-post-resultado.md](evidencia/107-handler-post-resultado.md) |
| §507 | Unicorn ejecuta un `.so` ARM64 real de Compose: `JNI_OnLoad` registra ocho natives y una función JNI procesa arrays con resultado comprobado; aún es un probe fuera del editor | [108-unicorn-arm64-jni-poc.md](evidencia/108-unicorn-arm64-jni-poc.md) |
| §508 | El CPU ARM64 y una ruta JNI Go pura ejecutan el mismo `.so` real en nativo y WASM; Studio aún no despacha métodos nativos | [109-go-arm64-jni-wasm.md](evidencia/109-go-arm64-jni-wasm.md) |
| §509 | Dalvik ejecuta un método Java `ACC_NATIVE`, carga la `.so` ARM64 con Go/WASM y vuelve con arrays `float` y resultado JNI comprobados | [110-go-arm64-dex-jni-integrado.md](evidencia/110-go-arm64-dex-jni-integrado.md) |
| §510 | El runtime JNI/ELF valida cargas malformadas e imports, acota/reutiliza memoria y su WASM pasa en Chromium real | [111-go-wasm-hardening-jni.md](evidencia/111-go-wasm-hardening-jni.md) |
| §511 | Una APK fixture con la DSO AndroidX real ejecuta `JNI_OnLoad` y devuelve `2`/`1.6` desde el worker Go/WASM de Chromium | [112-jni-go-wasm-chromium.md](evidencia/112-jni-go-wasm-chromium.md) |
| §512 | Una APK con ELF ARM64 sin `JNI_OnLoad` llama `Java_*`, devuelve `42` en Go nativo, Go/WASM y Chromium; los overloads usan el símbolo largo y las búsquedas JNI cachean la resolución | [113-jni-exported-symbol-fallback.md](evidencia/113-jni-exported-symbol-fallback.md) |
| §513 | Métodos JNI de instancia reciben `jobject`; referencias locales preservan identidad, alias de objetos y `float[]`, incluida la eliminación dentro del frame | [114-jni-instance-object-refs.md](evidencia/114-jni-instance-object-refs.md) |
| §514 | El linker Go carga la cadena `DT_NEEDED` empaquetada, reubica un símbolo entre dos DSO y lo ejecuta en APK/DEX/Chromium Go/WASM; la fixture imprime `42` | [115-jni-needed-transitive.md](evidencia/115-jni-needed-transitive.md) |
| §515 | La DSO ARM64 real Glide WebP ejecuta constructores y `JNI_OnLoad`, registra diez natives en un APK fixture y carga desde el worker Go/WASM de Chromium | [116-glide-webp-jni-real.md](evidencia/116-glide-webp-jni-real.md) |
| §516 | Glide WebP ARM64 real decodifica un `byte[]` en una Bitmap RGBA real; Go nativo y Go/WASM/Node producen los cuatro píxeles esperados | [117-glide-webp-real-decode.md](evidencia/117-glide-webp-real-decode.md) |
| §517 | La Bitmap WebP real llega por `setImageBitmap` al `ImageView` del preview; Go/WASM y Chromium publican sus píxeles | [118-glide-bitmap-imageview-preview.md](evidencia/118-glide-bitmap-imageview-preview.md) |
| §518 | JNI crea, mide y expone strings UTF-16/modified-UTF-8; una APK con `.so` ARM64 consulta `GetStringUTFLength` en Chromium/WASM | [119-jni-string-apis-go-wasm.md](evidencia/119-jni-string-apis-go-wasm.md) |
| §519 | JNI expone copias UTF-16 por `GetStringCritical` y extrae regiones UTF-16/modified-UTF-8 con límites validados | [120-jni-critical-y-regiones.md](evidencia/120-jni-critical-y-regiones.md) |
| §520 | JNI cachea IDs de campo y una APK con dos `.so` ARM64 lee y muta campos de instancia `int` y `long` en Go/WASM/Chromium | [121-jni-campos-instancia-int-long.md](evidencia/121-jni-campos-instancia-int-long.md) |
| §521 | JNI lee y escribe campos de objeto conservando identidad Dalvik; una APK con cuatro DSO devuelve ocho resultados en Chromium/WASM | [122-jni-campos-referencia-instancia.md](evidencia/122-jni-campos-referencia-instancia.md) |
| §522 | JNI lee y muta campos estáticos `int`/`long` desde DSO y DEX observa esos cambios en Chromium/WASM | [123-jni-campos-estaticos.md](evidencia/123-jni-campos-estaticos.md) |
| §523 | JNI obtiene la longitud y lee/escribe elementos de `Object[]` en campos DEX; identidad verificada en Go/WASM y Chromium | [124-jni-campos-arrays.md](evidencia/124-jni-campos-arrays.md) |
| §524 | `GetStaticFieldID` inicializa la clase DEX antes de que JNI lea el campo; `<clinit>` corre una vez en Go/WASM/Chromium | [125-jni-inicializacion-clase.md](evidencia/125-jni-inicializacion-clase.md) |
| §525 | JNI lee y escribe los seis tipos primitivos restantes de campos DEX, en slots de instancia y estáticos; APK/DSO confirma el wrap de `byte` en Chromium/WASM | [126-jni-campos-primitivos.md](evidencia/126-jni-campos-primitivos.md) |
| §526 | Una DSO ARM64 modifica `int[]` con `GetIntArrayElements`/`ReleaseIntArrayElements`; DEX lee el mismo elemento en Go/WASM/Chromium | [127-jni-int-arrays.md](evidencia/127-jni-int-arrays.md) |
| §527 | Una DSO ARM64 modifica `long[]` de más de 32 bits; DEX verifica el retorno y el arreglo en Go/WASM/Chromium | [128-jni-long-arrays.md](evidencia/128-jni-long-arrays.md) |
| §528 | JNI normaliza `boolean[]` por elementos, regiones y acceso crítico; DEX recupera la mutación de una DSO ARM64 | [129-jni-boolean-arrays.md](evidencia/129-jni-boolean-arrays.md) |
| §529 | JNI conserva `char[]` sin signo y `short[]` con signo entre una DSO ARM64 y DEX; la APK pasa en Go, WASM/Node y Chromium | [130-jni-char-short-arrays.md](evidencia/130-jni-char-short-arrays.md) |
| §530 | JNI crea, expone, modifica y vuelve a Dalvik un `double[]` por elementos, regiones y acceso crítico; la DSO cambia `4.0` a `2.0` en Go/WASM/Chromium | [131-jni-double-arrays.md](evidencia/131-jni-double-arrays.md) |
| §531 | JNI crea los arrays primitivos en la DSO y los devuelve al DEX con descriptor, signo y ancho preservados | [132-jni-primitivas-creadas-retornadas.md](evidencia/132-jni-primitivas-creadas-retornadas.md) |
| §532 | `NewObjectArray` crea y devuelve `String[]` con descriptor e identidad conservados en Go, WASM y Chromium | [133-jni-object-arrays-newobjectarray.md](evidencia/133-jni-object-arrays-newobjectarray.md) |
| §533 | JNI pasa argumentos `float`/`double` mezclados y devuelve el `double` calculado por una DSO | [134-jni-double-escalar.md](evidencia/134-jni-double-escalar.md) |
| §534 | Arrays JNI conservan la clase dinámica, validan superclases/interfaces y covarianza antes de mutar | [135-jni-arrays-asignabilidad-runtime.md](evidencia/135-jni-arrays-asignabilidad-runtime.md) |
| §535 | JNI conserva `ArrayStoreException` pendiente, la expone a la DSO y permite capturarla desde DEX | [136-jni-excepciones-pendientes-arraystore.md](evidencia/136-jni-excepciones-pendientes-arraystore.md) |
| §536 | DSO ARM64 invoca `CallVoidMethodA`/`CallIntMethodA` y recibe resultados de callbacks Java DEX | [137-jni-callbacks-java-desde-dso.md](evidencia/137-jni-callbacks-java-desde-dso.md) |
| §537 | `CallObjectMethodA` retorna un objeto DEX a través de una DSO y conserva identidad en la APK fixture | [138-jni-object-callbacks.md](evidencia/138-jni-object-callbacks.md) |
| §538 | `CallBooleanMethodA` devuelve `JNI_TRUE`/`JNI_FALSE` tras ejecutar una llamada de instancia DEX desde la DSO | [139-jni-boolean-callbacks.md](evidencia/139-jni-boolean-callbacks.md) |
| §539 | `CallLongMethodA` conserva el argumento y el retorno `jlong` de una DSO a través de DEX | [140-jni-long-callbacks.md](evidencia/140-jni-long-callbacks.md) |
| §540 | `CallDoubleMethodA` entrega el `double` DEX en `D0`, incluidos los bits `return-wide` | [141-jni-double-callbacks.md](evidencia/141-jni-double-callbacks.md) |
| §541 | `CallFloatMethodA` conserva en `S0` los bits IEEE-754 del retorno `float` DEX | [142-jni-float-callbacks.md](evidencia/142-jni-float-callbacks.md) |
| §542 | `CallByteMethodA`, `CallCharMethodA` y `CallShortMethodA` aplican signo y ancho JNI | [143-jni-byte-char-short-callbacks.md](evidencia/143-jni-byte-char-short-callbacks.md) |
| §543 | Una DSO ARM64 invoca `sumStatic(II)I` mediante `GetStaticMethodID` y `CallStaticIntMethodA` | [144-jni-static-int-callback.md](evidencia/144-jni-static-int-callback.md) |
| §544 | Las llamadas estáticas JNI `A` devuelven los nueve tipos primitivos de métodos DEX | [145-jni-static-primitive-callbacks.md](evidencia/145-jni-static-primitive-callbacks.md) |
| §545 | `CallStaticObjectMethodA` conserva la identidad del objeto DEX devuelto por una DSO | [146-jni-static-object-callbacks.md](evidencia/146-jni-static-object-callbacks.md) |
| §546 | Las llamadas estáticas JNI primitivas cubren `Method`, `MethodV` y `MethodA` | [147-jni-static-primitive-variadic.md](evidencia/147-jni-static-primitive-variadic.md) |
| §547 | Los callbacks DEX de objeto estático cubren `Method`, `MethodV` y `MethodA` | [148-jni-static-object-variadic.md](evidencia/148-jni-static-object-variadic.md) |
| §548 | Las llamadas JNI de objeto de instancia cubren `Method`, `MethodV` y `MethodA` | [149-jni-instance-object-variadic.md](evidencia/149-jni-instance-object-variadic.md) |
| §549 | Las nueve familias JNI primitivas de instancia cubren `Method`, `MethodV` y `MethodA` | [150-jni-instance-primitives-variadic.md](evidencia/150-jni-instance-primitives-variadic.md) |
| §550 | `NewObjectA` crea una instancia DEX y ejecuta su constructor desde una DSO ARM64 | [151-jni-new-object-a.md](evidencia/151-jni-new-object-a.md) |
| §551 | `NewObject`, `NewObjectV` y `NewObjectA` admiten tres convenciones de argumentos JNI | [152-jni-new-object-variadic.md](evidencia/152-jni-new-object-variadic.md) |
| §552 | El guest limita las llamadas JNI mientras una excepción está pendiente y mantiene las operaciones de recuperación | [153-jni-pending-exception-policy.md](evidencia/153-jni-pending-exception-policy.md) |
| §553 | Las llamadas JNI de objeto validan el tipo dinámico contra el descriptor de retorno | [154-jni-object-return-assignability.md](evidencia/154-jni-object-return-assignability.md) |
| §554 | `<clinit>` conserva la cadena `ExceptionInInitializerError` → `NoClassDefFoundError` por JNI, DEX y WASM | [155-jni-clinit-error-chain.md](evidencia/155-jni-clinit-error-chain.md) |
| §555 | Una DSO ARM64 llama `String.length()` por `GetMethodID` y `CallIntMethodA`, con longitud UTF-16 | [156-jni-string-method-callback.md](evidencia/156-jni-string-method-callback.md) |
| §556 | Una DSO ARM64 llama `String.charAt()` por `CallCharMethodA` y devuelve unidades UTF-16 | [157-jni-string-charat-callback.md](evidencia/157-jni-string-charat-callback.md) |
| §557 | Una DSO ARM64 llama `String.equals(Object)` por `CallBooleanMethodA`, incluyendo argumento `jstring` y null | [158-jni-string-equals-callback.md](evidencia/158-jni-string-equals-callback.md) |
| §558 | Una DSO ARM64 llama `String.startsWith(String)` por JNI; el stub compara prefijos UTF-16 y valida null | [159-jni-string-startswith-callback.md](evidencia/159-jni-string-startswith-callback.md) |
| §559 | Una DSO ARM64 llama `String.indexOf(String)` por `CallIntMethodA`; índices, emoji y `fromIndex` cuentan unidades UTF-16 | [160-jni-string-indexof-callback.md](evidencia/160-jni-string-indexof-callback.md) |
| §560 | Una DSO ARM64 devuelve el objeto de `String.substring(int)` por `CallObjectMethodA` y lo valida en DEX | [161-jni-string-substring-object-callback.md](evidencia/161-jni-string-substring-object-callback.md) |
| §561 | Una DSO ARM64 pasa un segundo `jstring` a `String.concat(String)` y devuelve el objeto por `CallObjectMethodA` | [162-jni-string-concat-callback.md](evidencia/162-jni-string-concat-callback.md) |
| §562 | Una DSO ARM64 compara `String` con `CallIntMethodA`; DEX valida orden lexicográfico UTF-16 | [163-jni-string-compareto-callback.md](evidencia/163-jni-string-compareto-callback.md) |
| §563 | Una DSO ARM64 llama `String.contains(CharSequence)` con `CallBooleanMethodA`; UTF-16, vacío y null | [164-jni-string-contains-callback.md](evidencia/164-jni-string-contains-callback.md) |
| §564 | Una DSO ARM64 llama `String.lastIndexOf(String)` con `CallIntMethodA`; emoji y extensión de archivo | [165-jni-string-lastindexof-callback.md](evidencia/165-jni-string-lastindexof-callback.md) |
| §565 | Una DSO ARM64 llama `String.endsWith(String)` con `CallBooleanMethodA`; compara sufijos UTF-16 | [166-jni-string-endswith-callback.md](evidencia/166-jni-string-endswith-callback.md) |
| §566 | Una DSO ARM64 llama `String.equalsIgnoreCase(String)` con `CallBooleanMethodA`; contrasta mapeos simples Unicode con Java 17 | [167-jni-string-equalsignorecase-callback.md](evidencia/167-jni-string-equalsignorecase-callback.md) |
| §567 | Una DSO ARM64 llama `String.regionMatches(boolean,int,String,int,int)` con cinco `jvalue` por `CallBooleanMethodA` | [168-jni-string-regionmatches-callback.md](evidencia/168-jni-string-regionmatches-callback.md) |
| §568 | AAB base-only: conversión Go/WASM y preview equivalente; rechazo explícito de bundles con módulos extra | [169-aab-base-go-wasm-preview.md](evidencia/169-aab-base-go-wasm-preview.md) |
| §569 | Go lee delivery, condiciones, fusing y tipo de módulos adicionales desde manifests protobuf de AAB | [170-aab-module-delivery-metadata.md](evidencia/170-aab-module-delivery-metadata.md) |
| §570 | Go/WASM calcula un plan de módulos AAB por SDK, solicitudes explícitas y dependencias; coincide con bundletool en Watch | [171-aab-module-selection-plan.md](evidencia/171-aab-module-selection-plan.md) |
| §571 | Tablas `resources.pb` de módulos AAB se fusionan en ARSC multipaquete; valores y configuraciones coinciden con bundletool en 1.998 recursos | [172-aab-resource-table-module-fusion.md](evidencia/172-aab-resource-table-module-fusion.md) |
| §572 | `aab-apk` fusiona features AAB seleccionadas en Go/WASM; incluye DEX, recursos y cinco ABI nativas | [173-aab-selected-modules-conversion.md](evidencia/173-aab-selected-modules-conversion.md) |
| §573 | La DSO real Glide WebP del AAB Watch ejecuta `JNI_OnLoad` y decodifica en una Activity fixture Go/WASM | [174-real-glide-webp-jni-preview.md](evidencia/174-real-glide-webp-jni-preview.md) |
| §574 | Studio permite seleccionar SDK y features AAB; Chromium importa base y feature on-demand `java` | [175-aab-profile-picker-studio.md](evidencia/175-aab-profile-picker-studio.md) |
| §575 | El inventario ELF reconoce `armeabi` legado y verifica las cinco ABI del AAB Watch | [176-legacy-armeabi-elf.md](evidencia/176-legacy-armeabi-elf.md) |
| §576 | Coroutines R8 y `Context.getMainExecutor` permiten que el `onCreate` Watch termine sin error | [177-watch-r8-coroutines.md](evidencia/177-watch-r8-coroutines.md) |
| §577 | Perfil configurable de features Android; habilitar la feature Samsung publica la pantalla de configuración Watch | [178-device-features-watch.md](evidencia/178-device-features-watch.md) |
| §578 | `invoke-static` inicializa su clase; la clase runtime de Activity sobrevive a `check-cast`; Glide DEX/DSO Watch ejecuta JNI y decodifica WebP en Chromium | [179-watch-glide-real-dex-invoke-static.md](evidencia/179-watch-glide-real-dex-invoke-static.md) |
| §579 | El Watch real entra por WallpaperService; se corrige `instance-of` transitivo, y la ruta Go/WASM/Chromium pasa 270/0 | [180-watchface-wallpaper-service-entry.md](evidencia/180-watchface-wallpaper-service-entry.md) |
| §580 | El AAB Watch abre su XML raw y corre 32 callbacks SAX DEX en el Engine; un frame termina con cero intentos JNI | [181-watchface-xml-sax-parser.md](evidencia/181-watchface-xml-sax-parser.md) |
| §581 | El guest ARM64 carga la DSO AndroidX real sin section headers y devuelve el golden JNI en Go, WASM/Node y Chromium | [182-elf-sectionless-androidx.md](evidencia/182-elf-sectionless-androidx.md) |
| §582 | El guest carga la DSO JNI ARM64 real de Termux, resuelve stderr y ejecuta close, winsize e IUTF8 en PTY virtual Go | [183-termux-bionic-stdio-jni.md](evidencia/183-termux-bionic-stdio-jni.md) |
| §583 | La PTY Go virtual mueve bytes entre extremos maestro/esclavo con colas limitadas y read/write Bionic; JNI Termux comparte sus ajustes de terminal | [184-termux-virtual-pty-streams.md](evidencia/184-termux-virtual-pty-streams.md) |
| §584 | La APK Termux real carga su DSO desde el inicializador DEX y `waitFor` cruza JNI/ARM64/Bionic hasta un hijo virtual ya terminado | [185-termux-real-dex-jni-waitpid.md](evidencia/185-termux-real-dex-jni-waitpid.md) |
| §585 | La APK Termux real llama `createSubprocess`; el shell virtual Go devuelve salida por PTY y DEX espera y cierra ese proceso | [186-termux-virtual-create-subprocess.md](evidencia/186-termux-virtual-create-subprocess.md) |
| §586 | El DEX/DSO real de Termux mantiene un shell `sh -l` vivo; entrada PTY ejecuta comandos, `exit 7` y `waitFor` recoge el estado | [187-termux-interactive-pty-session.md](evidencia/187-termux-interactive-pty-session.md) |
| §587 | `preview --sesion` acepta bytes PTY por FD/PID y conserva una transcripción acotada y serializable | [188-termux-preview-session-pty-transport.md](evidencia/188-termux-preview-session-pty-transport.md) |
| §588 | El perfil Android 15 arm64 y los procesos Go modelados permiten llegar al bind real de Termux; `onServiceConnected` deja como próximo bloqueo `Unsafe.getUnsafe` ausente | [189-termux-activity-service-runtime.md](evidencia/189-termux-activity-service-runtime.md) |
| §589 | La APK Termux real supera HiddenApiBypass, llega al script bootstrap por shebang y queda detenida en una redirección Bash no implementada; el proceso Go usa solo la ROM invitada | [190-termux-bootstrap-shell-runtime.md](evidencia/190-termux-bootstrap-shell-runtime.md) |
| §590 | Studio muestra sesiones PTY y permite enviar texto identificado por FD/PID en sus dos superficies; las pruebas no conectan una PTY Termux real al navegador | [191-studio-terminal-pty.md](evidencia/191-studio-terminal-pty.md) |
| §591 | Termux ejecuta `nano.postinst` bajo Go, busca `update-alternatives` solo en la ROM y se detiene con 126 ante el ELF ARM64 sin backend | [192-termux-rom-path-elf-frontier.md](evidencia/192-termux-rom-path-elf-frontier.md) |
| §592 | El loader Go aplica entradas RELR dinámicas directas y bitmap en un ELF ET_DYN sintético acotado; RELA AndroidX/Termux sigue pasando en Go/WASM | [193-elf-relr-go.md](evidencia/193-elf-relr-go.md) |
| §593 | La APK Termux real completa su segunda etapa con `update-alternatives`, `mkdir`, `rm` y `cp` Go acotados; conserva `usr` y copia el DSO preload, sin ejecutar ELF | [194-termux-second-stage-go-applets.md](evidencia/194-termux-second-stage-go-applets.md) |
| §594 | El ejecutable Termux `update-alternatives` es PIE AArch64 `ET_DYN` con `/system/bin/linker64`, libc y 84 relocaciones RELA | [195-termux-update-alternatives-elf.md](evidencia/195-termux-update-alternatives-elf.md) |
| §595 | Runner Go/WASM ejecuta un PIE ARM64 sintético con pila `argv/envp/auxv` y syscalls `write`/`exit`; rechaza el linker64 real | [196-elf-static-pie-process-go.md](evidencia/196-elf-static-pie-process-go.md) |
| §596 | `LoadAt` reubica el PIE real `update-alternatives` con 20 `RELATIVE`, 4 `GLOB_DAT` y 60 `JUMP_SLOT` contra direcciones guest inertes | [197-termux-pie-real-relocations-go.md](evidencia/197-termux-pie-real-relocations-go.md) |
| §597 | El loader valida `DT_VERSYM`/`DT_VERNEED`/`DT_VERDEF` y conserva exports versionados; los 64 imports Termux requieren `LIBC` de `libc.so` | [198-termux-symbol-version-go.md](evidencia/198-termux-symbol-version-go.md) |
| §598 | Se carga libc Bionic ARM64 real y el CPU Go ejecuta `strlen`, `strcmp` y `strcpy` en código del `.so` | [199-termux-bionic-string-functions-go.md](evidencia/199-termux-bionic-string-functions-go.md) |
| §599 | Las 64 imports del PIE `update-alternatives` se ligan por versión contra exports de `libc.so` Bionic real | [200-termux-bionic-export-linker-go.md](evidencia/200-termux-bionic-export-linker-go.md) |
| §600 | La CPU Go ejecuta `memcpy`, `memmove`, `memset` y `memcmp` del `.so` Bionic real sobre memoria guest | [201-termux-bionic-memory-functions-go.md](evidencia/201-termux-bionic-memory-functions-go.md) |
| §601 | El linker Go ejecuta `update-alternatives --help` ARM64 real de Termux hasta salir 0, enlazado con libc Bionic y TLS mínimo | [202-termux-process-entry-go.md](evidencia/202-termux-process-entry-go.md) |
| §602 | El runner dinámico abre y lee archivos de la VFS guest, consulta `fstat`/`newfstatat` y conserva límites separados para shell y proceso | [203-termux-process-vfs-go.md](evidencia/203-termux-process-vfs-go.md) |
| §603 | El runner dinámico crea y modifica archivos de la ROM invitada con capacidades de escritura opcionales | [204-termux-process-vfs-write-go.md](evidencia/204-termux-process-vfs-write-go.md) |
| §604 | El PIE ARM64 real Termux completa `update-alternatives --install` y deja estado, log y enlaces en la VFS de prueba | [205-termux-process-install-go.md](evidencia/205-termux-process-install-go.md) |
| §605 | `Runtime.exec`, `ProcessBuilder.start` y Bash despachan el PIE Termux real al enlazador ARM64; `--install` persiste en la ROM guest | [206-termux-process-runtime-exec-go.md](evidencia/206-termux-process-runtime-exec-go.md) |
| §606 | La PTY de `createSubprocess` real de Termux ejecuta el PIE `update-alternatives`, muestra su salida y persiste `--install` en la misma ROM | [207-termux-process-pty-elf-go.md](evidencia/207-termux-process-pty-elf-go.md) |
| §607 | El linker Go resuelve Bionic desde un perfil de sistema API/ABI en memoria sin guardar `libc.so` en la ROM de Termux | [208-android-system-profile-go.md](evidencia/208-android-system-profile-go.md) |
| §608 | Studio importa un perfil Android ZIP por OPFS y el preview Go/WASM usa el nivel API declarado | [209-android-system-profile-preview-go-wasm.md](evidencia/209-android-system-profile-preview-go-wasm.md) |
| §609 | Chromium abre la APK real de Termux con perfil API 26 y Go/WASM carga su DSO ARM64 de bootstrap | [210-termux-apk-bionic-dso-chromium.md](evidencia/210-termux-apk-bionic-dso-chromium.md) |
| §610 | El segundo stage de Termux termina con `update-alternatives`, `mkdir`, `rm` y `cp` ARM64 ejecutados en Go/WASM; `mmap` reserva 4 GiB con páginas residentes diferidas | [211-termux-coreutils-elf-go-wasm.md](evidencia/211-termux-coreutils-elf-go-wasm.md) |
| §611 | `pselect6` suspende y reanuda un ELF; Termux inicia el servicio, crea sesión y alcanza el prompt con `login` 0 en Go y WASM/Node; `Runtime.exec` ejecuta el PIE real | [212-termux-pselect6-resume.md](evidencia/212-termux-pselect6-resume.md) |
| §612 | La PTY de Termux recibe input en Go/WASM, pero Bionic aborta Bash en `je_free`; señales, `gettid` y sockets Unix quedan modelados de forma acotada | [213-termux-pty-bionic-heap-abort.md](evidencia/213-termux-pty-bionic-heap-abort.md) |
| §613 | `AT_RANDOM` está en la pila inicial; `DT_INIT_ARRAY` de libc se mide con KAB/SP Linux; `free` de 1 MiB falla en `arena_run_heap_remove` | [214-termux-bionic-allocator-startup.md](evidencia/214-termux-bionic-allocator-startup.md) |
| §614 | `TLS_SLOT_STACK_GUARD` coincide con la primera palabra de `AT_RANDOM`; Termux aún aborta en `free` tras el eco PTY | [215-bionic-tls-stack-guard.md](evidencia/215-bionic-tls-stack-guard.md) |
| §615 | La tabla TLS API 26 comparte `pthread_internal_t`, el KAB sale de la pila Linux, `set_tid_address` limpia el TID al salir, `clone` da TID propio y Bionic `pthread_self()` devuelve el hilo esperado; Termux aún aborta en `free` | [216-bionic-pthread-internal-main-thread.md](evidencia/216-bionic-pthread-internal-main-thread.md) |
| §616 | `RunLinkedProcess` ejecuta `DT_PREINIT_ARRAY` y constructores en orden; `libdl` resuelve la lista ELF precargada, y el PIE Termux termina `--help`/`--install` en nativo y WASM | [217-termux-bionic-process-init-libdl.md](evidencia/217-termux-bionic-process-init-libdl.md) |
| §617 | El runner deja el `DT_INIT_ARRAY` principal al CRT `__libc_init` de Bionic; el PIE Termux y las suites nativa/WASM siguen pasando | [218-bionic-main-init-array-handoff.md](evidencia/218-bionic-main-init-array-handoff.md) |
| §618 | `statfs`/`fstatfs` y nombres de sockets Unix permiten que Termux alcance `TerminalSession`; Bash sigue abortando en `free` en nativo y WASM | [219-termux-statfs-sockname.md](evidencia/219-termux-statfs-sockname.md) |
| §619 | Bionic API 26 recibe la pila alternativa, `sigaltstack` y limpieza inicial del TID; Termux continúa abortando en el allocator | [220-bionic-sigaltstack-main-thread.md](evidencia/220-bionic-sigaltstack-main-thread.md) |
| §620 | Termux Bash recibe `malloc(6)` en `0x72c27870`, pero la entrada jemalloc de su página sigue en cero al entrar en `free`; AOSP confirma el bit de asignación esperado, sin causa probada | [221-termux-bionic-jemalloc-mapbits.md](evidencia/221-termux-bionic-jemalloc-mapbits.md) |
| §621 | Se corrige el TPIDR_EL0 de Bionic API 26 de `pthread_internal_t+0xa8` a `+0x98`; la prueba de Termux sigue abortando en `free`, sin relación causal probada con el mapbit | [222-termux-bionic-tls-slot-offset.md](evidencia/222-termux-bionic-tls-slot-offset.md) |
| §622 | `malloc(6)` obtiene `0x72c27870` del tcache; el refill calcula página `0x27`, pero la traza registra stores de mapbits solo para páginas 13–15; la entrada de la página 39 queda en cero | [223-termux-bionic-tcache-origin.md](evidencia/223-termux-bionic-tcache-origin.md) |
| §623 | MNEG omitía la negación con XZR/WZR y desplazaba metadata jemalloc de página 13 a 39. Termux vuelve a ejecutar un comando PTY y mantener Bash vivo en Go nativo y WASM/Node | [224-termux-bionic-mneg-run-pointer.md](evidencia/224-termux-bionic-mneg-run-pointer.md) |
| §624 | El linker Go carga `LD_PRELOAD` desde el filesystem invitado, aplica interposición de símbolos y constructores; el DSO real de Termux se enlaza en nativo y WASM, aunque `=oreutils` aún termina 127 | [225-termux-ld-preload-go-wasm.md](evidencia/225-termux-ld-preload-go-wasm.md) |
| §625 | `ASR` de 64 bits truncaba los bits altos al calcular `envp`; Bionic daba a Bash `argv` como entorno y Bash mutaba `coreutils` a `=oreutils`; corregido y probado con la APK real en nativo y WASM/Node | [226-termux-bionic-asr64-envp.md](evidencia/226-termux-bionic-asr64-envp.md) |
| §626 | Studio inicia la instancia persistente Go/WASM desde Terminal, Termux crea una PTY real en Chromium y el formulario DOM ejecuta un comando en Bash | [227-termux-studio-pty-chromium.md](evidencia/227-termux-studio-pty-chromium.md) |
| §627 | Chromium hace clic y teclea en la terminal flotante; Termux recibe texto UTF-8 y Enter por CDP/PTY, sin helper READ falso por archivos privados | [228-termux-studio-pty-keyboard.md](evidencia/228-termux-studio-pty-keyboard.md) |
| §628 | Studio toma filas, columnas y píxeles del `ResizeObserver`; Go cambia el winsize de la PTY de Termux y el guest lo devuelve por `TIOCGWINSZ`; 279 comprobaciones, cero fallos | [229-termux-pty-resize-chromium.md](evidencia/229-termux-pty-resize-chromium.md) |
| §629 | El resize también actualiza la copia de dimensiones de un proceso ARM64 suspendido; su siguiente `TIOCGWINSZ` y sus `exec` ven 31×97; Chromium Termux 279/0 | [230-termux-live-process-winsize.md](evidencia/230-termux-live-process-winsize.md) |
| §630 | `TIOCSWINSZ` entrega `SIGWINCH` a la ejecución ARM64 suspendida; el manejador invitado ARM64 y `rt_sigreturn` restauran GPR, SIMD, máscara y pila alternativa; APK Termux y Chromium 279/0 | [231-termux-pty-sigwinch.md](evidencia/231-termux-pty-sigwinch.md) |
| §631 | `dlsym(RTLD_DEFAULT)` busca primero `LD_PRELOAD`, `RTLD_NEXT` continúa después del preload y los handles incluyen exports de todos los builtins Go | [232-libdl-global-symbol-scope.md](evidencia/232-libdl-global-symbol-scope.md) |
| §632 | `dlopen` carga un grafo nuevo AArch64, aplica relocaciones y corre `DT_INIT`; synthetic y `.so` AndroidX real pasan en Go nativo/WASM, `dlsym` sigue dependencias | [233-libdl-dlopen-guest-dso.md](evidencia/233-libdl-dlopen-guest-dso.md) |
| §633 | El guest JNI enlaza `dlopen`/`dlsym`; un DEX carga desde una APK fixture un plugin ARM64 mediante `System.loadLibrary` y `dlopen`, en Go nativo/WASM | [234-guest-jni-dlopen-apk.md](evidencia/234-guest-jni-dlopen-apk.md) |
| §634 | El guest JNI carga libc Bionic API 26 desde un perfil del sistema y ejecuta su `strnlen` real desde una DSO ARM64 pedida por DEX, en Go nativo y WASM/Node | [235-jni-guest-bionic-system-profile.md](evidencia/235-jni-guest-bionic-system-profile.md) |
| §635 | Una APK fixture hace `dlopen(libc.so)` desde JNI, resuelve `strnlen` con `dlsym` y ejecuta Bionic real; DEX recibe 9 en Go nativo y WASM/Node | [236-jni-libdl-bionic-profile.md](evidencia/236-jni-libdl-bionic-profile.md) |
| §636 | El DEX y `libtermux.so` oficiales se cargan en el guest JNI con el perfil Bionic API 26; PTY, comandos `update-alternatives` y `exit 7` pasan en Go nativo/WASM | [237-termux-jni-bionic-profile.md](evidencia/237-termux-jni-bionic-profile.md) |
| §637 | Una DEX/JNI llama `sqrtf` de `libm.so` Bionic real desde el perfil; Termux pasa con libc y libm en Go nativo/WASM | [238-jni-bionic-libm-profile.md](evidencia/238-jni-bionic-libm-profile.md) |
| §638 | DEX/JNI ejecuta el wrapper `dlopen` de `libdl.so` Bionic API 26; el `JUMP_SLOT` enlaza a la exportación real y el plugin se carga por el puente Go | [239-jni-real-bionic-libdl-wrapper.md](evidencia/239-jni-real-bionic-libdl-wrapper.md) |
| §639 | DEX/JNI ejecuta también el wrapper Bionic `dlsym`, compara su `JUMP_SLOT` con la exportación real y resuelve `plugin_answer` desde el plugin cargado | [240-jni-real-bionic-dlsym-wrapper.md](evidencia/240-jni-real-bionic-dlsym-wrapper.md) |
| §640 | La DEX fixture ejecuta los wrappers Bionic reales `dlerror` y `dlclose`; consume una vez el error del plugin ausente y recibe retorno 0 al cerrar el handle | [241-jni-real-bionic-dlerror-dlclose-wrappers.md](evidencia/241-jni-real-bionic-dlerror-dlclose-wrappers.md) |
| §641 | dlclose reduce referencias del grafo, ejecuta DT_FINI_ARRAY/DT_FINI y descarga DSO dinámicas al último cierre; JNI y RTLD_NODELETE permanecen fijados | [242-dlclose-dso-fini-unload.md](evidencia/242-dlclose-dso-fini-unload.md) |
| §642 | La generación API 34 descarga y verifica las fuentes de Bluetooth, AppSearch y Wi-Fi que exige el grafo fijado | [androidjar-ci-api34-provision.md](evidencia/androidjar-ci-api34-provision.md) |
| §643 | En Chromium/OPFS la edición por clase reutiliza 5/8 `code_item`; DEX/recursos iguales a build limpio e invalidación/fallback pasan; falta timing web | [i4-opfs-browser-2026-12-28.md](evidencia/i4-opfs-browser-2026-12-28.md) |
| §644 | La emisión selectiva en Chromium/OPFS persiste el manifiesto y emite 1/104 clases; `.class` y APK coinciden con build limpio, pero la edición fue más lenta | [java-incremental-go-dependency-graph-2026-12-28.md](evidencia/java-incremental-go-dependency-graph-2026-12-28.md) |
| §645 | La composición Web→Studio→Emulador 278f4c9 materializa 52 fuentes y el APK válido/inválido pasa por Chromium; Compose Back sigue bloqueado por la licencia local del SDK | [release-compose-back-2026-12-29.md](evidencia/release-compose-back-2026-12-29.md) |

**Excepciones.** Las dos únicas excepciones de la comprobación cruzada de `§` son `§0.x` y `§78`: los
`§0.x` son secciones internas de `docs/plan-android-jar-propio.md:94,97,757,775,810` y no se numeran
aquí; `§78` no existe y su hueco está explicado en el preámbulo. La tabla sigue el orden del fichero
original, donde `79`, `81`, `80` y `214`, `213` quedaron desordenados por decisión histórica; las filas
añadidas después (`§313`, `§314`, `§317`, `§348`, `§349`, `§350`, `§351`, `§352`, `§354`, `§355`, `§356`, `§357`, `§365`, `§358`, `§366`, `§408-§416`, `§417-§422`, `§423-§428`, `§429-§432`, `§433`, `§434`, `§435-§438`, `§439`, `§440`, `§441`, `§442`, `§443`, `§444`, `§445`, `§446`, `§447`, `§448`, `§449`, `§450`, `§451`, `§452`, `§453`, `§454`, `§455`, `§456`, `§457`, `§458`, `§459`, `§460`, `§461`, `§462`, `§463`, `§464`, `§465`, `§466`, `§467`, `§468`, `§469`, `§470`, `§471`, `§472`, `§473`, `§474`, `§475`, `§476`, `§477`, `§478`, `§479`, `§480`, `§481`, `§482`, `§483`, `§484`, `§485`, `§486`, `§487`, `§488`, `§489`, `§490` y `§491`) se sitúan en el bloque de su fichero, no en orden numérico. Las citas `archivo:línea` de `§408-§416` corresponden al pin de `studio` descrito en el preámbulo de `docs/evidencia/34-reparacion-layout-movil.md`, no al `HEAD` actual.

`§492` a `§549` también se incorporaron después y se sitúan junto al bloque de su fichero, no en orden numérico.

**Reservados en sesión.** Estas etiquetas están tomadas por trabajos en marcha y no se reutilizan:
`§311` (fidelidad: **reserva vacía, no medición**), `§315-316` (incremental), `§321-325` (infra),
`§327-328` (J5), `§329-333` (diagnóstico) y `§340-347` (paneles). `§334-339` ya no está
reservado: sus mediciones están escritas en este índice. `§348` ya no está reservado: su medición
está escrita en este índice. `§349` ya no está reservado: su medición está escrita en este índice.
`§350`, `§351`, `§352`, `§354`, `§355`, `§356`, `§357` y `§358` ya no están libres: sus mediciones están escritas en este índice.
`§353` sigue reservado a F5 como **reserva vacía, no como medición**: F5 está cerrado en `d22fe3a`/`36a69c0` con crítico APROBAR condicionado al gate (`docs/auditorias.md:30-33`) y no tiene `§` propio (`docs/evidencia/21-emulador-fiel.md` solo `§334-§339`). La etiqueta se libera solo al escribir esa medición con su comando; mientras tanto no se reutiliza, en particular Fase C de `docs/plan-compatibilidad-apps-pausado.md` pasa a `§359`. `§359` y siguientes ya no quedan libres: están asignadas como se detalla en la línea siguiente; `§358` ya está medido y registrado en este índice. `§313` ya no está reservado: su medición está escrita en este índice.
`§326` ya no está reservado: su medición está escrita en este índice.
`§314` ya no está reservado: su medición está escrita en este índice.
`§346` y `§347` ya no están libres: sus mediciones están escritas en este índice.
**Saltos y etiquetas de fase declaradas.** `§300`-`§309` son un salto de numeración sin
medición: no aparecen en este índice ni en ningún fichero de `docs/evidencia/` y no se
reutilizan. `§363` y `§364` son etiquetas de fase, no mediciones propias: `§363` es Fase F
(`docs/plan.md:84`), con su trabajo registrado en `§434`, `§438` y `§440` y sin párrafo
`§363`; `§364` es Fase G (`docs/plan.md:85`), aún pendiente. Ambas siguen reservadas y no
se reutilizan hasta que exista su medición con comando.
Actualización de la numeración del plan de apps reales reanudado: `§358` medido y registrado (opcode `0x1d`/`0x1e`), `§359` Fase C, `§360` Fase B, `§361` Fase D, `§362` Fase E, `§363` Fase F y `§364` Fase G, en ese orden; `§365` ya está medido en este índice. **`§366` ya está medido**: línea base del cuarto APK (`com.martinmimigames.simplefileexplorer_20.apk`), anterior a Fase D, con su fila en el índice y el recuento en 332. Sus 12 avisos y su `ejecucion.error` son pre-corrección y no se fusionan con `§361`. **`§367` ya está medido**: quinta APK (`org.quentin_bettoum.librememorygame_9.apk`), caso negativo fail-closed con la etiqueta «solo envoltorio, sin lógica Godot», con su fila en el índice y el recuento en 333; no sustituye a `§366`, no se cuenta como app cubierta y no se fusiona con `§361`. **`§359` (Fase C), `§360` (Fase B), `§361` (Fase D), `§362` (Fase E) y `§368` (integración de los cuatro frentes) ya están medidos**: cada uno con su fila en el índice y el recuento en 338; C, B, D y E quedan hechos en capa Go/node y en verificación CDP/gate, sin que ninguna APK se dé por funcionando. **`§369` (ROM con permisos), `§370` (lote integrado sobre `c448442`), `§371` (colecciones, cadenas y trazas) y `§372` (recursos y preferencias de Termux, integrados en `688a7ad` con 4784 pasos en la corrida final) ya están medidos**: cada uno con su fila en el índice y el recuento en 342; las cuatro mediciones siguen en `docs/evidencia/15-apps-reales.md`, con CDP, gate y publicación fuera, y sin que ninguna APK se dé por funcionando. **`§373` ya está medido**: relay WISP propio como opción precargada sin activar el módulo, con su fila en el índice y el recuento en 343; el relay Go de `tools/wispd/` está aprobado, sin petición externa mientras el módulo está apagado, sin gate externo, CDP, red ni publicación. **`§374` ya está medido**: primer relay WISP propio desplegado y verificado en remoto (VM Ubuntu 22.04.5 en `163.192.151.24`, SHA `0c7f334b…`, certificado Let's Encrypt hasta `2027-02-23`, servicio `wispd.service` `active`/`enabled`, handshake de 9 bytes y siete resultados, con la discrepancia `0x41`/`0x48` aceptada), con su fila en el índice y el recuento en 344; el módulo WISP sigue apagado y sin integrar en la navegación, con `prueba-sitio.js`/CDP pendientes de autorización y sin gate con variable externa ni publicación.
**`§375` ya está medido**: lote Boolean/gestor integrado en `c179a0b` sobre el pin `bf7477e…`, con el pin de entonces `2a42a846a87df44d66178ca9000aabdc764d9a04`, suite `162.890s`, 11 focales PASS, 34 ficheros byte-idénticos y las cinco APK en `~/.cache/apkc-web/integracion-gestor-boolean/`; el gestor sin clic pasa a 1330 pasos y 33 nodos y las sondas de clic cambian de actividad hasta `Download` sin mostrar todavía `leeme.txt`. Tiene su fila en el índice y el recuento en 345; CDP, gate y publicación siguen fuera y ninguna APK se da por funcionando.

**`§376` ya está medido**: navegación y filas reales del gestor desde la ROM sembrada, con el cherry-pick `0c01986d356c6eeb20a20809e5b96c74468d34ae` del commit `fd1e5ac` sobre `2a42a84`, gitlink de studio `a7e5ec847b934678aa3ab096a9d8cac077157555` y padre `69e798c`; pin de entonces de la regla 14 `0c01986d356c6eeb20a20809e5b96c74468d34ae`; pin vigente entonces `996ca07…`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`) (`bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, `3627870852d551d954c59039de25c6c4b89048c0`, `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, `c0e60ca39ee746abb5350fe4d6533de683d7467f` y `9a6ec572fc72dcb374e692d094b627b1960c8efc` quedan como registros históricos fechados), suite `197.304s`, 12 focales PASS, 34 ficheros byte-idénticos y `diff --check` rc 0. Con `--rom studio/apkc-emulador/rom.json`, el permiso `READ_EXTERNAL_STORAGE` y tres pulsos, el gestor da 3596 pasos, `error=None`, `layout=res/R5.xml` e `id/list` con `fotos` y `leeme.txt`, frente a 1330 pasos y 33 nodos sin pulsos; las cuatro APK de control siguen byte-idénticas a `integracion-gestor-boolean/`. Tiene su fila en el índice y el recuento en 346; CDP, gate y publicación siguen fuera, el gestor no se da por funcionando y el icono/extensión (`String.lastIndexOf`) queda sin resolver.

**`§377` ya está medido**: LayoutParams reales y frontera `bindService` en Termux, con el cherry-pick
`c54e55114568b05947170a879f989e550b6766ee` del commit `0c17130` sobre `0c01986`, gitlink de studio
`b54a0b4342356657ecafbdf3d7e19293a332a6dc`, padre `acc7d4483339b8d6e3b2dca5ce7113194736fa42` y
pin de entonces `c54e55114568b05947170a879f989e550b6766ee`; pin vigente entonces `996ca07…`; pin de entonces de la regla 14 `9a6ec57…`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`); suite `196.481s`, 17 focales
PASS, 34 ficheros byte-idénticos y `diff --check` rc 0. Sobre el árbol final, `apkc preview` del APK
de Termux da 6944 pasos, 25 avisos (`avisos-recortados: 40`), `layout=res/layout/activity_termux.xml`
y 13 nodos, con `com.termux.app.TermuxActivity.onCreate: java.lang.RuntimeException: bindService()
failed`; el error anterior de `setTerminalToolbarView` (`LayoutParams.height` de un objeto nulo)
desaparece, aunque el aviso de `getLayoutParams` está recortado y no aparece entre los 25 visibles.
Las otras cuatro APK siguen byte-idénticas a `integracion-filas/`. Tiene su fila en el índice y el
recuento en 347; CDP, gate y publicación siguen fuera y Termux no se da por funcionando.

**`§406` ya está medido**: botón de red general contra el relay real con CDP propio
(`8813`, CDP `9447`, perfil propio, sin captura del escritorio): la primera pasada
falló sin cuerpo, y la repetición con wasm sha `5a88f390…15549` (fuente `824a995…`)
da 0 sockets al rechazar y 1 socket a `wss://wisp.dolci-vita.link/wisp-general/`
al aceptar, con `webSocketCreated` y `status: 101` en CDP, y cuerpo de 577 bytes de
`example.com` con sha `25ddf2c8…e484` idéntico byte a byte al de `curl`. La fila
está en el índice y el recuento en 376; quedan escritas las salvedades de los
booleanos `handshake101: false` y `cuerpoConLongitud: false`, el `modeloCrudo`
vacío, la pasada intermitente con `marco chunked cortado: EOF` y la retirada del
drop-in. No se afirma que las apps funcionen; sin gate ni publicación y sin marcar
la fase como hecha (regla 11).

**`§407` ya está medido**: fidelidad visual de apps reales por framebuffer del cell en display
virtual (sin CDP, sin captura del escritorio): `droidloomctl status --json` → `running`,
`veth 40960 0`, un único ADB `10.177.0.2:5555` con `model:Droidloom`, ID de 64 bits
`11529215047590474917`, tres capturas válidas (Termux `636e4c46…`, NewPipe `ae4c44b6…` y
ApkShare `3e1c104f…`) y gestor inválido (byte-idéntico a ApkShare y `NullPointerException` en
`MainActivity.onCreate`). SSIM del recorte central: Termux `0,8305` engañoso (emulador sin texto),
NewPipe `0,0034` falla de fidelidad y ApkShare `0,4297` divergencia CONFIRMADA; el emulador
comparado son artefactos fechados de `§396`, no una corrida nueva, el display es
`FLAG_OWN_CONTENT_ONLY` y no se afirma parecido 1:1. Incluye los `<include>` de NewPipe plegados
6→12 nodos con ids verificados en `resources.arsc`, los ids reales de iconos por identidad de vista
y el texto con `fillText` de tres argumentos y doce estados móviles byte a byte iguales
(`43c3be17…`). La fila está en el índice y el recuento en 377; no se afirma que las apps funcionen,
sin gate ni publicación y sin marcar la fase como hecha (regla 11).

**`§434` ya está medido**: el criterio Go de Fase F pasa sobre el árbol final (dos focales `PASS`,
`pasos=237477 error=""`, aviso `compose:Text:My apps` y `layout="compose:org.fdroid.MainActivity"`
con `nodos=5`, `ok github.com/ajinasokan/apkc 3.534s`), con la cadena del §2 del plan aprobado
(`newUpdater`/`get`/`set` sobre `StateFlowImpl`, enganche por identidad del `Function2`, sin
`previewcompose.go`). La fila está en el índice y el recuento en 404; el bloque histórico de
`docs/situacion.md:1062-1070` y la fila de `docs/plan.md:84` conservan su redacción y ahora llevan
nota vigente fechada 2026-11-28. No se reejecutó aquí el oráculo: la salida se transfiere de la
ejecución confirmada por el orquestador. Sigue pendiente la cláusula de la pestaña, en curso en
otro worktree, y la comparación visual de Fase G; sin gate ni publicación y sin afirmar «Fase F
hecha» ni «0 pendientes» (regla 11).

**`§435-§438` ya están medidos**: cuatro frentes de la pestaña y del emulador, con comando y salida
en `docs/evidencia/40-emulador-xml-y-widgets.md`. El `§435` cierra la causa del estado marcado que el
pintor ignoraba (`vista-previa.js:171,406,1352,1410`) con la sonda CDP `0/6 → 6/6`, seis medidas dentro
del rect `40,100,200×48` y `[origen] PASS`, sin gate. El `§436` mide `minWidth`/`minHeight` en ART
(piso en hoja y contenedor, ignorado bajo `EXACTLY` con peso), cuatro focales PASS y cinco APK de
control byte-idénticos, y deja como pregunta abierta el `android:minWidth` TYPE_STRING que emite
`build --linker go` y que ART rechaza. El `§437` registra la matriz de fichas sin campos inertes
(`[arnés-e] 6/6 PASS`) y el prefijo suelto con receptor (`javap` da `(I)Landroid/view/View;`,
sonda `[sonda] 12/12`), con la deuda de `v.find`/`this.find` todavía abierta. El `§438` registra la
foto JPG recodificada a PNG (624 bytes, tres píxeles dentro del ImageView, aviso persistente, argv
sin `build`, 5/5) y la cláusula de Compose en la pestaña (`textoDelModelo`, `prueba: todo en orden`,
sonda 7/7). Las filas están en el índice y el recuento verificado es 409 entradas / 410 filas con
cabecera (`^| §` da 410). No se corrió gate, suite completa ni publicación, y no se afirma que
ninguna fase esté hecha ni que haya «0 pendientes» (regla 11).

**`§439` medido**: la navegación de 8791 estaba muerta sin excepción porque `visor-recurso.js` no
estaba en la lista blanca de `servidor.js`: el 403 abortó el grafo ESM y `vistas.js` no registró sus
`click`. Con `visor-recurso.js` en la lista blanca y en el `SHELL` del SW, la sonda CDP da las seis
vistas con hash y `body[data-vista]` correctos y cero excepciones, `prueba.js` verifica los 40 módulos
del grafo y `libsimdutf.so.36` queda instalado en `/usr/lib` con `pkexec`. Recuento vigente: 409
entradas / 410 filas con cabecera. Sin gate, suite completa ni publicación; no se afirma «0 pendientes».

**`§440` medido**: la frontera visual de la Fase G queda registrada con el JSON regenerado desde el
pin canónico `a8f184ad…` (35 `preview*.go` `cmp`-idénticos, `apkc-preview` `4fc63dac…` y
`fdroid.json` `400539ef…`, idéntico al original porque los cuatro ficheros que diferían del pin
viejo no cambian esta APK). La sonda CDP corre sobre el pintor servido en 8791 con `[origen] PASS`
(`ajenas:[]`; el contador `observadas` varía entre corridas) y `jobs vivos: 0`, sin chromium ni
perfil huérfanos, y la sonda de layout da `7/7`. Las dos PNG
comparadas muestran el F-Droid real con tema oscuro, cabecera, iconos y barra inferior frente al
lienzo claro con cuatro textos sobrepuestos en `0,0`; es una frontera visual medida, no fidelidad,
y no se afirma que F-Droid funcione. El crítico cerró los dos hallazgos `CONFIRMADO` anteriores
(pin viejo y chromium vivo) y solo faltaba esta entrada. Recuento vigente: 410 entradas / 411 filas
con cabecera. Sin gate, suite completa, publicación ni push.

**`§441` medido**: el clic sobre `id/list:3` llegaba al worker con el argv correcto pero la orden
viva no devolvía modelo; en Go, `aplicaEvento` no atendía `cortaFila` y el arranque JS descartaba
`--rom`. Con `pulsaFilaPedida` compartido y `modeloDeBytesConOpciones`, tres focales pasan, la
falsación negativa falla, la sonda wasm entrega `fin-ordenes=[1:0,2:0,3:0]` con las tres filas y
`prueba.js` queda en orden. El crítico aprobó el diff sin `CONFIRMADO` y confirmó que los dos fallos
de la suite son deuda del pin `a8f184ad…`, reproducidos sin los cambios. Recuento vigente: 411
entradas / 412 filas con cabecera. La CDP posterior confirmó que el clic real abre la carpeta y
publica `test_file1..3.txt` con `apkc:fin-orden codigo 0`; el `FAIL` previo era un falso negativo de
la sonda. No se corrió gate ni publicación; no se afirma «0 pendientes».

**`§442` medido**: `Column`/`Row` ahora se apilan como contenedores lineales y los cuatro textos de
F-Droid quedan en `y=0,24,48,72` con el JSON regenerado desde el pin fusionado (`e037fc2b…`), con
el golden no Compose intacto. El crítico aprobó el diff sin `CONFIRMADO`. El Nivel 2 quedó medido
como no publicable: el measure pass del dex no se ejecuta (`composeSetContent` usa un `Composer`
sintético), con cero `placeAt`/`setMeasuredSize`/`remeasure`; no se publicaron coordenadas inventadas
ni los umbrales de la foto del cell. Recuento vigente: 412 entradas / 413 filas con cabecera. Sin
gate ni publicación; no se afirma fidelidad ni «Fase G hecha».

**`§443` medido**: la deuda de §441/§442 se cerró por causa real. El emisor ya no escribe la cuenta
conmutativa sobre el índice vivo (`suma 10`, `0x290` 23x, falsación con `0x01b0` → `--- FAIL`) y la
frontera inerte se estrechó a `os.LookupEnv` añadiendo asertos, no relajándolos. `go test ./...` da
`ok` en dos ejecuciones independientes (249.335 s y 253.716 s), con cero `FAIL`. Recuento vigente:
413 entradas / 414 filas con cabecera. `banco/banco.sh` sigue sin ejecutarse en este escritorio por
falta de `rish`/`sudo`/`dexdump`; no se afirma validez ART por analogía ni «0 pendientes».

**`§444` medido**: la procedencia es **medido en dispositivo** (cell Droidloom, `uiautomator dump`
en display virtual 2) con remuestreo anisótropo declarado, no salida del dex y sin cambio de esquema
ni de `layout`. El primer diff se rechazó por recortar las etiquetas; el rediseño conserva el ancho
natural y mueve solo el centro, y la reentrada del crítico leyó las tres palabras completas y sin
solape. Recuento vigente: 414 entradas / 415 filas con cabecera. Sin gate ni publicación; no se
afirma fidelidad ni «0 pendientes».

**`§445` medido**: la capa medida del cell se publica en campos ya existentes con fail-closed por
actividad y secuencia, y la huella es solo un ancla falsable del test, no un guard de producción.
Nueve focales y la suite en verde; el JSON pasa a `c3d6bb9b…` sin campos nuevos. El crítico confirmó
mejora visible real frente a §444 y corrigió el claim del séptimo icono (sí se publica; faltan sus
etiquetas de texto). Recuento vigente: 415 entradas / 416 filas con cabecera. Sin gate ni publicación;
la división en dos renglones de tres cadenas queda como medición pendiente, no como fidelidad.

**`§446` medido**: el menú interno del Gestor pulsaba la fila sintética porque ganaba por profundidad;
el cambio prioriza por prefijo `id/menu_` y formato de idRef, sin literales de la apk ni cambio del
intérprete. La sonda con marcador demuestra los argv antes (`id/list:0/1`) y después
(`0x7f03000c/0x7f030007`), y las regresiones están en verde. Recuento vigente: 416 entradas / 417
filas con cabecera. Queda incierto el texto del tema tras el clic y la flecha pertenece a otro frente;
no se afirma «Gestor funciona» ni «0 pendientes».

**`§447` medido**: el registro del emulador ya no se borra en cada repintado; un buffer de sesión
conserva `println`, avisos y errores con nivel y tiempo relativo, y el aviso de fin de carga expira
solo salvo error reciente. Sonda 5/5 y oráculos en verde sobre el árbol integrado; `prueba-pestana.js`
sigue rojo con los mismos 35 fallos del prístino, así que no se afirma que esté en verde. Recuento
de ese punto: 417 entradas / 418 filas con cabecera. Sin gate ni publicación; no se afirma «0 pendientes».

**`§448` medido**: el `403` de `registro-sesion.js` se debió a un servidor con la lista blanca
cargada antes del fichero nuevo, no al código ni al service worker. Tras reiniciar el servidor, CDP
no registra ningún 403 ni error de carga. Recuento de ese punto: 418 entradas / 419 filas con cabecera.
Quedan abiertas la ausencia del módulo en el `SHELL` precaché y la vigilancia de `servidor.js` por
parte del regenerador; no se afirma «0 pendientes».

**`§449` medido**: la causa era la ausencia de `File.getParentFile()`, no la asincronía; el cell con
el mismo APK sí volvía al padre. El stub genérico y la Fase 0 con canje/restauración verificada dejan
el clic con capturas de vuelta a la raíz, con falsación y suite en verde. Recuento vigente: 419
entradas / 420 filas con cabecera. Queda fuera `File.isHidden()`; no se afirma «Gestor funciona» ni
«0 pendientes».

**`§450` medido**: el SW de desarrollo de 8791 precachea los 41 módulos del grafo; el guard nuevo
no relaja el de §439 y la falsificación falla/pasa con SHELL falso/bueno. La sonda offline corta la
red en el target del SW y aserta que ese target existe, con contraejemplo de MIME HTML. Recuento
vigente: 420 entradas / 421 filas con cabecera. El servidor sirve desde `studio/` (PID 60337);
quedan fuera la paridad del `sw.js` publicado y la vigilancia de `servidor.js`. Sin gate ni
publicación, sin «0 pendientes».

**`§451` medido**: el `404` de `android-stub.json` era operativo —servidor sirviendo desde un
worktree sin los ficheros del stub—, no un bug de página: `pestana.js:3468-3497` ya cae al SDK local.
Tras relanzar desde `studio/`, CDP captura dos respuestas 200, cero 404 y cero mensajes de recurso
fallido. Recuento vigente: 421 entradas / 422 filas con cabecera. Sin gate ni publicación, sin
«0 pendientes».

**`§452` medido**: la sesión de auditorías del 2026-11-28 queda registrada con sus salidas: el gate
sin `APK_FIXTURE` (`FALLO: pestaña omitida: falta APK_FIXTURE`, `e2e: 2 problemas`) y con ella
(`228 comprobaciones bien, 41 mal`, `e2e: 1 problemas`), la suite Go con `APK_FDROID` en
`222.337s`, la falsificación WISP, el navegador suelto en verde y los doce frentes `aud12-*` con
53 celdas `CONFIRMADO` y 16 `incierto` (solo se aplican los confirmados). El comando completo del
gate y el de la prueba suelta no constan en los logs de esas dos corridas rojas: quedan `incierto`.
**Después**, sobre el árbol integrado `1fad569`, el gate final y la publicación corrieron en verde
(`:149-168`): `pestaña: 269 comprobaciones`, apk de 10262 B verificada, `e2e: todo en orden`,
`Success! - Published to apkc-studio.surge.sh` y `prueba-sitio.js` con 16 comprobaciones bien, 103
peticiones y 0 fuera; con eso la fila 6 de `docs/plan.md` quedó hecha sobre el árbol final. Recuento
de ese punto: 422 entradas / 423 filas con cabecera; el vigente es 445 / 446 (`docs/evidencia.md:9`).
Sigue sin gate verde con la fixture traducida para `--locale` y sin «0 pendientes».

**`§453` medido**: J5 se cerró el 2026-11-29 sobre el sitio publicado: el stub full de AOSP se
empaquetó con `PREFIX=$HOME/.cache/apkc-web/publicar-j5 ANDROID_STUB_JAR=… sh tools/correr.sh sitio`
(`76 ficheros, version d294de1febc4`, zip 11672544 bytes) y se publicó con `surge . publish`
(`Success`, 76 files, 26.1 MB). El oráculo `SITIO_URL=https://apkc-studio.surge.sh/ … tcr node
studio/prueba-sitio.js` dio `18 comprobaciones bien, 0 mal`, con los dos endpoints del stub en
200, el jar servido idéntico al de J4 (2916833 B, sha `e2ddfb55…`), firma `apksigner v1/v2/v3` y
0 peticiones fuera del origen; `verificar-publicacion.sh` dio `e80031c3…`. Recuento de ese punto:
423 entradas / 424 filas con cabecera (el vigente es 445 / 446, `docs/evidencia.md:9`). Sin gate ni
push; el cierre es de J5, no se afirma «0
pendientes» para el proyecto.

**`§454` medido**: el 2026-11-29 una sonda CDP focal sobre `studio/` a 1280×800 falsó cuatro
defectos de la organización de módulos que `prueba-flotante.js` no cubre: el tirador sur del panel
inferior era tapado por `#hotswap-ayuda` (`elementFromPoint` daba la `.nota`, no el tirador), el
tirador oeste del explorador movía la arista derecha de 308 a 248 px, el asa sacaba el módulo a
`bottom=808` en una ventana de 800 px sin persistir, y `max-height: min(34dvh,300px)` dejaba la
altura en 272 px aunque el módulo pidiera 480. Tras corregirlos, la misma sonda da 7/7: tirador
alcanzable, `right=308` fijo, arrastre dentro del viewport, panel acoplado en `(8,352,1264,440)` y
geometría conservada tras recargar. Un quinto defecto apareció al verificar: acoplar y soltar sin
haber redimensionado aplicaba los 340×240 por defecto y encogía el panel; cerrado con
`tieneGeometriaGuardada()`. Recuento vigente: 424 entradas / 425 filas con cabecera. Sin gate,
`e2e.sh` ni publicación, por petición expresa.

**`§455` medido**: misma sonda y mismo día, segunda pasada sobre lo que funcionaba pero estaba mal
configurado. Antes: `--z="40"` y `z-index:80` en `.lateral` y `#panel-inferior`, con `siguienteZ(40)=19`
(el primer clic bajaba la capa); `instanciaModulo("explorador","")` daba 340×240 y z 40 aunque el
registro declara 260×240; `#marco-previa` tenía ocho tiradores genéricos bajo los ocho `.tirador-previa`
con ARIA; `siguienteZFlotante` y `claves`/`esperarCaja` no tenían uso; `flotanteModo` nunca se
asignaba `"en-vez"`; `data-modo` se escribía en cinco módulos y el CSS solo lo implementa en tres;
cada asa dejaba tres listeners en `window`; las capas flotantes escribían claves viejas y nuevas.
Después: `z="1"` y `z-index:41`, cero tiradores genéricos en `#marco-previa`, `#previa-flotante-en-vez`
conmuta y sobrevive a la recarga (`pref:"en-vez"`, panel oculto), y el tope móvil de 42dvh gana sobre
los 480 px. Recuento vigente: 425 entradas / 426 filas con cabecera. `node prueba.js`,
`node prueba-flotante.js` (71/71) y `node prueba-navegador.js` en orden; sin gate, `e2e.sh`,
`prueba-pestana.js` ni publicación.

**`§456` medido**: tercera pasada del mismo frente, sobre el separador de la vista dividida y las
secciones del emulador. Antes, un solo `nivelFiltro`/`apkc-studio/registro-nivel` gobernaba los
cuatro juegos de chips (panel/Pantalla × Registro/Consola), así que pulsar ERROR en el registro
cambiaba la consola; los seis botones de sección apuntaban a dos niveles distintos del DOM;
`pintarMedidas` escribía `arriba=0` sin alto propio; y cinco tiradores repetían en el HTML valores
ARIA que `actualizarAria()` calcula. Después, la sonda CDP da `pulsadosERROR` `["true","false",
"false","false"]`, cuatro claves `registro-nivel/<grupo>`, `arribaPref={arriba:null,alto:null,
ancho:"300"}`, y 6/6 pestañas con `aria-controls` a su sección exterior y `aria-labelledby` en la
sección. Recuento vigente: 426 entradas / 427 filas con cabecera. `node prueba.js`,
`node prueba-flotante.js` (71/71) y `node prueba-navegador.js` en orden; sin gate, `e2e.sh`,
`prueba-pestana.js` ni publicación.

**`§457` medido**: Fase H nueva (`docs/plan-fase-h-paridad-compose.md`) y dos correcciones. El hit-test
del Gestor medía la y del dedo sin restar los 38 px que el pintor baja por la banda del sistema:
falsificado con el modelo real daba `editable:null, oyente:"id/list:0"`, exactamente el clic en el
filtro que caía en la primera fila; tras publicar la geometría pintada da `editable:"0x7f030002"` y
cinco puntos pintados entregan el idRef correcto, con `--escribir 0x7f030002/hola`. En Compose, las
tres cabeceras medidas del cell se partían en dos renglones (67,2 px en 38 dp); con `ancho:
wrap_content` en esos tres nodos la sonda da una línea cada una y `[origen] PASS`. Corridas del
banco: Termux 13/8003 sin error, ApkShare 23/671 sin error, Libre Memory Game frontera `.so`,
NewPipe de 4861 a 5453 pasos con el stub de `String.hashCode`. Segunda parte del mismo `§`: la barra
de Compose publica tres `Function0` de `SelectableKt.selectable-*` con idRefs `0xfd000001..3`; tres
`--pulsar` encadenados dan `error=""`, 22 nodos y `pasos=237697`, y el hit-test del navegador
encuentra `0xfd000001` en el punto pintado. `Object.AZ` se canonicalizó a `toString` y NewPipe avanza
a 5457 pasos (siguiente corte: `IllegalStateException` de `performRestore`, frontera declarada). Las
cinco apps de ejemplo del banco corren sin error y se obtuvo captura real de `notas` en el cell. El
menú abierto del Gestor se capturó en el cell (display virtual 4) lanzando con `android.intent.action.MAIN`:
el crash era un `getAction()` nulo, no la APK. Frente a esa captura el pintor dibujaba cajas grises
separadas, mayúsculas centradas y dos etiquetas elipsizadas; ahora pinta un panel continuo, minúsculas,
alineado a la derecha y una línea por ítem. La anisotropía de §444 queda como aproximación declarada:
`wm size`/`wm density` sobre el display virtual no cambian su geometría. Recuento vigente: 427 entradas /
428 filas con cabecera. Ampliación del mismo `§`: las cinco apps de ejemplo del banco tienen captura
real en el cell (lienzo, notas, chatbt, tareas y cronometro) frente a su lienzo, con la barra de título
del tema como diferencia común; NewPipe cerró el error `performRestore cannot be called when owner is
Lifecycle$State` con `Enum.compareTo` por ordinales y el reset de `isRestored` desde el controlador,
y quedó un corte en `Iterator.hasNext`. La semilla del singleton se probó y se retiró por código muerto. Tercera ampliación del mismo `§`: auditoría de las trece rutas de clic — corregido el modo editar para usar el modelo pintado y restar la bajada del decor (falsado en node: antes el centro pintado seleccionaba la raíz), miniatura declarada frontera por el punto calculado sobre el modelo crudo; NewPipe añadió `CopyOnWriteArraySet` a `iterator` y avanzó a 5713 pasos, con nuevo corte en `FragmentManagerViewModel.mIsStateSaved`; la barra de título de las cinco apps se revirtió porque no declaran `android:theme` y el color difiere en `chatbt`. Suite Go `ok 302.107s`.
`APK_FDROID=… go test -count=1 ./...` → `ok 305.672s`; `node prueba.js`, `node prueba-flotante.js`
(71/71), `node prueba-navegador.js` y `node prueba-clic-listas-reales.js` en orden. Sin gate,
`e2e.sh`, `prueba-pestana.js` ni publicación.

**`§458` medido**: revocada la frontera de `58-paridad-compose-y-gestor.md:193-197` — medido el tema
en las cinco capturas reales del cell con `python3` + PIL/`Counter` sobre
`~/.cache/apkc-web/fase-h/*-real.png`: fondo `#1a1b20` en 117 px = 78 dp para lienzo, notas, tareas
y cronometro, `#0a0b0d` en 83 px = 55 dp para chatbt; tinta del título `(225,225,226)` = `#e1e1e2`
en las cuatro de fondo claro (141/151/162/270 px del color exacto en la banda de la barra). Con eso
`barraCelEjemplo` deja de inventar la altura y el color y se aplica en la pasada única y en las tres
salidas de `modeloConResultado`, con `nombreActividad` del manifiesto; se corrige la cita `§457.7`
y la tinta `#e1e2e9`. Tres golden byte a byte en verde. Recuento vigente: 428 entradas / 429 filas
con cabecera. Sin gate, `e2e.sh` ni publicación.

**§459 medido**: el 2026-11-29 se midió en el cell Droidloom (`droidloomctl status --json` → `state: running`, dispositivo `10.177.0.2:5555` con `model:Droidloom`) que la geometría isotrópica queda bloqueada: `create-device fase-h-iso2` → `5`, `create-display 5` → `6`, `wm size -d 6 360x640` → `Physical size: 960x640` y `wm density -d 6 160` → `Physical density: 240`, sin cambio; `dumpsys SurfaceFlinger --display-id` identifica `fase-h-iso2-display` con ID `11529215048498070528`. La vía `droidloomctl window-mode windowed --width 360 --height 640 --package com.ejemplo.notas` solo fija la política de ventanas (`dumpsys window displays` sigue en `mDisplayId=0 init=1920x1080 213dpi`) y se restauró con `fit-output`; lo mismo ya se había medido en §457 con el display 4. Recuento vigente: 429 entradas / 430 filas con cabecera. La anisotropía de §444 queda como aproximación necesaria; sin gate, `e2e.sh`, publicación ni push.

**§460 medido**: el 2026-11-29, en copia temporal (`~/Develop/.tmp/np-invest-6FQM4U`, repositorio real intacto) y con Go 1.24.0, el comando `go test -count=1 -run '^TestZZMedicionNewPipe$' -v .` midió NewPipe sobre el pin `cb95f313…`: 5713 pasos con corte en `FragmentManagerViewModel.mIsStateSaved` sobre nulo. La causa es que `dispatchOnContextAvailable` no existe como `method_id` en el dex de NewPipe (R8 lo inlinó o eliminó) y que el servicio `atiendeContextoDisponible` registra tres `OnContextAvailableListener` en un `ContextAwareHelper` sin dispararlos, leyendo además los oyentes de `m.actividad` mientras el registro los guarda en el objeto helper. Un servicio genérico que registra con `(Landroidx/activity/contextaware/OnContextAvailableListener;)V` y dispara `onContextAvailable(Landroid/content/Context;)V` en orden de registro al alcanzar `android.app.Activity.onCreate(Landroid/os/Bundle;)V`, una vez por máquina y sin fabricar estado de ciclo de vida, da 6137 pasos sin «Already attached»; el de colecciones (`Ljava/util/*` con receptor nulo → cero del tipo declarado) da 6455 con corte en `Resources.getResourceName`, y el de `Resources` da 6462 con `org.schabi.newpipe.MainActivity.onCreate: java.lang.NullPointerException: null` lanzado por la app. `error==''` no es alcanzable con unos pocos servicios: se declara frontera la familia `Fragment`/`Lifecycle`/`ViewModel` (6137 pasos) y el resto como aproximaciones declaradas; la vía siguiente es cubrir `Resources.getResourceName` y después el `NullPointerException` de `MainActivity.onCreate`, con el mismo comando. **Nota (§462):** la etiqueta «familia `Fragment`/`Lifecycle`/`ViewModel`» se precisó en §462: con los servicios de `Resources` y colecciones desactivados, el símbolo ausente en 6137 pasos es `Collection.removeAll` (`owner=Ljava/util/Collection;`, `proto=(Ljava/util/Collection;)Z`, receptor nulo), invocado desde `FragmentManagerImpl.execPendingActions`, no un `method_id` Fragment; la frontera y el recuento de pasos se mantienen, corregida solo la etiqueta. Recuento vigente: 430 entradas / 431 filas con cabecera. Sin gate, `e2e.sh`, publicación ni push.

**§461 medido**: el 2026-11-29 se añadió `BenchmarkHashNativo` al fichero existente `studio/apkc-emulador/previewfirma_test.go` y se materializó a `apkc/` con `sh tools/materializar-emulador.sh` (35 ficheros, sin tocar el pin `cb95f313…`). El comando nativo `tcr -c 3 -m 2G -- env GOTOOLCHAIN=local PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH go test -run '^$' -bench BenchmarkHashNativo -benchtime=3x -count=3 .` dio 60.127.263, 59.774.711 y 77.121.799 ns/op (0,060–0,077 s) con 208 B/op y 3 allocs/op. El mismo comando con `GOOS=js GOARCH=wasm CGO_ENABLED=0` y `go test -exec='env -i … go_js_wasm_exec'` (más `TMPDIR`/`GOTMPDIR` en disco) dio 834.112.597, 685.500.501 y 684.856.235 ns/op en `-count=3`, y 786.196.565, 687.773.867, 684.701.867, 683.912.363 y 687.507.797 ns/op en `-count=5`: 0,684–0,834 s sostenidos con el mismo perfil de asignaciones. Una primera ejecución con `-benchtime=1x -count=1` dio 5.055.830.784 ns/op (5,06 s), reportado como valor frío no aislado, no como media. Conclusión: dos ABI de 69.790.576 B suman 1,37–1,67 s en wasm y **no caben en 1 s**; un solo ABI consume casi todo el segundo. La vía es no hashear `.so` grandes dentro de wasm. Recuento vigente: 431 entradas / 432 filas con cabecera. Sin gate, `e2e.sh`, publicación ni push.

**§462 medido**: el 2026-11-29 se reauditó el corte de 6137 de NewPipe en la copia `~/Develop/.tmp/np-next-e1zVlD` (Go 1.24.0, repo real intacto; sin gate, e2e ni publicación), instrumentando `previewinterprete.go:6458` para imprimir `ref.owner`, `ref.name`, `proto` y receptor. Con los servicios genéricos de `Resources` y colecciones desactivados, `go test -count=1 -run '^TestZZMedicionNewPipe$' -v .` da 6137 pasos y `owner=Ljava/util/Collection; name=removeAll proto=(Ljava/util/Collection;)Z receptor=<nil>`, invocado desde `FragmentManagerImpl.execPendingActions`. No es ofuscación: la tabla `parchesInvocacion` (`AZ`→`toString`) no se extiende. El servicio de colecciones lo resuelve: 6455 con `Resources.getResourceName`; con los tres servicios, 6462 con NPE de `MainActivity.onCreate`. `error==''` no alcanzable; se mantiene la frontera de §460, corrigiendo su etiqueta: el corte inmediato es de colecciones, no un `method_id` Fragment. Tests focales en `zz_auditoria_test.go` (`-run '^TestZZAuditoriaCorte$'`). Recuento verificado: 432 entradas / 433 filas con cabecera (`grep -c '^| §' docs/evidencia.md` → 433). Sin gate, e2e ni publicación.

**§463 medido**: el 2026-11-29 se midió en el cell Droidloom vivo (`droidloomctl status --json` →
`state: running`, `host_pid 352122`) la geometría del menú del Gestor. Como el display de §459 ya no
estaba vivo, se crearon `fase-h-f0` (device 6) y su display 7, con ID de SurfaceFlinger
`11529215048842541667`. Con `am force-stop com.martinmimigames.simplefileexplorer`,
`am start -a android.intent.action.MAIN --display 7 -n com.martinmimigames.simplefileexplorer/.MainActivity`
y `input -d 7 tap 912 108`, el menú se abrió y `exec-out screencap -p -d <ID_SF>` produjo
`gestor-cell-F0.png` (960×640, 35.507 bytes), con cero píxeles distintos frente a la captura real de
§58: es medición nueva en el cell, no reutilización de la captura antigua. Los comandos literales y
sus salidas están en `docs/evidencia/64-geometria-menu-f0.md`: primer `#5f5f5f` en y=200 a x=742,
borde derecho del panel en x=959 (960 exclusivo), bandas `#3c3c3c` en x=500 a y=48..89 y 131..133,
`#2c2c2c` a y=134..615. La medición `left` con umbral 60 sobre `#5f5f5f` da literalmente
`filas con tinta: 156 412` y `min x por banda` 771, 779, 764, 798 y 758 para las cinco etiquetas;
el `777` que el crítico no pudo reproducir no se reproduce con esa definición (la banda 216-237 da
779; 764 y 798 sí coinciden). La conversión a canvas y dp con X=960/284=3,3803, Y=640/508=1,2598 y
scala 0,789 (`vista-previa.js:758`) se declara como **aproximación heredada de §444/§459**, no como
medición nueva. Recuento verificado: 433 entradas / 434 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 434). Sin gate, `e2e.sh`, publicación ni push.

**§464 medido**: el 2026-11-29 el builder `ses_dd6c0a4acffeN04HGSJVRE7Ryh` intentó igualar el fondo
del cell cambiando `TEMA_APARATO.fondo` (`vista-previa.js:28`) de `#ffffff` a `#ededf6`, con la
hipótesis de que el fondo por defecto medido en seis apps es `(237,237,246)`. El comando
`python3 ~/.cache/apkc-web/fase-h/menu-diff/metricas.py`, antes y después, dio las ocho cifras
idénticas: lienzo 0.2423, notas 0.787, chatbt 0.4767, tareas 0.7731, cronometro 0.8336, menú
pantalla 0.7348, menú 0.5765 y título 0.3903; ninguna subió, así que la regla 18 descarta el cambio.
`cd studio && node prueba.js` con el cambio aplicado dio `PRUEBA FALLA: 16 problemas` (salida 1):
`temaEfectivo` cambió al añadir la regla de lista (`{"fondo":"#ededf6",…}`), siete temas
(catppuccin, rose-pine, tokyo-night, gruvbox, taller, terminal y azul-refinado) dejaron de separar
la pantalla del tema del editor, `temaEfectivo` no usó el tema del aparato sin color declarado, la
pantalla de Contador no se pintó con el blanco del aparato (`{"fondoPintado":"#ededf6","marcos":2}`),
el alfa heredado rompió el contraste derivado, `temaDelModelo` sin segundo argumento cambió y el
`EditText` sin fondo no pintó el blanco del tema. Causa: `temaEfectivo` (`vista-previa.js:700`),
`colorCampoDe` (`:714,719`) y `temaDelModelo` leen `TEMA_APARATO.fondo`, y
`prueba.js:1906-1907,1944,1992` exigen `#ffffff`. Tras revertir, `prueba: todo en orden` y tres
golden Go PASS antes, durante y después (`ok … 0.042-0.043s`). Decisión: revertido, sin commit;
`git status -sb` limpio (`## web...origin/web [ahead 20]`), `git -C studio status -sb` limpio, gitlink
`HEAD:studio=18d6dc0…` y pin del emulador `f8a44768…` intactos. Vía siguiente concreta: la métrica no
reaccionó porque el fondo del cell no pasa por `TEMA_APARATO.fondo` en la ruta que comparan las
capturas; hace falta localizar el pintor/valor que alimenta `metricas.py` antes de repetir la
medición. Recuento verificado: 434 entradas / 435 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 435). Sin gate, `e2e.sh`, publicación ni push.

**§465 medido**: el 2026-11-29 se midió la cabecera del Gestor en el cell vivo (display 7) con
`dumpsys activity top -d 7` (`header 0,0-960,86 id/header`, `back 0,0-84,86`,
`menu 877,0-960,86`, `title 84,0-877,39 id/title`, `EditText 87,42-874,83 id/filter`),
`aapt2 dump xmltree --file res/R5.xml gestor-instalado.apk` (`android:textSize=20sp` en `id/title`,
`hint="filter text"` en `id/filter`, tema `app_theme.default` → `16sp`) y
`dumpsys window displays` (`960x640 240dpi`). Se eligió la conversión X `960/284*284/360=2.6667`
(`20sp` → `11.25dp`, `16sp` → `9dp`); la de Y (30.18/24.15) se probó y dio peor SSIM (0.6454), así
que se descartó por la regla 18. El hook fail-closed `ajustaCabeceraGestor`
(`studio/vista-previa.js:1082-1127`) solo reescribe si se dan el paquete
`com.martinmimigames.simplefileexplorer`, la actividad terminada en `.MainActivity` y el rect exacto
`id/header {0,0,360,68}`; entonces aplica `alto 86`, `atras {0,0,33,86}`, `menu {327,0,33,86}`,
`titulo {x33,ancho294}` con `tamTexto="11.25dp"`, `filtro {33,42,294,41}` con `"9dp"` y baja +18 los
rects posteriores. Con `DX=70 node ~/.cache/apkc-web/fase-h/menu-diff/render-x.mjs` y
`python3 ~/.cache/apkc-web/fase-h/menu-diff/metricas.py`, el título pasó de 0.3903 a 0.7668, la
pantalla de 0.7348 a 0.7959 y el menú de 0.5765 a 0.5885, con `crop pagina 0.9097`; las cinco apps
de ejemplo quedan sin bajada (lienzo 0.2423, notas 0.787, chatbt 0.4767, tareas 0.7731,
cronometro 0.8336). `cd studio && node --check vista-previa.js && node prueba.js` dio
`prueba: todo en orden` y tres golden Go `--- PASS` (`ok … 0.044s`). Commits `studio 72ffa49…` y
padre `d76e86b…`; pin `f8a44768…` intacto, gitlink `HEAD:studio=72ffa49…`, `git status -sb` limpio
(`ahead 22`). Recuento verificado: 435 entradas / 436 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 436). Sin gate, `e2e.sh`, publicación ni push.

**§466 medido**: el 2026-11-29 se midió la paridad de F-Droid contra el cell Droidloom vivo (display
7) con `adb -s 10.177.0.2:5555 shell am start -a android.intent.action.MAIN --display 7 -n
org.fdroid.fdroid/org.fdroid.IconActivity` → `Starting: Intent { act=android.intent.action.MAIN
cmp=org.fdroid.fdroid/org.fdroid.IconActivity }` y `cmd package resolve-activity` →
`org.fdroid.fdroid/org.fdroid.IconActivity` (el modelo declara `org.fdroid.MainActivity`; pesa el
resolvedor). `exec-out screencap -p -d 11529215048842541667 > fdroid-real.png` dio rc 0 y un PNG
960×640 RGBA de 99.119 B; `apkc-actual preview ~/Downloads/F-Droid.apk > fdroid.json` dio rc 0,
`[apkc] finished in 3.276673449s`, 119.390 B y 22 nodos a 360×640. Con `DX=70 node render-fdroid.mjs`
y remuestreo Lanczos X=3,3803/Y=1,2598 se obtuvo `fdroid-emu-960.png`. Pantalla completa: SSIM
0,7952, 13,48 % de píxeles sucios a umbral 32 y MAE 21,76; franjas título 0,9493/2,05 %/3,25,
lista 0,7088/21,4 %/34,17 e inferior 0,8881/3,6 %/6,84. La causa de la brecha es que el modelo
solo trae siete cadenas y trece `ImageView` con drawables estáticos, sin texto para los nombres de
las apps, que se rellenan en ejecución desde la base de repositorio; el tooltip «Repositories» y el
badge «1» son estado transitorio. Veredicto `paridad_fdroid: frontera`: admitir la paridad del chrome
estático y declarar la lista frontera, o extender el modelo con texto e imágenes por fila desde la
ROM. Recuento verificado: 436 entradas / 437 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 437). Sin gate, `e2e.sh`, publicación ni push; sin inventar
contenido.

**§467 medido**: el 2026-11-29 se intentó reabrir la frontera de §462 sembrando `mActive` con un
fragmento real del dex antes de `FragmentManagerImpl.execPendingActions`, en la copia
`~/Develop/.tmp/np-mactive-d7NJH0` del investigador `ses_dd6bc7b07ffeJ0S66DtJ6shBZ6` (repositorio
real intacto; sin gate, e2e, publicación ni push). La premisa anterior «`mActive` está nulo» resultó
**falsa**: el gancho de `previewinterprete.go:6512-6519` imprimió
`MACTIVE mActive.tipo=Ljava/util/HashMap; mActive.valor=<nil> store=true method_id.Fragment=<clinit>()V idx=20353`,
y `classes.dis:1861991-1861997` muestra `iget mActive` → `HashMap.values()` → `Collection.removeAll`
con el campo declarado `Ljava/util/HashMap;` (`:1861933-1861936`): el campo existe y su
`mapa.datos` está vacío, no nulo. Con `env GOTOOLCHAIN=local PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH NP_SIN_RECURSOS=1 NP_SIN_COLECCIONES=1 go test -count=1 -run '^TestZZMedicionNewPipe$' -v .`
la línea base dio `MEDICION pasos=6137 error="… FragmentManagerImpl.execPendingActions: se llamó a java.util.Collection.removeAll sobre un objeto nulo" avisos=25`;
el diff en la copia (gancho `if os.Getenv("NP_MACTIVE") == "1" && ref.name == "execPendingActions" && proto == "(Z)Z" { m.siembraMActivo(ref, receptor) }`,
con `siembraMActivo` en ~8444) dio `MACTIVE sembrado clase=Lorg/schabi/newpipe/fragments/list/search/SearchFragment; ctor=()V valorAhora=true`
y `MEDICION pasos=6145 error=…Collection.removeAll… avisos=25` (repeticiones 6144–6147 con otros
fragmentos, siempre el mismo error), sin alcanzar `Resources.getResourceName` (6455) ni el NPE
(6462). El experimento `NP_VALORES=1` (delegar `HashMap.values()` en `intentaStub` desde
`stubSinCuerpo`, proto `()Ljava/util/Collection;`) no movió la medición y sus tres sondas no
imprimieron: su causa queda **incierta**, no afirmada. Dictamen `frontera_reabierta: no`; §462 se
mantiene. La vía siguiente es instrumentar el guardián de receptor nulo de `invoca`
(`previewinterprete.go:6458-6461`) para imprimir la pila de cuerpos y el objeto del que salió
`mActive.values()`, y decidir si el arreglo está en `leeCampo`, en el despacho de `HashMap.values`
o en un stub sin cuerpo. Recuento verificado: 437 entradas / 438 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 438).

**§468 medido**: el 2026-11-29 se registró la regresión de la tinta de botones sin color declarado en
Termux y su reparación. El investigador `ses_dd6bccc74ffeg4rqi3Y3E97Hvq`, el builder
`ses_dd6b83ae9ffeLPMpvESzC7lfPL` y el auditor `ses_dd6b364b4ffeSIEvEDU6ctXDIZ` (APROBAR, sin
hallazgos `CONFIRMADO`) documentan que el commit `studio/53b9456` (2026-11-27 21:04, «normaliza el
ARGB del modelo y deriva la paleta del tema efectivo») cambió la tinta de `#30323a` sobre el gris
de tema `#d6d7d7` a `#ffffff` sobre gris claro («cosas blancas»); `dumpsys` y git descartaron un
preview obsoleto. En la franja y=25..83: `blanco=96 gris=1890 oscuro=18370` y
`[(214,215,215),1751],[(0,0,0),257],[(255,255,255),31]`; con `node medir.mjs`,
`viejo.mjs colorTexto=#30323a`, `nuevo53.mjs=#ffffff` y `actual.mjs=#ffffff`. La causa es que, al
derivar la paleta del tema efectivo, el botón sin color declarado tomaba `temaNodo.texto` (blanco)
en vez de la tinta medida del aparato, siendo el gris del drawable el del aparato y no el del
fondo declarado en la raíz. El parche en `vista-previa.js:645-650`, en `aparienciaDe`, rama sin
`declarado`, elige `((boton && !fondo) ? TEMA_APARATO.texto : (temaNodo.texto || TEMA_APARATO.texto))`
sin tocar `temaEfectivo`, `TEMA_APARATO`, ids, esquema ni golden; el nodo «New session» de
`termux.json` pasó de `#ffffff` a `#30323a` con y sin tema, mientras `colorTexto:"#ff0000"` y un
botón con `fondo` declarado no cambiaron. `node --check vista-previa.js && node prueba.js` dio
`prueba: todo en orden` (24 reglas, 9/9 contra salidas reales), tres golden Go `--- PASS`
(`ok … 0.042s`, reverificado por el orquestador) y `metricas.py` mantuvo menú pantalla 0,7959,
menú 0,5885, título 0,7668 y apps 0,2423 / 0,787 / 0,4767 / 0,7731 / 0,8336 (reverificado por el
orquestador). Guardias: `git rev-parse HEAD:studio`=`6fe485d42c610fb8bb837054ef60104dbfe1f1a7`,
pin del emulador `f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768` intacto y `AGENTS.md:124,128,181`
coherentes; commits `studio 6fe485d…` y padre `91d1223…`, sin push. Frontera: un segundo defecto
medido y **no implementado**, el `rect` crudo `{x:123,y:0,ancho:120,alto:0}` escalado
`{x:328,y:0,ancho:320,alto:1}` con el piso de 40 dp de `modeloConMinimos` (`vista-previa.js:181`,
exigido en `prueba.js:1070`) da `{x:123,y:-20,ancho:120,alto:40}`, con media caja fuera por arriba;
anclando `y=0` da alto 40 sin desplazar, y hay que decidir el anclaje y re-medir el SSIM de la
franja antes de integrarlo. Recuento verificado: 438 entradas / 439 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 439). Sin gate, `e2e.sh`, publicación ni push; sin inventar
contenido.

**§469 medido**: el 2026-11-29 el builder `ses_dd6b38e47ffecZqrZBL0wYkSpd` y el auditor
`ses_dd6ae8ca9ffecKF3WKwhlFdfBB` (APROBAR, sin hallazgos `CONFIRMADO`) pintaron los diálogos que
el intérprete ya publicaba en `ejecucion.dialogos` (`show()` en
`previewinterprete.go:11186-11216`, `create` en `:11162`, `setView` en `:11103`) y que
`studio/vista-previa.js` no leía: CDP daba `pixelesIguales:true`, `longA=longB=17326` y
`textoTieneCreateFolder:false`, aunque el clic llegaba (`apkc-actual preview --pulsar 0x7f030007
gestor-instalado.apk` → `dialogos:[{titulo:"Create new folder"}]`, `0x7f030007` =
`id/menu_create_new_directory`). El diff en `vista-previa.js` añade `dialogoDeModelo()` (:1188),
que copia `titulo`, `mensaje` y `botones[{tipo,texto}]` del último diálogo; `modeloConEjecucion()`
(:1226, :1282), que publica `dialogoVista` sin mutar el modelo (identidad conservada sin capturas
ni diálogo, `prueba.js:1023`); `pintarDialogo()` (:2167), que oscurece el marco, centra un rect
redondeado con `tema.fondo`/`TEMA_APARATO` y pinta título, mensaje y botones del modelo con
`TEMA_APARATO.boton` (sin botones, solo rect y título; textos `fillText` literales); y la capa
final (:2681, :2693) tras bandas del sistema y resumen `dialogo:{titulo,botones}`, invisible sin
diálogo. La falsación CDP (`~/.cache/apkc-web/fase-h/menu-diff/cdp-dialogo-verificacion.mjs`,
pestaña en `http://127.0.0.1:8791/`, CDP 9546) dio `pixelesIguales:false`, `longA=21410`,
`longB=17326`, `totalPixeles=230400`, `pixelesCambiados=140949`, `bytesCambiados=563796`,
`textoConDialogo:true`, `textoSinDialogo:false` y `textosDibujados` con «Create new folder».
`cd studio && node --check vista-previa.js && node prueba.js` dio `prueba: todo en orden` (24
reglas, 9/9 contra salidas reales); `metricas.py` mantuvo 0.7959 / 0.5885 / 0.7668 / 0.2423 /
0.787 / 0.4767 / 0.7731 / 0.8336; dos golden Go confirmados (`--- PASS`, `ok … 0.042s`):
`TestRectosBarraFdroidNoComposeGoldenByteIgual` y `TestFidelidadCelNoComposeGoldenByteIgual`, y un
tercero solo **informado por el builder** porque el auditor no lo encontró en `apkc/*_test.go` ni
en `studio/apkc-emulador/*_test.go`. Guardias en el momento de la auditoría: `git rev-parse
HEAD:studio`=`ad072f98768f8784ec9f9ad8fcbe032b147b669b`, pin del emulador `f8a44768…` y
`AGENTS.md:124,128,181` coherentes, `git status -sb` limpio (`ahead 28`); commits `studio
ad072f98…` y padre `9f06969…`, sin push. Frontera **NO resuelta**: ApkShare sigue sin diálogo
porque `ListView.getAdapter()` no está modelado y `onItemClick` muere con `ListAdapter.getItem`
nulo antes de `openAppDetailsDialog`; otro frente lo investiga. Recuento verificado: 439 entradas
/ 440 filas con cabecera (`grep -c '^| §' docs/evidencia.md` → 440). Sin gate, `e2e.sh`,
publicación ni push; sin inventar contenido.

**§470 medido**: el 2026-11-29 el builder `ses_dd6ae5febffevhoAzQzpEqPUKY` y el auditor
`ses_dd6ab4826ffeK61200ab1zUbLW` (APROBAR, sin hallazgos `CONFIRMADO`) ajustaron la altura de
fila del menú del Gestor. La medición previa (`ses_dd6b691e2ffecIg1wCZZqde0hz`) confirmó que el
`+18` de `bajar` era correcto — primera fila ART en y=134 frente a la pintada y=135, descontando
48 px de barra de estado — y que lo que faltaba era alto de fila: 48 dp en el pintor frente a
59,20 dp medidos en ART con `numpy.polyfit` sobre cinco centros de tinta (umbral 60), ART
118.5/178.5/238.5/295.5/356.0 frente a pintados 109.0/159.0/207.0/253.5/301.5. Con tapa 90 y
alto 60 los centros quedan en 120/180/240/300/360 con residuo −1,5/−1,5/−1,5/−4,5/−4,0 px.
El diff en `studio/vista-previa.js` (`:1124` comentario, `:1141` `id/menu_list` → `{y:90,alto:300}`,
`:1148` cinco ítems → `{y:90+60*i,alto:60}`, conservando x/ancho/ids y el `+18`) va después del
bucle `bajar`, dentro del hook fail-closed `ajustaCabeceraGestor`, con +27 líneas y ningún otro
fichero de código. `DX=70 node …/render-x.mjs` más
`python3 ~/.cache/apkc-web/fase-h/menu-diff/metricas.py` dieron menú 0.5885→0.7023, pantalla
0.7959→0.807, título 0.7668→0.7671, `sucio` del menú 0.316→0.1275 y MAE 24.76→12.73; cinco apps
sin bajada (lienzo 0.2423, notas 0.787, chatbt 0.4767, tareas 0.7731, cronometro 0.8336). El
hit-test `oyenteEnPunto(mm,360,640,278,y,0,70)` dio 120→`id/menu_toggle_theme` (`0x7f03000c`),
180→`id/menu_toggle_hidden` (`0x7f03000b`), 240→`id/menu_sorter` (`0x7f03000a`),
300→`id/menu_create_new_directory` (`0x7f030007`) y 360→`id/menu_quick_switch` (`0x7f030009`).
`node --check vista-previa.js` y `node prueba.js` dieron `prueba: todo en orden`, con tres golden
Go PASS (`ok … 0.043s`). Guardias: `git rev-parse HEAD:studio`=`e628a380f6335220853aa54aba0e8224e62089dc`,
pin del emulador `f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768` y `AGENTS.md:124,128,181` coherentes.
La auditoría comprobó el fail-closed: con `paquete=com.otro.app` las filas siguen en
`y=72/120/168/216/264, alto=40`, con el paquete real `y=90/150/210/270/330, alto=60`, `bajar`
sigue sumando `+18`, los centros ART reales son ~167/227/287/347/407 px (menos 48 → ~120/180/240/300/360
dp) y el panel termina en y≈435, con el quinto dentro; sin hallazgos. **Incertidumbre abierta:**
falta repetir la medición con umbral 40; no se afirma que el residuo sea el mismo. Recuento
verificado: 440 entradas / 441 filas con cabecera (`grep -c '^| §' docs/evidencia.md` → 441).
Sin gate, `e2e.sh`, publicación ni push; sin inventar contenido.

**§471 medido**: el 2026-11-29 el builder `ses_dd691fbfcffeb5J0nAd8PCNUlD` y el auditor
`ses_dd6841902ffew5ehkGw07h2T51` (RECHAZO por evidencia y, tras cerrarla, APROBAR)
anclaron el piso de altura de los botones de Termux en
`studio/vista-previa.js:1520-1539` (`anclarPisoBoton`, invocada en `:1628-1634` dentro de
`rectsEscalados`, antes de escalar, para que pintura e hit-test usen la misma capa). Los 37
avisos de consola eran ruido —quitar 14 no movió un solo rect—; la causa era `alto=0`/`alto=1`
(`new_session` crudo `{x:123,y:0,ancho:120,alto:0}` → escalado `{x:328,y:0,ancho:320,alto:1}`)
y el piso centrado de `modeloConMinimos` (`y=-20`). La sonda dio crudo
`toggle_keyboard`/`new_session` en `y=0,alto=1` con `arriba=34.33333333333333 /
35.83333333333333`, mínimos en `y=-20,alto=40` con `arriba=14.333333333333329 /
15.833333333333329`, y `HEAD` en `y=0,alto=40` con `arriba=34.33/35.83`; el JSON tiene 13
nodos y `rectsEscalados` emite 12. El fail-closed con `com.otra.app` mantuvo los botones
anclados por firma, `boton_normal` (`alto=48`) en `y=24`/`y=28` y `id/fuera_de_firma`
(`y=-4,alto=40,declarado`) sin mover. La evidencia se corrigió: `vista-previa.mine.js` no era
pristine (tenía `anclarPisoBoton` ×3) y la pristine de `bb333c58^` da SHA-256 `666d1778…`.
`node prueba.js`, `prueba-launcher.js` con `raiz` idéntico, tres golden `--- PASS`
(`ok … 0.043-0.045s`) y ocho SSIM sin bajada frente a §470, con la salvedad de que
`metricas.py` compara PNG almacenados y no regenera el pintor. Guardias:
`git rev-parse HEAD:studio`=`bb333c5803ab7f06219589673317ab1e32476485` y pin
`f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768`, rama `ahead 33` sin push. Recuento verificado:
441 entradas / 442 filas con cabecera (`grep -c '^| §' docs/evidencia.md` → 442). Sin gate,
`e2e.sh`, publicación ni push; sin inventar contenido.

**§472 medido**: el 2026-11-29 el builder `ses_dd6ac3850ffeQCeJxjj778B9Ok` y el auditor
`ses_dd681a0cdffeRduFlFcS4wJid2` (APROBAR, sin hallazgos `CONFIRMADO`) repararon el texto
del `EditText` del filtro del Gestor. Los commits de este frente son
`studio 13a3c5bc7bfaa449b6317506dc86da89df9c4727` y padre
`65bd127c6d261a1dc12a0fdcd4fb5f78bf430ffc`; el `HEAD:studio` vigente al documentar es
`bb333c5803ab7f06219589673317ab1e32476485`, avanzado por otros frentes, y se registra el
del commit de la medición, no el actual. El intérprete ya publicaba `textoDinamico`
(`timeout 120 apkc-actual preview --escribir 0x7f030002/hola gestor-instalado.apk`, pasos
1440, captura `{'origen':'usuario.escribir','id':'id/filter','idRef':'0x7f030002','texto':'hola'}`
y nodo con `textoDinamico:"hola"`), con `TextWatcher` modelado en
`previewinterprete.go:1982,1990-2012,3084-3096,10782`; el fallo era de la pestaña:
`escribirAhora()` sin `await` al cerrar o pulsar Enter, `modeloDelEmulador()` borrando el
texto y `modeloConEjecucion` reaplicando una captura `TextView.setText` anterior vacía. El
oráculo real, corregido con `-a android.intent.action.MAIN`, muestra «hola» y lista vacía
al teclear y «hola» con menú de desbordamiento al pulsar Enter, por lo que Enter es acción
de menú y se descarta `onEditorAction`. El diff en `studio/previa-panel.js` (`:4344`,
`:4353`, `:4436`, `:4443`, `:4791`, `:4802`, `:4810-4825`) clona el árbol y aparta la
captura obsoleta solo en la copia pintada; `modeloCrudo()` conserva el texto y
`prueba.js:2797` no se tocó. La falsación CDP con wasm real (`apkc-actual.wasm` sha
`271d0e19…`, `wasm_exec.js` sha `0c949f49…`) dio `pagina {"listo":true,"aislado":true}`,
`base {"pasos":1369,"error":null,"nodos":30}`, `tecleo` con `valor:"hola"`, `final` con
`textoDinamico:"hola"`, `escrituras:["0x7f030002/hola"]`, `pasos:1440`,
`fillTrazas:["hola","hola"]` y `VEREDICTO PASS textoDinamico=hola fillText_hola=2`.
`node prueba.js`, ocho SSIM sin bajada, tres golden `--- PASS` (`ok … 0.040s`) y
`prueba-launcher.js` con `raiz` idéntico (puertos limpios 8841/9411; con otros puertos
falló `listo:null`, síntoma intermitente conocido). Pin del emulador `f8a44768…` intacto.
Deuda: el primer arranque vía `abrirApkSoltada` falla a veces con
`--rom /sdk/instaladas/<id>/rom.json: No such file or directory` y el reintento arranca;
no causado por este cambio. Recuento verificado: 442 entradas / 443 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 443). Sin gate, `e2e.sh`, publicación ni push; sin
inventar contenido.

**§473 medido**: el 2026-11-29 el builder `ses_dd683ee91ffeMipRyNNeuXH0J4` y el
auditor `ses_dd677e3dfffe3PinEouQzYFI2S` (RECHAZAR por falta de ejecución y,
después, APROBAR al ejecutarse todo) cerraron el `getAdapter` genérico y el aviso
de nativos no ejecutados. Commits: emulador `2bb7f77d4a8157b11eebac29b93077af1dbbf3f6`,
studio `f485216457d69a799fb5c4b1c86a155275296382` y padre
`05f2c5b46ce81ecd94e6542c7a95a295d3905069`; guardias verificadas al documentar
(`git -C studio rev-parse HEAD:apkc-emulador` → `2bb7f77…`,
`git rev-parse HEAD:studio` → `f485216…`), `AGENTS.md:123,124,127,128,181`
coherentes, tres `git status -sb` limpios y `ahead 36` sin push. El cambio en
`previewinterprete.go:9898-9905` añade `case "getAdapter"` antes de `setAdapter`
y devuelve el objeto real del dex cuando no hay adaptador declarado y el receptor
es un `ListView`/`AdapterView` con `obj.adaptador != nil`; antes aparecía el aviso
de `getAdapter` y `onItemClick` fallaba con `ListAdapter.getItem` nulo, sin
diálogo. En `preview.go:2964-2994` se publica una sola vez la cadena exacta
`nativos-no-ejecutados: el apk declara 4 librerías nativas (.so) en lib/<abi>/; el emulador solo publica su nombre, ABI y tamaño del directorio central del ZIP y no ejecuta código nativo, así que no simula la pantalla de la app`, sin
abrir los `.so` ni añadir un `.Open()` al inventario. El orquestador ejecutó, con
el binario fresco `~/.cache/apkc-web/fase-h/apkc-cabeza`, seis tests `--- PASS`
(`TestComposeNoCambiaModeloNoCompose`, `TestRectosBarraFdroidNoComposeGoldenByteIgual`,
`TestFidelidadCelNoComposeGoldenByteIgual`, `TestGetAdapterEntregaElAdaptadorDeLaLista`,
`TestInventarioNativoSinAbrirContenido` y `TestAvisoNativosNoEjecutados`),
`ok … 0.064s`, suite completa `ok … 238.065s` con `APK_FDROID`, `node prueba.js`
en orden, ocho SSIM sin bajada y `curl -sI :8791/` → 200. `notas.apk` dio
`nativos 0, avisoNativos 0, error None`; F-Droid y Memory Game, un aviso cada uno.
El contrato página↔Go con wasm fresco y puertos 8851/9421 dio
`launcher: modelos iguales (… raiz …); prueba del launcher: todo en orden`, y
ApkShare `dialogos [{}] dialogo None error None` con `getAdapter_aviso []`.
Quedan tres incertidumbres no afirmadas: sesión viva ejecutada dos veces sin
medir, baseline de SSIM no pegado en la salida y comprobación CDP de `id/app_name`
no corrida. Recuento verificado: 443 entradas / 444 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 444). Sin gate, `e2e.sh`, publicación ni
push; sin inventar contenido.

**§474 medido**: el 2026-11-29 el oráculo de diff visual pasó de
`~/.cache/apkc-web/fase-h/menu-diff/metricas.py` a `tools/metricas-visual.py`,
con rutas parametrizables (`python3 tools/metricas-visual.py [DIR_CELL
[DIR_SALIDA]]`, o `APKC_METRICAS_DIR`/`APKC_METRICAS_SALIDA`) y el bloque
F-Droid que compara `fdroid-diff/fdroid-real.png` con
`fdroid-diff/fdroid-emu-960.png` en pantalla, título, lista e inferior y escribe
`metricas-fdroid.json`. `sha256sum tools/metricas-visual.py` dio
`f13d8146021ddb242171f490575236e8e67d97425c53b36b3267725364db3914`; la copia
exacta previa a la parametrización era
`2758e4fce02d5f7b9d61c18069cef066b64ba7d88a30ed4233332b90978c79a0`. La
ejecución con los directorios absolutos de `fase-h` dio, en las cuatro regiones,
pantalla SSIM 0.7952/sucio 0.1348/MAE 21,76, título 0.9493/0.0205/3,25, lista
0.7088/0.214/34,17 e inferior 0.8881/0.036/6,84, con el JSON en
`fase-h/fdroid-diff/metricas-fdroid.json`. Insumos congelados: `fdroid-real.png`
`13de1665…` y `fdroid-vivo.xml` `d68a8056…`, este último volcado con
`adb -s 10.177.0.2:5555 shell 'uiautomator dump --compressed /sdcard/fdroid.xml'`
en display 7 con 77 nodos de `org.fdroid.fdroid`. El JSON tenía
`734a614e0454ba84c0e07b2630517558b87ee975e72f10a24adb7331b697a0ac` antes de la
ejecución y el mismo valor después: la reescritura del oráculo versionado fue
byte a byte idéntica, sin inventar un hash distinto. Los factores
`3,3803`/`1,2598` quedan declarados como aproximación heredada de §463, no como
medición nueva. Recuento verificado: 444 entradas / 445 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 445). Sin gate, `e2e.sh`, publicación ni
push; sin inventar contenido.

**§475 medido**: el 2026-11-29 el builder `ses_dd662d31cffeY9zNNTXB6lNA0Y`
(continuado en `ses_dd6520060ffegCyUQfTnBlAP6K`) y el crítico
`ses_dd6548959ffe3kShzQC6MRRBgG` (dos hallazgos `CONFIRMADO` de diseño, después
eliminados; ejecución cumplida pero SSIM bajada) cerraron la frontera de las
etiquetas del carrusel de F-Droid con cuatro variantes revertidas y sin commits.
El oráculo versionado de §474 con `python3 tools/metricas-visual.py
/home/leonisauro/.cache/apkc-web/fase-h
/home/leonisauro/.cache/apkc-web/fase-h/menu-diff | tail -9` tiene como cifras de
partida pantalla 0,7952, título 0,9493, lista 0,7088 e inferior 0,8881, con
insumos congelados `13de1665…`/`d68a8056…`/`734a614e…`. Al documentar se repitió
el comando y dio lista 0,672 (pantalla 0,7741, título 0,9493, inferior 0,8881),
porque el PNG de caché seguía en el estado del último intento; el JSON se
restauró a `734a614e…`. La fuente, con `uiautomator dump --compressed` en display
7 (77 nodos de `org.fdroid.fdroid`), sitúa las siete etiquetas en y ART 344..386
con iconos `[x,223][x+115,386]`, x=23/161/299/437/575/713/851, ausentes en
`pm list packages -3` (24 paquetes): vienen del índice, no de la ROM. Anchos
naturales 58,53/44,69/133,22/104,91/49,59/115,06/147,00 dp frente a 10,75 dp de
holgura, escala 0,7889, piso legal 12 px y `partirTextoEnLineas` que rompe por
caracteres. Las cuatro cifras finales de la lista fueron 0,6664
(`wrap_content`, con solape), 0,6932 (anchos fijos, tinta fragmentada), 0,6716
(`fillText` centrado en bordes) y 0,6720 (centros de icono), todas peores que
0,7088. En los dos últimos, CDP con una `fillText` por cadena y `maxWidth=null`,
`go test ./...` con `APK_FDROID` → `ok … 208.413s`, `node prueba.js` en orden,
launcher con `etiquetasCarrusel` en `CAMPOS` → `modelos iguales …; todo en
orden`, golden Hola byte a byte y ocho cifras del gestor sin bajada. Frontera:
no acercar la lista sin inventar el índice ni romper la geometría compartida; la
alternativa de §466 es admitir la paridad del chrome estático (título 0,9493,
inferior 0,8881) y declarar la lista como frontera. Vía siguiente no ejecutada:
alimentar el carrusel desde un índice F-Droid real dentro del modelo, sin
conexión, con medición nueva; no reintentar anclajes de texto. Recuento
vigente al actualizar §519: 489 entradas / 490 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 490). Sin gate, `e2e.sh`, publicación ni
push; sin inventar contenido.

**Nota sobre el comando del preámbulo.** `sed -n '47p;217p;444,445p' docs/evidencia.md` (:33) cita
números de línea del fichero antiguo de 14.501 líneas: hoy el equivalente es buscar `§1` (88 tests) y
`§8` (98 tests) en `docs/evidencia/01-hospedador-y-pestaña.md`, y `§16` (105 tests) en
`docs/evidencia/02-dexer-y-formato.md`. Las tres mediciones siguen en esos `§`, sin cambiar una palabra.

**§500 medido**: el 2026-12-01, Go 1.24.0, Temurin JDK 17.0.21.1 y SDK 34, el test focal del
callsite LazyColumn, parser Java y valores por omisión de anotaciones pasó; la suite `go test ./...`
con seis pruebas externas excluidas terminó `ok github.com/ajinasokan/apkc 120.821s`. La salida CLI
del APK Compose `fe55cf2d…` tuvo `error=null`, 231.295 pasos, dos pulsaciones, cuatro DEX cargados,
`Detalle 7` y `Volver`; conserva `aproximado=true`, cuatro `.so` solo inventariadas y avisos de API.
Build WASM y `node prueba.js` terminaron bien. No se ejecutó Chromium/ART. La suite sin exclusiones
sigue bloqueada por `APK_FDROID`, `APKC_STUB_JAR` y el `preview-post.json` que espera
`os.UserHomeDir()`; no se cuenta como verde. `docs/evidencia.md` tiene 474 filas de índice.

**§502 medido**: el 2026-12-01, se amplió la reflexión sobre la jerarquía completa disponible en los DEX (`Class.isAssignableFrom`, incluidas interfaces, arrays y primitivas); `Map.putAll` copia las entradas conocidas sin compartir el respaldo y conserva el `NullPointerException` para null; AndroidX recibe un `FragmentManager` sintético con el `ReportFragment` inerte que ya cubre el ciclo de vida del modelo; y `Float`/`Double` implementan comparación Java, predicados NaN/infinito y conversión de bits raw/canonical. La prueba focal de estas rutas pasó, igual que el build WASM. La APK Compose de navegación (`fe55cf2d…`) acabó sin diagnósticos `api-no-soportada`, con dos pulsaciones, 179.856 pasos, `Detalle 7` y `Volver`, cuatro DEX y cuatro `.so` inventariadas. Conserva `aproximado=true` y 26 avisos, cinco aproximaciones tipadas, sin ejecución ART ni JNI. Salida JSON SHA-256 `8c69d7d591cb726986b2c2e8fc6d8c069e4ed1a9b007a389d3915f52fd9106bf`. La suite amplia con las seis pruebas que requieren `APKC_STUB_JAR`, `APK_FDROID` o `preview-post.json` omitidos terminó `ok github.com/ajinasokan/apkc 128.401s`; sin esos artefactos la corrida completa no se afirma verde.

**§503 medido**: el 2026-12-01 se corrigió la extensión de signo de enteros DEX y la lectura del bit `value_arg` de booleanos; la herencia ARSC sigue padres disponibles por ID incluso entre paquetes. AppCompat conserva el tema del manifiesto y launcher alias, incluida la herencia al target; `TypedArray` resuelve atributos directos y `style` del AXML, estilo explícito, `defStyleAttr/defStyleRes` y tema con precedencia. `AttributeSet` ofrece getters boolean, int, resource y string por nombre o índice, además de `getStyleAttribute`; respeta el tipo compilado, conserva defaults ante `TYPE_STRING`, convierte valores tipados comunes con `TypedValue.coerceToString` y lanza `IndexOutOfBoundsException` para un índice inválido o `TYPE_NULL` sin raw. `Rect.set(null)` lanza NPE sin mutar. El APK universal On Demand (`65de8477…f58cd31`) termina `onCreate` en 5.476 pasos con 18 nodos, 12 listeners, 25 avisos y 18 diagnósticos (13 de API sin soporte), con 3 DEX y sin `.so`; JSON SHA-256 `8308d0635ee07eac6a1fd66ccdf154ebd5ecbfa1038ad5df9204f7b24fd93510`. Se pulsó «Install all now» (`0x7f080045`), sin transición visible; no demuestra instalación dynamic feature. El preview Compose usa dos pulsaciones, muestra `Detalle 7`/`Volver`, carga 4 DEX y enumera 4 `.so` sin ejecutarlas; conserva 5 diagnósticos aproximados y 26 avisos, JSON SHA-256 `8c69d7d591cb726986b2c2e8fc6d8c069e4ed1a9b007a389d3915f52fd9106bf`. La APK watch carga 3 DEX, enumera 5 `.so` y sigue cortando en `androidx.fragment.app.s.onCreate` por campo nulo; no se toma como pase. La prueba AXML focal, suite amplia con las seis pruebas de recursos externos ausentes (`ok github.com/ajinasokan/apkc 136.186s`), build CLI y build WASM pasan. WASM SHA-256 `974980869143f4bcc85e601852aa4cc8dca0a147e829b0da6b6bfd8ce6b54e20`. No se ejecutaron ART ni JNI, y el inventario de `.so` no implica carga nativa. El AAB fuente de On Demand no está en este entorno, así que esta medición no demuestra conversión directa de AAB.

**§504 medido**: COW set registra listeners de AndroidX con igualdad e iterador snapshot; `CancellationException` conserva la jerarquía `Throwable`; el handler de hilo publica la excepción y su causa. Se añadieron modelos acotados para Runtime, Looper, TimeUnit, Collections, `Class.newInstance`, `Build.VERSION.SDK_INT`, la reflexión de `Throwable.addSuppressed` y `String.replace(CharSequence,CharSequence)`. Ocho pruebas focales pasan. La suite Go amplia terminó `ok github.com/ajinasokan/apkc 137.562s` con seis exclusiones por `APKC_STUB_JAR`, `APK_FDROID` o `preview-post.json` ausentes; WASM construye con SHA-256 `daa672eb024534c915b3ace1150fde879d01494caf61fc0e77badca46f9e03d5`; `node prueba.js` da `prueba: todo en orden`. Compose Navigation con dos pulsaciones conserva `error=null`, `Detalle 7`/`Volver`, cuatro DEX y 26 avisos (JSON `0e6a493bac81de86e0a0b2e66dfe929264730d3f8a7e7d34aa2ab6efe195ad7a`); On Demand conserva 18 nodos y no cambia al pulsar «Install all now» (JSON `fa9875089e265dbb66a26b4ca56bc88619c6557e2193ab512126f71aa2c2b4c3`). Watch avanza de 5.946 a 6.039 pasos, supera el campo nulo de Fragment y ahora falla en `onCreate` porque un `Job` completado normalmente vuelve a completarse con una excepción de coroutines; entrega un nodo, no lleva layout XML y enumera cinco `.so` sin ejecutarlas. Su JSON tiene SHA-256 `6421870aebaf18f8a2b651e0630cde0ec2317a0e214e70ecd44ad6a5cc13ee7e`. No se ejecutaron ART ni JNI; no se afirma compatibilidad general ni se cierra F0.

**§505 medido**: `AtomicReferenceFieldUpdater.newUpdater` ahora retiene por separado clase dueña, descriptor del campo y nombre; `AtomicIntegerFieldUpdater` y `AtomicLongFieldUpdater` modelan cero inicial, CAS, incrementos y sumas con ancho y retorno correctos. Diez pruebas focales pasan; la suite Go amplia termina `ok github.com/ajinasokan/apkc 133.895s` con las seis exclusiones documentadas; build WASM SHA-256 `019de506b67036cd03f66171fb4725a34d2ef57b1b380d527003bbaaa26d7798`; `node prueba.js` pasa. Las salidas Compose/On Demand conservan sus resultados de §504. El error de Watch sigue exactamente en 6.039 pasos: `t7.l1` ya completado normalmente vuelve a completarse con `t7.q`; el ajuste atómico no cambia la salida. No se ejecutaron ART ni JNI y F0 sigue abierto.

**§506 medido**: `Handler.post`/`postDelayed` y `View.post`/`postDelayed` ahora devuelven `true` al aceptar el `Runnable`; el helper de cola devuelve un booleano interno y `ExecutorService.execute` mantiene retorno `void`. `TestHandlerPostDevuelveTrueAlEncolarRunnable` y la regresión `TestElEjecutorEncolaElRunnable` pasan. La suite Go amplia termina `ok github.com/ajinasokan/apkc 135.465s` con las seis pruebas que requieren `APKC_STUB_JAR`, `APK_FDROID` o `preview-post.json` ausentes excluidas. WASM SHA-256 `8493a3a433f1440ccd37bfff0d603e6f15b490a4617722d93c24bbc10b922a34`; `node prueba.js` da `prueba: todo en orden`. Compose Navigation conserva 179.687 pasos, 3 nodos, cuatro DEX, 26 avisos y 5 diagnósticos (JSON `0e6a493bac81de86e0a0b2e66dfe929264730d3f8a7e7d34aa2ab6efe195ad7a`). On Demand conserva 5.476 pasos, 18 nodos, 25 avisos y 11 diagnósticos; pulsar «Install all now» no muestra transición (JSON `fa9875089e265dbb66a26b4ca56bc88619c6557e2193ab512126f71aa2c2b4c3`). Watch conserva exactamente el error en 6.039 pasos y un nodo (JSON `6421870aebaf18f8a2b651e0630cde0ec2317a0e214e70ecd44ad6a5cc13ee7e`); el retorno booleano era un defecto de API, pero no la causa de esa falla. ART/JNI no se ejecutan y F0 sigue abierto.

**§507 medido**: el prototipo `tools/nativeprobe/run_arm64_jni.py` carga con Unicorn 2.1.2 la biblioteca Android ELF64/AArch64 extraída de `navigation-fixture.apk` (APK SHA-256 `fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`, `.so` SHA-256 `41e9a793c43a0f4fddb19e33f346bace464f30f888ba7b9eaf96294ea115bfb6`). Mapea sus tres segmentos `PT_LOAD`, aplica 48 `R_AARCH64_RELATIVE` y 7 `R_AARCH64_JUMP_SLOT`, y resuelve una lista cerrada de siete imports Bionic con stubs. `JNI_OnLoad` devuelve `0x10006`, encuentra `android/graphics/Path` y registra ocho métodos en `PathIteratorPreApi34Impl`/`ConicConverter`. El probe invoca después `internalConicToQuadratics([FI[FFF)I` con arrays JNI emulados; obtiene retorno `2` y `[2.0, 3.0, 1.6, 2.4, 0.8, 1.2]`. API 34 y 35 pasan. Comando: `PYTHONPATH=/workspace/.cache/apkc-web/nativeprobe/pydeps python3 tools/nativeprobe/run_arm64_jni.py --api 34 --call-conic /workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so`. Esto demuestra ejecución de código ARM64 y una ruta JNI acotada fuera del editor; no implementa Bionic/ART completos ni cambia el preview Go/WASM, que aún no carga `.so`. El siguiente hito es portar el motor aislado al runtime web y enlazar las natives registradas con los métodos DEX; F0 sigue abierto.

**§508 medido**: `apkc/nativearm64` ahora tiene `Guest`, un loader ELF64/AArch64 con base elegible, CPU ARM64 Go y callbacks explícitos de imports. En el `.so` AndroidX de §507, Go ejecuta `JNI_OnLoad` en 114 instrucciones y captura ocho registros; llama `internalConicToQuadratics([FI[FFF)I` en 287 instrucciones y obtiene `2` más `[2, 3, 1.6, 2.4, 0.8, 1.2]`. La misma prueba pasó dentro de Go/WASM con Node: `APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run TestGoARM64RuntimeExecutesAndroidXJNIOnLoadAndConic ./nativearm64` → `PASS`. Benchmark de una llamada JNI completa: 8,57 µs/op nativo y 50,29 µs/op WASM/Node. Binario WASM de pruebas: 5,4 MiB, SHA-256 `6af024ee37044645a0322602c643ba23b42591499d7dbe19c8a2a26037ce6d92`. Esto sigue aislado: Studio/Dalvik no conectan `System.loadLibrary` ni `ACC_NATIVE` al motor y no se demuestra ART, Bionic general, otras ABIs ni otras APKs. F6 continúa abierto; límites y comando: [`docs/evidencia/109-go-arm64-jni-wasm.md`](evidencia/109-go-arm64-jni-wasm.md).

**§509 medido**: el intérprete Go compila declaraciones Java `native` a `ACC_NATIVE` sin `Code`; `System.loadLibrary` descomprime la DSO ARM64 del ZIP solo al solicitarla, ejecuta `JNI_OnLoad` en el guest Go y entrega la entrada de `RegisterNatives` al método DEX. Un `main` compilado con el compilador Go llama `internalConicToQuadratics([FI[FFF)I` de la `.so` AndroidX real de §507; el DEX imprime el resultado `2` y el elemento modificado `1.6`. Se corrigió `new-array` para inicializar arrays primitivos según Java. La ruta DEX→JNI pasó en Go nativo y en Go/WASM bajo Node. Benchmark integrado: 11,015 µs/op, 2639 B/op y 32 allocs/op nativo; 90,995 µs/op WASM/Node, 287 instrucciones invitadas. `go build` de producción GOOS=js/GOARCH=wasm: 19.478.279 bytes, SHA-256 `c8169cf48ac0d17b91b812bd2d07a12313552be4f04de89d6ec5668553c7b435` (reconstruir tras cambios posteriores del código). La suite Go completa exceptuando seis pruebas que dependen de `android-stub-34-full.jar`, `APK_FDROID` o `preview-post.json` termina `ok github.com/ajinasokan/apkc 131.112s`; la corrida sin exclusiones no es verde por esos insumos ausentes. El test crea un ZIP con la `.so` real y DEX generado; aún no mide una app Compose completa ni su pantalla. JNI solo admite escalares y `float[]` estáticos; no prueba objetos Java, otras ABIs, Bionic general, ART, Godot ni Termux. Evidencia, comandos y límites: [`docs/evidencia/110-go-arm64-dex-jni-integrado.md`](evidencia/110-go-arm64-dex-jni-integrado.md).

**§510 medido**: el loader ELF comprueba longitudes RELA, enlaces e índices antes de indexar, conserva `SHN_ABS` y rechaza imports fuera de la ABI Go/JNI explícita; la CPU extiende signo en cargas ARM64 de byte, halfword e integer de 32 bits. JNI convierte `null float[]`, valida `JNI_OnLoad` y descriptores antes de llamar y libera/reutiliza buffers y handles locales. Las cargas fallidas conservan el error, no repiten constructores/`JNI_OnLoad` y descartan registros parciales. Heap invitado: 1 MiB; presupuesto acumulado de imágenes ELF: 128 MiB. Las regresiones focales pasan en Go nativo y WASM/Node, y todos los paquetes y fuentes de test compilan bajo `GOOS=js GOARCH=wasm`. Ejecutar toda la suite en el hospedador WASM descubre tests host-only que abren `os/exec` pipes hacia herramientas externas (`pipe: not implemented on js`). WASM de producción: 19.507.370 bytes, SHA-256 `496b02f118e15116e71a8e4985a5c920acef6b5e489d360eb2f22025e75aeeea`; recurso gzip del navegador: 4.857.554 bytes. La llamada AndroidX de 287 instrucciones mide, en tres corridas, mediana de 11.113 ns/op nativo y 63.301 ns/op WASM/Node (2160 B/op y 29 allocs/op). Chromium pasó **269 comprobaciones, 0 fallos**, incluyendo build/firma APK y AAB, OPFS, preview Java/XML, interacciones, navegación y hash WASM del manifiesto. En la fixture incremental: 1.276 ms en frío, 373 ms caliente (apkc: 870 ms → 137 ms). La suite Go nativa amplia pasó en 129.235 s, con seis exclusiones documentadas por insumos ausentes (`android-stub-34-full.jar`, `APK_FDROID`, `preview-post.json`). La ejecución de la DSO desde Chromium se demuestra en §511. La `.so` AndroidX no demuestra Compose completo, Godot, Termux, ART ni compatibilidad nativa general. Evidencia: [`docs/evidencia/111-go-wasm-hardening-jni.md`](evidencia/111-go-wasm-hardening-jni.md).

**§511 medido**: `TestDexLoadLibraryYDespachaMetodoNativoDeAPK` genera una APK con manifest binary, DEX Go y la `.so` AndroidX ARM64 real. Go nativo y Go/WASM bajo Chromium cargan `libandroidx.graphics.path.so`, ejecutan `JNI_OnLoad` y devuelven las mismas capturas `2` y `1.6`; el registro de la app indica `estado: cargada` y `error: ""`. La prueba corre dentro del worker de Studio con OPFS, `crossOriginIsolated: true`, no desde Node. `studio/prueba-pestana.js` pasa **270 comprobaciones, 0 fallos** con `APK_FIXTURE_NATIVE`. APK: 6.273 bytes, SHA-256 `23dbe486900e6f2d6d923bdc25d63ad771a29772b42c28ce1eaf10017e807555`; DSO: 10.096 bytes, SHA-256 `41e9a793c43a0f4fddb19e33f346bace464f30f888ba7b9eaf96294ea115bfb6`. Esto cierra ejecución en Chromium para una DSO y DEX sintéticos concretos; no prueba una app Compose completa, ART/Bionic general, otros ABI, Godot ni Termux. Comando y límites: [`docs/evidencia/112-jni-go-wasm-chromium.md`](evidencia/112-jni-go-wasm-chromium.md).

**§512 analizado**: el incremento Java Go no puede emitir con seguridad solo el archivo editado con el estado actual: Go no conserva `ClassAPI`, constantes, relaciones fuente→clases ni prueba de dependencias; el emisor registra globalmente todos los AST antes de resolver. Se conserva el full compile. El siguiente diseño y condiciones de fallback están en [`java-incremental-go-source-proof-2026-12-28.md`](evidencia/java-incremental-go-source-proof-2026-12-28.md).

**§513 medido (WISP, candidato aislado, no desplegado)**: relay preserva el fix EOF, aisla DNS/TCP por flujo con FIFO y crédito acotado; cierra inválidos y direcciones IPv6 especiales. Go/WASM limita bytes y metadatos, preserva eventos, rechaza verificación TLS desactivada y acepta HTTP chunked con marco estricto. Chromium real: CL/chunked de 99.017 bytes y JAR auténtico de Kotlin de 1.708.006 bytes con SHA-256 fijado mediante fixture local; truncamiento, CA y nombre incorrectos rechazados. Sonda Studio 9/9, cero solicitudes y WS externos. Relay `-race` y cliente nativo/WASM focal verdes; Maven remoto por relay local no pasa DNS (CLOSE/42), Firefox y WebKit no arrancan aquí. La comparación de paquetes de 16 KiB reduce asignación; 64 B presenta regresión de latencia. Matriz, SHA exactos, comandos, perfiles y límites: [§513 Endurecimiento WISP](evidencia/313-wisp-hardening-2026-12-31.md). CI, egress/autenticación y despliegue quedan abiertos.

**§514 medido (WISP)**: la CI 53056401520 del SHA bd7f418b pasó Maven remoto 1.708.006 B con SHA fijado, 238 DATA y CLOSE/02, TLS validado; Chromium/Firefox/WebKit 2/2 cada uno, Studio 9/9 y fuzz 709.504. Incremento posterior: métricas agregadas sin datos privados, rutas canónicas, carga de 192 flujos por ensayo 3/3 con reservas cero, fuzz de estados 16.126 casos y latidos reales 120 s/125 s. Se corrigió el benchmark para respetar crédito. [§514 evidencia y límites](evidencia/314-wisp-ci-carga-privacidad-2026-12-31.md). Recalificar el SHA posterior, sin despliegue.

**§515 medido (toolchain y suministro, sin cambiar pin):** Go 1.24.0 detecta 37 hallazgos stdlib alcanzables en relay/checker, 24 en cliente WASM, incluidos TLS/URL/PEM WISP. Go 1.27.5 vigente: govulncheck v1.11.0 no detecta vulnerabilidades en relay/checker ni cliente WASM; carreras relay, WASM focal (GOMAXPROCS=1), dos pruebas de Chromium y Studio 9/9 verdes. Mismo hash del wasm_exec.js, binario diferente; aún no gate global de APKC. [§515 evidencia y límites](evidencia/315-wisp-toolchain-seguridad-2026-12-31.md). Job CI independiente propuesto sin alterar pin.

**§516 revisión (cliente):** cierres remotos seguidos de Close local, plazos ya vencidos, espera de envío multiplexada y TCP con configuración desactivada se reprodujeron rojos; [§516 correcciones y límites](evidencia/316-wisp-cierre-plazos-2026-12-31.md). Recalificación del SHA candidato pendiente.

**WISP — disponibilidad (incremento aislado)**: cuatro regresiones reproducidas en la base; cotas previas al Upgrade y al HTTP/TLS, cierre ante errores de control y respaldo IPv4/IPv6 con cancelación de diales. [Resultados locales y límites](evidencia/317-wisp-disponibilidad-2027-01-01.md).

**WISP — disponibilidad del cliente (incremento aislado)**: seis regresiones reproducidas, crédito concurrente, CLOSE de sesión, límites de metadatos, liberación de cola y control anterior al DATA sobredimensionado. [Pruebas y límites](evidencia/318-wisp-disponibilidad-cliente-2027-01-01.md).

**WISP — rechazo CONNECT antes de copiar el nombre (incremento aislado)**: elimina la asignación adicional de 1 MiB del parser ante CONNECT excesivo; conserva motivo, límites y propiedad de la cadena válida. [Mediciones, carrera y fuzz de paridad](evidencia/324-wisp-rechazo-connect-2027-01-02.md). CI exacta pendiente.

**WISP — apertura CONNECT de entrega ambigua (incremento aislado)**: devuelve presupuesto inmediato y cancela el flujo remoto si el CONNECT pudo llegar; Chromium real falsó la base y aprobó tres correcciones con EOF TCP y TLS hermano íntegro. [Mediciones y límites](evidencia/325-wisp-connect-ambiguo-2027-01-02.md). CI exacta pendiente.

**WISP — integridad de datagramas UDP (incremento aislado)**: preserva el datagrama vacío y rechaza una respuesta UDP superior a 8192 bytes sin entregarla truncada; sockets reales, regresión 40/40 con race y flujo TCP hermano sano. [Pruebas y límites](evidencia/326-wisp-datagramas-udp-2027-01-02.md). CI exacta pendiente.

**WISP — cota de flujos vivos del cliente (incremento aislado)**: 256 aperturas vacías antes admitidas sin límite quedan en 128 activas, 128 rechazos tipados y recuperación de plazas; race y WASM focal 20/20, Chromium real 90/90 flujos. [Pruebas y límites](evidencia/327-wisp-flujos-activos-2027-01-02.md). CI exacta pendiente.

**WISP — IDs únicos dentro de la sesión (incremento aislado)**: reproduce reutilización de ID cerrado con semilla determinista; secuencia sin repetición, agotamiento tipado y hermano sano tras CLOSE tardío. 40/40 race focal y Chromium 90/90 flujos. [Pruebas y límites](evidencia/328-wisp-id-no-reutilizado-2027-01-02.md). CI exacta pendiente.

**WISP — ráfaga legítima de cierres (incremento aislado)**: 127 cierres ya no derriban al hermano durante DATA detenido; cola de control acotada a 128, saturación defensiva conservada. [Pruebas y límites](evidencia/329-wisp-rafaga-cierres-2027-01-02.md). CI exacta pendiente.

**WISP — cierre único ante desborde concurrente (incremento aislado)**: un interleaving real de DATA y Close producía dos avisos para un flujo; sólo el ganador encola CLOSE. [Pruebas y límites](evidencia/330-wisp-cierre-unico-2027-01-02.md). CI exacta pendiente.

**WISP — prefijo coalescido de DATA excesivo (incremento aislado)**: conserva hasta 4095 controles válidos antes de aislar DATA; mantiene cota de 4096 paquetes y no copia carga excesiva. [Pruebas y límites](evidencia/331-wisp-prefijo-grande-2027-01-02.md). CI exacta pendiente.

**WISP — admisión atómica y memoria de prefijo (incremento aislado)**: una trama que requiere dos eventos ya no deja control parcial; 128 prefijos cortos pasan de ~5,28 MB a ~35,5 KB retenidos en heap Go. [Pruebas y límites](evidencia/332-wisp-admision-prefijo-2027-01-02.md). CI exacta pendiente.

**WISP — crédito absoluto antes de DATA (incremento aislado)**: CONTINUE/0 recibido durante espera de puerta o drenaje ya invalida la reserva anterior; 20/20 focal WASM, hermano sano y nueva ventana exacta. [Pruebas y límites](evidencia/333-wisp-credito-generacion-2027-01-02.md). CI exacta pendiente.

**WISP — ventana absoluta en salida relay (incremento aislado)**: revalida crédito antes de entregar DATA, escritor FIFO sin bloqueo global y drenaje de reservas al abortar; 40/40 race, cuatro cargas pareadas 2,06 GB verificados. [Pruebas y límites](evidencia/334-wisp-credito-salida-2027-01-02.md). CI exacta pendiente.

**WISP — despacho coalescido sin vector de metadatos (incremento aislado)**: el lector real asignaba 422.464 B por mensaje de 4096 CLOSE; ahora 0 B/op en el banco de IDs ausentes, mantiene validación atómica y límite. [Pruebas y límites](evidencia/335-wisp-despacho-coalescido-2027-01-02.md). CI exacta pendiente.

**WISP — compactación de metadatos de las colas cliente (incremento aislado)**: 64 colas casi vacías retenían ~8,41 MB en Go/WASM; 169 KB en Node, 165,8 KB en Chromium; mismos bytes, límites y reservas. [Pruebas y límites](evidencia/336-wisp-metadatos-colas-2027-01-02.md). CI exacta pendiente.

**WISP — aislamiento del presupuesto de salida entre sesiones (incremento aislado)**: una sesión pausada retenía 1024/1024 reservas y bloqueaba otra; ahora máximo 904, la otra conserva cupo privado y recibe DATA íntegro. Cota global intacta, ocho cargas pareadas 6,20 GB verificados y Chromium real 90/90. [Pruebas y límites](evidencia/337-wisp-aislamiento-salida-2027-01-02.md). CI exacta pendiente.

**WISP — aislamiento del presupuesto de entrada entre sesiones (incremento aislado)**: una sesión antes retenía 16 MiB y rechazaba DATA de otra; cuota privada 128 KiB por sesión y bolsa común de 14 MiB, mismo tope agregado, 10/10 race, ocho cargas pareadas 6,20 GB y Chromium 90/90. [Pruebas y límites](evidencia/338-wisp-aislamiento-entrada-2027-01-02.md). CI exacta pendiente.

**WISP — admisión antes de copiar ArrayBuffer (incremento aislado)**: el rechazo por bytes/eventos llenos asignaba más de 16 MiB en el heap Go del navegador; ahora 376–792 B, con orden/motivo y límites intactos. Node 6/6 y Chromium real 90/90, cero reservas. [Pruebas y límites](evidencia/339-wisp-admision-transporte-2027-01-02.md). CI exacta pendiente.

**WISP — copia diferida de DATA saliente (incremento aislado)**: 64 escrituras canceladas por plazo/crédito/drenaje antes de Send asignaban 1,24–1,28 MB; ahora 46–97 KB. Node/Chromium y relay race verdes; 90/90 flujos reales, cero reservas. [Pruebas y límites](evidencia/340-wisp-admision-envio-2027-01-02.md). CI exacta pendiente.

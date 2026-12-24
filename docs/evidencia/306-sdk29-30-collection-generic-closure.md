# §306 — cierre genérico List/Collection de API29/30, privado

Base de código f68d503895d3a005540097948a016ec8ab759f79.
Entrada SDK privada exacta de §304–305. Sin cambios al compilador,
generador Go, catálogo o distribución. No se promueve la SDK.

## Grafo completo histórico, sin cortar dependencias

El bloqueo de §300 List→Collection→Stream→Collector→
Collector.Characteristics desaparece tras la forma enum validada.
Recalculamos el mismo grafo conservador de **todos los miembros**
de cada owner a partir de las declaraciones API exactas de 29/30
y el extractor de firmas fijado, conservando la cuarentena
documentada de OutputConfiguration (declaración histórica con
T sin ámbito; no se corrige por inferencia).

Para la raíz Java genérica solicitada java/util/List, ambos niveles
tienen exactamente 43 owners en el cierre, ningún rechazo directo.
El algoritmo de selección usa la raíz de clase provista y
referencias completas de las firmas de clase y de método, incluyendo
tipos parametrizados y enclosing owners; no introduce firmas
por nombre de app o método. Se prohíbe cualquier owner con
conflicto, descriptor ausente, requisito desconocido o source issue.
El límite de presupuesto se fija al máximo medido (24 clases
modificadas, 133 firmas de método).

SCC no trivial principal (8 owners, atomizado como un todo):

- java/util/Collection, java/util/Set
- java/util/stream/Collector, DoubleStream, IntStream, LongStream,
  Stream y Stream$Builder

Otra SCC de 2 owners: Class y reflect/Constructor, ya exacta.
List es un singleton que depende de la SCC central, no se arregla
por separado. El cierre también incluye Optional, BaseStream,
funciones java.util.function, wrappers numéricos y Enum. La
variante full contiene la totalidad de la cohorte histórica, no
un subconjunto escogido de métodos.

**Tres formas acotadas requieren prueba específica de compilador
antes de promocionar el full** (exactas de fuente):

- Enum.valueOf: <T:Ljava/lang/Enum<TT;>;>(Ljava/lang/Class<TT;>;Ljava/lang/String;)TT;
- Optional.orElseThrow: <X:Ljava/lang/Throwable;>(Ljava/util/function/Supplier<+TX;>;)TT;^TX;
- BaseStream: <T:Ljava/lang/Object;S::Ljava/util/stream/BaseStream<TT;TS;>;>Ljava/lang/Object;Ljava/lang/AutoCloseable;

La variante leaf sólo contiene uniones de cierres **completos** que no
alcanzan ningún owner con una de estas nuevas cotas. No parte una SCC
ni deja medio owner. 30 owners del cierre, 12 entradas modificadas,
12 class Signatures + 12 method Signatures, iguales en ambos niveles:
Comparable concreto de Double/Integer/Long, ListIterator,
BiConsumer, DoubleFunction/IntFunction/LongFunction,
ObjDoubleConsumer/ObjIntConsumer/ObjLongConsumer y Supplier.
No añade List/Collection/Stream/Optional/Enum nuevos todavía;
es una etapa independiente segura para medir sus tipos.

## Prueba de flags/descriptor/rollback y reproducciones

Fuente current.txt y reporte signature meta con pines exactos
§300–301. Inventario de flags del volcado separado §300:
`465a32d76bf713f00ea8fbaa14bd585c33f62a8f2ba07f0341415c5bf73bbf23`.
Verificamos jerarquía, flags de clase/InnerClasses, descriptor e
identidad exacta de **todos** los métodos candidatos de cada owner.
No se sobrescribe una Signature existente. Se exige normalización
compile-only documentada: abstract implícito de interfaces, Code
inerte de default/static interface, native de stub de clase
sin Code. Se verifica el Code de default/static explícito byte por
byte como aconst_null/athrow con slots correctos. La única
diferencia de flags de clase histórica en el cierre es la forma
enum final de Collector.Characteristics ya probada §302, sin
cambiar aquí su forma.

Las nuevas firmas de método con flags verificados:
29: 79 abstract implícitos, 8 default interface, 9 static
interface (incluye 3 varargs), 8 native públicos, 4 native
estáticos y 1 native final =109.
30: 79 abstract implícitos, 8 default interface, 33 static
interface (incluye 5 varargs), 8 native públicos, 4 native
estáticos y 1 native final =133.

|API|Full class+method Signature|Plan SHA-256|Full SHA-256|Leaf SHA-256|
|---|---|---|---|---|
|29|23 + 109|ddf8bf67c59f24cccb447288c7bee7ff0ae1d567331679e81d380ace6a485cf6|2881cacf79f1172576e97ad5c17edca33782e34305a446046de2c2493f462f9f|919cc3e7954788289f508a7296c1a6cbb5758041af74f49c3198f9e9d63fbbdd|
|30|23 + 133|3105dbcf4712397ef77ebb3eae0ba13fc0089c30094fbb05bebea572a372c099|d841d52f2008dc5af7c50f9847b2f8004b29073d90216e72bcdaae43a40f2fec|1557032b667f6b6e1c83b73363649cd4587dabc4197c26e79e8a894be83219f6|

Full modifica 24 entradas de clase (23 class attrs, 109 o 133
method attrs); leaf 12. Los cuatro resultados tienen replay
byte-idéntico. Verificador independiente comprueba inventario
ZIP igual, entradas ajenas iguales, flags/hierarquía/fields/
descriptores/cuerpos intactos y reversión byte exacta por clase
de las adiciones de Signature. El primer chequeo de reconstrucción
independiente detectó diferencia en el orden de índices del pool
al insertar la firma de clase después de las de método; se corrigió
el **verificador** a clase-primero, sin cambiar ningún candidato.
Después ambos verificadores pasan y todas las firmas seleccionadas
quedan exactas contra fuente. Recibos:
29 `321c6be1c634f366f2a17087367836ef6fd12141e5253eeb1a869c5857739525`;
30 `20b912bcffbfcf2c048a97d40cf427404a069ee984a7491ab4e7cb94e4963110`.

## Javac real, 47/47

JavaCompiler API del JDK17.0.12, source/target 8, bootclasspath exacto.
La base previa rechaza los tres casos válidos por tipos raw/faltantes;
los candidatos leaf aceptan funciones tipadas pero rechazan aún
List central y formas acotadas. Full29/30 y oficial34 aceptan los
tres positivos y rechazan las ocho pruebas negativas por nivel.
11 aceptaciones válidas emiten una clase cada una, idénticas byte
por byte por fixture, los otros 36 casos dejan cero clases.

| Fixture positiva | Clase SHA-256 |
|---|---|
| LeafFunctionsGood (Supplier/BiConsumer/IntFunction) | a2a382df0daa18f96771493a9cb6e2f589db26141f6183b8c99a062876ea0079 |
| CollectionGood (List/Collection/Iterable/Iterator/ListIterator/Spliterator/Stream/Collector/Builder/BaseStream/Optional) | 8803cb5b9990abb4d8cdfe448d1f9688620fd885f4b17f880bfc3139cac633a5 |
| BoundedMethodsGood (Enum.valueOf F-bound; Optional.orElseThrow con Supplier de IOException) | 34a168a50028f6ebad31715989a15c410efe2d35bb92d55152f7e6054b75108c |

Negativos full/reference: get/retorno incorrecto, asignación
invariante Collection, Stream de tipo incorrecto, BaseStream
cota incompatible, Enum.valueOf(Class<String>), Optional con
Supplier<String> inválido, y **excepción comprobada IOException
sin declarar/capturar**; además LeafFunctionsBad. Confirmación de
diagnósticos específicos y cero clases. Resumen:
`c7b2ccb015ccb0b6f1301b9bcf883da382cf7f70934360f0bba93210f92d7e52`.
9 pruebas nuevas guard/SCC; suite Python 72/72.

## Reproducción privada

```sh
cd tools/androidjar/signaturemeta
python3 -m unittest discover -p 'test_*.py'
./replay_collection_closure29_30.sh API CURRENT_TXT REPORT_JSON SOURCE_INVENTORY ARGUMENTED_ENUM_BASE NEW_DIR
python3 verify_collection_javac.py JDK_BIN BASE29 BASE30 LEAF29 LEAF30 FULL29 FULL30 VERIFIED29_JSON VERIFIED30_JSON GOOGLE34 NEW_RESULT_DIR
```

Los scripts verifican pines, planes y salidas nuevas. No descargan,
instalan, ejecutan o publican SDKs. El javac medido demuestra la
forma histórica compilable de la cohorte, no el compilador propio:
**§307** mide el owner Android nongeneric PackageManager en una
variante privada posterior al cierre: 17/19 firmas completas,
coinciden con fuente/referencia34 y atraviesan javac.
**§308** mide ya el compilador propio WASM del pin 926906a:
la cota BaseStream y la inferencia acotada Enum.valueOf/Optional
funcionan en testigos aislados, pero quedan un cast intermedio
omitido, un literal de clase cualificado que no parsea y ausencia
de comprobación de excepciones verificadas. Owner tipado pasa
los casos acotados medidos. Ver
[§307](307-sdk29-30-typed-instance-owner-private.md) y
[§308](308-sdk29-30-collection-owner-wasm.md).
No se declara compatibilidad completa ni runtime.

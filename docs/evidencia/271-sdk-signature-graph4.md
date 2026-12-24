# §670 — Ronda 4 de Signature y explicación del bloqueo residual

`--round 4` sobre los SHA exactos de §669, mismas reglas y
presupuesto. Cuatro raíces seleccionadas automáticamente, cero métodos:
StringTokenizer (Enumeration<Object>), UUID (Comparable<UUID>),
Delayed (Comparable<Delayed>) y Flow.Processor<T,R>
(Subscriber<T>, Publisher<R>). Cada supertipo/orden de interfaces
coincide con stub y fuente libcore-current.txt auténtica fijada,
respectivamente líneas 15093, 15234, 15873 y 15948.

Plan SHA256:
* API34 87277e2993b861a5c07bec1901fc9dfc7334d943875ce4b0d9f5488391d951bc
* API35 25dca8c65744db87e2cb0a4e8ac6df9c3ebf6c2fbbf1b483688fcc4e7c573436

JAR SHA256 (dos aplicaciones y JSON idénticos):
* API34 f911d7250cceccbbee04a6cb905171fefa9381096a2954349b675f41bf9f363d
* API35 81cfcc649c62130acfabd96d72061be3eee10643fa966be08b11c70d40ce827a

Solo 4 .class cambian, reversión byte exacta, ZIP intacto. Oracle
34 5714/5716 clases y 78182/78216 firmas; 35 5972/5972 y
81181/81183; cero pérdidas ni altas de descriptores. Ocho pruebas
grafo y suite Go + javac verdes. Total acumulado: 133 class Signature
y 488 method Signature adicionales. Replays idénticos retirados.

Testigos fixtures/graph4 en javac17 bootclasspath y WASM 6930fe6
SHA 3e578ae495529f3f5814624650a3b5c2968c5165c3c935bd7dabb61b89b56529,
ambos API coinciden:

| Testigo | javac ronda3 | WASM ronda3 | javac ronda4 | WASM ronda4 |
|---|---|---|---|---|
| DelayedGood | acepta | acepta | acepta | acepta |
| DelayedBad | acepta | acepta | rechazo | rechazo |
| ProcessorGood | rechazo | acepta | acepta | acepta |
| ProcessorBad | rechazo | acepta | rechazo | rechazo |
| TokenizerGood | acepta | acepta | acepta | acepta |
| TokenizerBad | acepta | acepta | rechazo | rechazo |
| UUIDGood | acepta | acepta | acepta | acepta |
| UUIDBad | acepta | acepta | rechazo | rechazo |

Cuatro positivos y cuatro negativos correctos, negativos sin
.class. Solo compilación, no ejecución ni paridad universal.

## Residual reproducible

`explain_graph.py API SOURCE EXTRACTOR ROUND4.jar` usa entradas
fijadas, no escribe SDK. Opcional API34:
`--official34 /ruta/android.jar` exige referencia Google local SHA
6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad
(procedencia documentada en §09, platform-34-ext7_r03.zip). Compara
metadatos sin copiar clases de Google al SDK propio.

Cero raíces elegibles ahora. 133 class equal, 85 add,
53 hierarchy-mismatch. Métodos 497 equal (488 añadidos, 9 previos),
1765 add, 9 existing-conflict, 2 owner-prerequisite.
158 owners rechazados: 53 directos y 105 por dependencia; de los
158, 85 class add, 53 hierarchy-mismatch y 20 ya equal que no se
usan como puente para nuevas admisiones debido a sus dependencias.
La exclusión conservadora no invalida las firmas ya probadas.

### Cuello de botella estructural: enum

Las 53 raíces directas son enums cuyo source declara super
java/lang/Enum y el stub tiene java/lang/Object; las interfaces
fuente/stub coinciden exactamente. Comparación de las 53 con el
SDK Google API34: 51 coinciden super e interfaces; LinkOption
tiene super Enum correcto pero orden de interfaces OpenOption,
CopyOption inverso al Metalava; DrbgParameters.Capability ausente
en referencia API34. No se asume que estas dos sean equivalentes
ni que la referencia API35 no descargada tenga la misma forma.
El reporte lista los 53 por nombre, fuente/orden/super, referencia.

Propagación por raíz: Collector.Characteristics 76 owners,
TimeUnit 25, FileVisitResult 2, LinkOption 1, ResolverStyle 1.
La proyección no puede arreglar la jerarquía escribiendo solo
Signature. En api.go el parser marca esEnum/ACC_ENUM para
sintaxis enum pero no asigna padre implícito; classfile.go
elige Object al faltar super y agrega constructor público ()V
sintético. Javap de Collector.Characteristics: referencia API34
ACC_PUBLIC/FINAL/SUPER/ENUM, super Enum, values() y valueOf(String)
públicos estáticos, Signature Enum<Characteristics>; nuestro stub
ACC_PUBLIC/SUPER/ENUM, padre Object, constructor público ()V,
sin esos métodos.

Contrato pendiente: regla de generador a partir de declaraciones
enum auténticas, semántica JLS 8.9 (super Enum<E>, constructor de
enum distinto al constructor público ordinario y métodos
implícitos), flags y jerarquía ordenada validados por SDK/API
fijados; reconstruir únicamente stubs de compilación inertes y
contrastar cada descriptor y valor/constant existente. No modificar
un .class runtime ni inferir miembros de API inexistente. Pruebas
javac y WASM de enum ordinario/anidado, values/valueOf, generic bound,
flags y constructor. LinkOption y DrbgParameters requieren evidencia
de versión específica adicional.

### Métodos sin owner demostrado y conflictos

222 owners no tienen candidata Signature de clase (801 métodos:
787 add, 9 existing-conflict y 5 equal); se requiere que extractor
emita prueba de identidad y jerarquía también para clases cuya
cabecera no tiene Signature genérica, y contraste descriptor y
referencias por método. No inferir jerarquías por nombre.
Los 9 conflictos existentes son 2 TemporalField/TemporalUnit
(interface bound : vs ::), 4 Arrays compare/parallelSort
(Comparable raw vs Comparable<? super T>), 3 HexFormat
(Appendable : vs ::). Dos métodos ChronoField/ChronoUnit dependen
de enum incorrecto y tienen la misma diferencia de bound.
Se necesita una reparación independiente del generador y validación
del classfile contra fuente auténtica, descriptores y comportamiento
javac antes de sustituir cualquier atributo existente.
No se relaja el grafo ni se alteran esos candidatos en esta ronda.

Sin publicación, pin/catálogo ni modificación del compilador/runtime.

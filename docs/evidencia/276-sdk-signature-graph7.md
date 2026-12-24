# §675 — Séptima ronda bounded y ruta hacia SDK27–33

Base exacta §674. `--round 7` usa misma admisión por fuente,
owner/descriptor, orden jerárquico, referencias, conflictos y clausura
marginal; máximo 40 clases y 200 métodos. 33 raíces elegibles, se
seleccionan 12 cierres completos con dependencias, incluidos
ConcurrentSkipListSet, MethodType, LinkedList, TreeSet, Stack, EnumSet
y dependencias comunes. 16 class Signature +200 method Signature;
16 entradas .class alteradas. No se modifica el criterio.

Plan SHA:
* API34 da89bb15714abc03bfa039fb846a2c69c653e6d2012dc830ddeeee4938a5a350
* API35 790d316a63d2392148571effc37a8f7369f412fc54a29a32d0a6c3cbc4f411d4

JAR SHA (dos ejecuciones idénticas y reportes iguales):
* API34 b0d55149838231ad2a466b628e388588df4b03d588c3adf484073ea991d8fd4b
* API35 fe9c503c2424cae309210c1de7361daab803eb092cf8846816038f8aeaf7d95d

Inversión byte exacta de atributos/CP y ZIP inventory intacto. Oracle
34 5714/5716 clases y 78182/78216 firmas; 35 5972/5972 y
81181/81183. Cero pérdidas/recuperaciones de descriptores.
8 pruebas grafo verdes. Go suites ya medidas en §674; no se modifica
Go en esta ronda y no se inicia otra compilación por disco compartido.
Replays propios eliminados tras cmp.

## Testigos

Javac17 bootclasspath y WASM 2ce9b1d SHA
ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836.
API34/35 resultados idénticos, fixtures/graph7:

| Testigo | javac ronda6 | WASM ronda6 | javac ronda7 | WASM ronda7 |
|---|---|---|---|---|
| ClassValueGood | rechazo | rechazo | acepta | acepta |
| ClassValueBad | rechazo | rechazo | rechazo | rechazo |
| EnumSetGood | rechazo | acepta | acepta | acepta |
| EnumSetBad | rechazo | acepta | rechazo | acepta |
| LinkedGood | rechazo | rechazo | acepta | acepta |
| LinkedBad | rechazo | acepta | rechazo | rechazo |
| QueueGood | rechazo | rechazo | acepta | acepta |
| QueueBad | rechazo | acepta | rechazo | rechazo |
| StackGood | rechazo | rechazo | acepta | acepta |
| StackBad | rechazo | acepta | rechazo | rechazo |
| TreeSetGood | rechazo | rechazo | acepta | acepta |
| TreeSetBad | rechazo | rechazo | rechazo | rechazo |

Javac 6 positivos/6 negativos correctos; WASM 6 positivos/5 negativos.
Tres falsos positivos de ronda6 corregidos; EnumSetBad sigue emitiendo
.class con contradicción de inferencia tipo método
`EnumSet<ResolverStyle> f(Month m){return EnumSet.of(m);}`.
La declaración fuente auténtica es E extends Enum<E>, argumento E,
retorno EnumSet<E>. Se comunica al frente compilador independiente,
sin corregir ni ocultar aquí. No se ejecuta código.

Pendientes: 179 class equal, 43 add, 49 hierarchy-mismatch; 1098
method equal, 1164 add, 9 existing-conflict, 2 owner-prerequisite.
75 owners rechazados; 17 raíces aún elegibles, próxima unión
17 class/57 methods, no aplicada en esta tanda.

## Auditoría de ruta 27–33 (solo lectura, cero descargas)

`audit_legacy_route.py LOCAL_LEGACY_DATA_ROOT EXTRACTOR` verifica
SHA fuente del manifiesto y SHA de JAR histórico ya reconstructible,
extrae y audita metadatos disponibles con un plan simulado. No
aplica firmas ni produce otros JAR. API27/28 se identifican como
Doclava y no se interpretan con extractor Metalava. Dos ejecuciones
del resumen coinciden.

| API | Formato/fuente | Candidatas clase/método | Incidencias extractor | Raíces con adiciones |
|---|---|---:|---:|---:|
| 27/28 | Doclava current.txt | no aplicado | formato distinto | no aplicado |
| 29 | Metalava 2 combined current.txt | 448 / 2896 | 1 no atribuible | 202, no admisión |
| 30 | Metalava 2 combined current.txt | 466 / 3072 | 1 no atribuible | 206, no admisión |
| 31/32 | Metalava 2 libcore-current.txt (idéntica fuente) | 255 /1879 | 0 | 124 |
| 33 | Metalava 2 libcore-current.txt | 257 /1979 | 0 | 110 |

29/30 falla seguro: declaración fuente
OutputConfiguration ctor(Size, Class<T>) sin T declarado (líneas
17375 y 17926 respectivamente). El owner no tiene candidata class
Signature; problema fuente/extractor no atribuible bloquea toda
aplicación. No se inventa formal T ni se elimina diagnóstico.
Para restaurar una ruta, exigir declaración Java exacta y contrato de
constructor de ese nivel o un extractor que describa claramente owner
sin Signature y permita exclusión demostrable; no relajar regla.

Prioridad: comenzar con 31/32 (fuente libcore byte-idéntica, JARs
reconstruidos de distinta SHA), lote pequeño 8/60 de metadatos
declarativos, p. ej. AtomicReference<T> o Predicate<T> si cierre
completo con fuente propia lo admite. Validar javac/WASM positivos,
negativos, raw y frontera API, no aplicar metadata de API34/35
por analogía. 33 después, fuente distinta. Las simulaciones sin
reparación enum ya encuentran 49/49/50 clases de jerarquía divergente
respectivamente; preservarlas, no reutilizar las fuentes enum34/35
para niveles viejos. Para 27/28, fixtures específicos Doclava,
forma de generic class/método y oráculos históricos, ver §661–664.
No se aplica ni descarga masivamente nada en esta auditoría.

Sin publicación, catálogo, pines, runtime ni modificación de compiler.

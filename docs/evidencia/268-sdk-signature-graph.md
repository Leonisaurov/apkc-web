# §667 — Admisión Signature por grafo, piloto automático acotado

Partiendo del lote 2 exacto §666, se evita un tercer allowlist manual.
El extractor de fuente AOSP fijada y auditoría de clase/descriptor
generan candidatas de metadatos. La admisión construye dependencias
por referencias binarias del extractor (incluso usos raw de candidatas,
conservador), formas parametrizadas, enclosing, firma owner y todos los
métodos candidatos del owner. Si la jerarquía ordenada, descriptor,
referencia o Signature existente divergen, se excluye ese owner completo
y se propaga a dependientes hasta punto fijo. Duplicados se rechazan
antes de colapsar mapas. Un fallo fuente no atribuible impide aplicar.
Métodos cuyo owner no tiene candidata de clase con jerarquía verificada
no se admiten. No se sintetizan firmas para esos métodos.

Primero simulación sin escribir JAR; cada cierre incluye ciclos
completos. Límite 8 clases alteradas y 60 métodos por transacción.
Ranking determinista: más métodos, menos clases alteradas, nombre
binario raíz. Se aplica únicamente plan recomputado con SHA exacto.
No hay lista de tipos seleccionados a mano en esta fase.

API34/35: 271 candidatas de clase (175 add, 43 equal, 53 jerarquía
distinta), 158 owners rechazados tras cierre conservador, 222 owners
de métodos sin demostración de jerarquía, 90 raíces con adiciones
viables. Motivos y lista completa en plan JSON, incluidas dos
conflictivas de método en owners candidatos. El algoritmo escogió
java/time/LocalDateTime; cierre de 12 owners, seis ya exactos y seis
modificados: LocalDateTime, LocalTime, ChronoLocalDate,
ChronoLocalDateTime, ChronoZonedDateTime, TemporalQuery. Se añadieron
6 firmas de clase y 41 de métodos. Total acumulado 49 de clase y 354
de método. No se alteran miembros ni se añade comportamiento runtime.

Reproducción mediante apply_graph.py, primero sin --out.
SHA del plan:
* API34 20de01d56ccd8ae6dee0868ae2dbe64ee027296f8c40ad8dd36f6f53e38cb2f3
* API35 125b99557a9c6bf455c9803e2d066bf79671fe35a2d90b69a0c4fee5d124484f

Dos aplicaciones idénticas por API:
* API34 02e84da89572f1213a818ca3186158906199a7a9ac1d5d036e7fa88f370d261e
* API35 7a266543145797356092172cb191da917887fa2e2333645bba11addbcd3e062b

Solo seis entradas .class cambian; reversión de los añadidos confirma
todos los bytes previos. Auditoría de inventario conserva API34
5714/5716 clases y 78182/78216 firmas y API35 5972/5972 clases y
81181/81183 firmas, sin pérdidas ni recuperaciones de descriptores.
6 pruebas unitarias del grafo, Go androidjar + signaturemeta/javac
y revalidación de lote2 API34 tras extraer escritor común: pasan.
Un SHA de plan incorrecto se rechaza sin producir archivo.

## Comparación de compilación

Testigos fixtures/graph, javac 17 bootclasspath, WASM 974100c SHA
7b9cba530b2ab93450b68c30aa440fa463649ffd75d9a69ece0e904dee50f913.
Ambos niveles idénticos.

| Testigo | javac lote2 | WASM lote2 | javac grafo | WASM grafo |
|---|---|---|---|---|
| ChronoGood | rechazo | rechazo | acepta | acepta |
| ChronoBad | rechazo | rechazo | rechazo | rechazo |
| ChronoHierarchyGood | rechazo | acepta | acepta | acepta |
| ChronoHierarchyBad | rechazo | acepta | rechazo | rechazo |
| QueryGood | rechazo | rechazo | acepta | rechazo |
| QueryBad | rechazo | rechazo | rechazo | rechazo |

ChronoGood obtiene LocalDate desde ChronoLocalDateTime<LocalDate>;
ChronoHierarchyGood verifica asignación de LocalDateTime a esa interfaz
parametrizada. Contrario HijrahDate rechazado correctamente con metadata.
QueryGood requiere inferencia del método genérico LocalTime.query
con TemporalQuery<String>; WASM diagnostica inferencia anidada de R no
medida, aunque javac funciona. Se comunica como brecha independiente;
no se oculta ni se modifica compilador. Ningún negativo emite .class.
Sin publicación, catálogo ni pines.

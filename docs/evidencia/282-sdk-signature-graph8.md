# Ronda 8: cierre de todas las raíces previamente elegibles

Base exacta §675. `apply_graph.py --round 8` conserva criterio, presupuesto 40 clases/200 métodos y selección marginal de clausuras. De 17 raíces elegibles, 14 elecciones con solapamiento cubren todas: 17 class Signature +57 method Signature. No se aplica candidato bloqueado ni se cambia jerarquía. Source libcore-current.txt SHA `2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171`. Mismo extractor y reversión byte exacta de inserciones CP/atributo. ZIP inventory intacto; replay exacto JAR y reporte.

| API | SHA plan | SHA JAR final |
|---|---|---|
|34|64a060711ce612e707c096aac347f727c7768bf224e990ec8b21d13f9c723dd0|63ad35fe4a86a83dfb9c546dac3ffd86cbc403bc318e67044e61f6f4f76255c5|
|35|d5bc3be8b36c3c04f75dc981561affd85d663181059d525e8f6cf8255f8a94b1|831718c5eb23f2b57f1c344d136077eae745e3417e3ef0d7bc8382aecf0040aa|

Oracle independiente histórico API34: 5714/5716 clases,78182/78216 miembros; API35:5972/5972 y81181/81183. Cero pérdidas/recuperaciones frente a ronda7. 14 tests graph/quarantine/projection verdes. No Go build, sólo compiladores existentes, replay propio retirado tras cmp.

## Compilación con compilador candidato exacto

Javac17 -source 8 -target 8 -bootclasspath y WASM f1763802f13b0055f08cd3d1eca800864a0a84ac SHA `4591b9a2a7dcd88a224ceafac41442c22eb5e475786b7c82802d6de094cdbebd`. 16 testigos por API34/35, 32/32 decisiones coinciden, 8 positivos y 8 negativos por API. Todos negativos no producen .class. Nuevos pares en fixtures/graph8: IdentityHashMap, WeakHashMap, CopyOnWriteArraySet, EnumMap, WatchEvent sólo tipo y Charset aliases en compilación; regresiones EnumSetBad/Good, DefaultArgumentBad, FunctionDefaultGood de rondas anteriores ahora coinciden. No ejecución, acceso a archivos, sensores ni servicios. No se afirma compatibilidad de todos los métodos.

## Auditoría posterior y siguiente frente general

`explain_graph.py --round8 API SOURCE EXTRACTOR JAR` fijado a ambos resultados. 0 raíces elegibles, 0 cambios. 196 clases equal, 26 add bloqueadas, 49 jerarquía distinta. Métodos 1155 equal, 1107 add no admisibles por regla actual, 9 conflictos, 2 owner-prerequisite. 75 owners rechazados =49 directos de jerarquía +26 propagados (25 TimeUnit, 1 LinkOption). No se respalda reparación de esos enums sin pruebas declarativas adicionales; tampoco se sobrescriben conflictos Temporal/Arrays/HexFormat.

Otro frente sistemático: 222 owners sin class Signature candidata, 801 métodos (787 add, 5 equal, 9 conflict). Los 787 add tienen ownerSignature vacío. Distribución de mayor cobertura: java.util 136, java.security.cert 58, java.util.concurrent 51, java.util.stream 49, java.lang.invoke 42. No se tratarán servicios ni datos. Los mayores owners sin tipo genérico de clase son Collections (71 add), Collectors (44 add), Files (29), Arrays (23 add,4 conflict,2 equal). Primera elección para próximo lote: propietarios utilitarios públicos sin argumentos de clase (Collections/Collectors), verificados en fuente fijada líneas 13612/18191; ambos targets super Object, interfaces vacías y class Signature vacía, no conflictos en sus métodos, todas dependencias genéricas ya equal. Exigir prueba independiente de declaración owner incluso cuando su Signature sea vacía (el extractor actual emite sólo propietarios con Signature); verificar todos los miembros contra descriptor exacto y referencias, no asumir scope ni mutar clase. Arrays queda excluida por conflictos hasta evidencia. Lote acotado de metadata genérica de métodos, sin adivinar tipos o relajar el grafo. Esta ronda sólo audita/elige; no ejecuta ese nuevo frente ni modifica el extractor.

Sin publicación, catálogo, pin ni cambios de compilador/runtime.

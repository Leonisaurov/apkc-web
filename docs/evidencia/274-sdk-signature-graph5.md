# §673 — Primera transacción Signature tras corrección enum

`apply_graph.py --round 5 API SOURCE EXTRACTOR ENUM_EXTRA.jar`
simula antes de transacción y exige SHA del plan. Misma regla §667:
identidad, owner, descriptor, referencias, jerarquía ordenada, no
conflictos ni cambios de atributos existentes. Presupuesto máximo
40 .class y 200 method Signature, sin cortar cierre. Base exacta §672.

83 raíces elegibles; selector marginal elige ConcurrentSkipListMap,
TreeMap y Chronology, cuya unión incluye Collector.Characteristics
previamente corregida, TypeVariable, Constructor, Class, Enum,
colecciones, Comparable y streams primitivos. Cambian 16 clases;
15 class Signature nuevas (Enum ya tenía la suya) y 200 method
Signature. 75 owners siguen excluidos; no se altera criterio.

Plan SHA:
* API34 a29d6f97609fbf34d4ae4d2d88cde1936c558f35aa1f23af785c3db779be31f9
* API35 5516a37b2ffaba1267efeaeab65d14c4288a6838c55b1a5521415395ddfb05bf

JAR SHA, dos reproducciones idénticas incluido reporte:
* API34 120fca706ba5fa88855eb419fa0c29ef9babbc3d754a6cc361229da9326f3d60
* API35 99f8ba9806a4eea62afde72e10b46c8ff719a95a242b1952d5f5096358d4d325

Reversión byte exacta de todos los atributos/CP originales.
ZIP inventory preservado, solo 16 .class modificadas. Oracle
34 5714/5716 clases y 78182/78216 firmas; 35 5972/5972 y
81181/81183. Cero pérdidas ni recuperaciones de descriptores.
8 tests de grafo, suite Go androidjar y signaturemeta con javac
verdes. Se conservan logs, se descartan solo replays propios idénticos.

## Comparación de compilación (no ejecución)

Javac17 bootclasspath, WASM 2ce9b1d SHA
ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836.
Ambos API resultados idénticos, fixture graph5:

| Testigo | javac previo | WASM previo | javac ronda5 | WASM ronda5 |
|---|---|---|---|---|
| ClassGood | rechazo | rechazo | acepta | acepta |
| ClassBad | rechazo | rechazo | rechazo | rechazo |
| EnumClassGood | rechazo | acepta | acepta | acepta |
| EnumClassBad | rechazo | acepta | rechazo | rechazo |
| IntStreamGood | acepta | acepta | acepta | acepta |
| IntStreamBad | acepta | acepta | rechazo | rechazo |
| NavigableGood | rechazo | acepta | acepta | acepta |
| NavigableBad | rechazo | acepta | rechazo | rechazo |
| SkipGood | rechazo | rechazo | acepta | acepta |
| SkipBad | rechazo | rechazo | rechazo | rechazo |
| TreeGood | rechazo | rechazo | acepta | acepta |
| TreeBad | rechazo | rechazo | rechazo | rechazo |

6 positivos/6 negativos correctos; negativos no .class. Se corrigen
tres falsos positivos WASM previos, no se afirma paridad universal.

Simulación residual: 153 candidatas class equal, 69 add, 49
hierarchy-mismatch; 698 method equal, 1564 add, 9 existing-conflict,
2 owner-prerequisite. 43 raíces elegibles restantes. Próxima unión
bounded podría admitir 10 class +200 method y requiere otra
transacción/test. Sin publicación, catálogo, pines, runtime ni
modificación de compilador.

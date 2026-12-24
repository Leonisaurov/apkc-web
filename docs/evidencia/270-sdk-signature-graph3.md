# §669 — Tercera ronda de cierres automáticos API34/35

Se añade `--round 3` sobre SHA exactos de §668. Mismas reglas:
fuente fijada, identidad/owner/descriptor/referencias/jerarquía exactos,
rechazo propagado, selección marginal reproducible sin cortar cierres,
presupuesto 40 clases modificadas/200 métodos. Se simula primero y
se exige SHA del plan para aplicar. Mismas candidatas en ambos API.

44 raíces con adiciones antes de selección; 40 cierres seleccionados,
40 clases y 14 métodos Signature nuevos. 158 owners continúan excluidos
por incompatibilidad o dependencias; no se fuerzan. Familias:
Callable, primitivas funcionales, PrimitiveIterator, AbstractSpliterator,
comparables numéricos, NIO buffers, fechas y demás tipos inertes.
Total acumulado: 129 firmas de clase y 488 de método añadidas.

Plan SHA256:
* API34 538df6ca4712ccf8b116877774dee7cc178fc130596255af668f9ca8e9cf0895
* API35 3ddc868feb5c1b50d6b7e608580c44ca9b0dac372fe55baa54f949383b58aff7

JAR SHA256, dos reproducciones y JSON idénticos:
* API34 c790f24922ad0d1a17c86f3dec678a534f89fca20eac41f0753411eb36db2473
* API35 7d435c5d00e93646fe324cdd04b8394344e342b5b45f6a70ea88e71ed45c3e26

Reversión byte exacta del CP y atributos añadidos; solo 40 .class
modificadas. Oracle API34 5714/5716 clases y 78182/78216 firmas,
API35 5972/5972 y 81181/81183, cero adición/pérdida de descriptores.
8 pruebas del grafo y suite Go androidjar/signaturemeta con javac
verdes; plan ronda2 intacto. Replays propios eliminados tras cmp.

## Compilación objetiva

Javac17 con bootclasspath -source 8 -target 8 -proc:none. WASM
6930fe6 (captura e inferencia), SHA
3e578ae495529f3f5814624650a3b5c2968c5165c3c935bd7dabb61b89b56529.
Los dos API obtienen resultados idénticos, testigos en fixtures/graph3.

| Testigo | javac ronda2 | WASM ronda2 | javac ronda3 | WASM ronda3 |
|---|---|---|---|---|
| BufferGood | acepta | acepta | acepta | acepta |
| BufferBad | acepta | acepta | rechazo | rechazo |
| CallableGood | rechazo | rechazo | acepta | acepta |
| CallableBad | rechazo | rechazo | rechazo | rechazo |
| DoubleFunctionGood | rechazo | rechazo | acepta | acepta |
| DoubleFunctionBad | rechazo | rechazo | rechazo | rechazo |
| ObjIntGood | rechazo | acepta | acepta | acepta |
| ObjIntBad | rechazo | acepta | rechazo | rechazo |
| QueryGood3 | rechazo | rechazo | acepta | acepta |
| QueryBad3 | rechazo | rechazo | rechazo | rechazo |
| ZonedGood | acepta | acepta | acepta | acepta |
| ZonedBad | acepta | acepta | rechazo | rechazo |

Seis positivos y seis negativos correctos, negativos no emiten .class.
Tres falsos positivos WASM previos y dos aceptaciones raw de javac
se corrigen al incorporar información auténtica. Muestra no ejecutada.

Además repetidos QueryGood/QueryBad (LocalTime.query) de §667 y
PredicateGood/PredicateBad (implementación anónima) de §665 con
WASM 6930fe6 sobre ronda3: ambos API aceptan los dos positivos y
rechazan ambos negativos, coincidiendo con javac. Estas brechas
de compilador previas ya no se reproducen con este binario y
testigos; no se reclama paridad universal.

## Residual (simulación sin aplicación)

129 candidatas class equal, 89 add, 53 hierarchy-mismatch.
497 method equal (488 añadidas y 9 previas), 1765 add,
9 existing-conflict, 2 owner-prerequisite. De los candidatos no
admitidos, solo cuatro raíces siguen elegibles bajo la regla actual:
StringTokenizer, UUID, Delayed y Flow.Processor (cuatro class
Signature, cero métodos). El resto necesita nueva evidencia de
jerarquías, referencias o resolución de conflictos; no se fuerza.
Sin publicación, catálogo, pin ni modificación de compilador/runtime.

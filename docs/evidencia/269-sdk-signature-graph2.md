# §668 — Grafo de admisión por cierres agregados API34/35

Segundo lote automático, sobre las dos salidas exactas de §667.
Se conserva la regla de admisión anterior por jerarquía/owner/descriptor
y referencias; se amplía solo el selector determinista: tras cada raíz
se recalcula la ganancia marginal de la unión, ordenando por métodos
nuevos, clases modificadas nuevas, nombre binario. Nunca se trunca
un cierre para entrar en presupuesto. Máximo 40 .class cambiadas,
200 métodos. `--round 2` optativo; SHA de simulación requerido antes
de escribir salida. Los planes de ronda 1 siguen siendo idénticos.

Ambos API: 158 owners excluidos conservadoramente; 84 raíces con
adiciones antes de selección. 30 cierres seleccionados y 40 clases
modificadas, 120 métodos añadidos; sin conflicto/jerarquía divergente.
Acumulado desde los dos pilotos iniciales: 89 firmas de clase y
474 firmas de método (metadatos Signature, no nuevos descriptores).
Familias incluyen AtomicReference y variantes, Reference/Weak/Soft,
ThreadLocal, Dictionary/Enumeration, BiPredicate, Flow, tipos de
iteradores y fecha, entre otros. Inventario completo de cierres,
referencias, motivos de rechazo y registros en JSON dry-run.
Solo declaraciones, no se ejecutan operaciones sobre archivos, red,
datos personales, procesos o seguridad.

SHA256 planes:
* API34 4df59f0ca8c9fcc04188c679d23ecc13b6e9f737727b5d90d39834fe75fe3fc8
* API35 60391a3ff3c6f42565a5ef608c58cd4d1eb24cfa12525e937210a89df6a67d68

JARs, dos aplicaciones por API idénticas y reportes idénticos:
* API34 fd08bf6219990f0a5760b25c27f2802de7d51631a022d9eca7473515e2e3f177
* API35 b34af61320792d6b1b9c67c535e058194aa8b51437c4aa55f770b477c0213f3d

El escritor compartido comprueba reversión byte a byte de toda clase
y ZIP inventory: solo 40 .class cambian. Auditoría del inventario
público conserva API34 5714/5716 clases y 78182/78216 firmas; API35
5972/5972 clases y 81181/81183 firmas, cero pérdidas/recuperaciones de
descriptores. Ocho pruebas del grafo y suite Go androidjar,
signaturemeta con javac: verdes. Replays duplicados retirados tras
cmp, conservando reportes.

## Muestra representativa de compilación

Testigos en fixtures/graph2. Javac 17 con bootclasspath del candidato,
WASM 974100c SHA 7b9cba530b2ab93450b68c30aa440fa463649ffd75d9a69ece0e904dee50f913.
Resultado idéntico en API34/35:

| Testigo | javac ronda1 | WASM ronda1 | javac ronda2 | WASM ronda2 |
|---|---|---|---|---|
| AtomicGood | rechazo | rechazo | acepta | acepta |
| AtomicBad | rechazo | acepta | rechazo | rechazo |
| BiPredicateGood | rechazo | acepta | acepta | acepta |
| BiPredicateBad | rechazo | acepta | rechazo | rechazo |
| DictionaryGood | rechazo | rechazo | acepta | acepta |
| DictionaryBad | rechazo | acepta | rechazo | rechazo |
| FlowGood | rechazo | acepta | acepta | acepta |
| FlowBad | rechazo | rechazo | rechazo | rechazo |
| ThreadLocalGood | rechazo | rechazo | acepta | acepta |
| ThreadLocalBad | rechazo | acepta | rechazo | rechazo |
| WeakGood | rechazo | rechazo | acepta | acepta |
| WeakBad | rechazo | rechazo | rechazo | rechazo |

Todos los positivos nuevos se validan y todos los negativos rechazan
sin emitir .class, tanto javac como WASM; cuatro falsos positivos WASM
previos se corrigen por estas firmas. Javap de AtomicGood confirma
set/get descriptores borrados y checkcast String. No se mide ejecución ni
paridad universal; los problemas anteriores fuera de esta muestra no se
declaran resueltos.

Siguiente simulación solo lectura sobre ronda 2: extractor tiene
89 clase equal, 129 clase add, 53 hierarchy-mismatch; métodos
483 equal (incluye los 9 originalmente presentes), 1779 add,
9 existing-conflict, 2 owner-prerequisite. 44 raíces aún admitibles
por la regla conservadora; los candidatos restantes no se aplican
masivamente ni por fuerza. Sin publicación, pin, catálogo ni compiler.

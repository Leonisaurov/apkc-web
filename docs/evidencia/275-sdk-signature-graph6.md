# §674 — Segunda transacción Signature tras corrección enum

`--round 6` usa salida exacta §673; misma simulación, hash del plan
y unión marginal bounded (40 clases modificadas/200 métodos). Las 43
raíces elegibles previas se reducen por selección de seis cierres:
ConcurrentHashMap, ArrayDeque, Properties, CopyOnWriteArrayList,
ConcurrentLinkedDeque y ObjectStreamField, con dependencias exactas.
10 class Signature y 200 method Signature nuevas, 10 entradas .class
cambian. No se cambian flags, descriptores o atributos previos.
75 owners continúan rechazados por criterio conservador.

Plan SHA:
* API34 f829fff165f5f042f9bd9d1aba164bb5e7e7512712db30afee5cc1cfae6264a7
* API35 3dddfe8235ef003407ec5b3e6701fc98266d4fd1f38efd1d95db3d83ca5b1cdb

JAR SHA (dos ejecuciones y reportes idénticos):
* API34 aa35a39c78835528498877f3ea3883e32b66457bdacc524b1005f51e7c94ef12
* API35 ec771605170f2de855437e368cc8643e73071e12cae9dca61ee5456cc79ac008

Inversión byte exacta y ZIP inventory preservado; oracle 34
5714/5716 clases y 78182/78216 firmas; 35 5972/5972 y
81181/81183, cero pérdidas/recuperaciones. 8 tests grafo y suites
Go androidjar/signaturemeta con javac verdes. Replays propios
eliminados tras cmp; logs conservados.

## Testigos de compilación

Javac17 bootclasspath y WASM 2ce9b1d SHA
ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836.
Resultado idéntico API34/35; fixtures/graph6. No se ejecutan llamadas.

| Testigo | javac ronda5 | WASM ronda5 | javac ronda6 | WASM ronda6 |
|---|---|---|---|---|
| ArrayDequeGood | rechazo | rechazo | acepta | acepta |
| ArrayDequeBad | rechazo | acepta | rechazo | rechazo |
| CowGood | rechazo | rechazo | acepta | acepta |
| CowBad | rechazo | acepta | rechazo | rechazo |
| KeySetGood (overload V) | rechazo | acepta | acepta | acepta |
| KeySetBad (overload V) | rechazo | acepta | rechazo | rechazo |
| KeySetNoArgBad | rechazo | rechazo | rechazo | rechazo |
| LinkedDequeGood | rechazo | rechazo | acepta | acepta |
| LinkedDequeBad | rechazo | rechazo | rechazo | rechazo |
| MapGood | rechazo | rechazo | acepta | acepta |
| MapBad | rechazo | rechazo | rechazo | rechazo |
| PropertiesGood | rechazo | acepta | acepta | acepta |
| PropertiesBad | rechazo | acepta | rechazo | rechazo |

Primera muestra KeySetGood erróneamente esperaba semántica desktop
de `keySet()`. Tanto javac como WASM rechazaron y la referencia
Google API34 fijada, javap descriptor, confirma `keySet(): Set<K>`,
no KeySetView. Oráculos AOSP API34/35 y libcore-current.txt declaran
`keySet(V): KeySetView<K,V>` y heredan keySet() de la jerarquía.
Se conserva caso noarg como negativo correcto y se prueba el overload
auténtico. No se agrega descriptor covariante a mano.
6 positivos y 7 negativos finales correctos; los negativos no
emiten .class, cuatro falsos positivos WASM previos corregidos.
No se afirma paridad universal.

Residual: 163 class equal, 59 add, 49 hierarchy-mismatch;
898 method equal, 1364 add, 9 existing-conflict, 2 owner-prerequisite.
33 raíces elegibles aún; próxima simulación podría seleccionar
16 clases y 200 métodos (ConcurrentSkipListSet, MethodType,
LinkedList, TreeSet, etc.), no aplicada en esta tanda. Sin
publicación, catálogo, pines, runtime ni modificación de compiler.

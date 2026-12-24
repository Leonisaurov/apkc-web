# §666 — Segundo piloto Signature API34/35

Sobre el resultado exacto §665, reutilizando el extractor 00acb52,
libcore-current.txt del manifiesto AOSP y el mismo verificador de
identidad, descriptor, jerarquía ordenada, owner, referencias y
prerrequisitos genéricos. `apply_pilot.py --batch 2 API SOURCE EXTRACTOR
FIRST_PILOT.jar NEW.jar` exige SHA exacto de las entradas. Sin sustituir
Signature previa, solo anexa metadatos verificables. Toda clase
modificada debe recuperar todos los bytes originales tras invertir
los cambios a sus atributos y CP. Ningún cambio de ZIP inventory.

Añadidas 17 firmas de clase, 143 de métodos; 18 .class alteradas (los
dos métodos Collection.stream/parallelStream del primer piloto ahora
tienen referencia genérica validada). El allowlist incluye AbstractMap,
SimpleEntry, SimpleImmutableEntry, AbstractSet, HashMap, HashSet,
LinkedHashMap, LinkedHashSet, Optional, SequencedMap, SequencedSet,
BinaryOperator, ToIntBiFunction, BaseStream, Collector, Stream y
Stream.Builder. Ningún método del lote omitido. Total acumulado:
43 firmas de clase y 313 de método. Dos ejecuciones con JAR y JSON
idénticos por nivel:

* API34 41a789dd7cce2093144929d32c64767abced35189ebc8f97c9b091efe082895b
* API35 fcba38a6b2f0108aa1c5c8bafb196bd2603c599febd4913f6bc4e70144364f93

Auditoría contra inventario congelado: 34 conserva 5714/5716 clases y
78182/78216 firmas; 35 conserva 5972/5972 y 81181/81183. Cero
pérdidas y cero recuperaciones de descriptores (solo Signature).
Suite Go androidjar y signaturemeta, incluido javac, verde.

## Matriz

Entradas en signaturemeta/fixtures/pilot2 y pilot. Javac 17 con
-source 8 -target 8 -proc:none -bootclasspath del candidato, WASM
974100c SHA 7b9cba530b2ab93450b68c30aa440fa463649ffd75d9a69ece0e904dee50f913.
Los dos API tienen resultados idénticos.

| Testigo | javac lote1 | WASM lote1 | javac lote2 | WASM lote2 |
|---|---|---|---|---|
| HashMapGood | rechazo | rechazo | acepta | acepta |
| HashMapBad | rechazo | acepta | rechazo | rechazo |
| HashSetGood | rechazo | rechazo | acepta | acepta |
| HashSetBad | rechazo | acepta | rechazo | rechazo |
| OptionalGood | rechazo | rechazo | acepta | acepta |
| OptionalBad | rechazo | rechazo | rechazo | rechazo |
| StreamGood | rechazo | rechazo | acepta | acepta |
| StreamBad | rechazo | acepta | rechazo | rechazo |
| PredicateBad | rechazo | rechazo | rechazo | rechazo |
| ListBad | rechazo | rechazo | rechazo | rechazo |
| MapBad | rechazo | rechazo | rechazo | rechazo |
| PredicateGood (anónima) | acepta | rechazo | acepta | rechazo |
| PredicateNamed | acepta | acepta | acepta | acepta |
| RawGood | acepta | acepta | acepta | acepta |

Ningún .class emitido en los negativos lote2. Los tres negativos
anteriores de §665 ahora rechazan correctamente con 974100c incluso
sobre lote1, por el arreglo del compilador independiente. La anónima
sigue pendiente con esa versión, no por la metadata. Javap confirma
StreamGood invocaciones borradas List.stream, Stream.findFirst,
Optional.orElse seguido de checkcast String. No se ejecutan estas
apps/invocaciones ni se modifica runtime, compilador, catálogo o pines.

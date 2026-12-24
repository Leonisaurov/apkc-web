# §676 — Piloto Signature API31 y API32 con fuentes propias

Continuación de ruta §675 sin descargas, copiando ninguna clase
SDK34/35. Fuente libcore-current.txt Metalava2 local, idéntica por
SHA en ambos manifiestos AOSP:
f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af.
Baselines históricos reconstruidos §661 separados:
31 7c920716e6e1531e4eba88d84d0fe7abf94e471662117c2e8387e9d9ed6c2722;
32 1a9c2ab598b88ae168dd453a55d34ca4db026c5bdba032cd5b78ee0d253d5934.

`apply_legacy_graph.py API SOURCE EXTRACTOR BASE.jar` exige SHA
exactos. Plan primero sin --out; después --verified-plan-sha
del informe y --out nuevo para recomputar y aplicar. Misma regla
conservadora de §667, presupuesto original 8 clases/60 métodos
sin dividir cierre. No se relajan exclusiones. 124 raíces con
adiciones, 131 owners rechazados. Selección automática idéntica:
raíz AbstractMap.SimpleEntry, cierre Comparable, Comparator,
Map.Entry, Function, ToDoubleFunction, ToIntFunction, ToLongFunction.
8 class Signature +37 method Signature, solo 8 .class modificadas.

Plan SHA:
* API31 65e2c5282081fc8375010cf4a7967f9c2ade041ba4d0a33aac70ca39bed33a7f
* API32 f15581d8d7d66866d309376203daae357a79b7181ac4da66dc7c4602ad373988

JAR SHA, dos aplicaciones y reportes idénticos:
* API31 2ed6481daf2ebf9035d68ead178ef19b864975c60fdf056604a659a3ae0a87f1
* API32 b01ee45a7207fe18a30d88cc069399f8d63a29d05bbd8c6e090d73320b7e4e50

Inversión byte exacta de todos los atributos/CP y ZIP inventory
preservado. Oracle31: 5065/5065 clases, 70409/70409 firmas; oracle32:
5071/5071 clases y 70489/70489 firmas. Cero pérdidas/recuperaciones de
descriptores. Ocho tests grafo pasan; no se inicia compilación Go
pesada por gate de compilador separado, se usa extractor existente.
Se conservan JAR privados e informes; replays propios idénticos
retirados tras cmp.

## Testigos declaración/compilación

Javac17 source/target8 bootclasspath y WASM 2ce9b1d SHA
ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836.
API31/32 mismo resultado; fixtures/legacy31:

| Testigo | javac previo | WASM previo | javac piloto | WASM piloto |
|---|---|---|---|---|
| ComparatorGood | rechazo | acepta | acepta | acepta |
| ComparatorBad | rechazo | acepta | rechazo | rechazo |
| EntryGood | rechazo | rechazo | acepta | acepta |
| EntryBad | rechazo | rechazo | rechazo | rechazo |
| FunctionGood | rechazo | rechazo | acepta | acepta |
| FunctionBad | rechazo | rechazo | rechazo | rechazo |
| SimpleEntryGood | rechazo | rechazo | acepta | acepta |
| SimpleEntryBad | rechazo | acepta | rechazo | rechazo |
| RawGood | acepta | acepta | acepta | acepta |
| NewerBoundaryBad (API33) | rechazo | rechazo | rechazo | rechazo |
| DefaultFunctionProbe | rechazo | rechazo | rechazo | rechazo |

Cuatro positivos genéricos, cuatro negativos, raw y frontera
correctos en ambos; negativos sin clase. Dos falsos positivos WASM
previos corregidos. Javap del FunctionGood WASM muestra llamada
borrada apply(Object)Object y checkcast Integer. SimpleEntryGood
prueba constructor con metadata K,V auténtica. OnBackInvokedCallback
sigue ausente 31/32 y el mismo testigo acepta con baseline API33
existente en javac/WASM (no se reconstruye SDK33).

DefaultFunctionProbe es positivo según API Java/Android pero
rechazado por ambos: el JAR histórico tiene andThen/compose
ACC_ABSTRACT e identity ACC_STATIC|ABSTRACT (los metadatos Signature
ahora sí están, la forma del classfile no). Javac diagnostica
obligación de identity abstracto; WASM, andThen abstracto.
Se preserva explícitamente el comportamiento previo, no se inventan
cuerpos ni se cambia forma dentro de la transacción de metadatos.
La solución separada requiere reconstrucción/API31-32 de interfaz
default/static declaradas en fuente con validación, como el perfil
existente para API34/35, no serie de correcciones manuales.
No se declara equivalencia universal.

Residual ambos: 8 class equal/198 add/49 hierarchy mismatch,
46 method equal (37 nuevas +9 previas)/1827 add/4 existing-conflict/
2 owner-prerequisite; 116 raíces elegibles, 131 owners excluidos.
Simulación siguiente raíz Class (8+43) aún no aplicada.
Sin descargas, publicación, catálogo, pines, runtime ni cambio del
compilador.

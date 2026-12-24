# SDK31–33: segunda ronda genérica desde bases interface verificadas

`apply_legacy_graph.py --round 2` fija API31/32 al JAR de §278 (Signature+flags default/static) y API33 al de §279. Fuente histórica libcore-current.txt exacta: 31/32 `f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af`, 33 `485d70679c9da7d5d25c1181fabbbbd45c699e0bdadc24d9936eb9dc20f9a18e`. Sin compartir JAR entre niveles por analogía. Selección marginal por grafo existente, presupuesto 16 clases/120 métodos; 116 raíces elegibles en31/32,102 en33. El plan de cada nivel elige 16 class Signature y120 method Signature. No cambia criterio ni relaja prerequisitos. En31/32, cierre incluye Class, Iterable, String, Constructor, TypeVariable, CompletionHandler, LocalTime, tres tipos Chrono, Iterator, Spliterator, AtomicIntegerFieldUpdater, AtomicLongFieldUpdater, AtomicMarkableReference y Consumer. En33 difiere por fuente auténtica: Chrono, Iterator/Spliterator, Consumer y AtomicMarkableReference, más AtomicReference, AtomicReferenceArray, AtomicStampedReference, SimpleImmutableEntry, BiFunction, BinaryOperator, UnaryOperator y BaseStream. Ninguna actividad reflexiva o acceso a canales se ejecuta, sólo metadata pública para compilar.

Reproducir con a=31/32/33, src=fuente fijada, X=extractor existente, b=JAR base respectivo, P=salida nueva, G=generador existente, oracle=oracle fijado del nivel:

```sh
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 2 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 2 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|31|a6eb1722fe1eacb977af10bf7d23dcbfd8553833cb214016a3dd00f830a75ec4|c31770749cd371c2bb56b90245ab073997766f23d026ca2450a48fe1edcba4dd|
|32|9406d0d0b1c60a92eab2a879cdcf5dcb16dd44c25085cc008e24baa23462e02f|a9c00e52b49f895c21e1401d7858f223ebea2b994a1a04e0def2e2cfb35f5a07|
|33|282a4700c0bb946d9d3662f9c048c86c796d6089954e32c8c57c079d380988dc|a898407da28e2b929397cbbcda6a6fb6f74038a377daba328d5bdca4857bd90f|

Replays exactos JAR/reporte por nivel, inversión byte exacta y verificador separado comprueba sólo 16 classfiles metadata Signature alterados; resto de flags, Code y atributos previos y entradas ZIP intactos. Oracle 31=5065/5065 clases y70409/70409 miembros; 32=5071/5071 y70489/70489; 33=5272/5272 y73693/73693. Cero pérdidas/recuperaciones; 20 tests Python graph/quarantine/proyección/utility pasan.

Javac17 -source 8 -target 8 -bootclasspath y WASM exacto f30ee40f274fd17abe804c23794ea573f889998b SHA `0da1cecb5ed1aadabc1df274ead87c3aa9f4f64443053b8983ffaf94e3810492`: 12 testigos por API, 36/36 decisiones coinciden, 6 positivos/6 negativos y todos negativos sin .class. Comunes Iterator, Consumer, AtomicMarkableReference y ChronoLocalDateTime; en31/32 Class y CompletionHandler sólo como tipo, en33 AtomicReference y SimpleImmutableEntry. Sin ejecución ni operaciones de acceso.

Auditoría residual: 31/32 100 raíces elegibles,131 rechazadas; 182 class adds,24 equal,49 jerarquía distinta; 1707 method adds,166 equal,4 conflictos,2 owner prereq. Próxima unión simulada 16 clases/80 métodos. API33 86 raíces elegibles,147 rechazadas; 183 class adds,24 equal,50 jerarquía distinta; 1805 method adds,166 equal,6 conflictos,2 owner prereq. Próxima unión simulada 16 clases/42 métodos. No se aplican aún. Nuevo diferencial compiler reporta Arrays.asList genérico ausente (owner Arrays ya excluido por conflictos) y LambdaMetafactory.metafactory ausente en SDK34; investigar prueba declarativa exacta/contrato de bootstrap en frente independiente, no añadir aquí. No nuevas descargas, Go build, catálogo, pin, publicación ni modificación del compilador. Retirados replays propios tras cmp.

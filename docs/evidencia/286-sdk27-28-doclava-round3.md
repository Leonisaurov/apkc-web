# Doclava ronda3: cierre de las interfaces admitidas

Desde §285, ninguna ampliación de gramática ni de admisión. `apply_doclava.py --round 3` se fija a JAR ronda2 de cada API exacta, presupuesto 16 clases/20 métodos. Cierra las 13 raíces antes elegibles: 13 class Signature y 16 method Signature por API. Iterable, Enumeration, BiConsumer, DoubleFunction, IntFunction, LongFunction, ObjDoubleConsumer, ObjIntConsumer, ObjLongConsumer, Supplier, ToDoubleBiFunction, ToIntBiFunction y ToLongBiFunction. 13 métodos abstract y3 default con flags y Code existentes comprobados contra fuente; no modificados. Se conserva la cuarentena Map (3 referencias Set/Collection no probadas) y las 15 formas de padres raw/nested. Auditoría posterior con misma proyección: 25 class Signatures igual,60 method Signatures igual, 0 raíces elegibles, 0 cambios. Esto cierra la gramática medida, no toda la plataforma histórica.

Reproducir con a=27/28, src=fuente fijada §281, X=extractor existente, b=JAR ronda2 fijado, P=salida nueva, G=generador existente:

```sh
python tools/androidjar/signaturemeta/apply_doclava.py --round 3 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_doclava.py --round 3 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$src" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR final |
|---|---|---|
|27|190a0a097fdbc133159a7581ded74c1b1efb98c220656044045eebd5ff2bda8d|09795d4099c4ca5c8442a4874987a787aa19b418a9431ac502ce32c3247aed7a|
|28|4b1c0dea8d4e008429a02264ca364f7f5ff1264cf0bbc851037dd3511db339c4|3b7de8c60e183c5ae9af853875383ff7e68c4aa668a7235dc591f60c45adb251|

Replay exacto JAR/reporte; inversión byte exacta y verificador independiente sólo 13 clases cambiadas por Signature, resto de atributos y ZIP intactos. Oracle fuente histórica API27 4201/4201 clases y59404/59404 miembros, API28 4330/4330 y61139/61139, zero delta. Oracle independiente previo mantiene diferencias 22/31 por preservación íntegra de descriptores. 20 tests Python graph/proyección/quarantine/utility pasan. No Go build.

## Compilación focal

WASM exacto f30ee40f274fd17abe804c23794ea573f889998b SHA `0da1cecb5ed1aadabc1df274ead87c3aa9f4f64443053b8983ffaf94e3810492` (frente compiler verificó 30/30 utility2); javac17 -source 8 -target 8 -bootclasspath. 15 testigos por API, 30/30 decisiones coinciden; 7 pares positivos/negativos para Iterable, Enumeration, Supplier, BiConsumer, IntFunction, ObjIntConsumer y ToIntBiFunction. Todos negativos sin .class. ImageDecoder sólo tipo sigue rechazado en27/aceptado28. No se ejecutan clases. Sin descarga, compilación Go, catálogo, pin, cambio compiler/runtime o publicación. Retirados sólo replays temporales propios después de cmp.

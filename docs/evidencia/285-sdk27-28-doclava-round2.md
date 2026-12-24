# Doclava ronda2: interfaces padre libre de java.lang y java.util

Base exacta §281, API27/28. Se amplió únicamente gramática explícita de interfaces top-level sin padres, con parámetros de tipo declarados, a java.lang/java.util (java.util.function conserva regla anterior). Constantes enteras `field public static final int N = n; // 0x...` se admiten y preservan textualmente para Spliterator; no se generan campos ni metadata de campos. Las líneas originales se mantienen. Object se usa sólo como índice. El parser no interpreta padres raw ni completa argumentos; 15 formas candidatas de interfaz excluidas (Collection/List/Set/Map.Entry/BinaryOperator etc.). Una clase cuyo extractor falla por una referencia no resuelta se quita completamente de proyección, conserva diagnóstico y rango exacto, y se repite extracción hasta resolver dependientes. Sólo errores de tipo no resuelto atribuibles a owner retenido y línea dentro de su bloque autorizan cuarentena; cualquier otro error bloquea completamente. Map se excluye por tres referencias no resueltas a Set/Collection. No se inventan esas firmas ni generics de padres. Prueba de cuarentena transitiva y fallo global incluida, 20 tests graph/proyección/utilitarios pasan. Plan ronda1 API27 reproducido sin cambio.

## Transacción

Fuente y JAR base fijados; con a=27/28, src=fuente current.txt exacta §281, X=extractor existente, b=JAR sdk-a de ronda1, P=salida nueva y G=generador existente:

```sh
python tools/androidjar/signaturemeta/apply_doclava.py --round 2 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_doclava.py --round 2 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$src" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

47 declaraciones admitidas tras cuarentena; 25 candidatos de clase (4 equal,21 add) y 60 de método (15 equal,45 add), 21 raíces elegibles. Presupuesto 8 clases/60 métodos; dos clausuras completas Iterator/Spliterator añaden 8 clase Signatures y 29 método Signatures: Comparable, Comparator, Iterator, Spliterator, Consumer, ToDoubleFunction, ToIntFunction, ToLongFunction. Flags y Code preexistentes auténticos verificados para las 29 firmas: 9 abstract,11 default,9 static. No modificación Code. La verificación separada de todas las entradas comprueba únicamente esas 8 clases cambiaron por inserciones Signature, ninguna clase/miembro/atributo previo se altera; reversión byte exacta y replay JAR/reporte idéntico.

| API | SHA plan | SHA JAR |
|---|---|---|
|27|3290a4e04add80bc946335e03476aa38bda7802858e1877e79aca0bda5a79edd|2746f6fa0dd2c8d9d561c8015c073f4cd8d0734af8c9015bd54a43dde56de5f9|
|28|2f0ee2e8911a7cf27d9d8f3ff0229a0552e070feafc7424b144b22a066457deb|4175123f5afe0a281138ca412bc716b08a111e943f5a7ef18eb84a2424d9f968|

Oracle de fuente histórica API27 4201/4201 clases y59404/59404 miembros, API28 4330/4330 y61139/61139. Cero pérdidas y recuperaciones comparadas con ronda1. El oracle público independiente previo conserva sus diferencias 22/31 sin cambios por equivalencia de metadata; no se re-descargó. No equivale a cobertura total de Doclava.

## Pruebas focales

Javac17 -source 8 -target 8 -bootclasspath y WASM exacto 9642bef SHA `3211baf713b5083618893ce09810a502e403bc09041612bb3e595c3595cb6f40`. 13 decisiones por cada API (26/26 coinciden): pares válidos/inválidos Comparable, Comparator, Consumer, ToIntFunction, Iterator y Spliterator. Todos los negativos no producen .class. ImageDecoder sólo tipo, rechaza en27 y acepta28 por ambos. Se conserva el resto de candidatos para otra ronda, no ampliar gramática a clases ni raw parents sin prueba declarativa exacta. No ejecución, acceso a dispositivos ni datos. Sin descarga, Go build, pin, catálogo ni publicación; replay temporario propio retirado.

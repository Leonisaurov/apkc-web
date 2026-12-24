# Segunda ronda utilitarios: cierre de la familia probada

Base §283 utilitarios Collections/Collectors. `apply_utility.py --round 2` fija las dos bases exactas y permite máximo tres propietarios/20 métodos; sin modificar ninguna regla de admisión del owner, método, flags, jerarquía, referencias o conflictos. Fuente libcore-current.txt exacta SHA `2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171`. Tres propietarios elegibles restantes: Objects (3), Spliterators (7) y StreamSupport (5). Arrays sigue rechazada por cuatro conflictos; no se modifica. Ningún otro propietario de esta familia permanece elegible. No se amplían paquetes ni se inicia otro frente por las nuevas discrepancias de compilador observadas.

| API | SHA plan | SHA JAR |
|---|---|---|
|34|15478d5d800e5bb6016d942ecc81befd1f354e3d339d78733f5df30ba236c966|2cf4b0b8759eb0c70a730d3f7fbe919a89452b7bee589e222f3e898d5d539810|
|35|632686656cc8fd5dcb63c5dd3aec85091b5533d434ccf091ca41cfef1f27c556|6c9f3f90b02147604115bb1fb1a9023a033209ccf1c326d7f1849c6e269f98c3|

Replays exactos JAR/reporte, reversión byte exacta de atributos insertados. Verificación independiente: sólo las tres entradas mencionadas cambian, únicamente añaden method Signature; class Signature sigue ausente; demás atributos, flags, descriptores, bytes e inventario ZIP intactos. Oracle completo histórico sin pérdidas/recuperaciones: API34 5714/5716 clases,78182/78216 miembros; API35 5972/5972 y81181/81183. 17 tests graph/quarantine/utility/proyección pasan. No se recompila Go, no se descarga.

## Compilación focal con WASM exacto 0bdfe86

WASM 0bdfe86 SHA `08bb53e314c4e7b208644741493477609805e6eacfaa7c75834a5698089cff76` y javac17 -source 8 -target 8 -bootclasspath. 12 nuevos testigos (6 positivos y 6 negativos javac) y 3 regresiones §283 por API34/35. Las regresiones CountBad, ToListGood y StreamCollectGood ahora coinciden en ambos SDK. Nuevos: ObjectsGood/Bad, EmptyGood/Bad, StreamGood/Bad, IteratorBad, SpliteratorBad y SupplierStreamGood coinciden (9/12). Los tres discrepantes:

* IteratorGood: `Iterator<Number>` inferido desde `Spliterator<Integer>` permitido por firma `Spliterator<? extends T>` y contexto; javac acepta, WASM fija T a Integer, rechaza.
* SpliteratorGood: `Spliterator<Number>` inferido desde `List<Integer>` permitido por `Collection<? extends T>`; javac acepta, WASM fija T a Integer, rechaza.
* SupplierStreamBad: `Supplier<Spliterator<String>>` no puede producir `Stream<Integer>` por firma fuente `Supplier<? extends Spliterator<T>>`; javac rechaza por restricciones de igualdad T=Integer y T=String, WASM acepta y emite .class.

12/15 decisiones por API (24/30 total). Los tres nuevos testigos discrepantes se comunicaron al frente compiler, sin alterar SDK para esconder los fallos. No se ejecuta código, no se accede a archivos, servicios ni recursos. Sin cambios de compiler, catálogo, pin, publicación. Replays temporales propios retirados tras cmp.

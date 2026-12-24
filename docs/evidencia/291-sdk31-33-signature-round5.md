# SDK31–33: quinta ronda acotada de metadata genérica

`apply_legacy_graph.py --round 5` fija JAR exactos §290 y conserva fuentes fijadas §287, mismo grafo y presupuesto16 clases/120 métodos. No modifica Arrays ni owners rechazados. API31/32: 68 raíces elegibles, cierres PrimitiveIterator.OfDouble, Spliterator.OfInt/OfLong, Flow.Publisher, PhantomReference, SocketOption, DirectoryStream.Filter, Path, FileAttribute, PrivilegedAction/PrivilegedExceptionAction y SQLException. API33: 54 raíces elegibles, cierres PrivilegedAction/PrivilegedExceptionAction, SQLException, OffsetDateTime, TemporalQuery, PrimitiveIterator.OfInt/OfLong, Spliterators.AbstractSpliterator, Callable, DoubleFunction, IntFunction, LongFunction, ObjDoubleConsumer/ObjIntConsumer/ObjLongConsumer y ToDoubleBiFunction. 16 firmas de clase y16 de método por API, metadata pública exclusivamente. No se ejecutan operaciones de privilegios, red, filesystem, bases de datos ni servicios.

Reproducción con a=31/32/33, src=libcore-current.txt exacta §287, X=extractor existente, b=JAR ronda4 respectivo, P=salida nueva, G=generador existente y oracle=oracle fijado:

```sh
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 5 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 5 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|31|74f88a6545a75f9b2f4d2edc08ed411299f1709b5cc6f987f694bc4fdc9ff88a|20a1fb1fc681b5e01c74e21a566559b56998e9795ddee84dd3ba1b0f0bff1aa5|
|32|1688213c6a54bb3437d4addbcaec7027ca7cf6df20cf3dab1c5fdbc3d73f2f83|7a74808450f449133e95a75ef69865e0c807705fe2744235faf1978cf7b573cd|
|33|cc211237e0320896660e2dabd50889a27c2d1bb39b55b3921ba957505c485e4b|237eaca6e862fd602c0bfbf81719756772dbb444200a1e6e624d43c8e193ef6d|

Replays exactos JAR y reporte, reversión byte exacta, verificador independiente confirma sólo16 classfiles Signature cambiados, resto atributos/flags/Code/ZIP intactos. Oracle completo 31=5065/5065 clases,70409/70409 miembros;32=5071/5071,70489/70489;33=5272/5272,73693/73693; cero pérdidas/recuperaciones. 23 tests Python pasan.

Javac17 -source 8 -target 8 -bootclasspath y WASM existente exacto 1a2c5f4 SHA `7d9ebdbda25133e31643001dbd025c3548e44a6220093f0bbe96769ac27d7353`:36/36 decisiones coinciden,18 positivos/18 negativos, todos los negativos sin .class. 31/32 seis pares sólo tipo Publisher, FileAttribute, Path, PhantomReference, Spliterator.OfInt y PrimitiveIterator.OfDouble; 33 seis pares Callable/TemporalQuery sólo tipo y métodos ordinarios IntFunction,DoubleFunction,ObjIntConsumer,ToDoubleBiFunction. Sin ejecución.

Residual:31/32 52 raíces elegibles y131 rechazadas;134 class add,72 equal,49 hierarchy mismatch,1570 method add,303 equal,4 conflictos,2 owner-prerequisite. API33 38 raíces elegibles,147 rechazadas;135 class add,72 equal,50 hierarchy mismatch,1727 method add,244 equal,6 conflictos,2 owner-prerequisite. Próxima unión simulada 16 clases/15 métodos31/32 y16 clases/2 métodos33. No aplicación posterior. Sin publicación, catálogo, pin, descarga, Go build ni cambio compiler/runtime; retirados sólo replays propios tras cmp.

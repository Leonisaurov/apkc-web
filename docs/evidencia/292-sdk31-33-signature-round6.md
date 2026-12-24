# SDK31–33: sexta ronda acotada de metadata genérica

`apply_legacy_graph.py --round 6` fija los JAR exactos §291, mismas fuentes históricas §287, mismo grafo y presupuesto16 clases/120 métodos. No se cambia Arrays ni otro owner bloqueado. API31/32: 52 raíces elegibles, cierres OffsetDateTime, TemporalQuery, PrimitiveIterator.OfInt/OfLong, Spliterators.AbstractSpliterator, Callable, DoubleFunction/IntFunction/LongFunction, ObjDoubleConsumer/ObjIntConsumer/ObjLongConsumer, ToDoubleBiFunction/ToIntBiFunction/ToLongBiFunction y StructTimespec: 16 clases/15 métodos. API33: 38 raíces elegibles, cierres ToIntBiFunction, ToLongBiFunction, StructTimespec, PropertyChangeListenerProxy, File, Boolean, Byte, Character, Float, Short, BigDecimal, BigInteger, URI, ByteBuffer, CharBuffer, DoubleBuffer: 16 clases/2 métodos. Sólo metadata de declaraciones públicas exactas.

Reproducción con a=31/32/33, src=fuente libcore-current.txt fijada §287, X=extractor, b=JAR ronda5 correspondiente, P=salida nueva, G=generador existente y oracle=oráculo fijado:

```sh
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 6 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 6 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|31|e3a5acc16eabeae8c211b3d11db2f26520b65b479207614ff3f926cbe9b3c5e6|cbfa054df9f67e19f03cfdde4ae6a0633caed93dfa63a53e4cea8b5b66ca7a80|
|32|f76faf8e795c701ceb6461bbe6222f3fe5579e87ff2f10860e86023b58ec4198|8980e1f3d8c1a62994a8ff96bf57974275e3151b3e240b69b3025e0e4842a559|
|33|cf7f9ce2fb53e3b401c62665000065bf4d2a5afb407281395d18fc4748080c17|d3b7c7d94086e8d74ea7eba6eb53779c51a1a1174750b910d17f3708c2c2285d|

Replays idénticos JAR/reporte por nivel, inversión byte exacta y verificador separado confirma sólo16 classfiles Signature cambiados, resto metadata/flags/Code/descriptores/ZIP intactos. Oracle completo 31=5065/5065 clases,70409/70409 miembros;32=5071/5071,70489/70489;33=5272/5272,73693/73693. Cero pérdidas/recuperaciones. 23 tests Python pass. No Go build ni descargas.

Pruebas javac17 -source 8 -target 8 -bootclasspath y WASM exacto 1a2c5f4 SHA `7d9ebdbda25133e31643001dbd025c3548e44a6220093f0bbe96769ac27d7353`: 36/36 decisiones coinciden,18 positivos y18 negativos (negativos sin .class). Pares comunes StructTimespec sólo tipo y ToIntBiFunction ordinario; 31/32 IntFunction, Callable/OffsetDateTime/AbstractSpliterator sólo tipo; 33 File/URI/ByteBuffer/BigDecimal sólo tipo. Ningún syscall, archivo, red o servicio accedido por clases; no ejecución. Hubo desconexión de executor antes de crear fixtures, se reanudó desde JAR/replays ya verificados y se completó exclusivamente prueba pendiente, sin recompilar JAR redundante.

Residual:31/32 36 raíces elegibles,131 rechazadas;118 class add,88 equal,49 jerarquía distinta;1555 method add,318 equal,4 conflictos,2 owner prereq. API33 22 raíces elegibles,147 rechazadas;119 class add,88 equal,50 jerarquía distinta;1725 method add,246 equal,6 conflictos,2 owner prereq. Próxima unión simulada 16 clases/0 métodos en ambos. No aplicación posterior. Sin publicación, catálogo, pin ni modificación compilador/runtime; sólo replays temporarios propios retirados tras cmp.

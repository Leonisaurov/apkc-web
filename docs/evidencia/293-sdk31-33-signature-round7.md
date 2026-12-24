# SDK31–33: séptima ronda class Signature

`apply_legacy_graph.py --round 7` fija JAR exactos §292, fuente histórica §287 y mismo criterio/presupuesto 16 clases/120 métodos. 31/32: 36 raíces elegibles, 33:22. Se añaden 16 class Signature por API y cero method Signature. 31/32: PropertyChangeListenerProxy, File, Boolean, Byte, Character, Float, Short, BigDecimal, BigInteger, URI, ByteBuffer, CharBuffer, DoubleBuffer, FloatBuffer, IntBuffer y LongBuffer. 33: FloatBuffer, IntBuffer, LongBuffer, ShortBuffer, DirectoryStream, FileTime, CollationKey, Collator, Instant, LocalDateTime, MonthDay, OffsetTime, Year, YearMonth, ZoneOffset y ZonedDateTime. No se toca Arrays ni owners rechazados.

Reproducción con a=31/32/33, src=libcore-current.txt exacta, X=extractor, b=JAR ronda6, P=salida nueva, G=generador y oracle=oráculo fijado:

```sh
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 7 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 7 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|31|6169c9667cbf0de5b4bc7e59144c75179e116e5bcc9c31cd9fe77c0ab8fa5c3a|25914e7cba9779c2c45a552638d93aed8cc6c62bc0d01af1f2b75b3fa35c8a90|
|32|211ce92da24bb7c0d0c4e1d22710391142ea2958649b6250b929b3a932df2304|498be21f985209459bfc26da19f4a2a5997aeba081d6c5995072f3b87a2803dd|
|33|fcd3108c0b0a28e4fb61f633f179554a170b8934975467d34568d6bbe2c1702d|969fd57448cc16c2c7bd70fca282235750789b417736ec0f1df2b4387273b626|

Replays byte exactos JAR/reporte y reversión exacta. Verificador independiente confirma únicamente16 class Signature añadidas por nivel, **ninguna Signature de método** cambia; flags, Code, atributos, descriptores y ZIP intactos. Oracle completo31=5065/5065 clases y70409/70409 miembros,32=5071/5071 y70489/70489,33=5272/5272 y73693/73693. Cero pérdidas/recuperaciones. 23 tests Python pass.

Javac17 -source8 -target8 -bootclasspath y WASM exacto1a2c5f4 SHA `7d9ebdbda25133e31643001dbd025c3548e44a6220093f0bbe96769ac27d7353`: 24/24 casos coinciden (12 positivos,12 negativos sin .class). Pares comunes FloatBuffer/IntBuffer;31/32 File/ByteBuffer,33 Instant/DirectoryStream, todos **sólo asignaciones de tipos**, no se ejecuta código ni se accede a archivos o dispositivos.

Residual 31/32 20 raíces elegibles,131 rechazadas,102 class add,104 equal,49 hierarchy mismatch,1555 method add,318 equal,4 conflict,2 owner-prerequisite. API33 6 raíces elegibles,147 rechazadas,103 class add,104 equal,50 hierarchy mismatch,1725 method add,246 equal,6 conflict,2 owner-prerequisite. Siguiente cierre simulado 20/20/6 class Signature y cero métodos; mantiene los bloqueados. Sin Go build, descarga, publicación, catálogo, pin ni cambio compiler/runtime; replay propio retirado.

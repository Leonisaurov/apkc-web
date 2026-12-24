# SDK31–33: tercera ronda genérica acotada

`apply_legacy_graph.py --round 3` fija exactamente los tres JAR de §287 y usa la misma fuente AOSP histórica y criterios de admisión, máximo16 clases/120 métodos. No se cambia gramática, no se toca Arrays ni otro owner bloqueado. API31/32: 100 raíces elegibles, se seleccionan cierres Optional, AtomicReference, AtomicReferenceArray, AtomicReferenceFieldUpdater, AtomicStampedReference, BaseStream, Dictionary, SoftReference; 16 clases/80 métodos. API33: 86 raíces elegibles, cierres Dictionary, SoftReference, Predicate, InheritableThreadLocal, Spliterator.OfDouble, BiPredicate, Path y ListIterator; 16 clases/42 métodos. Los planes no reutilizan firmas entre niveles por analogía.

Reproducir con a=31/32/33, src=libcore-current.txt fijada §287, X=extractor existente, b=JAR ronda2 respectivo, P=salida nueva, G=generador existente y oracle=oracle fijado del nivel:

```sh
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 3 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 3 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|31|8a50d5afbe53e985396130d0c7a680b74ad5dabf7f8d31e223d1ab9f60cc76a2|c1ad759dbcd327f0504c239971aa55ade29adb8c6e364238e28dd68d8939d54a|
|32|ffdb2028e97748f23efefc559a8e05ba67d465c95ef3dbbe1f5a35dbc2c24933|e5dd5654f801272c185107ad08701b1268a71186002392aadfe291841175165f|
|33|d4c23c264068b0d80cd08c96eb198675bd1a10fc951993dfc0b817010b1f7382|df282c6dc37e60289299615a0358ac68a19f11ddbc5b4e1d5176fce0e008b4c4|

Replays por nivel JAR/reporte idénticos, inversión byte exacta. Verificador independiente sólo 16 classfiles Signature modificados, sin tocar clase Arrays ni demás atributos, flags, Code, descriptores/ZIP. Oracle completo 31=5065/5065 clases y70409/70409 miembros;32=5071/5071 y70489/70489;33=5272/5272 y73693/73693. Cero pérdida/recuperación. 23 tests Python pass, sin Go build.

Javac17 -source 8 -target 8 -bootclasspath y WASM f30ee40 exacto SHA `0da1cecb5ed1aadabc1df274ead87c3aa9f4f64443053b8983ffaf94e3810492`. 12 testigos por API, 36/36 decisiones coinciden (18 positivos y18 negativos en total; todos negativos sin .class). Pares comunes Dictionary, SoftReference, Predicate; 31/32 además Optional, AtomicReferenceArray y AtomicStampedReference; 33 BiPredicate, InheritableThreadLocal, Path sólo como tipo. No se ejecutaron ni se accedió a archivos/servicios.

Auditoría residual: 31/32 84 raíces elegibles,131 rechazadas; 166 class add,40 equal,49 hierarchy mismatch;1627 method add,246 equal,4 conflictos,2 owner prereq. Próxima unión simulada 16 clases/41 métodos. 33 70 raíces elegibles,147 rechazadas;167 class add,40 equal,50 hierarchy mismatch;1763 method add,208 equal,6 conflictos,2 owner prereq. Próxima unión 16 clases/20 métodos. No aplicación posterior en este lote; Arrays reificación sigue separada. Sin descargas, compilación Go, publicación, catálogo, pin ni cambio de compiler/runtime. Sólo replays propios se retiraron tras cmp.

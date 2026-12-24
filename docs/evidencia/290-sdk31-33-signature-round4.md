# SDK31–33: cuarta ronda genérica acotada

`apply_legacy_graph.py --round 4` fija los JAR de §289, mismas fuentes históricas exactas y regla de admisión, 16 clases/120 métodos máximo. No se modifica Arrays ni otros candidatos bloqueados. API31/32: 84 raíces elegibles, cierres SimpleImmutableEntry, InheritableThreadLocal, Spliterator.OfDouble, ServiceLoader, BiPredicate, ObjectStreamField, Enum, ListIterator, WatchEvent, WeakReference, EventListenerProxy y BiConsumer; 16 clase Signature/41 método Signature. API33: 70 raíces elegibles, cierres WeakReference, CompletionHandler, EventListenerProxy, BiConsumer, PrimitiveIterator.OfDouble, Spliterator.OfInt/OfLong, Flow.Publisher, PhantomReference, TypeVariable, DirectoryStream.Filter y FileAttribute; 16 clase Signature/20 método Signature. Sólo declaraciones públicas exactas, no ejecución ni acceso a servicios/archivos.

Reproducción con a=31/32/33, src=libcore-current.txt fijada §287, X=extractor existente, b=JAR ronda3 respectivo, P=salida nueva, G=generador existente y oracle=oracle fijado:

```sh
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 4 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 4 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|31|6202352a0933943242db7e709940b9212f2de76e8e07d503b09703ac26fda9ad|31bb06158ac2fd43bd44435e4ef80f674fe608777f751b02b5942803e0778601|
|32|3f0ec1cfbfde8893ab9c367ce4167640691f4923a46fba465e4aac78236046fa|14f0ae7529a13f3f8290a42ea112c2efccd06b79c02aba8872eba1bcc166ed61|
|33|090381f94c0cbf814182cfd77ba54f14f6029f812155c02955e82942f857a548|26ff6937dd923abf34aa981d0d0f8a33ee8f620415bbc49c31bbcea31bd774e6|

Replays idénticos JAR/reporte; reversión byte exacta y verificador separado sólo 16 classfiles modificados por Signature; todas las otras entradas, atributos, flags, Code y descriptores intactos. Oracle completo 31=5065/5065 clases,70409/70409 miembros;32=5071/5071,70489/70489;33=5272/5272,73693/73693. Cero pérdidas/recuperaciones. 23 tests Python. No compilación Go ni descargas.

Javac17 -source 8 -target 8 -bootclasspath y WASM exacto 1a2c5f4 SHA `7d9ebdbda25133e31643001dbd025c3548e44a6220093f0bbe96769ac27d7353`: 12 casos por API,36/36 decisiones coinciden,18 positivos y18 negativos (todos negativos sin .class). Pares comunes WeakReference, EventListenerProxy, BiConsumer; 31/32 adicional SimpleImmutableEntry, BiPredicate, ListIterator; 33 CompletionHandler, Flow.Publisher y FileAttribute sólo como tipos. Sin ejecución.

Residual 31/32 68 raíces elegibles,131 rechazadas;150 class add,56 equal,49 jerarquía distinta;1586 method add,287 equal,4 conflictos,2 owner prereq. API33 54 raíces,147 rechazadas;151 class add,56 equal,50 jerarquía distinta;1743 method add,228 equal,6 conflictos,2 owner prereq. Próxima unión simulada 16 clases/16 métodos en ambos. No otras aplicaciones. Sin publicación, catálogo, pin, cambio compilador/runtime. Sólo replays temporales propios retirados.

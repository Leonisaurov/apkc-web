# SDK31–33: cierre de todas las raíces admisibles del grafo histórico actual

`apply_legacy_graph.py --round 8` fija los JAR de §293, mismas fuentes fijadas §287. Presupuesto acotado 20 clases/20 métodos; regla de owner, referencias, descriptor, jerarquía, conflictos y cierre no cambia. 20/20/6 raíces antes elegibles, todas se cubren. API31/32: ShortBuffer, DirectoryStream, FileTime, CollationKey, Collator, Instant, LocalDateTime, MonthDay, OffsetTime, Year, YearMonth, ZoneOffset, ZonedDateTime, ZoneOffsetTransition, Date, Scanner, StringTokenizer, UUID, Delayed y Flow.Processor. API33 seis últimos propietarios de esa lista. 20/20/6 class Signature y cero method Signature. No se toca Arrays ni owners rechazados.

Reproducción con a=31/32/33, src=libcore-current.txt exacta, X=extractor, b=JAR ronda7, P=salida nueva, G=generador y oracle=oráculo fijado:

```sh
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 8 "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py --round 8 "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|31|4e0d2e160138fd7f9463b1941ea5e22601d0602eb3e424238b86d3442d6e53f2|f660054eeb0a32f07471fe2bb1c5ec145ea81de31611873f5e31c4ec10118b73|
|32|6b6d58afe19f5b0e126f65b87e7f942cf3536d746b942ab2df4293c59dd8b89e|eaa0728478e4afc99f0ab959890455a6020df204f177d3b080cfd57b77f591fe|
|33|bed35e19d5e52875d0c8b1eadee204bef1b1f9082a7975d16643495bf54722d0|6f59da59cb68a8cb9570dde92e0c692850be99b2a1d838c405c789cfb99a522f|

Replays exactos JAR/reporte, inversión byte exacta. Verificador independiente únicamente class Signature añadidas, 20/20/6 entradas, sin cambio de Signature de método, flags, Code, atributos, descriptores ni demás entradas. Oracle completo31=5065/5065 clases y70409/70409 miembros,32=5071/5071 y70489/70489,33=5272/5272 y73693/73693, cero pérdidas/recuperaciones. 23 tests Python pass. No Go build.

Javac17 -source8 -target8 -bootclasspath y WASM1a2c5f4 exacto SHA `7d9ebdbda25133e31643001dbd025c3548e44a6220093f0bbe96769ac27d7353`:24/24 casos coinciden,12 positivos/12 negativos sin .class; pares sólo asignaciones de tipos Date, UUID, Delayed y Flow.Processor, sin ejecución ni acceso a servicios.

## Residual bloqueado, no confundir con cobertura total

Auditoría posterior exacta `graph_plan` y `explain` de la misma fuente: **0 raíces elegibles/0 mutaciones** en cada API. 31/32:124 class equal,82 add bloqueadas,49 jerarquía distinta;318 method equal,1555 add bloqueadas,4 conflict,2 owner-prerequisite. 131 bloqueadas:49 directas y82 propagadas; causas propagadas Collector.Characteristics54,TimeUnit24,FileVisitResult2,ResolverStyle1,LinkOption1. 201 owners sin class Signature candidata;713 add,4 conflict,5 equal. API33:110 class equal,97 add bloqueadas,50 jerarquía distinta;246 method equal,1725 add bloqueadas,6 conflict,2 owner-prerequisite. 147 bloqueadas:50 directas y97 propagadas, Collector.Characteristics68,TimeUnit25,FileVisitResult2,ResolverStyle1,LinkOption1;209 owners sin class Signature candidata (761 add,6 conflict,5 equal). No se fabrican enums ni se reutilizan formas de otra versión sin prueba fuente exacta. Nuevas familias requieren otro contrato/prueba (forma enum, propietarios no genéricos con métodos genéricos, conflictos explícitos), fuera de este cierre. Fuente pública exacta y metadatos previos indisputados se preservan. No se distribuye SDK ni se publica/cambia catálogo/pin/compiler/runtime. No descarga/Go build; sólo replays propios retirados tras cmp.

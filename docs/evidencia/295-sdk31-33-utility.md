# SDK31–33: prueba histórica de propietarios utilitarios no genéricos

Auditoría independiente del grafo cerrado §294. Nuestro contrato §283 (`plan_utility`) prueba declaración owner pública top-level sin formales ni padres, target Object sin interfaces ni class Signature, flags, miembro público estático en rango exacto de fuente, descriptor y referencias, no conflicto y todos prerequisitos genéricos equal/no rechazados. El wrapper `apply_legacy_utility.py` fija los JAR exactos §294 y fuentes libcore-current.txt exactas §287; no cambia contrato, grafo, ni inventa metadata. Sólo paquetes ya medidos java.util/java.util.stream, presupuesto 3 owners/30 métodos. Se examinaron 8 declaraciones owner compatibles por API.

API31/32: único elegible `java/util/Objects`, tres métodos exactos de fuente: `compare(T,T,Comparator<? super T>)`, `requireNonNull(T,Supplier<String>)`, `requireNonNullElseGet(T,Supplier<? extends T>)`. No se añade class Signature. Arrays rechazado por conflicto/prerequisito (5 razones), Collections61, Spliterators1, Collectors37, StreamSupport5. API33: **ningún owner elegible**; Objects también rechazado por 2 dependencias de String (su class Signature histórica no aprobada por grafo, rechazada vía Stream). Arrays9, Collections61, Spliterators1, Collectors43, StreamSupport5. No se cambia String, no se relaja el contrato por tratarse de referencia raw ni se fabrican dependencias. Intento de aplicar plan API33 verificado rechazado sin JAR de salida. El JAR §294 permanece base33 exacta.

Reproducción con a=31/32/33, src=fuente exacta, X=extractor existente, b=JAR ronda8 por nivel, P=salida nueva:

```sh
python tools/androidjar/signaturemeta/apply_legacy_utility.py "$a" "$src" "$X" "$b" > "$P/plan.json"
# Sólo si hay selección probada (31/32; 33 falla seguro)
python tools/androidjar/signaturemeta/apply_legacy_utility.py "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|31|7d2d926891ac68b54d5fd96c41ec7e3c4c19c876d430c9518bf7c13dd4a0a890|954be524373c2f865b6df2a90c3416e93735c0b4498631cc70587b8cd00199e7|
|32|d35495372bd98084cd9668770fc8f4f7f2fb37979141359f6421495d87c858fa|954d49faf43f8ea63dd5f1857d4d0d5dc427d03ea70ec70a37613277c7c1a02f|
|33|52fafb553be65b66d99b7242f7f30e3f5c68c91501ec789009580b65aba4df7f|ninguno, base sin cambio|

Replays exactos JAR/reporte, reversión exacta de inserción, verificador separado confirma únicamente Objects.class y tres atributos method Signature añadidos, ausencia class Signature igual antes/después, otros atributos/flags/Code/descriptores/ZIP intactos. Oracle31=5065/5065 clases,70409/70409 miembros;32=5071/5071,70489/70489. Cero pérdida/recuperación. API33 §294 permanece 5272/5272 y73693/73693. 23 tests Python. No descarga/Go.

Javac17 y WASM1a2c5f4 exacto SHA `7d9ebdbda25133e31643001dbd025c3548e44a6220093f0bbe96769ac27d7353`: 12/12 decisiones coinciden, los tres métodos tienen caso válido y negativo por nivel; 6 negativos sin .class. Comparación/inferencia genérica solamente, sin ejecución de métodos. Auditoría posterior: ninguna nueva raíz del grafo ni utility owner elegible en este alcance. 31/32 201 owners sin class Signature candidata,710 method adds pendientes (antes713),8 equal (antes5),4 conflict; 33 mantiene209 owners,761 add,5 equal,6 conflict. Graph bloqueados jerarquía/propagación intactos. No cobertura universal, no ampliar paquetes ni relajar owner en este lote. No SDK distribution, publicación, catálogo, pin, cambio compiler/runtime; replays propios retirados.

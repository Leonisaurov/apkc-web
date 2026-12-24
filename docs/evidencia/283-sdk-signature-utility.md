# Metadata de métodos genéricos en propietarios utilitarios sin Signature de clase

Primera transacción general y acotada para `java.util` y `java.util.stream`. La fuente exacta libcore-current.txt SHA `2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171`; base ronda8 API34/35 fijada §282. El extractor anterior emitía sólo owners con Signature de clase, insuficiente para clases no genéricas con métodos genéricos. `apply_utility.py` añade prueba independiente del owner textual, sin inferir firmas ni modificar extractor: sólo clase pública top-level con encabezado sin formales ni padres, miembros método público estático o campos, límites exactos de líneas y paquete, target Object sin interfaces y sin atributo Signature, flags de clase compatibles. Todos los candidatos se ligan a la línea declarada dentro del owner, comprueban static/public/final/varargs de método, descriptor exacto y referencias del extractor. Toda dependencia genérica debe tener metadata equal y no estar rechazada por grafo. Conflicto o prerequisito incumplido bloquea todo owner. No se reescribe flags ni se fabrica Code. Nunca se añade Signature de clase.

Prueba seca: 8 declaraciones owner compatibles en paquetes, 5 owners elegibles con nuevas adiciones (Collections 71, Collectors 44, Spliterators 7, StreamSupport 5, Objects 3). Arrays excluida por 4 conflictos preexistentes de compare/parallelSort. Selección automática descendente por firmas con presupuesto máximo 2 owners/120 métodos: Collections y Collectors, 115 firmas por SDK. No ampliación a los 15 restantes por brechas medidas abajo. Transacción de adición y reversión byte exacta; verificador separado confirma sólo dos clases alteradas, sin Signature de clase antes/después; toda otra metadata y entrada ZIP intacta.

## Reproducción

Con a=34/35, src=fuente exacta, X=extractor existente, b=JAR graph8 fijado, P=salida nueva, G=generador existente y oracle=oráculo público histórico:

```sh
python tools/androidjar/signaturemeta/apply_utility.py "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_utility.py "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|34|ab5046609b458aa90e76dca75e90efedc0ec94f4fa4f2f00e35f68f7d9b15f0e|2c74cee5ba551cdffcd6e70fcc573c35f80af6db261f21ad807a6efee549fa89|
|35|08cc048f1e9e7da819d955ed6359a1444660630fcac459356f357b592e0f2407|31594ba6ce19e58eb96f416d01150b7f1708aa88d894cdfe418d67e75aeaa9ec|

Dos replays idénticos JAR/reporte por API. Oracle completo sin pérdida/recuperación: API34 5714/5716 clases y78182/78216 firmas, API35 5972/5972 y81181/81183. 17 tests de graph/proyección/utility pass; pruebas nuevas rechazan clase genérica, padre no probado, método de instancia, owner duplicado y límite no reconocido. No Go build ni descarga.

## Compilación de testigos y límites reales

Javac17 -source 8 -target 8 -bootclasspath y WASM f1763802f13b0055f08cd3d1eca800864a0a84ac SHA `4591b9a2a7dcd88a224ceafac41442c22eb5e475786b7c82802d6de094cdbebd`. 14 testigos por API (7 positivos y7 negativos con javac). WASM coincide 11/14 en cada API: positivos/negativos de singletonList, copy con wildcard, max con bound, joining con retorno concreto funcionan. CountGood pasa; CountBad falso positivo produce .class. ToListBad y StreamCollectBad rechazan sin clase, pero sus positivos fallan también. Las discrepancias:

* CountBad: `Collector<String,?,Integer>` no admite `Collectors.counting()` cuyo retorno auténtico es `Collector<T,?,Long>`. Javac rechaza; WASM acepta/produce .class.
* ToListGood: llamada genérica explícita `Collectors.<String>toList()` retorna `Collector<String,?,List<String>>`. Javac acepta, WASM parser rechaza «tras el punto se esperaba un nombre».
* StreamCollectGood: `List<String> f(Stream<String> s){ return s.collect(Collectors.toList()); }` javac acepta, WASM reporta retorno Object no asignable a List.

Estas brechas se notifican al frente compiler; metadata fuente comprobada no se cambia para ocultarlas. No se amplía lote hasta validación del compilador. Cero ejecución de clases o acceso a recursos. Sin publicación, catálogo, pin, cambio de runtime ni compilador. Replays propios retirados tras comprobación.

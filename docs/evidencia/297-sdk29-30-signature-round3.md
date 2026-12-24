# API29/30: tercera ronda con límites formales en cuarentena

Se continúa desde el candidato exacto de §296 (replay histórico
verificado, no SDK publicado). La misma fuente AOSP combinada de cada
versión, el mismo extractor y los mismos criterios de cierre, identidad,
jerarquía, descriptor y preservación byte-exacta. No se compila Go de
nuevo ni se importan declaraciones de una API a otra.

Además, mientras no se compruebe soporte de límites en el compilador
APKC, una política general admite únicamente formales con bound de
clase Object y ningún bound de interfaz/secundario: se bloquea el
owner de cualquier clase con formal no trivial y de un método candidato
**nuevo** con formal no trivial. Los formales ya presentes e iguales en
métodos no se reescriben. Tipos wildcard en los parámetros/retorno no
se confunden con límites de formales. Una forma no reconocida se
bloquea conservadoramente. F-bounds, simples class bounds, múltiples
bounds e interface bounds quedan pendientes de evidencia. El rechazo
se propaga por las dependencias de clase y de método completas; no se
recorta un cierre. Este filtro está activado únicamente en ronda3
API29/30, preservando las rutas históricas.

Plan API29: 45 owners directamente en cuarentena de límites; API30:
47. Además persiste la cuarentena histórica de OutputConfiguration
(§280). El ranking por cobertura, sin lista de clases manuales,
elige los mismos nueve cierres en ambos niveles, comprobados
independientemente: AtomicReference, AtomicReferenceArray,
LoaderManager.LoaderCallbacks (incluye Loader y listeners), SparseArray,
AtomicMarkableReference, AtomicStampedReference, Dictionary,
AbstractMap.SimpleImmutableEntry, Predicate. Dependencias incluyen
Enumeration, BiFunction, BinaryOperator y UnaryOperator.
Cada resultado selecciona 16 classfiles con 16 class Signature
y 76 method Signature nuevas, dentro del presupuesto 16/120.

| API | SHA256 plan | SHA256 candidato | Oracle clases / miembros |
|---|---|---|---:|
|29|554e64806259b0ab45221e50c7d119b1c09692ceb55ac6bed36f4042b67ddcc1|ac3a575625fbea0d915342610c9b1d4a0ae543f3abd02b16e5c0e70777b13771|4526/4526, 63738/63738|
|30|b037d2eac912ffba1b20823584893f38278d36b0c1f50e6a6de0e233f5b8dbf0|d2a870072b5448c957c59cc9bbe3e892bb0cc97639a91630f72b466f1d642499|4742/4742, 67084/67084|

Dos planes, dos JAR y dos reportes por API idénticos byte a byte.
Comparación de oracle con cobertura completa `-audit-exigir`: cero
pérdidas y recuperaciones. La inversión byte exacta de la escritura
existente preserva flags, Code, descriptores y atributos previos.
El verificador independiente nuevo confirma inventario ZIP, solo
16 entradas modificadas, 16/76 Signature coincidentes con registros
de fuente, ninguna Signature anterior modificada, y 49/52 owners de
las dos cuarentenas sin mutación.

## Reproducción privada

Reutilizar los binarios verificados de §296 y el JAR round2 del nivel;
a=29/30, S=current.txt histórico, X=extractor, G=generador, B=round2.jar
y P=directorio privado nuevo:

```sh
python3 tools/androidjar/signaturemeta/apply_legacy_graph.py --round 3 "$a" "$S" "$X" "$B" > "$P/plan.json"
python3 tools/androidjar/signaturemeta/apply_legacy_graph.py --round 3 "$a" "$S" "$X" "$B" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d' ' -f1)"
python3 tools/androidjar/signaturemeta/verify_legacy29_round3.py "$B" "$P/sdk.jar" "$P/plan.json"
"$G" -audit-api "$S" -audit-jar "$P/sdk.jar" -audit-jar-base "$B" -audit-json -audit-detalle -audit-exigir > "$P/delta.json"
```

Repetir en directorio nuevo y comparar plan, JAR y reporte con los
SHA de la tabla. No publicar, distribuir ni instalar SDKs.

Los dry-runs de ronda2 se repitieron tras el cambio: ambos planes son byte-idénticos a §296. Suite Python 29/29: límites simples, F-bounds, intersección y forma
malformada quedan en cuarentena; propagación transitiva por método y
clase comprobada; método ya exacto no se cambia. OpenJDK17 (mismo
pin §296) prueba estática contra el bootclasspath del candidato,
6 positivos y 6 negativos por API (24/24): AtomicArray, AtomicStamped,
Dictionary, Predicate y nuevas parejas LoaderCallbacks, SparseInt.
Cada grupo positivo produce seis clases, cada grupo negativo seis
diagnósticos de tipos incompatibles y cero clases. No se ejecuta
ninguna aplicación, no se usan servicios ni dispositivos.

Para repetir esos testigos (F=tools/androidjar/signaturemeta/fixtures):

```sh
for polarity in Good Bad; do
    mkdir "$P/$polarity"
    javac -source 8 -target 8 -bootclasspath "$P/sdk.jar" -d "$P/$polarity" \
        "$F"/legacyround3/{AtomicArray,AtomicStamped,Dictionary,Predicate}"$polarity"/*.java \
        "$F"/legacy29round3/{LoaderCallbacks,SparseInt}"$polarity"/*.java
done
```

El rechazo del grupo Bad es esperado y debe comprobarse (no solo código
de salida). APKC WASM del pin actual sigue sin validación de estos
testigos. No se declara compatibilidad integral ni se activan límites
sin prueba. Los candidatos permanecen aislados del catálogo.

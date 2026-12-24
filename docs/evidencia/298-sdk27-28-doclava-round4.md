# API27/28 Doclava: restauración exacta y nueva cobertura Android

**Recuperación histórica comprobada.** Se descargaron 22 perfiles
oficiales de fuente/atribución AOSP con los scripts ya fijados
(116 comprobaciones SHA reportadas en los logs). No se descargó
un android.jar. La fuente original combinada y sus manifiestos coinciden
con §281. Se reutilizaron los binarios de §296 (generator SHA
5da9a666001bb29e34b83bab0adb9bb78b0e919e46c8c76e86634ab7136d3199,
extractor SHA cfb79f7bd947da4cfdc1139312f52613a5498dcf525448256e2c2c93d93e787d).
No se reconstruyó Go. Los JAR base completos y los seis pares
de plan/JAR de rondas 1–3 se reprodujeron **exactamente** con los SHA
históricos de §281/285/286. Los cambios de gramática de ronda4 no
alteran dichas rutas.

**Nueva medición:** sin inferir ningún padre raw, se amplía la única
gramática admitida de interfaces top-level: todos los paquetes
android.* son recorridos, se exige cabecera de interfaz pública
abstracta sin padres y parámetros de tipo explícitos sencillos,
todos los métodos en la gramática ya verificada y ninguna metadata
de campo inferida. No hay lista de nombres de clases preferidas.
Las declaraciones y líneas se conservan textualmente. Los owners con
tipo no resuelto se aíslan enteros, y las dependencias se reextraen
hasta cierre. Se mantiene el filtro general de bound no trivial de
§297: class bounds, F-bounds, intersección y formas no probadas no se
promueven. Una ampliación futura de clases, padres y throws requiere
otra prueba declarativa, no deducción del descriptor.

Quedan exactamente dos interfaces elegibles por nivel:

- Android TypeEvaluator<T>: API27 líneas 3390–3391, API28 3423–3424.
  Método evaluate, descriptor borrado (FLjava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;,
  Signature (FTT;TT;)TT;.
- Android ValueCallback<T>: API27 líneas 48697–48698, API28 50984–50985.
  Método onReceiveValue, descriptor (Ljava/lang/Object;)V,
  Signature (TT;)V.

En ambas se añade class Signature
`<T:Ljava/lang/Object;>Ljava/lang/Object;`. No se modifica cuerpo.
Dos métodos abstract preexistentes confirmados, sin Code.
AccountManagerFuture queda excluido por throws fuera de gramática;
AccountManagerCallback se aísla por su referencia no probada, y
Map histórico conserva su cuarentena previa. DeviceFilter falla
bound/parent, y Parcelable.Creator y demás owners anidados/raw no se
reconstruyen. No se amplía el alcance a clases ni se inventa campo.

| API | SHA256 plan4 nuevo | SHA256 candidato4 nuevo | oracle clases, miembros |
|---|---|---|---:|
|27|62bfdebaf86da8f9d03bc5b79435dd9067d2016dd45b39a7340c61229de381f4|d4b4aac43be4c02d3ac539373d4e4215f0791812ba5f1d99e5a6c2391b93f9a3|4201/4201, 59404/59404|
|28|fe23a81ee221dcc6290e6b3f53d5830f03679e0aa6eef03b30c1782d09ed035c|0710ae393fc46ff13d6a3aae378a9a2cdfd1977a28ad47dc971dbf5fd180d987|4330/4330, 61139/61139|

Dos planes, JAR y reportes por API idénticos. Dos entradas por JAR
cambiadas, dos class y dos method Signature. La inversión de la
escritura existente y el verificador independiente nuevo comprueban
inventario ZIP, flags, campos, descriptores, atributos, Code, las
firmas antiguas y ambos owners en cuarentena conservados. Oracle
histórico -audit-exigir: cero descriptor pérdidas/recuperaciones.
Las diferencias conocidas del segundo inventario público anterior
no se dan por resueltas; se conserva el inventario previo.

## Reproducción privada

Preparar un directorio nuevo separado por API. Dentro de cada directorio,
crear los perfiles de tabla usando el script de tools/androidjar indicado.
Todos verifican hashes antes de admitir fuente, incluido el primer perfil
que se verifica al final de la descarga:

| subdir | script | argumentos previos al subdir |
|---|---|---|
|base|descarga-aosp-anterior.sh|API|
|legacy27 (solo27)|descarga-nfc-text-aosp27.sh|27|
|nfc (solo28)|descarga-nfc-aosp28.sh|ninguno|
|text (solo28)|descarga-text-aosp28.sh|ninguno|
|annotations|descarga-annotations-aosp.sh|API|
|viewdebug|descarga-viewdebug-aosp.sh|API|
|dalvik|descarga-dalvik-annotations-aosp.sh|API|
|strings|descarga-strings-aosp.sh|API|
|jdkannotations|descarga-jdk-annotations27-aosp.sh|API|
|keyset|descarga-proyecciones-legadas-aosp.sh|API legacy-keyset|
|backup|descarga-proyecciones-legadas-aosp.sh|API legacy-backup|
|websync|descarga-proyecciones-legadas-aosp.sh|API legacy-websync|
|flaky (solo27)|descarga-proyecciones-legadas-aosp.sh|27 flaky27|

```sh
# a = 27 o 28; P = perfiles exactos; G/X = herramientas locales previas
bash tools/androidjar/signaturemeta/replay_doclava27_28_rounds.sh "$a" "$P" "$G" "$X" NUEVA_SALIDA_PRIVADA
```

La ruta verifica los SHA originales de base, plan y JAR de cada una
de rondas1–3 antes de que ronda4 siquiera se aplique; exige dos
planes/JAR/reportes iguales, pins medidos de ronda4, oráculo y
verificador de metadata. Una salida no comprobada no se publica.

## Compilación estática

31/31 pruebas Python, incluyendo proyección opt-in Android, miembros
no admitidos, owners bound/raw/anidados y cuarentena con línea exacta.
Preflight sin perfil requerido rechaza sin crear la salida.

OpenJDK17.0.12+7, javac -source 8 -target 8 -bootclasspath del JAR.
En ambos niveles, **el JAR ronda3 rechaza los dos testigos buenos**
por ausencia de parámetros de tipo, sin .class. Ronda4 acepta ambos
buenos (2 clases) y rechaza ambos malos por Integer incompatible
con String, sin .class; 12 decisiones en total. Los testigos son
EvaluatorGood/Bad de fixtures/legacy29round2 y ValueCallbackGood/Bad
de fixtures/doclava4. No se ejecutan. WASM APKC de pin nuevo pendiente.
No se cambia catálogo ni se publica ningún SDK.

## Diferencial WASM integrado (medición posterior)

Se amplía la validación de la misma ronda4, no se modifica un JAR.
WASM de APKC Web integrado en 144eb12, SHA256
53b4956c67bd37c7fc4fd286e9454ee048448cce904fe83ebe6cf7a20a655f15.
Harness navegador-sim.js SHA256
1f288edaf9f76276c01676c550920bffbc800cb186ca3784482d2a6bca9b4541,
con wasm_exec.js vecino SHA256
0c949f4996f9a89698e4b5c586de32249c3b69b7baadb64d220073cc04acba14.
Los cuatro JAR (ronda3 y ronda4 de ambos API) se comprueban por SHA antes
de iniciar. Cada compilación WASM usa un filesystem en memoria nuevo;
no se ejecutan clases, aplicaciones ni se contactan servicios.

**Ronda4: 8/8 decisiones y artefactos correctos** entre javac17 y
WASM. Los cuatro positivos (EvaluatorGood/ValueCallbackGood en
27/28) coinciden en todos los descriptores simbólicos observados en
javap, incluidos invokeinterface de sus métodos y checkcast String
de evaluate. Se pasan ambas versiones de .class por la misma
herramienta DEX del WASM y coinciden los bytes (4/4). Ambas etapas
DEX retornaron 0.

| Testigo | SHA256 DEX de javac y WASM (igual en 27 y 28) |
|---|---|
| EvaluatorGood |52ee25fa3a770a40f1ff21b06674e96c44423c82bf6bd1e5c8bff50f454c82db|
| ValueCallbackGood |2401f9be8bc43e18bec600f3931e4009cf445998c526d6c4f7b19b4e5bd86f2f|

Los cuatro negativos (código de salida 1 de ambos compiladores)
muestran diagnóstico explícito de incompatibilidad Integer→String
en javac y de argumento genérico incompatible en APKC. No se emite
.class en ninguna de las dos salidas ni existe clase en el árbol
de filesystem WASM. No basta un error de E/S o excepción de harness.

**Control anterior ronda3:** ambas API carecen de Signature de
TypeEvaluator y ValueCallback. Los cuatro testigos que usan sus
tipos parametrizados se rechazan con javac (tipo sin parámetros).
WASM comparte rechazo de EvaluatorGood en ambos niveles, pero por
retorno Object incompatible con String, no por aridad.
WASM acepta incorrectamente ValueCallbackGood en ambos niveles,
y emite clase. Se conserva ese diferencial de base (2/4 decisiones
iguales, 0/4 coincidencias con diagnóstico de aridad) como
pendiente del compilador frente a clases sin metadata genérica
suficiente, **no** se extrapola al SDK completo ni se inventa
metadata. La corrección de fuente en ronda4 permite los dos tipos
verdaderamente genéricos y verifica sus argumentos de manera focal.
No se pide cambiar la política de compilador sin distinguir
un stub incompleto de una clase auténticamente no genérica.

Resumen crudo de evidencia JSON (12 casos), SHA256
3ddb6aecc58f47b55f6a3299995d7dfbd090d5f3dfe25556f0f2aed18985d067.
Reproducción (R=directorio de los replay27, replay28 de §298):

```sh
python3 tools/androidjar/signaturemeta/verify_doclava_wasm.py \
    WASM_144eb12 SHIM/navegador-sim.js JDK17/bin R NUEVA_SALIDA_PRIVADA
```

El gate exige 8/8 de ronda4, anota explícitamente discrepancias de
ronda3. Se registran diagnósticos y descriptores, sin distribuir
artefactos SDK o DEX.

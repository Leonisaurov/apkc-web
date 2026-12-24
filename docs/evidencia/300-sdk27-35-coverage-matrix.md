# P0 — Matriz de SDK API27–35: declaración, descriptor, flags y Signature

**Auditoría sólo lectura** del árbol Web 1c7eaa9, no SDK distribuido.

**Rectificación posterior:** el denominador de las tablas históricas de
descriptor/flags se derivó del mismo parser Go que alimenta el escritor
del JAR y por ello comparte sus omisiones y descriptores inválidos.
La [auditoría independiente 27–30](sdk27-30-independent-lexical-throws.md)
identifica 22/22/47/48 miembros legítimos ausentes respectivamente,
además de 16 valores constantes String perdidos en cada nivel y el
atributo Exceptions ausente sistemáticamente. Las siguientes tablas
conservan la medición histórica, no acreditan cobertura completa.
Se usan los cuatro candidatos privados exactos recuperados en
§296–298 (27/28 ronda4, 29/30 ronda3); los cinco candidatos privados
modernos siguen sin materializar, con hashes históricos fijados
en §299. Google Android34 SHA
6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad
es sólo referencia independiente, **no** candidato APKC, no se
mezcla ni copia al SDK. No se afirma cobertura Android 31–35 propia.
No se descarga SDK binario ni módulos de implementación en este lote.

## Fuentes y metodología

Fuentes públicas exactas: current.txt de API27–30 combinado histórico
(§280/281), core/api/current.txt de frameworks/base API31–35, libcore
31–35 (§299) y pequeños inventarios públicos bluetooth-current.txt
de packages/modules/Bluetooth para 33–35. Sus SHA son los manifiestos
aosp/API.sha256 del propio árbol y tags históricos de §299 y 280/281.
Cada fuente nueva 31–35 de framework y 33–35 Bluetooth coincide con
hash exacto (no snapshot reciente). Bluetooth 27–32 está en la fuente
framework; en 33–35 es modular: no se declara ausente por buscar
exclusivamente en framework. Otros módulos no materializados quedan
fuera del denominador; este no es inventario integral de SDK moderno.

Pequeña prueba Go opt-in `TestDumpSourceInventory` usa el modelo
`leeAPI` y filtro público/protegido de `leeFirmasOracle` para emitir
Clase, Method/Field, descriptor borrado y flags interpretados
(sin escritor de JAR). Se deduplican miembros por kind/name/descriptor
como el auditor existente; variantes incompatibles de flags se
registran como ambiguas. El contador method incluye constructores.

Se descubrió que parsear una fuente moderna framework aislada
produce tipos simples sin resolver como LString; al faltar el
libcore del mismo nivel. No se presenta esa medición preliminar
como falta real de referencia. Se concatena exactamente libcore,
framework y Bluetooth del mismo API (más newline entre componentes)
antes del parser. Se atribuye cada owner de nuevo a su componente
a partir de la primera proyección, y se exige igualdad de inventario
de owners sin duplicados. Ningún nombre se normaliza por conjetura.
Las cinco concatenaciones y manifiestos se reprodujeron byte a byte.
Todas las métricas Class/Method/Field combinadas de los cinco JAR
medidos coinciden con el auditor anterior en clases/miembros totales
y presentes; no se confunde cobertura con line count textual.

La comparación binaria examina flags de clase y InnerClasses para
anidados, método/campo públicos y protegidos, ignorando bits de
implementación synthetic/bridge y ACC_SUPER. Ausencia de metadata
InnerClasses o flags ambiguos queda sin medir. Se cuentan flags
**raw interpretados** y por separado diferencia únicamente ACC_NATIVE
(stub de compilación, no evidencia de runtime). La Signature fuente
se compara únicamente mediante extractor estricto en su alcance:
Doclava27/28 proyección conservadora de interfaces, 29/30 exclusión
exacta del constructor con T no declarado, 31–35 componentes
incompletos con issues. Un campo con atributo Signature observable
no implica que se conozca la Signature que se esperaba: extractor
no modela campos genéricos. No se promueve ningún candidato.

## Tabla general de cobertura declarativa

| API | Clases fuente | Métodos (incl. ctor) | Campos | Comprobación privada |
|---|---:|---:|---:|---|
|27|4201|38137|21267|4201/4201, 38137/38137, 21267/21267|
|28|4330|38772|22367|4330/4330, 38772/38772, 22367/22367|
|29|4526|40370|23368|4526/4526, 40370/40370, 23368/23368|
|30|4742|41968|25116|4742/4742, 41968/41968, 25116/25116|
|31|4567|40464|23185|sin JAR candidato, no medida|
|32|4573|40491|23238|sin JAR candidato, no medida|
|33|4713|41951|24341|sin JAR candidato, no medida|
|34|4937|44455|25887|sin JAR candidato, no medida|
|35|4938|44466|25884|sin JAR candidato, no medida|

Google API34 de **referencia**, alcance de tres componentes fuente
combinados: clases 4828/4937, métodos 43184/44455, campos 25250/25887.
No se declara incompatibilidad del APKC ni se toma esta referencia como
el denominador de todos los módulos. Las diferencias fuente/ref se
mantienen en cuarentena por posible diferencia de inventarios, forma
de stub o parser: no se inventan descriptores ausentes.

En los nueve niveles se declaran 28 owners esenciales medidos
de familias Activity/Dialog/Context/Intent, ClipData, ContentResolver,
PackageManager/ApplicationInfo/PackageInfo, Resources, Paint/Canvas,
Drawable/View/ViewGroup, EditText/TextView/Button/ListView/Layouts,
Bundle/Handler/Uri/BluetoothAdapter/WebView. Los cuatro candidatos
privados contienen todos los descriptores de ese inventario Go, pero
no todos los descriptores legítimos de la fuente: la rectificación
posterior encuentra diferencias en Context/View/LayoutParams en
29/30. En referencia
API34 concatenada, BluetoothAdapter (42 métodos, 28 campos),
Paint.Style (3 campos), ClipData y EditText no tienen faltantes
de descriptores declarados en su fuente; Activity10, Context6,
Intent13, PackageInfo2, PackageManager11, Resources1, Canvas3,
Paint4, View23, TextView8 diferencias permanecen registradas
como auditoría parcial, no parche automático.

## Flags y Signature

| API / rol | clase igual / diferencia | método igual / sólo native / otro | campo igual / diferencia |
|---|---:|---:|---:|
|27 privado|4186 / 15|10226 / 27911 / 0|21267 / 0|
|28 privado|4316 / 14|10118 / 28654 / 0|22367 / 0|
|29 privado|4526 / 0|6763 / 30009 / 3598|23368 / 0|
|30 privado|4742 / 0|7003 / 31306 / 3659|25116 / 0|
|34 ref|4725 / 103|37958 / 1198 / 4028|25249 / 1|

No hay método/campo de flags ambiguos medidos en esos niveles.
El escritor classfile.go documenta concretamente ACC_NATIVE para
método concreto sin Code (líneas 194–206), por eso no significa
decenas de miles de métodos de runtime ausentes. Las 15/14
diferencias de clase privada27/28 son las mejoras de anotación
ya respaldadas por fuentes Java (§661–664): SuppressLint, TargetApi,
FlakyTest sólo27, cuatro ViewDebug anidadas, dos TestTarget y seis
anotaciones Java estándar; el lector Doclava las describe como
clases abstractas y el candidato restituye annotation+interface.
Las 3598/3659 diferencias restantes privadas29/30 son en su totalidad
ACC_ABSTRACT añadido sobre interfaces (3592/3653 públicos y 6
varargs respectivamente), no sobre clases concretas: Metalava
omite modificador abstract implícito en interfaz, el modelo
de flags los devuelve raw. No se declaran regresiones de flags
automáticamente. No se cambia ninguna de ellas en este lote.

| API | strict class records / method records | exact class / method | add class / method |
|---|---:|---:|---:|
|27|27 / 62|27 / 62|0 / 0|
|28|27 / 62|27 / 62|0 / 0|
|29|448 / 2882|40 / 254|272 / 2607|
|30|466 / 3055|40 / 255|282 / 2779|
|31|397 / 3065, 35 issues|sin candidato|sin candidato|
|32|397 / 3065, 35 issues|sin candidato|sin candidato|
|33|399 / 3296, 45 issues|sin candidato|sin candidato|
|34|414 / 3774, 50 issues|ref 349 / 3072|ref 0 / 0|
|35|414 / 3779, 50 issues|sin candidato|sin candidato|

Las cantidades add son metadatos candidatos, **no** owners
admisibles sin cierre de dependencias. Restan 136/144 class
hierarchy-mismatch y 19 conflictos de método en 29/30. Extractor
27/28 sólo proyección Doclava; 31–35 issues como tipos de red
y WiFi de componentes ajenos al alcance. Atributos Signature
observados entre descriptores coincidentes privados27–30:
clase 28/28/40/40, método 98/101/275/276, campo 0/0/0/0;
esperado campo no medido. Referencia34 atributo observado
clase409, método3586, campo890. No se afirma paridad genérica.

## P0 concreto: familia general enum → Collection/Stream → API instance-owner

Descriptor presente no basta. Fuentes exactas API27–35 declaran
las tres firmas PackageManager getInstalledApplications(int),
getInstalledPackages(int) y queryIntentActivities(Intent,int)
con retorno List<ApplicationInfo>, List<PackageInfo> y List<ResolveInfo>.
Todos sus descriptores borrados están presentes en privados27–30,
pero todos carecen de Signature de método y java/util/List carece
de class Signature. Fuente y referencia binaria **de API34** exactas
corroboran los tres métodos y List<E> (no se extrapola la referencia
como prueba binaria del 29/30). El extractor de 29/30 ofrece las
tres adiciones pero PackageManager carece de class Signature
candidata (owner no genérico). El grafo cerrado de ambos 29/30
rechaza la clase List por dependencia Collection → Stream →
Collector → Collector.Characteristics (hierarchy-mismatch).
En 29/30 Collector.Characteristics y Paint.Style están en inventario,
pero super java/lang/Object, sólo ctor ficticio ()V, sin values/valueOf.
Fuente explícita enum y extractor prueban super java/lang/Enum;
referencia34 exacta tiene Enum<Self> y métodos intrínsecos.
27/28 ya contienen padre Enum y values/valueOf, pero Enum sigue raw.

Por tanto el siguiente parche independiente no es meter tres
trucos para APKShare:

1. Verificar archivos Java históricos exactos de los enums
   (commit/tag y SHA fuente, manifest/license) y ampliar **sólo**
   el contrato general de `pruebaEnumSimple`/enum_shape.go
   de §272–273 al nivel 29/30. Collector.Characteristics se
   estudia primero como raíz de mayor cierre, no por aplicación.
   Exigir owner anidado, constantes, interfaces ordenadas,
   constructor implícito sin argumentos/cuerpo antes de regenerar
   forma Enum/Signature/values/valueOf. Paint.Style puede tener
   constructor con argumentos explícitos y requiere otra prueba:
   no se aplica piloto simple de forma indiscriminada.
2. Baseline exacto por API, proyección exclusiva de clases con
   fuente corroborada, prueba de forma binaria e inversión
   de atributos/descriptores/ZIP, replays y oracle sin pérdidas.
   El caso F-bound de Enum debe atravesar compilador WASM exacto;
   no se promueve metadata acotada/unbound a ciegas.
3. Recalcular cierre List/Collection/Stream/Collector con reglas
   existentes, no cortar dependencias ni inventar padres raw
   Doclava. Medir positivos/negativos de List<E>, enum y streams
   con javac y WASM antes de aceptar.
4. Sólo después abrir contrato general de owners Android no
   genéricos para métodos de instancia: prueba fuente/owner,
   flags, descriptor exacto, Signature sin conflicto, todos
   prerequisitos genéricos igual/admitidos, grafo y replay.
   Así los retornos List<T> de PackageManager y demás APIs
   de colecciones se resuelven sin caso especial. Si no hay
   referencia/jerarquía demostrada del nivel, se mantiene bloqueo.

No se presenta un parche de metadata ya probado; en este lote
se entrega auditoría y testigos reproducibles, sin tocar las
clases o activar SDK. Falta prueba fuente Java de constructor de
cada enum y soporte WASM exacto; no se finge compatibilidad.

## Testigos javac y reproducción

OpenJDK17.0.12+7 -source 8 -target 8 -bootclasspath del
candidato privado exacto del nivel (o referencia34 identificada),
testigos en fixtures/sdkcoverage. 17 grupos dirigidos:

| JAR | CoreDescriptorGood | PackageListsGood + ListShapeGood | EnumContractsGood |
|---|---|---|---|
|27 privado|acepta, 1 clase|rechaza, 4 diagnósticos, 0 clases|rechaza, Enum raw, 0 clases|
|28 privado|acepta, 1 clase|rechaza, 4 diagnósticos, 0 clases|rechaza, Enum raw, 0 clases|
|29 privado|acepta, 1 clase|rechaza, 4 diagnósticos, 0 clases|rechaza, Enum raw + 3 métodos implícitos ausentes, 0 clases|
|30 privado|acepta, 1 clase|rechaza, 4 diagnósticos, 0 clases|rechaza, Enum raw + 3 métodos implícitos ausentes, 0 clases|
|34 referencia|acepta, 1 clase|acepta, 2 clases|acepta, 1 clase|

CoreDescriptorGood compila BluetoothAdapter.getDefaultAdapter,
Paint.Style.STROKE, Intent.setType, PackageManager.getPackageInfo
y EditText.getText. Los grupos genéricos privados rechazan
List<ApplicationInfo> por tipo sin parámetros y los otros 3
retornos Object incompatibles con ApplicationInfo/PackageInfo/
ResolveInfo; son positivos fuente válidos, no negativos intencionados.
Los enums 27/28 rechazan Enum<?> por tipo sin parámetros, 29/30
también Paint.Style.values/valueOf y Collector.Characteristics.values
por símbolos inexistentes. Referencia34 rechaza PackageListsBad
(ApplicationInfo no convertido a ResolveInfo) y EnumContractsBad
(Style no convertido a Characteristics), ambos explícitos sin clases.
Esto demuestra las carencias sin ejecutar código y sin presentar
Google34 como candidato APKC. No se probó javac de privados31–35
ni WASM en este lote.

Para reproducir cada grupo usar directorio de salida nuevo,
J=javac17, B=JAR del nivel y F=tools/androidjar/signaturemeta/fixtures/sdkcoverage:

```sh
"$J" -source 8 -target 8 -bootclasspath "$B" -d NEW_CORE "$F/CoreDescriptorGood/CoreDescriptorGood.java"
"$J" -source 8 -target 8 -bootclasspath "$B" -d NEW_GENERIC "$F/PackageListsGood/PackageListsGood.java" "$F/ListShapeGood/ListShapeGood.java"
"$J" -source 8 -target 8 -bootclasspath "$B" -d NEW_ENUM "$F/EnumContractsGood/EnumContractsGood.java"
```

Repetir negativos con referencia34, un directorio por fichero;
comprobar diagnósticos y ausencia de .class, no sólo exit status.
No se ejecuta aplicación, acceso a paquete, Bluetooth, archivo
ni compartir Intent; sólo se compilan métodos de testigo.

Script Go opt-in + Python:
preparar directorios API/current.txt, libcore-current.txt y
bluetooth-current.txt de las fuentes históricas verificadas
por nivel (los tags de §299, framework core/api/current.txt;
Bluetooth packages/modules/Bluetooth/framework/api/current.txt).
Para 27–30 referencia fuente combinada ya fijada.

```sh
python3 tools/androidjar/signaturemeta/prepare_sdk_coverage_inputs.py SOURCE_ROOT NEW_INPUT_DIR
GOMAXPROCS=2 go -C tools/androidjar test -buildvcs=false -p 1 -c -o /PRIVATE/dump.test .
APKC_SOURCE_AUDIT_INPUT=NEW_INPUT_DIR/source-pins.json APKC_SOURCE_AUDIT_OUTPUT=/PRIVATE/source-inventory.json /PRIVATE/dump.test -test.run '^(TestDumpSourceInventory|TestInventoryForAuditSeparatesFieldsMethods)$'
APKC_SOURCE_AUDIT_INPUT=NEW_INPUT_DIR/combined-source-pins.json APKC_SOURCE_AUDIT_OUTPUT=/PRIVATE/combined-inventory.json /PRIVATE/dump.test -test.run '^TestDumpSourceInventory$'
python3 tools/androidjar/signaturemeta/audit_sdk_coverage_matrix.py \
    NEW_INPUT_DIR/source-pins.json /PRIVATE/source-inventory.json \
    NEW_INPUT_DIR/combined-source-pins.json /PRIVATE/combined-inventory.json \
    GENERATOR EXTRACTOR OFFICIAL34 NEW_REPORT_DIR \
    --candidate 27=/PRIVATE/sdk27.jar --candidate 28=/PRIVATE/sdk28.jar \
    --candidate 29=/PRIVATE/sdk29.jar --candidate 30=/PRIVATE/sdk30.jar
```

Se exige pin binario exacto de toolkit §296 (sólo se recompiló
el test read-only, no el producto): generador SHA
5da9a666001bb29e34b83bab0adb9bb78b0e919e46c8c76e86634ab7136d3199,
extractor cfb79f7bd947da4cfdc1139312f52613a5498dcf525448256e2c2c93d93e787d.
Dump test bin SHA
387a9d9c069d9275cfb17426d6dfdd7a2a84c704c2657f98e568057b17ccb82a,
ambas pruebas dirigidas PASS, inventarios SHA
465a32d76bf713f00ea8fbaa14bd585c33f62a8f2ba07f0341415c5bf73bbf23
y 12b0face3ed62180c66c47bde0599fd794bef60b411429eefd3a709838811fe3.
El informe final observado SHA
c065448e9a0c1aee3e2c67dfb680638ea265b5a903886621f4ca395b0d88a59c.
39/39 pruebas Python PASS. Se guardan sólo código y diagnóstico,
no binarios ni fuentes AOSP descargadas.

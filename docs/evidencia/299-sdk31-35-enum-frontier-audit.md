# API31–35: auditoría de frontera Enum/F-bound desde fuente auténtica

**Sólo lectura, sin promoción de metadata.** Árbol base 45829f7f50938e4431cd66c7b92f440f0394f594.
Los JAR privados finales históricamente medidos y sus perfiles completos
no están disponibles en esta recuperación local. No se reemplazan por
android.jar de Google ni por JAR de otro nivel. Se preserva la identidad
exacta de cada baseline, necesario para una futura auditoría residual:

| API | Último baseline SHA256 histórico (no regenerado) |
|---|---|
|31 (utility §295)|954be524373c2f865b6df2a90c3416e93735c0b4498631cc70587b8cd00199e7|
|32 (utility §295)|954d49faf43f8ea63dd5f1857d4d0d5dc427d03ea70ec70a37613277c7c1a02f|
|33 (ronda8 §294, utility no elegible)|6f59da59cb68a8cb9570dde92e0c692850be99b2a1d838c405c789cfb99a522f|
|34 (Arrays §288)|433d922a983f0d5b3ab400393ce0da6346e46c6db4b2baa92a90dca2154c7762|
|35 (Arrays §288)|ca9ce4a4f6be4badd051033ed30d88e49d65e61393c4f4f4137f7c3f62695873|

La ronda8 de 31–33 documentó cero raíces residuales elegibles y la
propagación de bloqueos por enums. Antes de ampliar la gramática de
clases o construir firmas F-bound, se mide la **misma familia
automáticamente** en cinco inventarios públicos libcore, fuente exacta
de los perfiles anteriores. Descarga únicamente api/current.txt
de Gitiles AOSP, con su digest histórico. Cada nivel se comprueba
separadamente aunque coincidan bytes; no compartimos JARs.

| API | Tag | SHA256 libcore-current.txt |
|---|---|---|
|31|android-12.0.0_r1|f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af|
|32|android-12.1.0_r1|f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af|
|33|android-13.0.0_r1|485d70679c9da7d5d25c1181fabbbbd45c699e0bdadc24d9936eb9dc20f9a18e|
|34|android-14.0.0_r75|2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171|
|35|android-15.0.0_r1|2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171|

Extractor reutilizado SHA
cfb79f7bd947da4cfdc1139312f52613a5498dcf525448256e2c2c93d93e787d.
Ningún Go build. Los cinco hashes de fuente exigidos coinciden,
sin problemas del extractor. Se detectan todos los owners cuya
declaración explícita enum y supertipo JVM son `java/lang/Enum`,
sin lista manual. Se calcula cierre inverso por referencias de
clase, método y enclosing, tolerando ciclos.

| API | Class Signature candidatas | Method Signature candidatas | Enums explícitos |
|---|---:|---:|---:|
|31|255|1879|49|
|32|255|1879|49|
|33|257|1979|50|
|34|271|2273|53|
|35|271|2273|53|

49 enums comunes tienen super, interfaces ordenadas y Signature de
fuente idénticos en los cinco niveles. Esto no significa que sean
válidos sobre nuestros JAR privados ni autoriza mutarlos. El alcance
potencial de dependencias (owners fuente, sobreaproximación por refs
y ciclos, **no** cantidad de owners residuales desbloqueados) muestra
el siguiente orden:

| raíz | 31/32 | 33 | 34/35 |
|---|---:|---:|---:|
|Collector.Characteristics|210|464|490|
|TimeUnit|35|36|36|
|ResolverStyle|22|22|22|

El ranking de potencial no prueba elegibilidad. Por ejemplo
Collector.Characteristics tiene un único owner fuente directo y
el cierre puede recorrer ciclos de utilidades genéricas. El próximo
frente necesita recuperar baselines privados, verificar enums e
interfaces contra la fuente exacta y comprobar soporte recursivo
F-bound y límites de clase/interfaz del compilador WASM con testigos.
No se fabrica Signature, no se quita cuarentena.

## Referencia binaria independiente (sólo API34)

Google Android34 local de §288, SHA256
6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad.
Sin extracción/distribución de clases de Google. Se contrasta
super, **orden** de interfaces y Signature de los 53 enums fuente
API34: 51 coinciden exactamente, 1 forma difiere y 1 referencia falta.
`java/lang/Enum` tiene la misma Signature F-bound fuente y referencia:
`<E:Ljava/lang/Enum<TE;>;>Ljava/lang/Object;Ljava/lang/Comparable<TE;>;Ljava/io/Serializable;`.
Los cinco candidatos genéricos de método de owners Enum/enum tienen
descriptor y Signature exactos conforme al binario de referencia.

- LinkOption: fuente CopyOption, OpenOption; referencia invierte
  orden. No se reordena ni normaliza ese conflicto, aunque las dos
  interfaces sean visibles para javac.
- DrbgParameters.Capability: fuente enum explícito (Android14
  línea 7999), pero la referencia no tiene esa clase ni su owner.
  No se agrega un descriptor basado sólo en inventario fuente para
  esconder la ausencia. En API35 sólo se registra fuente, no se
  afirma referencia equivalente.

## Control javac17, sin ejecución

OpenJDK17.0.12+7, -source 8 -target 8 -bootclasspath del android.jar
oficial API34 fijado arriba (no Java SE anfitrión como oracle de
presencia Android). Fixtures/modernenum:
EnumSelfGood (preserva tipo recursivo de TimeUnit y
Collector.Characteristics), EnumSetGood, LinkOptionGood producen
3 clases. EnumSelfBad (inferencia F-bound con enums incompatibles),
EnumSetBad (String fuera de bound) y MissingCapabilityBad (tipo
ausente) rechazan con diagnósticos específicos, 0 clases. 6/6
comprobaciones estáticas. El control LinkOptionGood sólo prueba
asignación a las dos interfaces, no el orden. No se ejecuta nada.
No se declara cobertura WASM de estos límites ni se promueve
metadata.

35/35 pruebas Python (cierre sobre ciclos, refs de métodos,
exigencia explícita de enum y no errores fuente, digest incorrecto
rechazado, referencia ausente/orden divergente distinguidos).

## Reproducción privada de auditoría

Preparar S/API/libcore-current.txt, los cinco tags exactos mediante
Gitiles `platform/libcore/+/refs/tags/TAG/api/current.txt?format=TEXT`
(decodificar Base64 y comprobar SHA de tabla).
X es el extractor previo, O android.jar oficial34 exacto:

```sh
python3 tools/androidjar/signaturemeta/audit_modern_enum_frontier.py "$S" "$X" "$O" > frontier.json
```

Opcional `--baseline 31=/path/private.jar` y similares sólo para los
candidatos privados SHA exactos de tabla. Con ellos el informe
incluye el residual real usando el contrato explain/graph
existente. En esta medición los cinco se marcan unavailable,
residualExact está vacío: no se extrapolan del JAR oficial.
El script no contiene ruta para escribir o aplicar JAR alguno.

Dos informes completos repetidos resultan byte-idénticos (cmp), SHA256
d1e66f0cf1096b5fbfb7eb80dcded74483b1af9d30a4c17353eb070cdf208f05.
Los cinco métodos genéricos de la comparación API34 son compareTo,
getDeclaringClass, valueOf, adjustInto y addTo (con sus owners y
descriptores detallados en JSON). Sólo se respalda código y evidencia,
no JAR ni fuente descargada.

# §304 — proyección privada de enums con argumento int API29/30

Base exacta de código: 3b41325d853a961f2c8b497911f097d612f69afd.
Continuación de §301–303, sin cambiar el generador Go ni el catálogo,
sin publicar ni distribuir JAR/classfiles/DEX. Se aplica sobre ambos
candidatos de enum simple, después de comprobar también el JAR viejo
round3 y las fuentes API/Java fijadas.

## Contrato de proyección, no ejecución de implementación

La clasificación recorre todas las declaraciones enum públicas
en las fuentes Java exactas fijadas por §301. Se admite solamente
una declaración anidada directa pública, sin interfaces, con constantes
de un argumento int literal decimal canónico no negativo y sin cuerpos
individuales. El constructor privado o implícitamente privado debe tener
un único parámetro int y **exactamente** una asignación al miembro
package-private final int. El resto de la declaración debe ser
exactamente ese almacenamiento. Identificadores se derivan del texto;
no hay una lista de nombres de enum en el transformador.
Se rechazan overloads, campos extra, métodos extra, cuerpos distintos,
interfaces, múltiples argumentos, literales fuera de forma, y
modificadores no probados. El texto API público debe contener
exclusivamente los enum_constant correspondientes.

La cohorte histórica medida son las cuatro declaraciones anidadas
directas públicas de Paint: Align, Cap, Join y Style. Los tokens
de cada una son idénticos en API29, API30 y la referencia fuente 34
(las tres revisiones exactas de §301). Se compilan las declaraciones
extraídas conservando tokens con javac 17.0.12 --release 8 dentro de
un owner mínimo con nombre/paquete originales. Las clases derivadas
son idénticas byte por byte entre los tres niveles por enum: son la
forma Java real, **no una compilación del framework Paint completo**.

| Forma | Constructor privado | Signature | Almacenamiento package-private |
|---|---|---|---|
| javac de declaración histórica real | (String,int,int)V | (I)V | final int, flags 0x10 |
| referencia Android SDK34 compilable | (String,int)V | ()V | omitido |
| candidato compile-only 29/30 | (String,int)V | ()V | omitido |

En las tres formas, padre Enum<Self>, clase flags 0x4031,
InnerClasses flags 0x4019, mismas constantes públicas estáticas finales
0x4019, mismos métodos públicos estáticos values/valueOf 0x9;
sin interfaces extra. Se conserva la normalización de **stub público
compilable**, no se pretende preservar constructor interno de runtime.
Los métodos emitidos son inertes (aconst_null; athrow), no se emula
inicialización de enum ni campo privado/package-private. Las fuentes
Java históricas y la referencia oficial permanecen externas, fijadas por
digest; no se incorpora contenido del SDK Google al repositorio.

## Delta exacto y replay determinista

Se reutiliza la transformación de §302 sólo después de probar la forma
nueva; las declaraciones candidatas y su outer deben ser idénticas a
las viejas en su predecesor simple. No se toca Enum/Comparable otra vez.
Las únicas cinco entradas modificadas por nivel son Paint.class y sus
cuatro enum .class. Se verifican todos los InnerClasses del JAR
referentes a la cohorte: sólo cada hijo y su outer declaran una fila
cada uno, el cambio es 0x4009→0x4019; invertir las cuatro banderas del
outer recupera exactamente sus bytes previos. Las demás entradas ZIP
se mantienen idénticas.

| API | Plan SHA-256 | Candidato privado SHA-256 |
|---|---|---|
|29|896b6f3a3779e005865b62a7493e2445f6ddf08933812122737e54f2779a3aff|c5d2c1bee2f54441a2eb16b092d4cbf7a9f2f47032bc9370066e7cace3a07dc1|
|30|8720b5cbef23aabab44167ef11759b92e446400ca9b32c996f3fe2ffece000ef|6ed145f2abc16c7f002e1a99f5a2c3dea658c72dd21f346723cb680e6d112d70|

Replays byte-idénticos ambos. Verificadores independientes:
29 `3379f5f48c6f3d0f4c13587503388ad178f1e5f7f2bcd66561e9d316940f8fe1`,
30 `b4a2b5a58e53864106c6be9ded267677d7f74f13a4d6dd07120c2f5210f73bee`.
Coinciden exactamente con la forma normalizada de referencia 34,
excluyendo dos métodos privados de implementación ($values, <clinit>).
Los campos existentes se conservan, los constructores públicos
artificiales ()V se eliminan y los nuevos son privados.

## Oráculo javac externo real

JavaCompiler API del JDK17.0.12, source/target 8, bootclasspath exacto;
20/20 decisiones observadas. Prueba positiva usa values/valueOf de
los cuatro enums, Enum<Style>→Comparable<Style>, compareTo,
cast desde Object a Style y setters Paint.setStyle/setStrokeCap/
setStrokeJoin/setTextAlign con constantes. Antes (candidatos simples)
falla en ambos niveles, cero clases. Después ambos y el SDK34
oficial pasan, cada uno una clase **idéntica byte por byte**:
`e6e171b9f34c2327988ceebc9e1fa454c2640a94fba8039d2ce015ff8827687d`.
Javap comprueba los intrínsecos de cada enum, invokeinterface
Comparable.compareTo(Object), invoke-virtual del Enum concreto
compareTo(Enum), checkcast Paint.Style y descriptores de los cuatro setters.

Cinco negativos por cada candidato y referencia (15/15): constructor,
cast cruzado de enum, acceso del almacenamiento no público, cota
Enum<Paint>, compareTo del otro enum. Todos dan cero clases y el
mismo código de diagnóstico javac correspondiente en cada nivel.
Resumen del oráculo:
`ca2548ef4e8e39197a69122ea208ecd38ccd37df83d309f37646e9496f73191c`.
13 pruebas nuevas del guard, suite Python completa 63/63.

## Reproducción (sólo entradas y salida privadas)

```sh
cd tools/androidjar/signaturemeta
python3 -m unittest discover -p 'test_*.py'
./replay_argumented_enum29_30.sh API JAVA_ROOT SOURCE_ROOT REPORT_ROOT ROUND3_JAR SIMPLE_JAR GOOGLE34_JAR JAVAC NEW_DIR
python3 verify_argumented_enum_javac.py JDK_BIN SIMPLE29 SIMPLE30 CANDIDATE29 CANDIDATE30 GOOGLE34 NEW_RESULT_DIR
```

Los scripts no descargan ni publican, requieren nuevos destinos y
verifican entradas y digest de plan antes de aplicar. La prueba de
fuente no establece normalización general para cualquier constructor
explícito, ni enums con cuerpos o interfaces, ni ejecución runtime.
**Actualización §305:** el compilador propio WASM926906a ya se midió
con ambos candidatos. Los positivos tienen 22 refs DEX simbólicas
iguales a javac y D8, y las 53 filas de instrucciones propias iguales;
el DEX completo difiere en posiciones de fuente observadas. Hay dos
falsas aceptaciones de cast entre enums finales incompatibles (29/30),
no se declara conformidad completa. El campo interno directo se
rechaza por ausencia real, los constructores, cotas y compareTo
incorrectos se rechazan con diagnósticos específicos. Ver
[§305](305-sdk29-30-argumented-enum-wasm.md) para evidencia y límites.
Se mantiene privada la cohorte, sigue abierta la corrección de cast,
el bridge oficial §303, Collection/Stream/List y catálogos.

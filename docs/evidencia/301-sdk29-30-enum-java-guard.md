# P0 — Prueba Java del enum simple y del enum con constructor

**Auditoría sólo lectura** en Web1c7eaa9. No se modifica el generador,
compiler, catálogo ni SDK. Se continúa el bloqueo global §300
(List → Collection → Stream → Collector → Collector.Characteristics).
Se prueba la forma de Java histórica antes de autorizar un cambio
genérico, no se añaden métodos por conveniencia de APKShare.

## Procedencia exacta y alcance

Se resolvió cada tag oficial en Gitiles al commit exacto y de ese
commit se leyó el archivo Java y se fijó su SHA. Sólo seis archivos de
fuente (no SDK binarios). El inventario público current.txt de 29/30
y framework/libcore de 34 ya coincide con sus manifiestos exactos
§280/299/300. Se reutilizan informes del extractor fijado §300,
comprobando su SHA, y candidatos privados 29/30 ronda3 y referencia
Google34 exacta (misma SHA de §288). No se confunde referencia34 con
un JAR oficial 29/30 ni con el SDK propio.

| API/tag | Collector.java libcore commit / SHA |
|---|---|
|29/android-10.0.0_r1|2b72e0b8486db652721095e55f1f068b41989ce0 / 2cfa35bea68423c6f7cf383f18f8600d19e2094c7551981281957a245ff2e420|
|30/android-11.0.0_r1|fe163dc550e4182ab9785a48afda9e1bac98f6f0 / 2cfa35bea68423c6f7cf383f18f8600d19e2094c7551981281957a245ff2e420|
|34/android-14.0.0_r75|1427ca186dbe7baf8b75cff1d40a19491b69ecc3 / 2c40775adef5c2a04bd0b8c319cd25579743a9bf0aea4cbb964225978edd362c|

Ruta `ojluni/src/main/java/java/util/stream/Collector.java`.
34 coincide también con el manifiesto del piloto §272.
Fuente libcore GPLv2 con excepción Classpath, aviso upstream
NOTICE-libcore/NOTICE-ojluni; no se copia implementación ni se
distribuyen estos archivos. Una futura generación verifica fuente
y atribución original completas en manifiesto antes de aplicar.

| API/tag | Paint.java frameworks/base commit / SHA |
|---|---|
|29/android-10.0.0_r1|57bb140be9e48cf08acba131f7463e461777bb8e / 155a0cb182f1054acb87bf55ffd36adc1bd83a3affbb9d85d859faf41b2fd8fd|
|30/android-11.0.0_r1|34a1b9c951c38537ab96b69bc308f6e0884823f5 / 54fcf61ed94b510ac640c59d4e92b5fc93a84d913e74299fa78a8d3f1cb366f9|
|34/android-14.0.0_r75|e0bc3c7701a52f8c9bdf67adb7353312c48e5aff / af6c0f43545b29e26fa8bbd83b98806b10c08daba7a6737f37e5c94f326029f5|

Ruta `graphics/java/android/graphics/Paint.java`, Apache-2.0,
NOTICE-frameworks-base. Sólo análisis de declaraciones.

El nuevo auditor no lista Style o Characteristics como excepción:
de los archivos Java completos fijados, descubre **todos** los
enums públicos anidados directos del extractor con el mismo paquete
y owner, exige identidad/nesting, enum explícito, lista de constantes
exacta entre Java, inventario público y JAR, jerarquía
y Signature de fuente. Deliberadamente no admite niveles anidados
más complejos, interfaces sin prueba ordenada ni lexical escapes/text
blocks. Tokens de comentarios y literales no se confunden con
declaraciones. Un constructor no demostrado se pone en cuarentena,
no se interpreta código de sus cuerpos ni se ejecuta.

## 15 comprobaciones de forma fuente/binario

Cada nivel coincide en exactamente cinco owners:
- Collector.Characteristics: tres constantes simples, sin constructor
  explícito, argumentos ni cuerpos de constante (una raíz simple).
- Paint.Align, Cap, Join y Style: tres constantes por enum con
  argumentos literales int (0,1,2), un constructor explícito con
  parámetro int, sin cuerpos de constante (cuatro raíces argumentadas).

Las constantes del archivo Java conservan su orden real. El
inventario de firma puede ordenarlas alfabéticamente (p. ej. Paint.Style
tiene orden Java FILL, STROKE, FILL_AND_STROKE; current.txt las ordena
FILL, FILL_AND_STROKE, STROKE). Se comprueba identidad/set de constantes
para un stub de compilación; no se afirma ordinal ni comportamiento
runtime a partir de ese orden.

Privados **29 y 30**, cinco clases por nivel:
super java/lang/Object cuando la fuente dice Enum,
sin class Signature, flags clase 0x4021 e InnerClasses 0x4009,
sólo constructor público ()V artificial, values/valueOf ausentes.
Campos public/static/final/enum coinciden con el set de fuente.
La nueva guarda read-only identifica exactamente las cinco formas
erróneas por nivel; la única forma simple apta para seguir demostrando
la transacción es Collector.Characteristics en cada API.
Las cuatro Paint argumentadas quedan en cuarentena separada.

**Referencia 34:** las cinco clases declaran super java/lang/Enum,
Signature `Ljava/lang/Enum<Lowner;>;`, flags 0x4031 e InnerClasses
0x4019 y métodos públicos estáticos values()/valueOf(String)
con descriptores de su owner. Pero incluso en Paint, cuyo Java
histórico demuestra constructor int, el stub de Google contiene
constructor privado (Ljava/lang/String;I)V y Signature ()V.
Esto es normalización de un stub, no el descriptor de la
implementación Java argumentada. **No** se traslada la forma privada
Google34 a la implementación o a otro API sin contrato declarado.

En el mismo nivel34, el esquema de constructor Java esperado
por fuente para Paint (String,int,int)V es diferente del stub
filtrado de Google; fuente y referencia sí concuerdan en el
contrato público de Enum<Self>, constantes y valores intrínsecos.

## Testigos javac — semántica Java, no presencia Android

OpenJDK 17.0.12+7, -source 8 -target 8 sobre clases Java sintéticas
independientes, sin reutilizar implementación AOSP.
`fixtures/enumconstructor/EnumShapes` compila y produce tres clases
(incluidas dos enums anidadas). `javap`/parser binario confirma:

| Forma | super / Signature | ctor privado / Signature | values/valueOf |
|---|---|---|---|
|Simple sin constructor|Enum / Enum<Simple>|(Ljava/lang/String;I)V / ()V|public static|
|Argumented int|Enum / Enum<Argumented>|(Ljava/lang/String;II)V / (I)V|public static|

Ambos flags de clase enum/final/super, clase anidada no pública en
este testigo; no se copia su código. El testigo genérico recursivo
compatible compila. EnumWrongArgumentBad mezcla los dos tipos
F-bound, javac rechaza con inference variable E incompatible
bounds y no produce clases. Sólo 2 decisiones de Java estáticas,
sin ejecución y sin reclamar que el classpath de Android
o el WASM sean equivalentes.

## Guardas propuestas para una futura transacción de generador

1. Mantener contrato general existente `pruebaEnumSimple`/
   `aplicaEnumSimple` (§272), separar selección por manifiesto
   de fuente y versión del algoritmo. Seleccionar todos los enums
   candidatos de archivos fijados y verificar paquete, owner,
   jerarquía pública ordenada, constantes y flags. Prohibir
   inferir padres o constructores de nombres o del SDK Google.
2. Sobre JAR privado exacto verificar forma vieja, ACC_ENUM,
   constantes y atributos existentes, ausencia de Signature,
   super Object erróneo, el único constructor artificial
   ()V público y ausencia de intrínsecos. Si contiene otra
   forma/constructor, no se admite por la guarda actual.
3. Para fuente simple, sólo después del contrato probado, proyectar
   padre Enum, flags final/inner static correctos, Signature
   estricta Enum<Self>, constructor privado (String,int)V con
   Signature()V, values()/valueOf(String) con Code inerte
   (como §272), no implementación ni inicialización. Comprobar
   que se elimina únicamente el ctor artificial no fuente,
   preservando demás campos, métodos y atributos, delta oracle
   cero pérdidas, replays exactos e independiente verificación.
   Aún falta comprobar Enum<E extends Enum<E>> y su cierre de
   Signature y el runtime WASM exacto antes de habilitar.
4. Para argumentos explícitos, constructor/cuerpo/constantes
   requieren contrato distinto. Registrar la forma fuente y
   divergencia de ctor stub; no aplicar constructor simple a
   las cuatro Paint. Futuro soporte argumento requiere probar
   tipos, aridad, visibilidad, sobrecarga, constantes con cuerpo,
   semántica de filtrado de stub y metadata con testigos
   positivos/negativos, sin ejecutar enum real ni inventar ordinal.
5. Sólo tras una transacción y prueba WASM del enum, recalcular
   cierre de Collector/Stream/Collection/List, después contrato
   general de owner público Android no genérico y métodos de
   instancia de retorno parametrizado (§300). Sin relajar
   dependencia rechazada ni usar excepciones por aplicación.

No hay parche de metadata aún, porque esta prueba deliberadamente
no construye un SDK ni verifica la corrección F-bound de la JVM
APKC. Es un contrato de prueba de forma fuente y de referencia,
con una raíz simple concreta para siguiente etapa.

## Reproducción y tests

40/40 pruebas Python en la suite signaturemeta de 1c7eaa9, incluyendo
guardas de enum simple/argumentado, cuerpo/constructor no probado,
owner/nesting, lexical escape y forma vieja diferente. Dos informes
read-only idénticos cmp, SHA256
2a335c17d1141de4b17cc0f6771ad5456f2eb3c92ac6d74abb9109b5878cb034.

Preparar JAVA_ROOT/API/Collector.java y Paint.java desde las rutas
de commits exactos anteriores, comprobando hashes. SOURCE_ROOT/API
es el inventario exacto de §300; REPORT_ROOT los reportes del
extractor de ese lote.

```sh
python3 tools/androidjar/signaturemeta/audit_enum_java_shape.py JAVA_ROOT SOURCE_ROOT REPORT_ROOT \
  --jar 29=PRIVATE29 --jar 30=PRIVATE30 --jar 34=OFFICIAL_REFERENCE34 > proof.json
```

No Go builds ni publicación. Sólo código y evidencias registrados;
ningún archivo fuente AOSP descargado, JAR o .class distribuido.

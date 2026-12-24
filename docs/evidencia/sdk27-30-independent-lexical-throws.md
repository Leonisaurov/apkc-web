# SDK 27–30: corrección independiente de cobertura léxica y throws

Auditoría sólo lectura desde Web 89612256 (estado de código que conserva
los candidatos privados previos). Ningún JAR regenerado, publicado,
distribuido ni incorporado al catálogo. No se ejecutó Go/WASM.
La corrección léxica propuesta en afe38fd9 es una hipótesis de
reparación para estos cuatro niveles, no una regeneración ya validada.

## Identidad y denominador

Se verifica `current.txt` contra cada manifiesto `tools/androidjar/aosp/API.sha256`
(27/28 históricos combinados, 29/30 históricos combinados Metalava).
Se leen clases y miembros público/protegidos desde el classfile, con un
parser textual independiente del modelo Go (derivado del auditor de
§312). Constructor contado como método. Ningún tipo no resuelto ni
declaración duplicada en los cuatro textos.

| API | Clases legítimas presentes / fuente | Miembros legítimos presentes / fuente | Faltan |
|---|---:|---:|---:|
| 27 | 4192/4192 | 59404/59426 | 22 |
| 28 | 4330/4330 | 61139/61161 | 22 |
| 29 | 4526/4526 | 63738/63785 | 47 |
| 30 | 4742/4742 | 67084/67132 | 48 |

API27 tiene 9 clases extra respecto del texto base (proyecciones
históricas adicionales); no se cuentan como clases legítimas ausentes
ni se declaran errores por ser extra. Los otros niveles tienen
exactamente los owners de la fuente. Esta matriz no altera los
contadores históricos de §300; éstos contaban declaraciones que
el propio parser ya había perdido o distorsionado.

SHA-256 candidato privado:
- 27 ronda4: d4b4aac43be4c02d3ac539373d4e4215f0791812ba5f1d99e5a6c2391b93f9a3
- 28 ronda4: 0710ae393fc46ff13d6a3aae378a9a2cdfd1977a28ad47dc971dbf5fd180d987
- 29 colección+owner: 54189bc2decc84c3d04917378a160b4d0c10aaf138b76163a238837b9a5d1b55
- 30 colección+owner: 67df72e27d469bd101212302eb90990bc27651ab8768db8517e99f4efcf4fcb8
- Referencia oficial API34 (sólo lectura y comparación, no fuente de
  metadatos históricos): 6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad

## Dos causas léxicas

1. En cada fuente, un lexer independiente encuentra 16 grupos de varias
   líneas donde `//` de un literal URI era interpretado como comentario;
   con comentarios fuera de comillas hay cero grupos de ese tipo.
   Los 38 miembros afectados incluyen 31 campos de URI: 15 desaparecen,
   16 sobreviven pero sin atributo ConstantValue. Los 7 restantes son
   campos vecinos desaparecidos (por ejemplo `XmlPullParser.IGNORABLE_WHITESPACE`
   y `XPathConstants.NODE`): 22 faltantes en cada nivel. El nombre
   `javax.xml.XMLConstants.W3C_XML_SCHEMA_NS_URI` y descriptor String
   constan literalmente en la fuente. Se comparó el valor esperado JSON
   del literal contra ConstantValue del classfile, no un nombre aproximado.
2. Los 25/26 faltantes adicionales en 29/30 son declaraciones con
   anotación de argumentos anidados o con paréntesis en una cadena:
   Context, View, ViewGroup y cuatro LayoutParams (ActionBar,
   ViewGroup, WindowManager, LinearLayout). 24/25 tienen el mismo
   nombre pero descriptor corrupto (ej. `checkCallingOrSelfPermission`
   retorno `L")publicabstractint;` en vez de `I`). El campo
   `WindowManager.LayoutParams.flags:I` no tiene ni el nombre correcto
   en el inventario binario: la fuente contiene un ExportedProperty con
   FlagToString anidados. El API30 añade getImportantForContentCapture.
   La coincidencia de nombre y parámetros se verificó para los dos
   overloads de checkUriPermission. El parche léxico general de
   afe38fd9 abarca el mecanismo, pero falta regenerar y volver a auditar
   27–30; no afirmar corrección de WindowManager ni de los otros aún.

## Excepciones declaradas: defecto de metadatos separado

Para cada ctor/method público/protegido con `throws` textual, se
resuelven literalmente todos los tipos desde el inventario AOSP,
incluida la primera cota de las variables de método/clase para el
descriptor borrado. No hay tipos throws sin resolver. Se compara la
lista ordenada contra el atributo Exceptions, y para variable de
throws se busca además el segmento `^Tnombre;` en Signature.
No se confunde un método sin atributo con método inexistente: los
métodos de esta tabla sí existen en los candidatos.

| API | throws fuente / coincidencia Exceptions privada | Exceptions privado ausente | Ref34: exacto / distinto / método ausente / atributo ausente |
|---|---:|---:|---:|
| 27 | 3964/0 | 3964 | 3898/2/62/2 |
| 28 | 3907/0 | 3907 | 3904/1/0/2 |
| 29 | 3942/0 | 3942 | 3942/0/0/0 |
| 30 | 4007/0 | 4007 | 4007/0/0/0 |

Los cuatro throws-variable de 29 y 30 son
Optional, OptionalDouble, OptionalInt, OptionalLong.orElseThrow.
En cada nivel sólo Optional<T> contiene `^TX;` por la proyección
anterior; las tres primitivas no. Ni siquiera Optional<T> contiene
Exceptions con la cota Throwable. La referencia34 conserva ambas
formas en los cuatro casos, sin que eso autorice copiarla.

Siguiente cambio propuesto (no implementado aquí): emitir Exceptions
con erasure nominal por declaración y agregar ThrowsSignature sólo
cuando corresponda a variable válida, utilizando las cotas y jerarquía
del mismo perfil. Rechazar tipo no referencia, arrays, variables sin
cota demostrable, propietario no resuelto, sintaxis residual antes de
emitir. Comparar bytes de descriptor, flags y Code antes/después, y
declaración java con javap y javac positivos/negativos (override y
llamada checked), preservando metadatos ya probados. El chequeo del
compilador fuente de excepciones checked es trabajo independiente.

## Oráculos javac existentes (JDK17, -source 8 -target 8 -bootclasspath)

Tres fixtures mínimos comparados contra los cuatro candidatos y
Google34. La prueba XmlMissingGood referencia el campo W3C_XML_SCHEMA_NS_URI
y el int IGNORABLE_WHITESPACE; XmlConstantGood usa FEATURE_SECURE_PROCESSING
en valor de anotación que exige constante en compilación; XmlAbsentBad
referencia un nombre inexistente. Las cuatro SDK privadas rechazan los
tres (0 clases por caso), aunque dos son válidos. Google34 acepta los
dos positivos (1 y 2 clases), rechaza el negativo sin artefacto.
No se interpreta el SDK moderno como prueba histórica; las
declaraciones exactas en los cuatro AOSP históricos respaldan
independientemente los positivos.

Reproducción privada: `sdk-historical-lexical-audit/audit.py` cuenta
agrupaciones léxicas y ConstantValue desde los JAR ya fijados;
`sdk31-33-modern-independent-audit.py` inventaría la superficie
completa; `sdk-historical-lexical-audit/throws-audit.py` inventaría
throws/Exceptions. Pasar current.txt, su SHA fijado y el JAR
local exacto (no se descarga binario adicional). El paquete de
evidencia contiene scripts, fixtures, logs y JSON; ningún bytecode.

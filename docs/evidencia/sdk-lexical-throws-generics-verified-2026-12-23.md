# SDK histórico: léxico, metadatos de excepciones y argumentos genéricos

Fecha de evidencia: 23 diciembre 2026. Candidatos privados de trabajo; ningún JAR ni catálogo publicado.

## Inventario independiente (declaraciones, no equivalencia semántica global)

| API | Clases esperadas presentes | Miembros textuales legítimos presentes | Recuperados tras corrección léxica |
|---|---:|---:|---:|
| 27 | 4192/4192 | 59426/59426 | 22 |
| 28 | 4330/4330 | 61161/61161 | 22 |
| 29 | 4526/4526 | 63785/63785 | 47 |
| 30 | 4742/4742 | 67132/67132 | 48 |
| 31 | 5065/5065 | 70438/70438 | 29 |
| 34 tardío con perfiles | 5714/5716 | 78213/78247 | 31 |

Los dos auditores, fuente e inventario binario, son independientes. Se recuperan delimitadores dentro de cadenas y anotaciones anidadas por una regla léxica general, no por listas de nombres. API27–30 verifican 31/31 valores URI de ConstantValue. API34 conserva 34 faltantes históricos y dos tipos; no confundir la cohorte tardía con lanzamiento r1. Base r1 rechaza acceso a VANILLA_ICE_CREAM (API35) que base r75 aceptaba, pero pierde 30 declaraciones explícitas; las 30 pruebas reales producen 20 casos resueltos por herencia y 10 fallos en llamadas válidas a super.onLayout por la abstracción heredada de ViewGroup; no sustituir el predeterminado sin reconciliación de fuentes y pruebas. Los módulos opcionales de r1 no están autorizados por el manifiesto base.

## Generador de Exceptions (opt-in, exactitud local)

`-source-throws` conserva el modo anterior y añade sólo metadatos cuya declaración histórica y tipo pueden comprobarse. API27: +3964 atributos Exceptions en 660 clases, cero cuarentena; API28: +3907 en 648 clases, cero cuarentena; API29: +3938 en 642 clases, 4 genéricos en cuarentena; API30: +4003 en 658 clases, 4 genéricos en cuarentena. Total directo: 15812/15820 declaraciones checked, ocho genéricas pendientes de cierre validado. Comparación completa ZIP/classfile confirma las mismas entradas, flags, descriptores, Code y atributos ajenos a Exceptions. API29 raw aún tiene deficiencias independientes, por ejemplo forma de @Override y propietarios genéricos; en javac, control sin anotación de override válida cambia rechazo→aceptación, y llamada no gestionada cambia aceptación→rechazo preciso. No se reclama equivalencia con SDK completo. API32 ya auditada en lectura: 4040 declaraciones throws presentes del inventario público, todas sin Exceptions; los 4013 casos comunes a los componentes base tienen listas throws iguales. La excepción android.net.ParseException está definida en la fuente Connectivity fijada, no en el módulo base; requiere grafo moderno con procedencia por módulo, no concatenación arbitraria. El flag histórico sigue rechazando API >30.

Un candidato privado independiente sobre el cierre typed-owner29 verificado añade 3942 atributos Exceptions y 3 Signatures de Optional primitivas, preserva ^TX; restaura los bytes originales exactamente al deshacer la proyección comprobada. Se usa únicamente como oráculo experimental; no constituye la nueva implementación del generador ni una dependencia de producción.

## Compilador (candidatos exactos)

- Adaptación de argumentos genéricos `c050c16ca7c56490c8ffe5df73e594c9ac05f3aa`/árbol compilador `e3007137922ac1dbc4b5fcdb7c4331d0da8e846a`: 29/29 decisiones nativas y WASM, 25/25 válidas referencias simbólicas y DEX exacto contra javac→APKC, 4 inválidas sin clase, 2 pruebas JVM con clase emitida desde WASM, 144 subcasos vecinos nativos. Los cuatro casos SDK29/30 originales `GenericArgumentCastGood` y `CollectionGood` pasan también DEX byte a byte y referencias de D8. Confirma orden de evaluación: el cast debe fallar antes de la siguiente llamada o efecto lateral.
- Checker de excepciones (candidato separado): 28 casos generales nativos y cinco Optional tanto con SDK oficial34 como con typed-owner29 experimental corregido, 15 suites vecinas nativas sin omisiones. No integrar hasta gate WASM. No reclamar alcance JLS total.
- Literales Class (validado aparte e integrado sólo en código fuente): 30/30 decisiones WASM observadas, 11 negativas sin clase, 19 referencias/constantes/Signature exactas, seis controles SDK29/30; DEX de anotación con forma literal correcta pero visibilidad de retención previa distinta. Falta cerrar regresiones y documentar retención como problema independiente.

La regresión combinada completa del árbol anterior `b8f3f06` sigue separada: foco 160 resultados aprobado, paquetes auxiliares ARM64 y otros aprobados, tres particiones raíz en ejecución. No atribuir sus resultados a los cambios posteriores.

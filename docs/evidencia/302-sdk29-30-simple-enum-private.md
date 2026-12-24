# §302 — API29/30: proyección privada de enum simple

Base exacta de código: `61e1f3109bd9d739e9db2c9d3166a074711c9e43` (auditorías
§300–301). Sin cambios al generador Go principal, catálogo SDK, CI ni publicación.
La transacción complementaria es opt-in, posterior al generador y a graph round3;
no altera los hashes históricos de las rondas anteriores.

## Prueba y delta

Se ejecuta el mismo verificador de fuente Java, texto API y metadatos fijados de
§301. Se descubren todos los enums públicos de los archivos Java fijados y se
seleccionan exclusivamente los de declaración simple sin interfaces explícitas,
constructores explícitos, argumentos ni cuerpos por constante. Se exige la forma
vieja exacta (incluyendo identidad de constantes, padre Object, flags e
intrínsecos ausentes). No depende del nombre de una aplicación ni transcribe de
memoria descriptores de la SDK. Las fuentes históricas son las fijadas en §301.

La selección real en cada nivel fue Collector.Characteristics; las cuatro
declaraciones de Paint con argumentos siguen en cuarentena. El único constructor
viejo debe ser el artificial público ()V, con Code exacto de llamada al padre
Object.<init>()V; se verifica incluso la referencia simbólica del pool. Cualquier
otra forma se rechaza. El constructor nuevo es privado (String,int)V con
Signature ()V, conforme a javac para enum de constructor implícito. values y
valueOf(String) son públicos estáticos, con tipos del propio enum. Los tres
cuerpos son inertes (aconst_null; athrow), **no implementación runtime**.
Se actualiza el padre a Enum<Self> y las banderas de clase e InnerClasses
(incluyendo el owner); se conserva byte por byte toda otra entrada ZIP.
Comparable<T> y su compareTo ya estaban correctos en round3; se verifica
coincidencia de jerarquía y firma comprobada de fuente. En Enum se agrega
la firma genérica de clase y compareTo(E), sin promover otros métodos
genéricos todavía. Se conserva su constructor artificial preexistente,
fuera de la transacción de enum hijo. Tampoco se habilitan List ni PackageManager.

La lista de entradas modificadas es exactamente:

- java/lang/Enum.class
- java/util/stream/Collector$Characteristics.class
- java/util/stream/Collector.class

| API | Plan SHA-256 | Candidato privado SHA-256 |
|---|---|---|
| 29 | f5df6ec75a6bd864e9ca6c850927c203cd689700fa63d20800a038484b2058f9 | 6e2d11177095eb415a9ede2eea00dabc18b4d29661a46cd175262492caf2999e |
| 30 | 8b32b5be1d6877e8fe350a251065ffc2cd2fa68582e5c0da7f24877b9efe5f56 | 0882b0293401880da17467ca4158faa03a4f49f7ae69dfbe324219d8da7478a5 |

Ambos replays son idénticos byte por byte. El oráculo de forma oficial
Android34 (referencia privada, no distribuida, digest §301) coincide para
Collector.Characteristics en padre, Signature, constantes, flags de clase e
InnerClasses, constructor privado, flags/descriptor de values y valueOf.
El oráculo incluye dos miembros de implementación privada ($values y
<clinit>) que se omiten deliberadamente de los stubs compile-only. El
verificador también comprueba campos preservados, cuerpos inertes,
constructores filtrados, edición local reversible del owner y cuarentena
byte-idéntica. Esto no implica equivalencia global de binario Google ni
compatibilidad completa de Android.

## Reproducción

```sh
cd tools/androidjar/signaturemeta
python3 -m unittest discover -p 'test_*.py'
./replay_simple_enum29_30.sh API JAVA_ROOT SOURCE_ROOT REPORT_ROOT ROUND3_JAR GOOGLE34_JAR JAVAC NEW_PRIVATE_DIR
```

Entradas de §300–301, con pines exactos embebidos. No descarga herramientas,
no distribuye ni instala JAR, y nunca sobrescribe un archivo. El plan
dry-run se recalcula y requiere el digest exacto para aplicar. 50/50 pruebas
Python focales y regresiones, incluyendo seis pruebas nuevas de guard.

**Actualización §303, WASM integrado:** las dos candidatas propias superan
los cinco casos aislados por nivel: values/valueOf, Comparable/compareTo,
cota Enum<String>, compareTo(String) y constructor inválido; 10/10 decisiones
y DEX idéntico en los positivos. Se detectó un fallo separado del
compilador con el SDK oficial34: selecciona un puente synthetic/bridge
como sobrecarga de fuente. Se preserva este resultado y se abre revisión
independiente, sin promover el catálogo. Ver
[§303](303-sdk29-30-simple-enum-wasm-differential.md) para digests, controles,
falsos positivos y brechas de sintaxis. Sigue pendiente el contrato general
de normalización de constructores con argumentos, y la clausura de
dependencias que permitiría promover Collection/Stream/List.

### Matriz javac medida

OpenJDK javac 17.0.12, `-source 8 -target 8 -bootclasspath`. Para ambos
niveles, los tres grupos de compilación (base, candidato, referencia oficial34)
tienen decisiones esperadas: 18/18. La prueba positiva con F-bound de
`Enum<E>`, asignación a Comparable, compareTo y values/valueOf falla en
base29/30 por falta de tipo genérico e intrínsecos (cero clases), y compila
con ambos candidatos y la referencia (una clase cada uno). Las cuatro
clases resultantes son idénticas byte por byte; SHA-256:
`a4f554c4a3fa4abab95e62aa37a20feb79a75acff5942a09c1b8f07ed2b9feef`.
La mezcla de tipos enum en la llamada F-bound rechaza por cotas incompatibles
en ambos candidatos y referencia, y la construcción de enum se rechaza por
ser enum. Todos los negativos dejan cero clases. Esto es oracle javac,
no ejecución del stub ni prueba del compilador propio.

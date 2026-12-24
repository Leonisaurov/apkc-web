# §307 — API29/30 owner de instancia nongeneric tipado, privado

Continuación de §306, sobre cada FULL JAR exacto y plan completo
con todas sus firmas seleccionadas ya presentes y exactas; exige
el recibo javac real §306 por SHA-256
`c7b2ccb015ccb0b6f1301b9bcf883da382cf7f70934360f0bba93210f92d7e52`.
Sin cambiar el compilador, generador Go, catálogo ni publicar
archivos SDK/DEX/class.

## Contrato general de instancia no genérica

Se parametriza el owner (no el nombre de un método ni una aplicación).
Debe ser clase pública top-level nongeneric sin Signature de clase
ni candidato a ella, con header y paquete fuente exactos, jerarquía
y flags concordantes al inventario fuente separado §300, sin
issues de extractor. Deben quedar probados **todos** sus candidatos
fuente de firma de método en una sola transacción de owner.
Se permite solamente método de instancia público/protegido sin
formales de método ni de owner, sin enclosing desconocido,
con descriptor y flags declarados exactos, todos los tipos
referenciados presentes y cada tipo parametrizado dentro del cierre
histórico completo de §306 (firmas de clases y métodos exactas).
Cualquier método estático, candidato incompleto, referencia fuera
del cierre, conflicto de Signature, bandera ambigua o declaración
fuente ajena aborta la admisión. No se modifica la Signature de
clase, no se ponen stubs sin fuente, no se admiten tres métodos
aislados para una aplicación.

Aplicando ese contrato a android/content/pm/PackageManager:
- 29: 17/17 firmas de método fuente, todas nuevas.
- 30: 19/19 firmas, incluidas dos adicionales MIME de API30.
- Todas las referencias parametrizadas son List/Set históricamente
  ya exactos en el FULL predecessor; demás referencias están presentes.
- Clase owner sigue sin Signature de clase, flags/hierarquía y métodos
  existentes exactos. Sólo se agrega metadata Signature a descriptor
  ya existente. Inventario, métodos, Code, attrs de otros miembros
  y campos siguen intactos; la transformación se invierte byte a byte.

| API | Plan SHA-256 | Candidato privado SHA-256 | Métodos |
|---|---|---|---|
| 29 | bb49754ab11d25ef0e07ada019701a8df4acd2e82e7216a5d4c1ad3318aeff0d | 54189bc2decc84c3d04917378a160b4d0c10aaf138b76163a238837b9a5d1b55 | 17 |
| 30 | 547369875915670d23bc58d3638ad734eed5bb53339fce056b337dbdff962ace | 67df72e27d469bd101212302eb90990bc27651ab8768db8517e99f4efcf4fcb8 | 19 |

Replays byte-idénticos ambos, exclusivamente **una entrada
PackageManager.class** modificada en cada nivel. Verificación
independiente byte reversible y fuente histórica:
29 `a5d0f64d65fb0636b855b7375b88a72e5c3a409135edcc793ca616be05b26af9`;
30 `2dc0267d7536a6f964d6abb6dc21120a5dc1aafdec7bd35269390c540e08f55d`.
Los 17 y 19 descriptores y respectivas Signatures son también
idénticos en la fuente exacta y binario de referencia Google34.
No se copian los nuevos métodos de referencia fuera del nivel
histórico ni se distribuye la referencia. 10 nuevos tests guard,
suite Python 82/82.

## Javac real del owner completo: 35/35

JDK17.0.12, source/target 8, bootclasspath exacto. 35 resultados
esperados verificados de forma independiente:

- Fixture común PackageOwnerGood invoca los 17 métodos históricos,
  con los retornos tipados de listas de aplicación, paquete,
  módulo, información de permisos/actividades/proveedor/etc.,
  Set<String>, y parámetros List<IntentFilter>, List<ComponentName>.
  Antes ambas bases FULL con owner raw rechazan el positivo.
  Candidatos29/30 y referencia34 aceptan y emiten una clase idéntica:
  `22af401dccd215f8f3bb8384e865acee39c5a7372f781d8ca113a411f6cb8e7c`.
- Fixture PackageOwnerMimeGood invoca ambas APIs MIME. Candidato30
  y referencia aceptan, misma clase
  `a8ab29425a6897a861e56cb9fae63856e001aa727a09a19ca0c9c5f0d4284287`;
  29 rechaza por descriptor inexistente (no se le agregaron APIs
  futuras).
- Antes, la metadata raw permite incorrectamente siete controles
  que debían ser inválidos en Java tipado: List<ResolveInfo> a
  partir de paquetes, List<PackageInfo> como filtros de
  getPreferredActivities, Set<Integer> en retorno de permisos,
  los tres por cada nivel; adicionalmente Set<Integer> como
  parámetro MIME en 30. El oráculo documenta clases emitidas de
  estos controles raw como un defecto de la **base**, no un pase
  semántico. Ambos candidatos y la referencia los rechazan
  correctamente (29 continúa sin MIME).
- La asignación inválida del primer ApplicationInfo a ResolveInfo
  se rechaza específicamente por ApplicationInfo incompatible con
  ResolveInfo, no por Object raw. Candidatos y referencia dejan
  cero clases en todos los negativos y controles de API inexistente.

Resumen privado SHA-256
`7e3a4f1489eed3549fc1383d8199a41e0d29fb7df8688f4f38d3aa2b07d34119`.

## Comprobación del compilador propio

No cerrar como "SDK completa": este resultado inicial es javac y
prueba de forma. La medición posterior
[§308](308-sdk29-30-collection-owner-wasm.md) registra 8/8 decisiones
acotadas del owner (tres positivos DEX byte-idénticos, cinco
negativos específicos) y un control raw anterior, junto con
brechas de compilador en colecciones. La prueba no cubre cualquier
aplicación. Estas son las familias a medir y ampliar, en paralelo
con los frentes de bridge/cast:

1. LeafFunctionsGood/Bad en WASM (funciones unbounded).
2. CollectionGood, CollectionGetBad, CollectionAssignBad,
   StreamTypeBad: List/Collection/Stream y parámetros/retornos
   genéricos, Collector capture/inferencia, Stream.Builder.
3. BaseStreamBoundBad: cota autorreferente de interfaz, dos
   variables T y S; comprobar el caso positivo correspondiente
   en CollectionGood.
4. BoundedMethodsGood: inferencia acotada de Enum.valueOf<T extends
   Enum<T>> y Optional.orElseThrow<X extends Throwable>; negativos
   EnumValueOfBad, OptionalThrowBad y OptionalCheckedBad (excepción
   IOException no manejada). No asumir que el compilador propio
   valida checked exceptions por aceptar el caso positivo.
5. PackageOwnerGood y PackageOwnerMimeGood (todos los métodos);
   testigos ya existentes PackageListsGood/Bad de §300, y
   PackageOwnerPreferredBad, PackageOwnerSetBad, PackageOwnerListBad,
   PackageOwnerMimeBad. Verificar que retornos encadenados y
   parámetros tipados sí se comprueban, no sólo el descriptor
   borrado. Preservar cualquier falsa aceptación o limitación de
   sintaxis explícita como resultado, sin declarar promoción.

## Reproducción privada

```sh
cd tools/androidjar/signaturemeta
python3 -m unittest discover -p 'test_*.py'
./replay_instance_owner29_30.sh API CURRENT_TXT REPORT_JSON SOURCE_INVENTORY FULL_JAR FULL_PLAN JAVAC_RECEIPT GOOGLE34 REPORT34 NEW_DIR
python3 verify_instance_owner_javac.py JDK_BIN FULL29 FULL30 CANDIDATE29 CANDIDATE30 GOOGLE34 NEW_RESULT_DIR
```

Sin descargas, sin ejecución de SDKs, sin catálogo ni publicación.

Verificación simbólica independiente de las clases javac positivas:
`javap` encontró exactamente los 17 descriptores del plan29 en
PackageOwnerGood y exactamente los dos adicionales del plan30 en
PackageOwnerMimeGood, sin faltantes ni extras. Como las clases
positivas son byte-idénticas por fixture entre niveles y referencia,
es la misma cobertura en todos los oráculos. Resumen:
`7f9c46a98ff972d50a74ae4f75cc2ca65dd2c5131a4bc0aaf606d1a602cdfcf3`.

```sh
python3 verify_instance_owner_symbols.py JDK_BIN PLAN29 PLAN30 JAVAC_ORACLE_DIR NEW_RESULT_DIR
```

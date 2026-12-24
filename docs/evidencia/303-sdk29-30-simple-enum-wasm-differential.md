# §303 — enum simple API29/30, diferencial WASM privado y puente Java

Base: §302, candidatos privados exactos. Compilador WASM preexistente
`5adad5dc524076d8b64c9a81fb6270bc445880e0fdcf7778cbcd5d60d9c70d39`
(compilador de Web 1c7eaa9; build original de fuente 4e9f936, no reconstruido).
Hospedador Node con forma del navegador, memoria independiente por proceso:
`navegador-sim.js` 1f288edaf9f76276c01676c550920bffbc800cb186ca3784482d2a6bca9b4541,
`wasm_exec.js` 0c949f4996f9a89698e4b5c586de32249c3b69b7baadb64d220073cc04acba14.
Javac 17.0.12, source/target 8, bootclasspath exacto. No Chromium UI ni
ejecución Android, no se distribuyen SDK, classfiles ni DEX.

## Matriz aislada, soporte medido

| Prueba | Base propia 29/30 | Candidato propio 29/30 | Referencia Google 34 |
|---|---|---|---|
| EnumIntrinsicsDirectGood (values/valueOf) | 2/2 rechazo esperado por ausencia de values | 2/2 aceptación, equidad simbólica y DEX | aceptación, equidad simbólica y DEX |
| EnumComparableGood (Enum<Self>→Comparable<Self>, compareTo) | 2/2 rechazo esperado por jerarquía no asignable | 2/2 aceptación, equidad simbólica y DEX | aceptación, equidad simbólica y DEX |
| EnumBoundBad (Enum<String>) | no medido en esta matriz | 2/2 rechazo específico de cota genérica | rechazo específico |
| EnumCompareBad (compareTo(String)) | no medido | 2/2 rechazo específico, tipo genérico incompatible | **FALLO**: javac rechaza, APKC acepta y emite una clase |
| SimpleEnumConstructBad (new Enum concreto) | no medido | 2/2 rechazo específico de instancia enum | rechazo específico |

En total 18/19 concordancias aisladas; candidatas propias 10/10,
controles base 4/4 y referencia 4/5. La salida Java del oráculo coincide con
todas las decisiones esperadas. Todos los rechazos de compilador propios
aislados contienen diagnóstico explícito y cero clases (árbol virtual
completo, no sólo archivo exportado). Las seis aceptaciones correctas
tienen descriptores/operaciones simbólicas iguales y DEX idéntico byte por
byte a javac y entre los niveles.

DEX values/valueOf (29, 30, 34):
`ebd3e844145f5b30d7c5a3dff7122c164654f5d2639d8e5960bb11169916a968`.
DEX Comparable/Enum compareTo:
`38fca6b7beb6a8208fb4d9215367068d32b2e02d831350088183341671652454`.
Dexdump comprueba explícitamente:
- invoke-static Collector$Characteristics.values:()[L...Collector$Characteristics;
- invoke-static Collector$Characteristics.valueOf:(Ljava/lang/String;)L...Collector$Characteristics;
- invoke-interface java/lang/Comparable.compareTo:(Ljava/lang/Object;)I
- invoke-virtual Collector$Characteristics.compareTo:(Ljava/lang/Enum;)I

## Brechas preservadas, no atribuidas al SDK

El primer grupo extenso del candidato29 produjo siete filas. Además de
cuatro casos aislados, tuvo tres casos generales: `EnumIntrinsicsGood`
con ternario y `SimpleEnumGood` con método fuente F-bound son válidos en
javac pero el WASM no soporta todavía estas construcciones (diagnóstico
explícito, sin clases). `SimpleEnumWrongTypeBad` falla en ambos, pero
APKC lo rechaza por el parser de método genérico, no por comprobar la
mezcla de tipos enum; no se cuenta como éxito semántico. Se detuvo esa
matriz amplia explícitamente (exit 130) antes de completar un caso del
segundo grupo y se reanudó con la matriz aislada indicada; las siete
observaciones completas y la interrupción se conservan.

En total 22 observaciones terminadas, javac22/22 decisiones esperadas,
APKC19/22 (incluye el rechazo no-semántico del parser), no un pase total.
SHA de resumen agregado de las observaciones, con diagnóstico extraído
de cada log real:
`e3a338b04cc49707b21698e13308d52c0b82207b7cc43a92696948afc870491d`.

**Hallazgo adicional**: la aceptación inválida de la referencia 34
emite `invokevirtual Collector$Characteristics.compareTo:(Ljava/lang/Object;)I`.
La clase real java/lang/Enum del SDK34 contiene compareTo(Enum) flags
0x11 con Signature (TE;)I, y compareTo(Object) flags 0x1041
(public + bridge + synthetic), sin Signature. Las candidatas propias
contienen compareTo(Enum) flags 0x111 (native de stub) con Signature
(TE;)I, y no el puente. Esto muestra que el compilador trata un método
puente como sobrecarga de fuente; hace falta corregir ese caso y
probar que no se pierde una sobrecarga ordinaria válida. No elimina
los puentes del SDK oficial, ni altera código del compilador en este
checkpoint.

## Reproducción privada

```sh
cd tools/androidjar/signaturemeta
python3 verify_simple_enum_wasm.py WASM SHIM JDK_BIN BASE29 BASE30 CANDIDATE29 CANDIDATE30 GOOGLE34 NEW_RESULT \
 --target candidate29 --case EnumIntrinsicsDirectGood
# Repetir con --target y --case según tabla; sin filtros ejecuta todas.
```

Los hashes exactos de todos los insumos están integrados en el harness;
la carpeta debe ser nueva. La matriz deliberadamente devuelve error
cuando encuentra una discrepancia real. No hay ejecución de los cuerpos
inertes ni compatibilidad general. Paint y las familias dependientes de
List/PackageManager siguen sin promoción.

## Reproducción independiente del puente y sobrecarga ordinaria

La fixture `fixtures/bridgeoverload` se compila con javac --release 8
para crear Mapper<T> y Box implements Mapper<Box>. La salida de javac
presenta exactamente tres métodos map en Box:

| descriptor | flags |
|---|---|
| (Lbridgefixture/Box;)I | 0x1 público |
| (I)I | 0x1 público, sobrecarga ordinaria |
| (Ljava/lang/Object;)I | 0x1041 público, bridge + synthetic |

La firma de clase es
`Ljava/lang/Object;Lbridgefixture/Mapper<Lbridgefixture/Box;>;`.
No se fabricó el puente: lo generó javac como parte del bytecode real.
Se agrega únicamente la biblioteca sintética al classpath privado derivado
del SDK34 de referencia, sin modificar el JAR original.

Resultados (mismo WASM exacto):
- BridgeTypedGood: ambos aceptan y seleccionan
  `invokevirtual Box.map:(Lbridgefixture/Box;)I`, igualdad simbólica.
- BridgeOrdinaryGood: ambos aceptan y seleccionan
  `invokevirtual Box.map:(I)I`, igualdad simbólica.
- BridgeWrongBad: javac rc1, cero clases; APKC rc0 y emite clase que
  invoca `Box.map:(Ljava/lang/Object;)I`. Se reproduce el defecto
  independientemente de Android. 2/3 decisiones, no pase total.

Resumen privado SHA-256:
`be64b8a80462c31b6a9b16200d8852106426b82cb81da2dccb9b83a3f9f1020d`.
Se compartieron a cargo del frente de compilador los dos casos positivos
y el negativo exacto; la corrección debe respetar las sobrecargas
ordinarias y resolver el comportamiento heredado. No hay cambio de
producción en esta entrega.

```sh
python3 verify_bridge_overload_wasm.py WASM SHIM JDK_BIN GOOGLE34 NEW_RESULT
# El WASM medido debe devolver error de discrepancia hasta corregir el compilador.
```

La corrección futura deberá volver a validar ambas familias con el WASM
de su pin nuevo y los mismos oráculos. El presente script está fijado al
WASM de la medición histórica, no falsea resultados del pin posterior.

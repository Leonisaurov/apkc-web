# §308 — diferencial actual colecciones + owner PackageManager privado

Base de evidencia e592d91ba4c93fa6fc185408076e94239960bb0a;
WASM preexistente de compilador 926906a6bac68eabedbef8ccc6677a7b3bb25207,
SHA-256 6cfe4bdc6ea776dc5cb44e2395852d7286b260aed4747dad41e201ae0deba6e7.
Candidatos FULL y typed owner exactos de §306/307. Javac17.0.12
recibos ya medidos §306/307, verificados por digest; classpaths
históricos exactos, referencia34 sólo biblioteca de D8 o javac.
Hospedador navegador simulado Node, memoria nueva por caso,
mismo shim/runtime exactos de §303. D8 real y dexdump 35.0.0
pines §305. No recompilación Go, no Android/UI/runtime, archivos
SDK/DEX/class no se distribuyen.

## Matriz principal compacta

21 casos observados, 17 decisiones acept/rechazo concordantes con
javac. Cuatro decisiones discrepantes (dos por nivel):
BoundedMethodsGood falla en parser pese a válido, OptionalCheckedBad
se acepta pese a excepción comprobada no manejada. Además se
preserva la discrepancia de instrucciones/referencias de los
dos CollectionGood que sí se aceptan. La ejecución devuelve
exit 1 por estas discrepancias; no es una suite verde.

### Owner Android

| Caso | API29 | API30 |
|---|---|---|
| PackageOwnerGood (17 métodos comunes) | acepta, DEX exacto | acepta, DEX exacto |
| PackageOwnerReturnBad | rechaza ApplicationInfo incompatible con ResolveInfo, cero clases | mismo |
| PackageOwnerPreferredBad | rechaza List<PackageInfo> incompatible con List<IntentFilter>, cero clases | mismo |
| PackageOwnerMimeGood (get/set) | no medido aquí (API30) | acepta, DEX exacto |
| PackageOwnerMimeBad | no medido aquí | rechaza Set<Integer> incompatible con Set<String>, cero clases |

8/8 decisiones acotadas del owner. La fixture común de los 17
métodos usa las referencias de owner verificadas §307, llamadas
encadenadas, retornos/argumentos genéricos y arrays. Ambos niveles:
- 56 símbolos de clase exactos comparados a javac;
- 53 refs DEX extendidas (llamadas, campos, casts, arrays) idénticas
  en APKC, javac→APKC dex y D8 independiente;
- 143 renglones crudos de instrucciones iguales, DEX APKC de
  ambas rutas byte-idéntico SHA
  f973ad1554fe8f1e5242a867c26d848985eef587fb83af06d4c7bb9bf17d0647
  (3072 bytes), igual también entre 29/30.
- MIME30 positivo: 6 refs DEX exactas con D8, 13 instrucciones
  exactas, DEX APKC byte-idéntico
  18211d12157379422da51afaef6f432b0e7be74335c983e7d6445bf128eddbfa.

Control raw anterior: misma fuente PackageOwnerPreferredBad
con FULL29 **sin firmas del owner**, javac y WASM aceptan el List
incorrecto como parámetro raw. DEX ambas rutas idéntico
af55907e454b0c685e1d5520d43d7cda8f77e45d015f239c579b15b846ec22db,
6 instrucciones, 2 refs también D8. Es una aceptación incorrecta
de tipo por metadata raw esperada en la **base**, no un caso
válido de Java tipado. Ambas variantes typed ya lo rechazan con
el diagnóstico específico, evidencia del beneficio del cierre.

### Colecciones y cotas

Resultados iguales en API29/30:

- CollectionGood (List, Collection, Iterable, Iterator,
  ListIterator, Spliterator, Stream, Collector, Builder,
  BaseStream, Optional) acepta, pero falta un checkcast String
  entre Iterator.next y Optional.orElse; javac y D8 tienen 16
  refs extendidas y WASM15. No paridad de instrucciones/DEX.
- BaseStreamBoundBad: rechaza específicamente Stream<Integer>
  fuera de la cota BaseStream.S, cero clases. La cota
  autorreferente de interfaz se comprueba.
- BoundedMethodsGood: parser falla primero en
  Enum.valueOf(Collector.Characteristics.class, value),
  diagnóstico «tras el punto se esperaba un nombre», cero clases.
  No se atribuye este bloqueo a inferencia de método.
- EnumValueOfBad original: rechazo por retorno borrado Enum
  incompatible con String; no demuestra que la cota del método
  se compruebe. El testigo aislado posterior sí la mide.
- OptionalThrowBad (Supplier<String>): rechaza específicamente
  «inferencia de X: String fuera de cota Throwable», cero clases.
- OptionalCheckedBad (Supplier<IOException>, sin catch/throws):
  javac rechaza por excepción no reportada; APKC acepta, emite
  clase inválida idéntica en ambos niveles SHA
  32c999a64ce173a8ace823de2ff84e8a0f19f8a90c4cc58735bbaa53771f4ab5.
  Javap verifica Optional.orElseThrow:(Supplier)Object seguido
  de checkcast String, sin declaración de Exceptions en esta
  fuente. No se ejecuta la clase inválida.

Resumen original 21 casos SHA
08f6197d1d2fac8989e6b4e59cc817f11906321a10f996ba444153f7d798730d.
Resumen a partir de dexdump originales con refs extendidas
incluyendo const-class/new-array/new-instance/instance-of SHA
ed32ac329f2cc3efcc07b1201c08fcebf4b40316106e078927fae2942b83d131.
Se mantienen las discrepancias y los hashes DEX distintos.

## Testigos aislados nuevos (javac 12, WASM 8)

Javac real, mismos JAR FULL 29/30 y referencia34: 12/12
decisiones, tres positivos idénticos byte por byte por fixture.
WASM ambos niveles: 8/8 decisiones correctas; 4 positivos
paridad exacta, 2 negativos específicos, 2 positivos con
paridad de referencias/instrucciones fallida. Exit 1 por esta
última discrepancia, no pasa todo.

- **EnumValueOfBoundGood:** entrada Class<Collector.Characteristics>
  como parámetro, sin usar literal anidado; ambos compiladores
  infieren el retorno del método estático <T extends Enum<T>>.
  Clase: símbolos iguales; DEX propio javac/WASM byte-idéntico
  c5d0991261a9a82701a25d13597fcf4df1d1a1dfa7a2d1cb4c587c4e88f422b5
  y refs iguales con D8.
- **EnumValueOfBoundBad:** Class<String> como parámetro con retorno
  Object (no se enmascara por retorno borrado incompatible).
  Rechazo específico «inferencia de T: String fuera de cota
  Enum<String>», cero clases. Queda comprobado el F-bound
  estático para estos casos, no cualquier inferencia.
- **OptionalThrowGood:** Supplier<IOException>, con throws
  IOException explícito. Ambas clases tienen el mismo atributo
  Exceptions (throws java.io.IOException) y símbolos.
  DEX propio byte-idéntico
  3e1567f9e465061a752d11e7c1630890e65104c8872b1ad5968b75d6977a0064
  y refs D8 iguales. Contraste: la inferencia de cota X funciona
  y la declaración throws se emite; falta comprobar la excepción
  inferida y su cobertura catch/throws, como OptionalCheckedBad.
- **GenericArgumentCastGood:** retorno de optional.orElse(values.next())
  con Iterator<String> y Optional<String>. Javac y D8 insertan cast
  String del resultado next:Object antes de usarlo como parámetro
  borrado Object; WASM no lo hace. Ambas rutas sí convierten el
  retorno de orElse:Object a String. Es una diferencia observable
  potencial en orden de excepciones y heap pollution, no equivalencia
  de Java completa. DEX javac→APKC
  fb9323acddeb42acae3b2625607a3fe668a2e6ad9ded9256605810ccd5ebe299;
  WASM→APKC
  5cd677d9603200e555e9d9b688463d3645932a6166327b88288be88a6e3ec59a.
  En ambas APIs, diferencia exacta de una referencia
  check-cast Ljava/lang/String; faltante; D8 y javac concuerdan.
  No añadir casts indiscriminadamente: los 17 métodos de owner ya
  medidos, y otros casts de retorno, son exactos.

Resumen focused
ec0530e6935ee534190d2c4bb93f92b6db83fb9110b9d508c0567ebc13c2985d.
Salida oracle javac
629fb41cdd6417c91a6bc7cac71858168c01a41bc7f46118e75b43f93da1c71c.

## Próximas correcciones y límites

Se entregaron a los frentes independientes de compilador:
(a) literal de clase cualificado/anidado y su Class<T>;
(b) adaptación de valores genéricos borrados al contexto de
argumento y orden de casts; (c) comprobación de excepciones
verificadas con throws de método genérico inferido. Los casos
de bridge/cast nominal seguían como frentes separados. No se
modificó el compilador ni se forzó un resultado distinto. La
prueba de owner y colección es del pin histórico especificado,
no del futuro pin corregido. Antes de promover SDK debe repetirse
la matriz en el pin integrado nuevo y completar aún las familias
restantes, versiones y condiciones de compilación.

## Reproducción privada

    cd tools/androidjar/signaturemeta
    python3 verify_collection_owner_wasm.py WASM SHIM JDK_BIN D8_JAR DEXDUMP FULL29 FULL30 OWNER29 OWNER30 GOOGLE34 COLLECTION_JAVAC_ORACLE OWNER_JAVAC_ORACLE NEW_RESULT_DIR
    python3 verify_collection_focused_wasm.py WASM SHIM JDK_BIN D8_JAR DEXDUMP FULL29 FULL30 GOOGLE34 NEW_RESULT_DIR

Los scripts verifican pines y entradas exactas, mantienen todos
los resultados de discrepancia, no descargan ni publican ni
ejecutan SDK ni DEX. Sólo fuentes, pruebas y documentación en el
parche.

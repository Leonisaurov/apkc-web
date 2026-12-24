# API27/28: piloto Doclava conservador

No se interpretan todas las declaraciones Doclava como Metalava. Se añadió un adaptador explícito, acotado a las interfaces top-level de java.util.function sin padres, con parámetros de tipo explícitos y miembros de la gramática verificada. Usa las líneas fuente textuales sin reescribir tipos; conserva números de línea dejando otras líneas vacías. Object se conserva exclusivamente como declaración de índice para resolución de erasure, sin extraer sus métodos. Cualquier contenido no reconocido del paquete bloquea la transacción; una forma de propietario/miembro no admitida se pone en cuarentena con línea y texto. BinaryOperator y UnaryOperator declaran padres raw en Doclava: no se reconstruyen argumentos inexistentes. El resto de la plataforma queda fuera de este piloto. No se infiere ninguna firma a partir de un descriptor o del SDK de escritorio.

## Fuentes y artefactos

| API | Fuente current.txt SHA | Base histórica SHA |
|---|---|---|
|27 android-8.1.0_r1|e3c135a1bfbd639351ae10f4f9db1b0567d3382e7cacf59e512368a8dbf05bb9|c83e2ce8f6a6ca489108ebf38ef992ae7bcdc47a524c329c12cf7766624c0926|
|28 android-9.0.0_r1|a238eec0246c6e105566303031b22d4c02c8b9a63dba7017cffdb4f3555d2573|fd3b959732ec4f53541230464dec075a34624c0c386723501dcd51df6bc7569e|

Bases §663/664, con las mejoras previas incluidas (no reemplazadas por plain). Para reproducir con a=27 o 28, src=fuente fijada, b=JAR base fijado, X=extractor Signature existente, P=directorio de salida nuevo y G=generador existente:

```sh
python tools/androidjar/signaturemeta/apply_doclava.py "$a" "$src" "$X" "$b" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_doclava.py "$a" "$src" "$X" "$b" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$src" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

41 interfaces admitidas como fuente, 2 excluidas por padres raw, 19 firmas de clase y 32 de método elegibles, cero errores en proyección. Presupuesto 4 clases/20 métodos. Clausuras elegidas BiFunction, BiPredicate, Function y Predicate: 4 firmas de clase y 15 de método por API. Se comprueba owner, jerarquía, descriptor, referencias, conflictos, cierre del grafo y reversión exacta de atributos añadidos. Las 15 declaraciones tienen ya el flag y Code existentes correctos según fuente: 4 abstract,9 default,2 static. No se reescribe Code ni se modifica flags. Independientemente se compararon cada atributo, flags y descriptores con `signature_only_extension` en las cuatro clases; todas las demás entradas byte-idénticas. Dos replays idénticos JAR y reporte. 14 pruebas graph/quarantine/proyección OK.

| API | SHA plan | SHA JAR |
|---|---|---|
|27|2d6cc0168834fa5d1fe744990e0396e6d6c24fa927949b8049234ecac7ce7b86|b2f190430b3d84cde8752fb7032f1248d22271f6bfa8ac9df29c77f44d401123|
|28|972c72442acbba69ff2fb5bf770e637cd1962823a1c826232a1bc39581d7938c|b1f1d8e100b3fefc3ff8fa8340a86aa9bcccb0d3d77c3ddd46507b4f693bb4b5|

Oracle de fuente Doclava histórica: 27=4201/4201 clases,59404/59404 miembros; 28=4330/4330,61139/61139. Comparación contra baseline sin pérdidas ni recuperaciones. Estas cifras son distintas del oracle público independiente anterior (27:4192/4192 clases,58930/58952 firmas; 28:4330/4330 y60837/60868), cuyo archivo completo no se ha vuelto a descargar. La preservación byte a byte excepto Signature y los descriptores íntegros demuestra que dichas diferencias permanecen sin cambios, no que hayan sido resueltas. Se conservan 22/31 diferencias previas sin fabricar miembros.

## Pruebas de compilación

Javac17 -source 8 -target 8 -bootclasspath y WASM 2ce9b1d SHA `ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836`. 15 testigos por API: 13 coinciden, positivos y negativos BiFunction/Predicate/Function correctos, negativos sin clase. DefaultFunctionProbe compila ambos. Javap WASM comprueba invokeinterface andThen/applyAsInt e invokestatic identity. Las dos divergencias conocidas se mantienen: DefaultArgumentBad aceptado WASM/rechazado javac, FunctionDefaultGood rechazado WASM/aceptado javac. ImageDecoder sólo como tipo: rechazado en 27 sin .class, aceptado en 28 por ambos. No se ejecuta código. Sin nuevas descargas, compilación Go, catálogo, pin ni publicación; retiradas sólo copias replay propias después de cmp.

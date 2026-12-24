# Arrays: reparación de cuatro conflictos con prueba fuente + SDK público

Base §284 API34/35 fijada. Fuente AOSP libcore-current.txt exacta de ambos niveles SHA `2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171`. Google Android34 android.jar local SHA `6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad` como referencia independiente; no binario de Google empaquetado. Los 29 métodos candidatos de Arrays (owner no genérico, super Object y sin interfaces) tienen exactamente las mismas Signatures en extractor de la fuente y classfile oficial API34. Fuente API35 byte-idéntica, y owner/descriptor y flags corroborados separadamente contra su baseline; la referencia binaria es API34, no se afirma disponer del oficial35.

Cuatro conflictos anteriores son errores de metadata: `compare(Comparable[],Comparable[])`, variante de rangos, `parallelSort(Comparable[])` y variante de rangos. Signature anterior contiene `<T:Ljava/lang/Comparable;>` raw e incorrecto tipo de bound; declaración auténtica contiene `<T::Ljava/lang/Comparable<-TT;>;>` (bound de interfaz `Comparable<? super T>`). Se reemplazan sólo esas cuatro Signatures, sin perder descriptor ni tocar método/flags/Code. Se conservan los bytes CP previos y se añade UTF8 si hace falta; sólo se cambia el índice del atributo existente; inversión comprueba bytes originales exactos. Tras reparación, se ejecuta el contrato general completo de `apply_utility.plan_utility`, que admite whole-owner 23 adiciones (2 iguales permanecen), incluido `asList([Ljava/lang/Object;)Ljava/util/List;` con `<T:Ljava/lang/Object;>([TT;)Ljava/util/List<TT;>;`. No se abre un portillo para miembros raw/inferidos ni se relajan conflictos de otros owners. Verificador independiente compara todas las entradas/atributos y exige cambios de Signature exactamente 4 sustituciones/23 adiciones en Arrays. Por elección explícita, las 4 firmas erróneas antiguas no se preservan como valor semántico; todos los demás bytes/atributos y descriptores se conservan.

## Reproducción

Con a=34/35, src=fuente fijada, X=extractor, b=JAR utility2 previo, off=JAR oficial34 fijado, P=salida nueva, G=generador existente y oracle=oráculo histórico público:

```sh
python tools/androidjar/signaturemeta/repair_arrays.py "$a" "$src" "$X" "$b" "$off" > "$P/plan.json"
python tools/androidjar/signaturemeta/repair_arrays.py "$a" "$src" "$X" "$b" "$off" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$oracle" -audit-jar "$P/sdk.jar" -audit-jar-base "$b" -audit-json -audit-detalle > "$P/delta.json"
```

| API | SHA plan | SHA JAR |
|---|---|---|
|34|083291ad2d71981c236e5e2b51ff8e2db8211292bc77d700d1411bb3b4212a75|433d922a983f0d5b3ab400393ce0da6346e46c6db4b2baa92a90dca2154c7762|
|35|166c8d643f6db42eff323bb67605e36ff55c5493cfce32781327db8e781e6a35|ca9ce4a4f6be4badd051033ed30d88e49d65e61393c4f4f4137f7c3f62695873|

Replays exactos JAR/reporte. Oracle 34=5714/5716 clases y78182/78216 miembros; 35=5972/5972 y81181/81183, cero delta. 23 tests Python pasan, nuevos tests rechazan Signature antigua no coincidente y cambio ajeno de flags. No descarga ni Go build.

## Testigos compiler

Javac17 -source 8 -target 8 -bootclasspath: cinco positivos y cinco negativos por API ahora coinciden 10/10 con control independiente Google34; `asList("a",Integer.valueOf(1))` asignado a `List<String>` antes aceptado con stub raw, ahora falla. WASM exacto f30ee40 SHA `0da1cecb5ed1aadabc1df274ead87c3aa9f4f64443053b8983ffaf94e3810492`: 6/10 por API (12/20 total); asList ambos testigos correctos, también CompareGood, ParallelSortGood, CopyOfBad, StreamGood. Cuatro divergencias del compilador: CompareBad y ParallelSortBad aceptan indebidamente array de Other que implementa Comparable<Integer>; CopyOfGood rechaza retorno `Object[]` a `String[]` aunque fuente `Arrays.copyOf(T[],int):T[]`; StreamBad acepta `Stream<Integer>` desde `String[]`. Testigos/logs entregados al frente compiler, sin alterar metadata para esconderlos. No se ejecutan los casos ni se amplía otra familia en este lote.

## LambdaMetafactory: no es hueco de API pública

Las fuentes públicas libcore-current.txt API34/35 y oracle pin no declaran LambdaMetafactory. JAR oficial Google34 exacto tampoco contiene `java/lang/invoke/LambdaMetafactory.class`, igual que los JAR candidatos. Compilación javac bootclasspath oficial de tres lambdas válidas del diferencial (`lambda-explicit-type-good`, `lambda-function-return-good`, `lambda-predicate-return-good`) falla rc3 sin .class, mismo diagnóstico fatal «Unable to find method metafactory» que stub previo. Es un límite del contrato de bootclasspath/comparación javac; no prueba API pública faltante ni autoriza exponer clase interna. No se inventa clase ni método ni se exporta metadata. Comparador host `--release8` sirve como referencia Java SE separada del bootclasspath Android; una ruta de lowering/desugaring del compilador queda fuera de este cambio. No descarga, compilación Go, publicación, catálogo, pin ni modificación compiler/runtime. Retirados sólo replays temporales propios tras cmp.

# API29/30: flags interface y piloto Signature aislado

Fuentes combinadas históricas `current.txt` exactas API29 etiqueta android-10.0.0_r1 SHA `542d4115065177ec3872f4de3757d1d5607411c918ce433e0024713fd8009aee`; API30 android-11.0.0_r1 SHA `6d47e06890825e07701ab909a2d0d0dd9ce70e2110358b1df353379aa2c38418`. Baselines originales respectivos `c8eb5aec0269fb0d7becf6afc8c3c41c40ce6b250275857ed3beea2c8624c943` y `c8c2ffe34b199956ebc0b3503ad881e11f3c9f4719bf7b5f4d4bccbe8e8dcbf4`. Generador existente SHA `5c4417f89c1673194eb563e5bc0ae104359c804adb6797ae2a6a7f1ee0d5e7ae`, sin descarga ni Go build.

## Fuente incompleta: no inventar T

Las líneas 17375/17926 declaran el constructor de OutputConfiguration con `Class<T>` sin declarar T en método ni clase. El oracle y el classfile confirman únicamente el descriptor borrado `(Landroid/util/Size;Ljava/lang/Class;)V`, no el ámbito de T. No hay fuente Java específica local que resuelva la discrepancia. La transacción verifica el digest original, el único error exacto y la línea textual, conserva el error en el reporte, aísla el owner y todos los owners de candidatos que lo referencian directa o transitivamente. Cualquier otro error o línea diferente rechaza la transacción. Pruebas verifican propagación y fail-closed. API29 excluye 4 owners/14 métodos, API30 5 owners/17 métodos; sus classfiles completos permanecen byte-idénticos a los baselines. Ninguna firma del constructor inferida. El resto conserva el grafo y todas sus exclusiones.

## Reproducción

Con L=perfil local api29 o api30, a=29 o 30, t=etiqueta exacta anterior, P=salida nueva, G=generador y X=extractor existentes:

```sh
"$G" -api "$a" -tag "$t" -in "$L/base" -preserve-interface-code -out "$P/interface"
python tools/androidjar/verifica-interface-code.py "$L/plain/android-stub-$a.jar" "$P/interface/android-stub-$a.jar"
python tools/androidjar/signaturemeta/apply_legacy_graph.py "$a" "$L/base/current.txt" "$X" "$P/interface/android-stub-$a.jar" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py "$a" "$L/base/current.txt" "$X" "$P/interface/android-stub-$a.jar" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$L/oracle.txt" -audit-jar "$P/sdk.jar" -audit-jar-base "$L/plain/android-stub-$a.jar" -audit-json -audit-detalle > "$P/delta.json"
```

| API | Interface corregidas / métodos | SHA etapa interface | SHA plan | SHA JAR final |
|---|---|---|---|---|
|29|80/325|46216e052571d747f205dbb36cb9e0e7464df4222affc173a24943985675736f|d636b8182bc13cd97194bc0e06b061ff9b7e1c7ac875f9e2f227baefa02c76a7|73dfd1af5f32f6d4ea4524c8267110230484f066a62cbeb6b3f1e736000aad0d|
|30|87/373|a8b7bdbed1964b7cf89ba9088c26580ef36ffbfaf640b93979152bb2d75c47a6|fb7b462e495d94abb91a00d81237edf92875c86d18dd54171251b067429f1fd2|0b74ccef0bdbc7a0d9c93729eee87b5b82be8e3dd785990ee7074d16ba192fda|

Ambos replays interface idénticos JAR y procedencia; verificador comprueba únicamente corrección de flags y cuerpo inerte. Ambos replays finales idénticos JAR y reporte; inversión exacta de cada Signature. Misma clausura AbstractMap$SimpleEntry, 8 clases y 37 métodos en cada API, sin adivinar referencias. Tras cuarentena API29: 448 clases candidatas (312 add,136 jerarquía distinta), 2882 métodos (2840 add,21 equal,19 conflict,2 owner-prerequisite), 246 owners rechazados. API30: 466 clases (322 add,144 jerarquía distinta), 3055 métodos (3012 add,22 equal,19 conflict,2 owner-prerequisite), 260 owners rechazados. Oracle API29 4526/4526 clases,63738/63738 miembros; API30 4742/4742,67084/67084. Cero pérdidas/recuperaciones de descriptores. 11 tests graph/quarantine OK.

Compilación: javac17 -source 8 -target 8 -bootclasspath y WASM2ce9b1d SHA `ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836`. 19 casos por API: 17 coinciden por API. Dos discrepancias conocidas en cada una: DefaultArgumentBad acepta WASM indebidamente; FunctionDefaultGood rechaza WASM, javac acepta. DefaultFunctionProbe, DefaultDispatchGood y StaticDispatchGood aceptan ambos, negativos genéricos sin clase. OnBackInvokedCallback ausente en ambos. Nuevo fixture Newer30Boundary sólo tipo WindowInsetsController: rechazado en 29 sin clase, aceptado en 30 por ambos. Ningún acceso a cámara, dispositivos ni servicio; no se ejecuta código. Retiradas únicamente copias propias temporales/intermedias tras cmp. No publicación, catálogo, pin ni cambio compilador.

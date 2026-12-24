# §665 — Piloto de metadatos Signature API34/35

Aplicación opcional y privada sobre candidatos §660 (previo API34:
40de4dfc3b030b790498a848a44587c954dad5a69c21f9ad7084d7424bf9d47e;
API35: 9783cc64c4d59a5778e1f79ac3c307d891e7a4cae36d4e2da13c4b33126346ed).
Se verificaron los manifiestos AOSP 34 y 35 completos. La fuente
libcore-current.txt coincide byte por byte en ambos manifiestos, SHA256
2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171.
El extractor de 00acb52 se incorporó sin cambios. No se añade código runtime.

26 firmas de clase y 170 firmas de métodos por API: interfaces
funcionales, Iterable, Comparable, Collection, List, Map, Entry,
ArrayList y dependencias enumeradas por el allowlist. Se omitieron los
dos métodos Collection.stream/parallelStream por falta de Signature
genérica revisada de Stream. Todo tipo parametrizado citado debe tener
Signature seleccionada compatible o ya coincidente. No se alteran
firmas existentes. Los candidatos fuera del piloto no se aplican.

Reproducción: compilar extractor desde tools/androidjar mediante
`go build -o /ruta/signaturemeta ./cmd/signaturemeta`; usar
`python signaturemeta/apply_pilot.py API /ruta/libcore-current.txt
/ruta/signaturemeta /ruta/base.jar /ruta/new.jar`.
La salida de JSON enumera clases, firmas añadidas y omisiones.
Dos ejecuciones originales y una tras corregir gestión de temporal
produjeron los mismos bytes y reporte:

* API34 b62f47363c632de281595e2389f8f67870027211c62e7cc07065f39768709448
* API35 43f8bbcf95b74a4413c771128f8be2649748443ae547f5ac0ee83e43dfbcd5a5

Exactamente 26 entradas .class de cada ZIP cambian, resto idéntico.
Las modificaciones se revierten dentro de la transacción comparando
todos los bytes originales de la clase (incluido CP, atributos de campo,
método y clase). Se rechaza sobrescritura de Signature de clase y método
ya presentes. Auditoría con oráculos congelados: API34 5714/5716 clases,
78182/78216 firmas; API35 5972/5972 clases, 81181/81183 firmas; cero
pérdidas y cero adiciones de descriptores directos en ambos. Suite Go
androidjar y signaturemeta (incluido javac) verde.

## Compilación (API34 y API35)

Mismos resultados para los dos niveles, javac 17 bootclasspath real,
-source 8 -target 8 -proc:none; WASM 8b72503 SHA
e83d5eecd956ff966fc856038e228c82a561b5da7268b0f8f4b1da3701aabbf3.
Código de testigo en signaturemeta/fixtures/pilot.

| Testigo | javac base | javac piloto | WASM base | WASM piloto |
|---|---|---|---|---|
| PredicateGood (anónima) | rechazo | acepta | rechazo | rechazo |
| PredicateBad | rechazo | rechazo | acepta | acepta |
| ListGood | rechazo | acepta | rechazo | acepta |
| ListBad | rechazo | rechazo | acepta | acepta |
| MapGood | rechazo | acepta | rechazo | acepta |
| MapBad | rechazo | rechazo | acepta | acepta |
| RawGood | acepta | acepta | acepta | acepta |
| PredicateNamed | no probado | acepta | no probado | acepta |
| PredicateCall | no probado | acepta | no probado | acepta |

Javap de ListGood/MapGood WASM confirma llamadas con descriptor borrado
y checkcast String. Predicate anónima falla en WASM por obligación
test(Object) no implementada, mientras clase nominal pasa. Los tres
negativos de argumentos de tipos genéricos pasan erróneamente en WASM;
por ello el piloto no se considera paridad completa. Se comunica al
frente compilador independiente. No se mueve pin, catálogo ni publicación.

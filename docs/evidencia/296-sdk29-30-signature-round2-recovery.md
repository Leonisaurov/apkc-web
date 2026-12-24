# API29/30: recuperación de la segunda ronda Signature

El árbol recuperado de APKC Web conserva §280, pero no la ruta de
segunda ronda para API29/30. Se reabre **solo** con los dos JAR de
primera ronda fijados en §280; no se inventan declaraciones ni se
reutiliza inventario de otra API. El mismo aislamiento transitivo del
constructor OutputConfiguration se exige antes de formar el grafo.
Presupuesto: 16 classfiles modificados y 120 firmas de método; el
selector acepta cierres completos, no recorta dependencias.

## Reproducción privada, no distribución

1. Obtener el perfil de ocho fuentes históricas mediante
   `bash tools/androidjar/descarga-aosp-anterior.sh 29 PRIVATE_API29` y
   su equivalente para 30. La descarga proviene de Gitiles AOSP y
   verifica cada SHA de `tools/androidjar/aosp/{29,30}.sha256`.
2. Usar los binarios locales de generador androidjar y extractor
   signaturemeta del árbol fuente recuperado (el generador previo de
   §280 tenía SHA 5c4417f89c1673194eb563e5bc0ae104359c804adb6797ae2a6a7f1ee0d5e7ae).
   Una reconstrucción de herramientas solo es aceptable si las
   salidas intermedias verifican sus digests históricos; no sustituir
   un JAR local por uno de Google ni por otro nivel.
3. Ejecutar:

```sh
bash tools/androidjar/signaturemeta/replay_legacy29_round2.sh \
    29 PRIVATE_API29 /path/to/androidjar /path/to/signaturemeta PRIVATE_OUT29
```

Repetir para 30 con otro directorio nuevo. La ruta comprueba JAR
original, flags de interface, SHA del plan de primera ronda y JAR
de primera ronda, hace dos dry-runs de segunda ronda idénticos,
exige exactamente 16/120, aplica con digest del plan, compara la
salida con SHA recuperado histórico, compara segundo replay y exige
cobertura del descriptor oracle de la misma versión. La escritura
existente preserva entradas ZIP, verifica la inversión byte exacta
de atributos nuevos y prohíbe reemplazar Signature existente.

| API | SHA256 JAR esperado y medido, idéntico al checkpoint anterior |
|---|---|
|29|361f3ca837de60429c7691e6142868ac871725587e111805f76cd68a8c7f12d2|
|30|a60698fcff1b6e1f125152a9ab143f4d618ff98a978fdefd5caad7ff6ca29d6f|

Esta restauración no ejecuta código de los JAR ni valida todavía el compilador WASM. Las pruebas de ruta pueden
ejecutarse en `tools/androidjar/signaturemeta` con
`python3 -m unittest test_legacy_graph test_graph`. Para afirmar
cobertura compilatoria se requieren además los testigos históricos,
javac17 con el candidato como bootclasspath y un APKC WASM de pin
verificado, con negativos sin archivo .class; no usar la JVM del
anfitrión como oracle de APIs Android. No se publica ni cambia
el catálogo de SDKs.

## Evidencia real de reproducción recuperada

Go 1.24.2, `GOMAXPROCS=2 go build -buildvcs=false -p 1` en
`tools/androidjar`, desde árbol recuperado
88a0a8c0670695d3750dd1dcd2170aec5da0452f:

* generador SHA 5da9a666001bb29e34b83bab0adb9bb78b0e919e46c8c76e86634ab7136d3199
* extractor SHA cfb79f7bd947da4cfdc1139312f52613a5498dcf525448256e2c2c93d93e787d

Herramientas reconstruidas distintas en hash binario de las previas,
pero cada perfil de 8 fuentes, JAR original, JAR de interfaz,
plan y JAR ronda1, y JAR final ronda2 coinciden con los digests
históricos exactos. Ambos procesos terminaron 0. Se comprobaron por
duplicado planes, JAR y reportes de ronda2. El plan recuperado
se ancla también en el replay a los SHA medidos:

| API | SHA256 plan2 | clases / métodos Signature | clases oracle | miembros oracle |
|---|---|---:|---:|---:|
|29|b8c5dc97f855f490ec8524211f31895418669399be1ad96c206bd92f8da70b89|16 / 120|4526/4526|63738/63738|
|30|9b7b568b5dda1b726edf9f80b4314ea6e00bd5a4fce4fc9cc7275d0f389432ed|16 / 120|4742/4742|67084/67084|

Ambos descriptor oracle mediante `-audit-exigir`: cero clases o
miembros faltantes, cero pérdidas/recuperaciones respecto a ronda1.
En ambos se seleccionan los cierres AtomicIntegerFieldUpdater,
ChronoLocalDate, AtomicLongFieldUpdater, LongSparseArray y TypeEvaluator,
por separado desde fuente histórica. No se adivina firma faltante.

Suite Python completa `unittest discover`: 26/26. Prueba de replay
rechaza API no soportada (exit 2) y perfil sin archivos (exit 1),
en ambos casos sin crear directorio de salida.

Javac OpenJDK 17.0.12+7 con `-source 8 -target 8 -bootclasspath`
contra cada round2.jar: 8/8 decisiones esperadas de cuatro testigos
nuevos, `fixtures/legacy29round2`:
EvaluatorGood y SparseGood producen una clase, EvaluatorBad y SparseBad
rechazan Integer incompatible con String y no producen .class.
Son pruebas estáticas; no se ejecuta el código compilado.
WASM de APKC sigue pendiente de pin verificado, y no se ha publicado,
instalado ni distribuido ningún JAR, herramienta o fuente descargada.

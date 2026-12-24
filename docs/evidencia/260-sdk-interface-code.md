# §659 — Representación default/static de interfaces en el SDK

**Medición:** 2026-12-22 UTC. La fuente pública de libcore fijada declara
métodos default y static en interfaces. El escritor marcaba todos los
métodos de interfaz como abstract, incluso los static y default;
se perdía la semántica Java de herencia. La opción conserva los
modificadores de la fuente y solo agrega un atributo Code mínimo que
falla de inmediato (aconst_null; athrow). No hay implementación de
interfaces ni runtime funcional. Métodos genuinamente abstractos
y anotaciones no se modifican.

| API | Interfaces cambiadas | Métodos corregidos | Cambio inventario |
| --- | ---: | ---: | ---: |
| 34 | 133 | 583 | ninguno |
| 35 | 135 | 590 | ninguno |

El auditor binario comprueba cabeceras, campos y constantes, métodos,
descriptores y atributos; los únicos cambios permitidos son quitar
ACC_ABSTRACT y añadir ese Code exacto a métodos de interfaz no anotación.
Las otras entradas son idénticas byte a byte. Javap -v muestra
ACC_PUBLIC (default) o ACC_PUBLIC/ACC_STATIC (static), con descriptor intacto.
Dos reconstrucciones habilitadas son idénticas; con opción deshabilitada
se reproduce exactamente el JAR y PROCEDENCIA.md anterior.

* API34 SHA-256: `40de4dfc3b030b790498a848a44587c954dad5a69c21f9ad7084d7424bf9d47e`
* API35 SHA-256: `9783cc64c4d59a5778e1f79ac3c307d891e7a4cae36d4e2da13c4b33126346ed`

## Compilación no ejecutada

Con javac 17 y `-source 8 -target 8 -bootclasspath android-stub-N.jar`
para usar realmente java.* de nuestro JAR, por cada API:

* InterfaceDefaultWitness implementa la interfaz Predicate y solo
  proporciona su método genuinamente abstracto: previo rechaza,
  candidato acepta.
* InheritedRandomWitness usa un método público heredado de
  SplittableRandom: previo rechaza, candidato acepta.
* InterfaceAbstractNegative omite el método genuinamente abstracto:
  previo y candidato rechazan sin emitir clase.

Go/WASM anterior y candidato corregido
(SHA 950c41e3a00ba887637a711c32010425df91a1a14f7d687a2bc92a5e8afea988)
aceptan y emiten clase para los tres testigos, incluso el negativo.
Es una discrepancia independiente del compilador: no detecta la
obligación de implementar el método abstracto. No se ejecutó bytecode.
38 pruebas Go del generador aprobadas.

## Reproducción

Entradas fijas de §658 (API34) y §657 (API35). Añadir
`-preserve-interface-code`, escribir en un nuevo directorio y comprobar:

```sh
python3 tools/androidjar/verifica-interface-code.py "$base" "$jar"
go -C tools/androidjar test -count=1 ./...
```
Sin publicación, catálogo ni pines.

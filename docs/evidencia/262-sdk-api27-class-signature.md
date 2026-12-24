# §661 — Firma genérica de Class<T> API27

**Medición:** 2026-12-22 UTC. La fuente base pública fijada Android 8.1
y el inventario público declaran la misma cabecera Class<T> con los
mismos cuatro tipos interfaz. El escritor no emitía el atributo
Signature de la clase. La opción `-restore-class-typevar27` verifica
ambas entradas fijadas, los tipos interfaz y parámetro de origen,
y añade únicamente esa firma JVM de clase. No pretende ser un
generador general de firmas genéricas.

Se modifica exactamente java/lang/Class.class. No se añade, elimina ni
cambia miembro declarado alguno. Cobertura directa sigue 4192/4192
clases y 58925/58952 firmas. JAR y PROCEDENCIA.md reproducibles.
SHA-256: `b9352a6ce731a320df725a579fc31a586db6ae8140ae57995f7ca2e2b2e78c89`.

Javap -v confirma el parámetro T con Object y las interfaces de origen.
Javac 17 con bootclasspath del JAR API27:
el testigo Repeatable27Witness.java, que declara una anotación repetible
con contenedor de metadata concordante, es rechazado por el previo (Class
raw), aceptado por el candidato (3 clases). Repeatable27Negative.java,
con contenedor de metadata Documented incompatible, se rechaza
explícitamente con candidato sin clases. Los testigos no se ejecutan.
38 pruebas Go anteriores continúan pasando.

Mantener las entradas de §660 y añadir `-restore-class-typevar27`,
generar dos veces y verificar con `-audit-api` que no hay ganancias
ni pérdidas de inventario. Sin publicación, catálogo ni pin.

## Extensión API28 con fuentes propias del nivel

La receta existente se valida también para API28 con los seis archivos
libcore/ojluni de Android 9 r1 (commit
`5c2be05f23f66028ccebfd7de64a3673fee6e509`) y el inventario público
de API28. `descarga-jdk-annotations27-aosp.sh 28 DIR` prepara sus firmas.
Las opciones históricas `-jdk-annotations27-aosp DIR` y
`-restore-class-typevar27` conservan sus nombres para compatibilidad,
ahora admiten 27 y 28, seleccionando las fuentes por nivel.

El JAR de catálogo API28 reproducido tiene SHA
`27fdb37bd664ed49be8227fb532045f1f3465fd97649eb703a6bae4eb9d41c31`,
4330 clases, 60792/60868 firmas. Kit previo completo reproduce SHA
`11eef80aded654bea4a511282ef64b5faf543ca65aeaf5876ae767d8a99e6de0`,
60829/60868 firmas. La opción de interfaz §659 corrige 75 interfaces,
296 métodos. El nuevo kit recupera cuatro firmas de anotación y
firma genérica Class<T>, quedando 60833/60868, 35 diferencias.
Solo cambian siete clases (Class y seis anotaciones); seis
constructores ficticios solo-JAR se eliminan y se añade aviso.
Sin pérdidas auditadas. Dos reconstrucciones idénticas, SHA
`013207a8c1ce431e30d06f071ff4168c493f8f0700cc39d2b47e934fb78d9d80`.
Javac bootclasspath acepta el testigo de anotación repetible válido
(3 clases) antes rechazado y rechaza negativo sin clases. WASM
del candidato compiler (SHA 764fb48899198277cf8a53c51e7725dafa953b52820a31d8eca06b65e5b4b758)
acepta positivo y negativo tanto antes como después; no se afirma
esa validación semántica. No se ejecuta código.

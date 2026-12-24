# §664 — FlakyTest verdadero en API27

Fuente Android 8.1 r1 fijada, frameworks/base
250714c67ba9d2029bc88284672949a87b243b9a,
legacy-test/src/android/test/FlakyTest.java (Apache 2.0).
La declaración coincide con inventario público 27 fijado:
anotación Deprecated, RUNTIME, METHOD e int tolerance() default 1.
Se recupera el descriptor ()I y se elimina el constructor ficticio
de una clase ordinaria que interpretaba mal Doclava antiguo.
No cambia ninguna firma pública previa ni otra entrada del JAR.
No se ejecutan pruebas mediante esta anotación.

Añadir al comando §663 API27 `-flaky27-aosp DIR`, preparando
`descarga-proyecciones-legadas-aosp.sh 27 flaky27 DIR`.
Dos generaciones idénticas (JAR y PROCEDENCIA).
SHA256 JAR c83e2ce8f6a6ca489108ebf38ef992ae7bcdc47a524c329c12cf7766624c0926.
Javap confirma flags 0x2601, método 0x0401 y atributo AnnotationDefault
entero 1, dos metaanotaciones y Deprecated. 38 pruebas Go pasan.

Inventario API27: 4192/4192 clases, 58930/58952 firmas. De 22 diferencias
directas, 17 ya accesibles por herencia, 4 protegidas en clases finales
y una constante R.attr de cutout no corroborada por fuente exacta.
No se inventa.

Javac bootclasspath: @FlakyTest sin valor y con tolerance=2 aceptados;
tolerance="bad" y aplicación a un campo rechazados. APKC WASM privado
764fb48899198277cf8a53c51e7725dafa953b52820a31d8eca06b65e5b4b758
acepta ambas declaraciones válidas pero también los dos negativos.
Queda registrada esta brecha del compilador de anotaciones; no es un
fallo de generación de la clase ni se afirma equivalencia semántica.
No se modifica catálogo, pin, publicación ni runtime.

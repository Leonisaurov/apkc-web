# §658 — Corrección comprobada de descriptor anidado API34

**Medición:** 2026-12-22 UTC. Las declaraciones públicas AOSP fijadas
para Wi-Fi (fuente base API34) y el inventario público de API34 corroboran
un retorno de clase anidada. La generación previa había emitido una ruta
de tipo no existente en vez de la clase interna JVM real. La corrección
es optativa, exige coincidencia de fuente e inventario, existencia
efectiva de la clase interna en el catálogo y una única firma candidata.
No cambia parámetros, modificadores ni otros miembros.

Comparación de JAR: **exactamente una entrada de clase cambia**.
Se sustituye un descriptor erróneo solo-JAR por el descriptor válido.
No se declara adición pura ni conservación de ese descriptor incorrecto.
La auditoría no pierde firmas públicas de inventario, suma una y reduce
en uno las firmas solo-JAR. API34 queda 5714/5716 clases y
78182/78216 firmas; API35 inalterada, 5972/5972 y 81181/81183.
Javap -p -s -constants confirma que solo cambian las dos líneas
correspondientes al nombre de retorno y su descriptor JVM.
SHA-256 JAR API34: `450733412e9cde5b902d61a23cd4a3c84cf073e0cf36c2b48e9a3fd8f65b939e`.
Dos reconstrucciones y reconstrucción final tras prueba unitaria
dan JAR y PROCEDENCIA.md idénticos.

## Verificación

Repetir §657 para API34, añadir `-repair-wifi34-nested`, auditar contra
el candidato sin esa opción. Javac 17.0.12 rechaza el testigo de tipo
con el candidato anterior y lo acepta con el corregido. Go/WASM anterior
y corregido (SHA 018164e42de3bfee10ee30dea7079499d7040a1514e8b7b2bd2e6cc8e21c312b)
aceptan ambos: javap -c del bytecode no ejecutado revela que el anterior
todavía referencia el descriptor incorrecto; el resultado con JAR nuevo
referencia la clase interna auténtica. No se afirma que Go/WASM rechace
correctamente el descriptor inválido. 37 pruebas Go pasan, incluida
prueba negativa de tipo anidado no demostrado.

## Diferencias residuales relevantes

Los dos descriptores faltantes de API35 se declaran en superclases, no
en subclases en la fuente pública fijada. Se comprobó en javac que
ambos son accesibles por herencia; no se fabrican declaraciones duplicadas.
API34 tiene una discrepancia análoga de dibujo, accesible vía superclase.
En una prueba independiente de javac con el JAR como bootclasspath,
Provider.get se resuelve como heredado, pero SplittableRandom.nextInt(int)
se rechaza pese a declaración default en la interfaz de origen; se
mantiene como brecha real de compatibilidad y no se inventan métodos.
Las dos anotaciones MediaDrm API34 no están declaradas en la fuente
pública original localizada. No se reconstruyen a partir del oráculo.
Sin publicación, catálogo, pines ni ejecución de Wi-Fi.

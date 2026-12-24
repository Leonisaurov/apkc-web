# §660 — Reconstrucción API27 y anotaciones estándar

**Medición:** 2026-12-22 UTC. El JAR base de fuentes fijadas reproduce
exactamente la huella histórica del catálogo Studio
`1e35fd411b9c4fee48e1da540b15e778ae496353988e1ad9d9f38b3f9145c01d`:
4192/4192 clases y 58821/58952 descriptores. Con todos los perfiles
históricos NFC/texto, lint, ViewDebug, Dalvik y strings se reproduce
dos veces el JAR de 58921/58952 firmas, SHA
`d66eb036941f3e6ad2a367cee29976bf0c13dce7e335248f241e591488223ba9`.
La opción de interfaces §659 corrige 71 interfaces/283 métodos con
idéntico inventario; SHA `6922c09981e02c34ec91e0473e40ed48566e245de8c6746935647614efdf6037`.

El nuevo perfil lee seis declaraciones estándar de libcore/ojluni
Android 8.1 r1, commit `6b815ed6cde82df78ed12a60e4b9acfcc3fe9412`,
sus metadatos y aviso original GPLv2 + Classpath Exception. El oráculo
se limita a contrastar declaraciones. No incluye implementación.

* 4 firmas adicionales, 58925/58952 (27 diferencias de inventario).
* Se restauran tipos y metadata de SuppressWarnings, Repeatable,
  Retention, Target, Documented e Inherited; se eliminan explícitamente
  6 constructores ficticios solo-JAR. No se pierden firmas auditadas.
* Solo cambian esas seis clases y se añade NOTICE-jdk-annotations.
* Dos reconstrucciones producen el mismo JAR y PROCEDENCIA.md.
* SHA-256 JAR: `e55d09535c8624092af09e54051ceb2dcea6d136c7e84b519146d51cc75c8a26`.

Javac 17 con bootclasspath del JAR previo rechaza el testigo de
anotaciones; el candidato acepta el positivo de SuppressWarnings,
Documented, Inherited, Retention y Target; el negativo de objetivo
inválido se rechaza sin clases. Javap -v demuestra Signature de
Repeatable.value y anotaciones meta. Un testigo suplementario con
Repeatable sigue fallando en javac porque el JAR aún no representa
java.lang.Class<T> como clase genérica. El WASM nuevo (SHA
950c41e3a00ba887637a711c32010425df91a1a14f7d687a2bc92a5e8afea988)
acepta positivo y negativo tanto en el JAR previo como en el candidato;
no se afirma validación de destino de anotaciones en WASM.
38 pruebas Go aprobadas.

## Reproducción

Mantener perfiles históricos y §659, añadir:

```sh
bash tools/androidjar/descarga-jdk-annotations27-aosp.sh 27 "$p/jdk27"
# Añadir -jdk-annotations27-aosp "$p/jdk27"
"$p/androidjar" -audit-api "$p/jdk27/jdkannotations27-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle
go -C tools/androidjar test -count=1 ./...
```

El catálogo de Studio no cambia. No se publica ni se ejecuta ningún JAR.

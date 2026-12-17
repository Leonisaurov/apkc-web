# Incorporación de niveles anteriores

Cada fila es una etiqueta exacta candidata de AOSP. Un HTTP 200 en una
ruta no verifica su contenido ni prueba que el JAR resultante sirva.

| API | Etiqueta candidata | Ruta de la firma de framework por confirmar en contenido |
| --- | --- | --- |
| 27 | `android-8.1.0_r1` | `api/current.txt`; candidato reproducible local |
| 28 | `android-9.0.0_r1` | `api/current.txt`; candidato reproducible local |
| 29 | `android-10.0.0_r1` | `api/current.txt`; candidato reproducible local |
| 30 | `android-11.0.0_r1` | `api/current.txt`; candidato reproducible local |
| 31 | `android-12.0.0_r1` | `core/api/current.txt`; candidato reproducible local |
| 32 | `android-12.1.0_r1` | `core/api/current.txt`; candidato reproducible local |
| 33 | `android-13.0.0_r1` | `core/api/current.txt`; candidato reproducible local |

Para admitir una fila:

1. Comprobar en el manifiesto de la etiqueta la revisión de los repositorios
   `frameworks/base`, `libcore` y los módulos pertinentes. Comprobar el
   número de API de la revisión, no solo el nombre de la etiqueta.
2. Descargar y fijar los hashes del inventario público, el inventario de
   `libcore`, los identificadores de recursos exactos, los XML de atributos
   y los avisos aplicables. No reutilizar el inventario de otro nivel. Las
   ediciones antiguas pueden usar `public.xml` en vez de `public-final.xml`
   y otra sintaxis de firma. Resolver esas diferencias explícitamente.
3. Cotejar clases y miembros contra un oráculo exacto de ese SDK, conservado
   fuera del artefacto. Usar al menos una API exclusiva del nivel como prueba
   positiva y otra posterior como prueba negativa.
4. Exigir dos generaciones idénticas y compilar las plantillas con
   el nombre de API correcto. Un JAR apto para estas plantillas no implica
   que cubra toda la plataforma.

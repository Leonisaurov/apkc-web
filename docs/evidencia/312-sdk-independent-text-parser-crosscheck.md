# §312 — Cruce independiente del inventario de texto del SDK

No se alteraron los JARs privados medidos en §310–311. Se usó un lector de declaraciones Metalava independiente, que conserva cadenas entre comillas y balancea argumentos de anotación, y un lector de classfiles para verificar los miembros declarados. El oráculo de nivel es el mismo texto público fijado por SHA en §310–311. Se comprobaron cero tipos sin resolver y cero duplicados en estos tres inventarios.

| API | clases esperadas/emitidas | declaraciones del texto independiente | miembros coincidentes con JAR completo | faltantes | extras (no incluidos en el texto) |
|---|---|---:|---:|---:|---:|
| 31 | 5065/5065 | 70438 | 70409 | 29 | 2525 |
| 32 | 5071/5071 | 70518 | 70489 | 29 | 2528 |
| 33 | 5272/5272 | 73724 | 73693 | 31 | 2803 |

La comparación anterior del generador era completa **respecto de su subconjunto de texto reconocido**, no respecto de todas las declaraciones. La comparación independiente demuestra omisiones de análisis textual, no una diferencia de hashes ni una pérdida introducida por los perfiles. Se preserva la medición anterior con su denominador correcto.

El patrón aparece también en API34 y 35: comentarios `//` dentro de valores de cadena (por ejemplo constantes URL), anotaciones con paréntesis entre comillas y declaraciones adyacentes. Debe corregirse el análisis léxico de forma general y reauditar los niveles, no agregar miembros por nombre ni copiar el SDK oficial. La cobertura de clases no implica cobertura completa de miembros, genéricos, accesibilidad, recursos o comportamiento. No se publica ni se activa catálogo.

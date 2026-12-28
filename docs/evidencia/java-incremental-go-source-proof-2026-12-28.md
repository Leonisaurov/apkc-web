# Incremental Java en Go: frontera de seguridad y siguiente diseño

Fecha: 2026-12-28. Rama: `perf/go-incremental-source-proof`, creada desde el tip verificado
`a55dbaa0dc1519b84198e61f1ffa6909bab0fbad`. Este registro no declara una mejora ni cambia los
gitlinks de integración.

## Evidencia medida

En la ejecución Chromium/OPFS de 244 clases (248 `.class`, 73 192 bytes), el tiempo de `compile go`
fue 6 065, 7 355 y 6 507 ms para el incremental con una fuente editada; el build limpio midió
4 256, 3 914 y 4 096 ms. Las medianas son 6 507 ms y 4 096 ms. El compilador actual documenta el
motivo en `apkc/compilar.go`: cuando cambia cualquier fuente Java, el emisor Go compila el proyecto
completo porque resuelve referencias entre fuentes. Solo el caso sin cambios salta la emisión, tras
validar fuentes, classpath y roster de `.class`.

Las pruebas Chromium/OPFS de I4 en la misma fixture demostraron igualdad de salidas y 491/493
`code_item` reutilizados; la caché corrupta cayó a 0/493 y coincidió con el APK limpio. Eso califica
el dexado, no la reutilización de `.class`.

## Por qué no se activó una compilación parcial

`compilarProyectoJavaConClasspath` en `apkc/javaemisor.go` parsea y registra todas las unidades en
`ctx.propias` antes de preparar formales/supertipos y emitir. Filtrar la emisión por fuente es
posible solo si también se conserva ese registro global y se demuestra que las salidas de unidades
no cambiadas siguen válidas. El camino Go hoy guarda digests de fuentes, `ClassRoster` y
`AndroidJar`, pero no guarda `ClassAPI`, valores de constantes, ni un mapa fuente → clases emitidas.
`ClassAPI`/`ClassFields` y el índice de referencias de `classIndex` se actualizan en
`closeApiGap`, que es el cierre del camino javac.

Sin los tres datos faltantes, una edición puede añadir/quitar clases anidadas, mover una firma o una
constante, crear una ambigüedad de wildcard o cambiar la resolución de un tipo sin que el atajo
pueda decidir a quién recompilar. Un error al emitir solo el archivo cambiado tampoco prueba que
el build completo falle igual. Por eso no se debe escribir parcialmente `build/classes` antes de
un fallback completo exitoso.

## Diseño conservador recomendado

1. Versionar un estado Go nuevo con roster exacto de fuentes, classpath, digest del roster completo
   de clases, `ClassAPI`, `ClassFields`, dependencias observadas desde constant pools y mapa por
   unidad fuente de todas sus clases de salida (incluidas anidadas/sintéticas).
2. Rechazar el fast path si el estado falta/no se puede leer, el classpath o el roster de fuentes
   cambió, una fuente fue agregada/borrada, el roster de `.class` no cuadra o una entrada no se
   puede parsear. Todo eso invoca el compilador completo.
3. Para fuentes cambiadas, parsear y registrar todas las unidades y preparar globalmente el
   contexto como ahora; emitir solo las unidades cambiadas en memoria. Comparar para cada una el
   conjunto de clases de salida y sus `ClassAPI`/constantes con el estado previo. Si cualquiera
   difiere, descartar esos bytes y ejecutar el build completo. Esto detecta firmas, visibilidad,
   overloads, importes/supertipos efectivos, constantes y clases añadidas/eliminadas antes de
   tocar `build/classes`.
4. Solo al probar igualdad de forma/constantes y un roster intacto, escribir atómicamente los
   `.class` cambiados, actualizar su digests y conservar las otras clases. Ante error de parser,
   resolución, ambigüedad o estado, no convertir una prueba parcial en éxito: ejecutar el camino
   completo, que conserva sus diagnósticos.
5. Falsar body-only, llamadas indirectas, overload/supertype/import API changes, constantes,
   wildcard ambiguous/missing symbols, nested class add/delete, fuente add/delete y estado
   truncado. Cada caso seguro compara `.class`, `classes.dex` y APK entrada por entrada contra
   build limpio; cada incertidumbre exige recompilación completa.

La medida principal de coste de este diseño es el parseo/registro global de fuentes más verificación
del roster. El ahorro esperado está en la emisión (hoy repite todos los cuerpos), pero no se declara
hasta medir el prototipo frente a estos oráculos.

## Alcance ejecutado

Inspeccionados `compilarFuentesEnGo`, `clasesAlDia`, `classRosterSHA`, `compilarProyectoJavaConClasspath`,
`closeApiGap`, `classIndex`, `readClass`, `shapeOf`, `staleCallers` y `constantsMoved`. No se cambió
la semántica del compilador ni se corrieron suites amplias para este análisis. No hay commit de
código de compilación ni prueba de incremental Java nuevo; se requiere el diseño anterior para
seguir de forma correcta.

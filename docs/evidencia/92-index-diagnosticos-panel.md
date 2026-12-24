# §491. El Registro agrupa diagnósticos por aviso en una pasada

Fecha: 2026-12-01. `pintarLog` buscaba los diagnósticos de cada aviso con un `filter` sobre la lista
completa y buscaba cada aviso entre todos los cortes con `some`. Al acumular varias pantallas, esos
recorridos repetidos crecían como `O(avisos × diagnósticos)` y `O(avisos × cortes)`.

Ahora `indiceDiagnosticosPorAviso` arma un `Map` en una sola pasada, conserva la primera categoría
del aviso y agrupa los contextos distintos en orden de llegada. Un `Set` indexa los detalles de
corte. Pintar cada aviso consulta ambos índices sin volver a recorrer las listas completas.

`prueba.js` verifica categorías, callers distintos, deduplicación de contexto repetido y un lote de
24.576 diagnósticos con mensajes propios. `node prueba.js` terminó con `prueba: todo en orden`.

Alcance: es una prueba Node del agrupador y su lote sintético; no se ejecutó Chromium ni se midió una
sesión Android real. No hubo gate, `e2e.sh` ni publicación.

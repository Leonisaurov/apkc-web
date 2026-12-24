# Integración privada de compilador y generador SDK, diciembre 22

El compilador conserva exactamente el árbol de `64704cf4a168ac15d58d1052078204bfd8d3db16`
(incluye fixture SAM sintético documentado y las correcciones de constructores).
El generador standalone `tools/androidjar` se incorpora íntegro desde
`2bc53cd88aa65df93105534cb05f32a4dfe6760e` (SDK graph6). La rama de compilador
no había modificado ese directorio respecto a su base. El padre del SDK
`6d8659d` ya contenía perfiles históricos que no existían en la base del
compilador; no se mezclan otros archivos de esa historia ni se cambian el
catálogo, el SDK publicado o Pages.

Las evidencias SDK se conservaron en sus rutas originales sin reemplazar
el índice de evidencia del compilador. Este checkout privado no es una
publicación ni certifica cobertura runtime. Las pruebas del compilador y
del generador se deben ejecutar contra los oráculos ya fijados; no usar
un SDK descargado sin comprobar su procedencia.

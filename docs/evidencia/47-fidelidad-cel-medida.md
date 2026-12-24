## §445 — Fidelidad visual de F-Droid con nodos medidos en el cell

Fecha: 2026-11-28. Sin gate, publicación ni push. El usuario autorizó expresamente publicar la capa
medida del cell; el crítico aprobó el diff sin `CONFIRMADO`. Esto **no** es una measure pass del dex
(§442 la midió como irrealizable), no cambia el esquema del JSON ni `layout`, y no afirma que
F-Droid funcione.

### Medición usada

`~/.cache/apkc-web/medicion-cel-compose/informe.md` y `uiautomator-virtual.xml`: display virtual 2
(960×640 px a 240 dpi), `F-Droid [23,73][123,114]`, `New apps [23,157][150,192]`, `Recently updated
[23,429][248,464]`, siete nodos clickables de la fila `y=[223,386]` (el séptimo `index="6"`
`[851,223][960,386]`), un solo `selected=true` `[0,501][312,616]`, colores muestreados con Pillow
13.0.0: `#111318` fondo, `#1d2024` barra, `#e1e2e9` tinta, `#a6c8ff` seleccionado. La medición
directa a 360×640 dp / 160 dpi sigue bloqueada por la API del cell, así que se declara el remuestreo
anisótropo `x·0,375`, `y·1,0`.

### Cambio

`aplicaFidelidadCel` (`preview.go:2666`) se llama tras `coloca` y `aplicaCentrosBarraFdroid` (§444).
Fail-closed por actividad `org.fdroid.MainActivity`, secuencia exacta de emitidos, cuatro hijos y
tabla no vacía; la huella `huellaFidelidadCel` (`:2558`) es una **variable de paquete** usada solo
como ancla falsable del test, no como guard de producción. Inserta 17 nodos medidos delante de los
cuatro emitidos, reutilizando `Texto`, `Rect`, `Color`, `Fondo`, `Imagen`/`Pixeles` (13 recortes
reales de `fdroid-medido.png` comprimidos en base64/zlib), oculta el segundo `Discover` y conserva
los anchos naturales 80/64/72 para no repetir el recorte rechazado en §444. Cero campos JSON nuevos.

```
tcr -c 2 -m 2G -r 256M -- env GOTOOLCHAIN=local PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH \
  go test -count=1 -run 'TestRectosBarraFdroid|TestFidelidadCel' -v .
--- PASS × 9
ok github.com/ajinasokan/apkc 0.047s
```

Los cuatro focales de §444 conservan centros ±1 dp, franja `[560,640]`, separación ≥100 dp y cero
solapes; la cuenta se actualizó a 22 nodos / 21 hijos sin relajar umbrales. Suite completa:
`ok github.com/ajinasokan/apkc 263.239s`, 0 `FAIL`. Falsación: reasignar la huella o alterar bounds
en copia aislada → `--- FAIL`. Golden no Compose byte a byte.

`fdroid.json` regenerado desde `<build>/apkc`: SHA
`c3d6bb9bc121101d6f61d5b7bdf58724c3d46d59ddb0c7b48a1cb29ffe89819c` (antes `714e22f6…`). Fondo
raíz `#111318`; `F-Droid {9,73,38,41}`, `New apps {9,157,48,35}`, `Recently {9,429,84,35}`; siete
iconos en `x=9/60/112/164/216/267/319`, `y=223`, `41×108`; pastilla `{43,518,30,46} #a6c8ff`;
centros de la barra 59/180/301 en `y=570`.

### Corrección documental del crítico

La entrega del builder dijo que el séptimo icono (`StegPony`) no se publicaba. El crítico lo
falsificó: el nodo 13 del JSON es `ImageView {319,223,41,108}` y el test `previewcoloca_test.go:1349`
lo exige. **Lo que no se publica son las etiquetas de texto de los siete iconos**, no el icono. Se
corrige aquí antes de citar la entrega como evidencia.

### Resultado visible y límite

El crítico leyó `lienzo-compose-g.png` nuevo frente al de §444 y `celda-fdroid.png`: fondo oscuro,
cabecera con tres iconos, secciones, siete iconos, pastilla azul, un solo `Discover` en azul y las
tres etiquetas de la barra completas, sin fragmentos ni solape. Respecto a §444 (fondo blanco, solo
`Discover` y la barra) la mejora es real; **no hay regresión**, porque en §444 esas tres cadenas no
existían. Frente al cell real queda una desviación declarada: `F-Droid`, `New apps` y `Recently
updated` se parten en dos renglones por el remuestreo anisótropo con glifos a tamaño natural. La
medición que lo cerraría es contar por CDP las líneas/ancho renderizado de esas cadenas a la fuente
efectiva (`getClientRects`) y fijar el tamaño medido, sin ajustar a ojo.

Sonda CDP sobre 8791 con el wasm nuevo instalado solo durante la prueba: `[origen] PASS`,
`ajenas:[]`, `jobs vivos: 0`; wasm servido restaurado a `319797fb…` y servidor 200 con COOP/COEP.
El emulador pasó al pin `037948b…`. No se afirma «Fase G hecha» ni «F-Droid funciona» (regla 11).

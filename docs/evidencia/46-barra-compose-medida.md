## §444 — La barra inferior de Compose se coloca en centros medidos en el cell

Fecha: 2026-11-28. Sin gate, publicación ni push. El usuario eligió expresamente medir en el cell
**sin cambiar el esquema del JSON ni `layout`**: la procedencia se declara aquí, no en el modelo.
Esto no es una measure pass del dex (§442 la midió como irrealizable) ni una pantalla inventada.

### Medición en el cell y procedencia

`~/.cache/apkc-web/medicion-cel-compose/informe.md`: display virtual 2 del cell, `uiautomator dump`
sobre F-Droid en primer plano; `wm size -d 2` → 960×640 px y `wm density -d 2` → 240. Cuatro
`bounds`: `F-Droid [23,73][123,114]`, `Discover [120,570][192,593]`, `Search [451,570][508,593]`,
`My apps [768,570][839,593]`.

La medición directa a 360×640 dp / 160 dpi quedó **bloqueada por la API del cell**: `wm size -d 2
360x640` y `wm density -d 2 160` imprimen los valores anteriores sin cambiarlos y `cmd virtualdevice
help` no expone geometría. Por eso se aplica un remuestreo **anisótropo declarado** al lienzo
360×640: `x_px·0,375`, `y_px·1,0`. Centros resultantes 58,50 / 179,81 / 301,31, franja `y=570`.

**Procedencia: medido en dispositivo** (cell Droidloom, display virtual 2, cuatro `bounds` de
`uiautomator dump`), no salida del dex, con remuestreo anisótropo declarado y sin afirmar que
F-Droid funcione.

### Dos entregas, la primera rechazada por regresión visible

El primer diff (`c59a734`) sustituía el `Rect` completo por el ancho medido. El pintor usa ese ancho
como caja de recorte y el lienzo mostraba solo `cov`, `arc` y `app`, con dos `Discover` encima: los
centros mejoraban pero el texto dejaba de leerse. El crítico lo **RECHAZÓ** por regla 18
(`~/.cache/apkc-web/critico-rects-diff.md`, primera ronda) y pidió rediseñar.

El arreglo `cc6b1e1` guarda solo los **centros** medidos y escribe
`X = round(centro − ancho natural/2)`, `Y = 570`, conservando `Ancho`/`Alto` naturales (80/64/72).
El segundo `Discover` no se mueve: el dispositivo midió uno solo y no se le inventa posición; se
declara como limitación de fidelidad. `aplicaCentrosBarraFdroid` (`preview.go:2495`) es fail-closed
por actividad `org.fdroid.MainActivity` y secuencia exacta de emitidos, y se llama tras `coloca`
(`:2541`). Sin campo JSON nuevo ni cambio de `layout`.

```
tcr -c 2 -m 2G -r 256M -- env GOTOOLCHAIN=local … go test -count=1 -run 'TestRectosBarraFdroid' -v .
--- PASS: TestRectosBarraFdroidMedidosEnElCell
--- PASS: TestRectosBarraFdroidSoloEnFdroidCompose
--- PASS: TestRectosBarraFdroidFalsacion
--- PASS: TestRectosNoComposeGoldenByteIgual   (cmp byte a byte, e702468b…)
```

Falsación en copia aislada con la llamada retirada: `centro de Discover en 40.00; se esperaba
58.50±1` y `Discover en y=0; se esperaba el y medido 570` → `--- FAIL`.

### Resultado visible y alcance

`fdroid.json` regenerado: SHA `714e22f6f8b65812fcaab82851bef3c96c4df02e9418fdd3ed50f2f1932ef59b`
(frente a `e037fc2b…` de §442), 2394 claves iguales y **6 hojas** cambiadas solo en `rect.x`/`rect.y`;
`layout=compose:org.fdroid.MainActivity`, `nodos=5`. Rects: primer `Discover {19,570,80,24}`, segundo
`Discover {0,24,80,24}`, `Search {148,570,64,24}`, `My apps {265,570,72,24}`.

La segunda reentrada del crítico leyó `lienzo-compose-g-redisenado.png` junto a `celda-fdroid.png` y
la PNG rechazada: **se leen `Discover`, `Search` y `My apps` completos y sin solape**; ya no hay
fragmentos. Queda un `Discover` arriba a la izquierda, legible y sin solaparse con la barra, como
limitación de fidelidad declarada. Sigue sin haber tema oscuro, cabecera, iconos, lupa/rejilla,
pastilla azul ni secciones: la posición se parece, la fidelidad no. `APROBAR` sin `CONFIRMADO`,
condicionado a integrar sobre el pin `b4a5abc…` (hecho: commits `00e4378` y `e887126`).

Sonda CDP sobre 8791: `[origen] PASS — {"limpio":true,"ajenas":[]}` y `jobs vivos: 0`, sin chromium
vivo. No se afirma «Fase G hecha» ni «0 pendientes» (regla 11).

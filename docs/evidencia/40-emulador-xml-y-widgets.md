# Emulador XML, widgets y fichas: cuatro frentes medidos (2026-11-28)

Cuatro `§` (435-438) que registran mediciones de la pestaña y del emulador traídas de los oráculos
de cada frente: el estado marcado que el pintor ignoraba (B), el piso `minWidth`/`minHeight` medido
en ART (A), las fichas de propiedades y el autocompletado (E y F) y la foto importada junto a la
cláusula de Compose de la pestaña (G y Compose). Cada bloque lleva el comando que lo reproduce y su
salida. En este frente solo se escribe documentación: no se corrió ningún gate, ninguna suite
completa ni publicación, y no se afirma que fase alguna esté hecha ni que haya «0 pendientes».
Las cifras y las salidas se transfieren de la ejecución confirmada por cada oráculo; las citas
`archivo:línea` son las vigentes en el árbol materializado al medir.

---

## 435. Estado marcado en el pintor: el modelo ya lo traía y el canvas lo ignoraba (frente B)

**HECHO — causa y alcance (2026-11-28).** El modelo publicaba `marcado` para los cinco tipos
marcables (`CheckBox`, `RadioButton`, `Switch`, `ToggleButton` y `CheckedTextView`), pero el pintor
no lo consumía: un `grep` sobre `studio/vista-previa.js` solo devolvía cuatro líneas de prosa y de
rótulo (`vista-previa.js:171,406,1352,1410`), ninguna de ellas en el trazo. El cambio confirmado en
`1b1ffd4` hace que el pintor dibuje el estado con formas geométricas, sin depender de drawables: la
marca se pinta con `pintarMarca` y el gancho `pintarGancho` (`vista-previa.js:116,126,130,133,142,149,154`),
y el nodo publica `marcado` al modelo (`:1482`), que el pintor lee al dibujar (`:2329`).

**HECHO — oráculo, antes y después.** Sonda CDP `~/.cache/apkc-web/xml-b/sonda-marcado.mjs` con
`LD_LIBRARY_PATH=/home/leonisauro/.cache/apkc-web/chromium-libs`, antes y después del cambio:

```sh
LD_LIBRARY_PATH=/home/leonisauro/.cache/apkc-web/chromium-libs node /home/leonisauro/.cache/apkc-web/xml-b/sonda-marcado.mjs
```

Salida relevante, fragmentos literales transmitidos (el `[sonda] 0/6` es la pasada de antes, cuando
el canvas no cambiaba entre marcado y desmarcado; el `[sonda] 6/6` es la de después, cuando los seis
casos cambian tinta dentro del rect):

```text
[sonda] 0/6
[sonda] 6/6
[origen] PASS
```

Los seis casos, todos dentro del rect `40,100,200×48`: `CheckBox` 57 px, `Switch` 236 px,
`RadioButton` 60 px, `CheckedTextView` 50 px, `ToggleButton` 57 px y `TextView` 0 px de diferencia
(control: una vista no marcable no debe cambiar). Las capturas
`~/.cache/apkc-web/xml-b/canvas-despues-*.png` están escritas y fueron leídas una a una; las de
`canvas-antes-*.png` son el estado previo a `1b1ffd4`. El `[origen] PASS` comprueba que la sonda no
pide nada fuera del origen de la página. Sin gate.

---

## 436. `minWidth`/`minHeight` son un piso medido en ART, no un valor fijo (frente A)

**HECHO — medición en el aparato (2026-11-28).** Dos fixtures (200/120 dp y 150/80 dp) se
compilaron con `apkc build --compiler go` más `aapt2`, se lanzaron en el cell y se volcaron con
`adb shell uiautomator dump`. ART aplica el piso tanto en una hoja como en un contenedor: 13→288 px
y 13→216 px en el primer fixture, 28→173 y 28→115 en el segundo. Bajo `EXACTLY` con peso, en
cambio, ART ignora el piso: 24→24 y 48→48. Es decir, `minWidth`/`minHeight` son suelo de la medida
resuelta solo mientras el `MeasureSpec` no impone un tamaño exacto.

**HECHO — implementación.** `apkc/preview.go:95,255,256,2717,2720,2725,3874,3876,3877` lee los
atributos de la vista (no de `LayoutParams`) y aplica `medidaConPiso` solo en ese caso, sin añadir
campos JSON nuevos: el formato del modelo queda intacto.

**HECHO — oráculo Go.** Comando literal:

```sh
tcr -c 2 -m 1G -r 128 -- env PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH go test -count=1 -run 'TestPreviewMinWidthEsPisoDeUnaHoja|TestPreviewMinHeightEsPisoDelContenedor|TestPreviewElPesoNoLevantaElMinimo|TestElJSONDelPreviewAplicaElPisoDeLosMinimos' -v .
```

Salida relevante:

```text
--- PASS: TestPreviewMinWidthEsPisoDeUnaHoja
--- PASS: TestPreviewMinHeightEsPisoDelContenedor
--- PASS: TestPreviewElPesoNoLevantaElMinimo
--- PASS: TestElJSONDelPreviewAplicaElPisoDeLosMinimos
PASS
```

Cuatro focales PASS. Los cinco APK de control quedaron byte-idénticos: el cambio no altera los
artefactos de las mediciones anteriores.

**Pregunta abierta (no un hallazgo cerrado).** `apkc build --linker go` emite `android:minWidth`
como `TYPE_STRING` y ART lo rechaza con `Can't convert value ... to dimension: type=0x3`. El modelo
de `preview.go` lee ambas formas (`TYPE_STRING` y dimensión), pero el enlazador de Go queda por
arreglar: esta medición no lo corrige ni lo da por solucionado. Sin gate ni suite completa.

---

## 437. Fichas de propiedades y autocompletado: matriz sin campos inertes y prefijo suelto con receptor (frentes E y F)

**HECHO — fichas (frente E, 2026-11-28).** `PROPIEDADES` (`studio/layout-editor.js:39`, bloque
`:35-51`) tiene 15 entradas y `TIPOS` (`:101`, bloque `:90-139`) 18 tipos. La matriz tipo×propiedad
quedó sin campos inertes: `contentDescription` y `enabled` se leen y se escriben al XML, pero no se
ofrecen en la ficha (`layout-editor.js:46,48,237`), y `hint`/`textColorHint` se añadieron a los
campos de entrada (`:43,160,235`) con ida y vuelta por `EDITOR.cambiar()` (`:621`).

Oráculo `~/.cache/apkc-web/xml-e/arnes-fichas.mjs`:

```sh
node /home/leonisauro/.cache/apkc-web/xml-e/arnes-fichas.mjs
```

Salida:

```text
[arnés-e] 6/6 PASS
```

**HECHO — autocompletado (frente F).** Causa confirmada: el prefijo suelto no tenía receptor;
`contextoDeCompletado` (`studio/autocompletado-datos.js:568-589`) devolvía `null`. La firma del
método se leyó de un oráculo, no se adivinó:

```sh
javap -s -classpath "$ANDROID_HOME/platforms/android-34/android.jar" android.view.View | grep -A2 findViewById
```

Salida:

```text
  public android.view.View findViewById(int);
    descriptor: (I)Landroid/view/View;
```

Con el receptor resuelto, la sonda CDP `studio/sonda-autocompletado.js` (usa `Input.insertText`,
sirve el `android.jar` desde el propio origen y sale 0 solo si todo está en PASS y ninguna petición
sale del origen, `studio/sonda-autocompletado.js:1-12`) da:

```sh
node sonda-autocompletado.js
```

```text
[sonda] 12/12
[origen] PASS
```

`find` suelto ofrece `findViewById` del tipo en curso; en un `.xml` no aparece ningún método Java,
conforme al contrato de los dos contextos separados.

**Deuda medida, no cerrada.** `v.find` pone primero `findFocus` por orden alfabético, aunque
`findViewById` sigue estando en la lista. `this.find` queda como frontera distinta y no se afirma
resuelto. Sin gate.

---

## 438. Foto importada y Compose en la pestaña: JPG recodificado y cláusula de estado (frentes G y Compose)

**HECHO — causas (frente G, 2026-11-28).** El emulador solo hacía `png.Decode` (`apkc/preview.go:3373`),
así que las fotos JPG del teléfono importadas a `res/drawable` no aparecían. Además, «Usar última
APK» ejecutaba la copia vieja sin avisar. La corrección web está en `studio/previa-panel.js`:
`pngDeImagen()` (`:5606`) recodifica con canvas y `toBlob("image/png")` antes de escribir (`:5677`),
y `avisoApkVieja()` (`:3305,3313,3341,3616`) avisa sin forzar una compilación.

Oráculo:

```sh
node sonda-imagen.js --directorio=. --cache=/home/leonisauro/.cache/apkc-web/xml-g
```

Salida relevante, fragmentos literales transmitidos:

```text
5/5 PASS
png=624 bytes
[218,30,39] [23,187,60] [33,61,199]
[origen] PASS
```

El `aviso` es persistente y el `argv` de la ejecución no contiene `build`.

El JPG importado se recodifica a PNG de 624 bytes y sus tres colores de muestra aparecen dentro del
rect del `ImageView`; el aviso persiste y el argv de la ejecución no contiene `build`, es decir, no
se recompila sola.

**HECHO — Compose en la pestaña.** El criterio Go ya estaba verde y registrado en §434; la
cláusula de la pestaña que faltaba la cubre ahora `textoDelModelo` (`studio/vista-previa.js:2464,2472-2477`):
un layout con sufijo `compose:` devuelve `Emulador aproximado de Compose …` sin inventar un
`res/A1.xml`. `studio/prueba.js:2037-2046` falsifica que `res/A1.xml` sigue diciendo lo de siempre:

```sh
node prueba.js
```

Salida:

```text
prueba: todo en orden
```

La sonda de la pestaña da 7/7. Sin gate, suite completa ni publicación; no se afirma «Fase G hecha»
ni «0 pendientes» (regla 11).

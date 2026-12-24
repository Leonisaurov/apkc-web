## §475. Frontera de las etiquetas del carrusel de F-Droid: cuatro intentos revertidos

Fecha 2026-11-29. Builder `ses_dd662d31cffeY9zNNTXB6lNA0Y`, continuado en
`ses_dd6520060ffegCyUQfTnBlAP6K`; crítico `ses_dd6548959ffe3kShzQC6MRRBgG`,
con dos hallazgos `CONFIRMADO` de diseño que después se eliminaron: las
condiciones de ejecución se cumplieron, pero la SSIM bajó. Cuatro variantes,
todas revertidas, sin commits. Solo documentación: sin gate, `e2e.sh`,
publicación ni push.

**Oráculo y cifra de partida.** El oráculo versionado en §474 se ejecuta con:

```sh
python3 tools/metricas-visual.py /home/leonisauro/.cache/apkc-web/fase-h /home/leonisauro/.cache/apkc-web/fase-h/menu-diff | tail -9
```

Las cuatro cifras de partida son las registradas en
`docs/evidencia/75-oraculo-visual-versionado.md:37-46`: `fdroid pantalla:
SSIM=0.7952 sucio=0.1348 MAE=21.76`, `fdroid titulo: SSIM=0.9493 sucio=0.0205
MAE=3.25`, `fdroid lista: SSIM=0.7088 sucio=0.214 MAE=34.17` y `fdroid
inferior: SSIM=0.8881 sucio=0.036 MAE=6.84`. El JSON se escribe en
`/home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/metricas-fdroid.json` y las
cuatro regiones están en `metricas-fdroid-ANTES.json:1-22`. Insumos congelados:
PNG `13de1665…`, XML `d68a8056…` y JSON baseline `734a614e…`. Al documentar se
repitió el comando literal y dio `fdroid pantalla: SSIM=0.7741 sucio=0.1459
MAE=23.43`, `fdroid titulo: SSIM=0.9493 sucio=0.0205 MAE=3.25`, `fdroid lista:
SSIM=0.672 sucio=0.2333 MAE=37.08` y `fdroid inferior: SSIM=0.8881 sucio=0.036
MAE=6.84`: el PNG de caché `fdroid-emu-960.png` seguía en el estado del último
intento. El JSON se restauró a su hash congelado `734a614e…` copiando
`metricas-fdroid-ANTES.json` sobre `metricas-fdroid.json` y se reverificó con
`sha256sum`.

**Medición de la fuente.** El volcado
`adb -s 10.177.0.2:5555 shell 'uiautomator dump --compressed /sdcard/fdroid.xml'`
sobre el display 7 dio 77 nodos de `org.fdroid.fdroid` en `fdroid-vivo.xml`
(`d68a8056…`). Las siete etiquetas del carrusel están en y ART 344..386, con
iconos `[x,223][x+115,386]` y x=23/161/299/437/575/713/851; se reproduce con
`grep -o 'text="[^"]*"[^>]*class="android.widget.TextView"[^>]*bounds="[^"]*"' /home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/fdroid-vivo.xml`.
`pm list packages -3` da 24 paquetes y no contiene esas cadenas: vienen del
índice F-Droid, no de la ROM. `medir-fuente.json:1-106` fija escala 0,7889, paso
51,75 dp, icono 41 dp y holgura 10,75 dp (8,48 px); los anchos naturales medidos
son 58,53/44,69/133,22/104,91/49,59/115,06/147,00 dp. El piso legal de 12 px
supera los 14 dp escalados (11,04 px) y `partirTextoEnLineas` rompe por
caracteres, no por palabras.

**Cuatro intentos, ANTES 0,7088 → DESPUÉS.** Las cuatro cifras finales de la
lista son 0,6664 / 0,6932 / 0,6716 / 0,6720; ninguna supera la de partida.

1. Inyección de siete `nodoTextoCelUnaLinea` (`wrap_content`) → lista **0,6664**:
   las cajas crecen, `propagaMinimos` desplaza a los vecinos y solapa «Recently
   updated».
2. Inyección con `nodoTextoCel` de ancho fijo 28/18/43/43/21/43/41 →
   **0,6932**: sin solape, pero tinta fragmentada (`PsstPsst` → `["Pss","tPs","st"]`,
   `Unbar` → `["U","n","ba","r"]`), visible en `etiquetas-cdp.json:29-56`.
3. Campo `etiquetasCarrusel` FUERA de `raiz` y capa `fillText` con
   `textAlign="center"` en x de borde (9/60/…) → **0,6716**: una sola llamada
   por cadena y sin doble tinta, pero desplazamiento medial; cifra en
   `metricas-fdroid-DESPUES.json:12-15`.
4. Igual, pero con centros de icono (29,5/80,5/132,25/184/236,75/287,5/339,25)
   → **0,6720**; las siete cadenas y sus `maxWidth=null` quedan en
   `etiquetas-cdp-centros.json:1-57`.

**Verificación en verde de los intentos.** En los dos últimos, la falsación CDP
con wasm real entregó siete cadenas completas del carrusel, una `fillText` por
cadena y `maxWidth=null`, con `F-Droid` y `Recently updated` intactos.
`go test ./...` con `APK_FDROID` → `ok … 208.413s`; `node prueba.js` en orden; el
contrato del launcher con `etiquetasCarrusel` en `CAMPOS` → `modelos iguales …;
todo en orden`. Golden Hola byte a byte y ocho cifras del gestor sin bajada en
todos los intentos. Todo revertido; guardias `2bb7f77…`/`f485216…` intactas,
tres repositorios limpios y `ahead 38` sin push.

**Frontera declarada y vía siguiente.** La lista de F-Droid no se puede acercar
al real sin inventar contenido del índice ni romper la geometría compartida: los
anchos naturales pedirían hasta 147,00 dp donde solo hay 10,75 dp de holgura, y
toda variante que reparte o recorta la tinta baja la SSIM. La alternativa válida
ya documentada en §466 es admitir la paridad del chrome estático (título 0,9493,
inferior 0,8881) y declarar la lista como frontera. La vía siguiente concreta,
no ejecutada, es alimentar el carrusel desde un índice F-Droid real dentro del
modelo (sin conexión) y hacer una medición nueva con el mismo oráculo; no
reintentar anclajes de texto.

Recuento vigente: 445 entradas / 446 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 446). Sin gate, `e2e.sh`, publicación ni
push; sin inventar contenido.

## §488. Selector XML con `<shape>` incondicional

Fecha: 2026-12-01. El preview ya obtiene el fondo de un drawable XML `<shape>` con `<solid>` en la
raíz. Este cambio también lee el primer `<item>` incondicional de un `<selector>` cuando contiene
ese shape y publica su color en el campo `fondo` del modelo JSON. Los items con atributos
`state_*` se omiten; el selector conserva un fondo vacío si no hay un item incondicional compatible
o si ese item no contiene un shape con color sólido. La resolución está en
`studio/apkc-emulador/preview.go` (`fondoDeDrawableXML`, `itemSelectorTieneEstado` y
`colorDeShapeXML`).

`TestPreviewPublicaShapePredeterminadoDeSelectorXML` arma un APK sintético con un item
`state_pressed=true` rojo antes del item sin estados verde. El modelo y su JSON publican `#00ff00`;
cuando se quita el fallback, no publica `fondo` y no toma el rojo condicionado. El mismo test mantiene
el caso `<shape>` en la raíz y verifica `#123456`.

Comandos en el entorno Go 1.24:

```sh
sh tools/materializar-emulador.sh
cd apkc
go test -count=1 -run '^(TestPreviewPublicaShapePredeterminadoDeSelectorXML|TestElPreviewDecodificaJPEGYWebP)$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-onboarding/tmp/apkc-selector-default.wasm .
```

Resultado: `ok github.com/ajinasokan/apkc 0.029s`; el build WASM terminó correctamente y el
artefacto no quedó vacío. Como control negativo, al forzar temporalmente el rechazo de todo
`selector`, el caso con fallback falló con fondo vacío; al restaurar el soporte, ambos subcasos y el
shape de raíz pasaron.

Alcance: el item condicionado no se evalúa para estados actuales de la vista. No se ejecutaron el
renderer del navegador ni un dispositivo ART, y no se obtuvo captura real. Los selectores con
estados pulsado, seleccionado, enfocado, habilitado, colores directos, vectores, capas o formas sin
`solid` quedan fuera; este slice no cierra la fidelidad de drawables Android.

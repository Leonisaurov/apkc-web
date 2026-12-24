## §487. `RelativeLayout` alinea un hijo al borde inferior

Fecha: 2026-12-01. El parser ahora reconoce `android:layout_alignParentBottom` como la séptima
regla relativa y la colocación alinea el borde inferior del hijo con el borde interior del padre,
descontando `paddingBottom` del padre y `layout_marginBottom` del hijo. El comportamiento está en
`studio/apkc-emulador/preview.go` (`regPadreAbajo`, parser de reglas y `resolverReglasRelativas`);
el materializador copia esos archivos a `apkc/` para la compilación de Studio.

El fixture `TestRelativeAlignParentBottomRespectaPaddingYMarge` en
`studio/apkc-emulador/previewcoloca_test.go` construye un `RelativeLayout` de 360×640 dp con
padding de 8 dp y una vista de 40×20 dp con margen inferior de 5 dp. Comprueba el rectángulo
`{X: 8, Y: 607, Ancho: 40, Alto: 20}` (`640 - 8 - 5 - 20 = 607`).
`TestGeometriaReglasRelativasDelLayout` conserva los seis casos previos; juntos fijan las siete
reglas que describe el plan.

Comandos en el entorno Go 1.24 y Android SDK API 34:

```sh
sh tools/materializar-emulador.sh
cd apkc
go test -count=1 -run '^(TestGeometriaReglasRelativasDelLayout|TestRelativeAlignParentBottomRespectaPaddingYMarge|TestPreviewColoca.*)$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-onboarding/tmp/apkc-align-parent-bottom.wasm .
```

Resultado: tests de geometría `ok github.com/ajinasokan/apkc 0.007s`; build WASM correcto y
artefacto no vacío. `git diff --check` no encontró errores de whitespace.

Control negativo: al retirar temporalmente el cálculo de `layout_alignParentBottom` y volver a
materializar, el mismo fixture falla con `{X: 8, Y: 8, Ancho: 40, Alto: 20}` en vez de `y=607`;
restaurar el cálculo hace pasar la prueba. El árbol final conserva la implementación.

Alcance: es una prueba sintética del cálculo del modelo; no se midió en ART, no se comparó con un
dispositivo y no se generó captura visual. No demuestra paridad de `RelativeLayout` ni cierra F4.
La prueba ejecutada fue focal; no se corrieron suite completa, Chromium, gate ni publicación.

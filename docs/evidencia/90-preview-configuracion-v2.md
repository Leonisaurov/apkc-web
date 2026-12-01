## §489. Contrato de preview v2 con perfil visual explícito

Fecha: 2026-12-01. El JSON del preview ahora publica `contractVersion: 2` y un objeto
`configuracion` con el perfil que realmente usa el modelo: `base-mdpi-360x640`, 360×640 dp,
densidad de 160 dpi, locale (`default` o el solicitado), runtime `modelo-apkc` y `nivelApi: null`.
Ese `null` deja claro que la vista no está ejecutándose bajo una versión concreta de Android. El
objeto está presente también en los repintados de sesión.

Studio conserva los modelos históricos sin versión (v0) y v1, acepta v2 solo si sus campos de
configuración están completos y son válidos, y rechaza versiones futuras. `TestPreviewPublicaLaVersionDelContrato`
fija el perfil v2 y verifica que un resultado v1 no reciba los campos nuevos. El golden
`TestComposeNoCambiaModeloNoCompose` fija el JSON v2 completo. `TestLaSesionHeredaElLocaleDelEntorno`
verifica que el locale de la sesión aparezca en el contrato y sobreviva a un clic.

Comandos:

```sh
sh tools/materializar-emulador.sh
cd apkc
go test -count=1 -run '^(TestPreviewPublicaLaVersionDelContrato|TestComposeNoCambiaModeloNoCompose|TestLaSesionHeredaElLocaleDelEntorno|TestPreviewPublicaShapePredeterminadoDeSelectorXML|TestRelativeAlignParentBottomRespectaPaddingYMarge)$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-onboarding/tmp/apkc-preview-contract-v2.wasm .
cd ../studio
node prueba.js
```

Resultado: Go `ok github.com/ajinasokan/apkc 0.021s`, build WASM correcto y `prueba: todo en
orden` en Node. `node prueba-pestana.js` no llegó a arrancar: faltaban `APK_EJEMPLO` y `KS_EJEMPLO`;
no se registró como una prueba pasada.

Alcance: el perfil es fijo y aproximado, no configurable; no asigna API level, no arranca ART y no
representa un dispositivo conectado. El entorno no incluye `adb`, `emulator` ni una imagen Android.
No se ejecutó Chromium ni se obtuvo captura real. El contrato de resultado de build y la selección
de un perfil/API configurables siguen abiertos.

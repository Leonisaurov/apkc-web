## 401. Clic único y API visible verificados en navegador (2026-11-27)

Cierra la deuda que `docs/plan.md` dejaba «en curso» en §287: la compilación en un clic
ya tiene medición CDP real sobre chromium headless, con el wasm fijado por su sha.

### Oráculo

```sh
# en apkc/
env GOROOT=/home/leonisauro/sdk/go1.24.0 GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /home/leonisauro/.cache/apkc-web/clic-unico/apkc.wasm .
# sha256 del binario: e42ee4784dd6e87042e5a2988e9b89900b9a55cfb7695ebcaf849efea698991e

# en studio/
env CHROME_BIN=/usr/bin/chromium LD_LIBRARY_PATH=<shimlib> APKC_WASM=/home/leonisauro/.cache/apkc-web/clic-unico/apkc.wasm node prueba-navegador.js
```

El sha del binario se comprobó con `sha256sum /home/leonisauro/.cache/apkc-web/clic-unico/apkc.wasm`.

### Salida literal

Línea 12 de `~/.cache/apkc-web/clic-unico/prueba.log`, pegada sin reescribirla:

```text
  clic único: {"primero":{"oculto":false,"expandido":"true","pestana":"compilar","vista":true,"foco":true,"deshabilitado":false},"desdeOtra":{"oculto":false,"expandido":"true","pestana":"compilar","vista":true,"foco":true,"deshabilitado":false},"pestanaAntes":"salida"} | api: {"selector":"33","ocultos":["33","13"],"preferencia":"33","destino":"33"}
```

### Matiz

`studio/pestana.js:3864-3878`: el clic desde la barra del fichero abre el panel,
selecciona la pestaña Compilar aunque el panel estuviera en otra y enfoca el botón
primario `#compilar-debug`. La compilación la dispara el **segundo** clic en
`#compilar-debug`. No se afirma «un clic compila».

### Fronteras

- `apksigner verify`/`zipalign -c` sobre el APK resultante quedan `incierto`: la
  prueba solo lee bytes de OPFS.
- Los 5 fallos de `prueba-navegador.js` son preexistentes y ajenos (pestañas 5 vs 4,
  dos `swap`, canvas del inspector).
- Sin gate ni publicación.

### Fila de `docs/evidencia.md` (escrita en la fila `§401`)

| §401 | Clic único y API visible verificados en navegador con CDP real (`prueba-navegador.js`, chromium headless, wasm sha `e42ee4784dd6e87042e5a2988e9b89900b9a55cfb7695ebcaf849efea698991e`): salida literal en el Oráculo; matiz (`studio/pestana.js:3864-3878`) de que el clic abre el panel, selecciona Compilar y enfoca `#compilar-debug`, y la compilación la dispara el segundo clic —no se afirma «un clic compila»—; `apksigner verify`/`zipalign -c` sobre el APK resultante quedan `incierto` (la prueba solo lee bytes de OPFS), 5 fallos preexistentes y ajenos (pestañas 5 vs 4, dos `swap`, canvas del inspector), sin gate ni publicación | [29-clic-unico-navegador.md](evidencia/29-clic-unico-navegador.md) |

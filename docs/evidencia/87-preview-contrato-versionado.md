## §486. Versión explícita del contrato de preview

Medido el 2026-12-01 sobre `studio/apkc-emulador/`, el fork generado `apkc/` y Studio. Todo modelo
serializado por `apkc preview` y las sesiones lleva `contractVersion: 1`; los errores de orden de la
sesión también marcan la versión. Studio trata una salida sin esa propiedad como el formato histórico
v0, acepta v1 y rechaza otras versiones hasta implementar sus campos y semántica.

Esto hace explícita la versión del modelo que ya consume la pestaña. El resultado de build, la
configuración del dispositivo, el paquete público de tipos y la retirada del materializador aún no
forman parte de este corte arquitectónico.

### Go

Con Go 1.24.0, materializar el emulador y ejecutar en `apkc/`:

```sh
sh tools/materializar-emulador.sh
go test -count=1 -run '^(TestPreviewPublicaLaVersionDelContrato|TestPreviewSobreUnAPKDeLosEscritores|TestFidelidadCelNoComposeGoldenByteIgual)$' .
```

La suite focal pasó (`ok github.com/ajinasokan/apkc 0.010s`). La suite disponible completa pasó
excluyendo las seis pruebas que requieren fixtures ausentes:

```sh
go test -count=1 -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$' ./...
```

Resultado: `ok github.com/ajinasokan/apkc 182.121s`.

### WASM y Studio

La build `GOOS=js GOARCH=wasm` terminó correctamente. `node prueba.js` terminó con
`prueba: todo en orden`; `node --check` pasó en `vista-previa.js`, `prueba.js` y `prueba-pestana.js`.
Chromium terminó con `269 comprobaciones bien, 0 mal`, 623 peticiones locales y cero WebSockets.
El test de APK compañera comprueba que la salida WASM trae `contractVersion: 1` hasta el modelo que
Studio pinta. `prueba.js` acepta explícitamente el v0 histórico y v1, y rechaza v2 desconocido.

Este paso no cambia la cobertura del intérprete ni lo convierte en ART. Falta versionar los
resultados de build, definir API/configuración de dispositivo y cerrar el paquete público sin tipos
privados. F0 y la conversión de AAB ajenos siguen abiertos. No se ejecutó el gate ni `e2e.sh`; no
hubo publicación ni push.

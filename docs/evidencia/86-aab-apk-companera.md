## §485. APK compañera para el AAB propio

Medido el 2026-12-01 en `apkc/` y `studio/`. `apkc build --aab --aab-apk` genera
`build/app-companion.apk` desde el plan del enlazador Go junto con `build/app.aab`. La opción solo
se registra en `build` y exige `--aab`, `--linker=go` y `--signer=go`. La compañera conserva su
propio registro incremental; no reemplaza `build/app.apk` ni sus digests.

Studio muestra la opción al seleccionar AAB. Si se activa, compila y ofrece ambos ficheros, verifica
el bundle y la APK, guarda la APK compañera como última APK y ejecuta `preview` sobre
`build/app-companion.apk`. La APK anterior permanece intacta.

### Go

Con Go 1.24.0 y el entorno local del SDK:

```sh
go test -count=1 -run '^TestElAABGoPuedeCrearAPKCompaneraSinPisarAPKAnterior$' .
```

Salida: `ok github.com/ajinasokan/apkc 0.025s`. La prueba firma ambos artefactos, valida v1/v2,
comprueba DEX idéntico, confirma que la APK conserva byte a byte el manifiesto AXML y
`resources.arsc` del build, y verifica que el manifiesto protobuf y `resources.pb` del AAB son la
conversión de esas mismas entradas compiladas.

La suite disponible pasó excluyendo los seis tests que necesitan fixtures ausentes:

```sh
go test -count=1 -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$' ./...
```

Salida: `ok github.com/ajinasokan/apkc 193.725s`. La corrida focal adicional confirma las
restricciones de la bandera y terminó en `0.028s`.

### WASM y Studio

La build `GOOS=js GOARCH=wasm` terminó correctamente. `node prueba.js` terminó con
`prueba: todo en orden`; `node --check` pasó para `pestana.js`, `prueba-pestana.js` y `prueba.js`.
Chromium terminó con `269 comprobaciones bien, 0 mal`, 644 peticiones locales y cero WebSockets.
Los dos casos nuevos verifican DEX compartido, preservación de `app.apk`, enlace
`app-companion.apk`, firma v1/v2, `/sdk/ultimo.apk` y preview con el texto recién compilado.

El resultado se limita al AAB generado por apkc en la ruta Go y al fixture Java de Studio. No
convierte AAB ajenos ni genera APK universales/splits; tampoco demuestra instalación ART, Kotlin,
Compose general, JNI o ejecución de `.so`. La equivalencia visual o funcional de aplicaciones
terceras sigue pendiente. No se corrieron el gate integral ni `e2e.sh`; no hubo publicación ni push.

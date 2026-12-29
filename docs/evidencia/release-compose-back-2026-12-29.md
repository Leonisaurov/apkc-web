# Candidato de integración release: Compose Back (28–29/12/2026)

## Pines exactos

La rama de revisión Web parte de `integration/reconciled-apkc-2026-12-29` en
`64d7e2113d792c2119b2c869352d2db7c3cf51ea`. El candidato Studio es
`integration/release-compose-back-2026-12-28` en
`6f7169004a52c11e1b6cd8408f0808b21f2b2596`; parte del pin revisado
`26e26c4563a459e6b4e2d63700cfff5c027845e9` y solo actualiza el gitlink del emulador a
`278f4c91398afff3f51e0bfd5e7348d827230359` (`work/apkc-compose-string-split-integration`).
La rama Web `integration/release-compose-back-2026-12-28` queda en
`c6039ce19aee1bf138d6eb9fde79fd17d5951c71`; solo mueve su gitlink Studio al candidato anterior.
El pin recursivo resultante es Web→Studio `6f7169004a52c11e1b6cd8408f0808b21f2b2596`→Emulador
`278f4c91398afff3f51e0bfd5e7348d827230359`. Los refs originales y las ramas predeterminadas no
cambiaron.

## Materialización y compilación

Desde el checkout del candidato Web, `sh tools/materializar-emulador.sh` copió **52** fuentes
`preview*.go` del emulador fijado; cada fuente pasó `cmp` contra la misma ruta en el checkout Studio.
No se sustituyó el pin en el checkout para obtener el resultado.

El `android.jar` completo de Android 14 `android-14.0.0_r75`, generado desde AOSP, tiene SHA-256
`747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674` (3,201,318 bytes). El stub
mínimo previamente generado para ese grafo tiene SHA-256
`5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`. La compilación de wasm fresca
con Go 1.24.0 y las fuentes materializadas produjo SHA-256
`36c6694bf3afd46d607a24d7226ef30a561db324459f8ecf56eb6f6b9e32c299`.

La prueba Go nativa focal en `apkc/`, con el stub completo, pasó:

```sh
GOROOT=/tmp/go1.24.0/go GOCACHE=/tmp/apkc-reconcile-gocache \
GOMODCACHE=/tmp/apkc-reconcile-gomod GOPATH=/tmp/apkc-reconcile-gopath \
GOTMPDIR=/tmp/apkc-reconcile-gotmp \
APKC_ANDROID_JAR=/tmp/apkc-web-androidjar-output/android-stub-34-full.jar \
go test -buildvcs=false -count=1 \
  -run '^(TestCompose|TestStringSplit|TestArrayListAddAll|TestStringBuilderAppend|TestEncodedSigned)' .
```

## Chromium y OPFS

Se ejecutó `node studio/prueba-pestana.js` con `/usr/bin/chromium`, el wasm fresco anterior, el
`android.jar` completo, OPFS real y un keystore de depuración temporal. La suite informó **270
comprobaciones bien y 6 mal**. Pasaron el camino de build/verificación wasm, la entrada al `android.jar`
del mismo origen y su SHA antes de guardarlo, el render real de una APK válida en la superficie de
vista previa, y el rechazo de una APK ZIP inválida con el motivo visible:

```text
apkc preview no devolvió un modelo legible para app.apk: preview: el apk no es un zip: zip: not a valid zip file
```

La APK positiva específica cargada por el ensayo de Studio, construida reproduciblemente desde su
plantilla de contador, tiene SHA-256
`2e9c3d95d8394f9749f509d7cc299965f0880fefb165374c3b954f67d5fac445`. Es una fixture de contador,
no la APK Compose histórica. Su preview no se usa como evidencia del recorrido Compose Back.

Los seis fallos observados son la aserción estricta de número de comandos (el resultado mostró 3
builds `--inc` y 2 completos, todos con código 0, donde la prueba esperaba otra cuenta) y cinco
aserciones de idioma de app (`id/saludo` para locale `es`, sin locale, `es-MX`, persistencia del
idioma tras clic y separación entre idioma de interfaz y app). No se relajó ninguna aserción. La
corrida previa con el stub mínimo tuvo además dos rechazos por el tamaño esperado del jar; se repitió
con el jar completo y esos dos rechazos desaparecieron.

## Compose Back: pendiente de ejecutar en Chromium

La prueba reproducible incluida en Emulator exige la APK Compose exacta
`bb31c50b762aea3587a719abfd6aed28f4a7cb86951ce20712e04d9e51a00bb2`. No estaba disponible en los
archivos de trabajo ni en la Library consultada. Se intentó construir desde la fixture de fuente
incluida en Studio usando JDK 21 y Gradle 8.7; Gradle rechazó la compilación porque la licencia local
de `Android SDK Platform 34` no está aceptada. No se aceptó la licencia ni se usó una APK de terceros.

Por eso este candidato **no certifica todavía** que Chromium ejecute Compose `Detalle 7 → Volver →
Pulsos:1`. La compilación de fuentes, el grafo Android API 34, el canvas real, OPFS y los caminos de
APK válida/inválida sí tienen evidencia independiente arriba. Para cerrar el caso Compose hace falta
la APK exacta ya autorizada, o autorización para aceptar la licencia del SDK 34 y generar la APK
desde la fixture fijada; después se debe ejecutar en Chromium el recorrido de estado de la prueba
`TestComposeNavigationReproFixtureReturnsHomeAfterRealPop`.

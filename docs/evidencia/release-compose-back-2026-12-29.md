# Candidato de integración release: Compose Back (28–29/12/2026)

## Pines exactos

La rama de revisión Web parte de `integration/reconciled-apkc-2026-12-29` en
`64d7e2113d792c2119b2c869352d2db7c3cf51ea`. La revisión Studio queda en
`integration/release-compose-back-2026-12-28` en `a24c89e273cbcd80cfbd5061b2b575073334dcf8`;
incluye el pin revisado del emulador `278f4c91398afff3f51e0bfd5e7348d827230359` y las pruebas
de Chromium de este documento. El candidato Web actualiza su gitlink Studio a ese SHA. El pin
recursivo probado es Web `b4afdf3f22f9762b8e29408c65db12b75adcee15` → Studio
`a24c89e273cbcd80cfbd5061b2b575073334dcf8` → Emulator
`278f4c91398afff3f51e0bfd5e7348d827230359`. Se mantienen las ramas predeterminadas y de
producción sin cambios.

## Materialización y compilación

Desde el checkout del candidato Web, `sh tools/materializar-emulador.sh` copió **52** fuentes
`preview*.go` del emulador fijado; cada fuente pasó `cmp` contra la misma ruta en el checkout Studio.
No se sustituyó el pin en el checkout para obtener el resultado.

El `android.jar` completo de Android 14 `android-14.0.0_r75`, generado desde AOSP, tiene SHA-256
`747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674` (3,201,318 bytes). El stub
mínimo previamente generado para ese grafo tiene SHA-256
`5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`. La compilación fresca de
WASM con Go 1.24.0 y las fuentes materializadas produjo SHA-256
`36c6694bf3afd46d607a24d7226ef30a561db324459f8ecf56eb6f6b9e32c299`.

La prueba Go nativa focal en `apkc/`, con el stub completo, pasó:

```sh
GOROOT=/tmp/go1.24.0/go GOCACHE=/tmp/apkc-reconcile-gocache \
GOMODCACHE=/tmp/apkc-reconcile-gomod GOPATH=/tmp/apkc-reconcile-gopath \
GOTMPDIR=/tmp/apkc-reconcile-gotmp \
APKC_ANDROID_JAR=/tmp/apkc-web-androidjar-output/android-stub-34-full.jar \
APKC_COMPOSE_REPRO_APK=/workspace/apkc-compose-release/recovered-compose.apk \
/tmp/go1.24.0/go/bin/go test -buildvcs=false -count=1 \
  -run '^TestComposeNavigationReproFixtureReturnsHomeAfterRealPop$' .
```

## Chromium y OPFS

Se ejecutó `node prueba-pestana.js` con Chromium, el WASM fresco anterior, OPFS real, el `android.jar`
completo y un keystore temporal de depuración. El resultado final fue **280 comprobaciones bien, 0
mal**. El registro completo, que conserva todas las comprobaciones, está en
[`chromium-compose-release-final.log`](chromium-compose-release-final.log). La prueba mantiene la
aserción de comandos estricta: registró 9 builds `--inc` y 5 builds completos; el contador ahora toma
la lista completa del bloque, incluidas las pruebas I4 y la desactivación del checkbox.

La APK Compose fue recuperada del Library privado como `compose-navigation-repro-bb31c50b.apk`
(`libfile_d9f4df5ca2108191b19f114762af2056`), con procedencia del proyecto first-party
`org.example.composefixture` (`libfile_0e686083d8848191b4d3cc836b504174`, Navigation Compose 2.8.2).
Antes de abrirse en Chromium se verificaron sus **11,140,981 bytes** y SHA-256
`bb31c50b762aea3587a719abfd6aed28f4a7cb86951ce20712e04d9e51a00bb2`. El panel abrió esa misma APK
por su ruta de arrastre, produjo píxeles no vacíos y, en una sola sesión, pasó por:

```text
Pulsos: 0 → Pulsos: 1 → Detalle 7 / Volver → Pulsos: 1
```

Las cuatro aserciones nuevas revisaron bytes/hash, render real, sesión compartida, guion de tres
clics y estado de vuelta. No se construyó la APK para este ensayo ni se aceptó ninguna licencia del
SDK.

También pasaron los cinco controles de locale. La suite ahora abre la fixture traducida por el mismo
camino de APK soltada antes de cambiar locale; antes solo escribía los bytes de esa APK en OPFS, pero
el panel seguía usando la ruta de la APK Compose abierta justo antes. La fixture de locale de esta
corrida tuvo SHA-256 `ba133f841fab75e469189bd9ad49dfdd2458f8fefe66f974a41a213f9936e040`. El control de
`--inc` tenía otro error de medida: tomaba el snapshot de comandos antes de los builds I4 y el último
build completo. El snapshot se movió al final del bloque y conserva la expectativa original `9/5`.

La suite también abrió y verificó una APK positiva generada dentro de la pestaña, y rechazó la APK
ZIP inválida alterada con el motivo visible. Los gates de red registraron 0 solicitudes externas de
la pestaña. La salida íntegra registra 280 comprobaciones y las cuatro nuevas aserciones Compose.

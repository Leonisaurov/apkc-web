# Candidato de integración release: Compose Back (28–29/12/2026)

## Pines exactos

La rama de revisión Web parte de `integration/reconciled-apkc-2026-12-29` en
`64d7e2113d792c2119b2c869352d2db7c3cf51ea`. La revisión Studio queda en
`integration/release-compose-back-2026-12-28` en `2ab0a763ddbc9a2535ed035ecb05a63317641ee1`;
incluye el pin revisado del emulador `278f4c91398afff3f51e0bfd5e7348d827230359` y captura de
flags de build en el límite real de ejecución. La rama Web `integration/release-compose-back-2026-12-28`
en `2ed86cc7835f76e4a01a21dc4aab14f8fb5cf765` fija ese Studio SHA. El contenido fuente probado
corresponde a Web `2ed86cc7835f76e4a01a21dc4aab14f8fb5cf765` → Studio
`2ab0a763ddbc9a2535ed035ecb05a63317641ee1` → Emulator
`278f4c91398afff3f51e0bfd5e7348d827230359`. Las ramas predeterminadas y de producción quedan
sin cambios.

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

La prueba Go nativa focal en `apkc/`, con el stub completo, pasó. Desde el directorio `apkc/`, el
comando es:

```sh
APKC_ANDROID_JAR=/path/to/android-stub-34-full.jar \
APKC_COMPOSE_REPRO_APK=/path/to/compose-navigation-repro-bb31c50b.apk \
go test -buildvcs=false -count=1 \
  -run '^TestComposeNavigationReproFixtureReturnsHomeAfterRealPop$' .
```

## Chromium y OPFS

Se ejecutó `node prueba-pestana.js` con Chromium, el WASM fresco anterior, OPFS real, el `android.jar`
completo y un keystore temporal de depuración. El resultado final fue **280 comprobaciones bien, 0
mal**. El registro completo, que conserva todas las comprobaciones, está en
[`chromium-compose-release-final.log`](chromium-compose-release-final.log). La prueba mantiene la
aserción de comandos estricta: registró 9 builds `--inc` y 5 builds completos leyendo `argv` en el
límite `hospedador.ejecutar`. El control con el checkbox apagado terminó en un build completo
despachado sin `--inc`; no infiere el flag desde la opción UI.

La APK Compose es una fixture first-party de navegación AndroidX Compose 2.8.2, con paquete
`org.example.composefixture`. Antes de abrirse en Chromium se verificaron sus **11,140,981 bytes**
y SHA-256
`bb31c50b762aea3587a719abfd6aed28f4a7cb86951ce20712e04d9e51a00bb2`. El panel abrió esa misma APK
por su ruta de arrastre, produjo píxeles no vacíos y, en una sola sesión, pasó por:

```text
Pulsos: 0 → Pulsos: 1 → Detalle 7 / Volver → Pulsos: 1
```

Las cuatro aserciones nuevas revisaron bytes/hash, render real, sesión compartida, guion de tres
clics y estado de vuelta. No se construyó la APK para este ensayo ni se aceptó ninguna licencia del
SDK.

También pasaron los cinco controles de locale. La suite abre la fixture traducida por el mismo
camino de APK soltada antes de cambiar locale; antes solo escribía los bytes de esa APK en OPFS, pero
el panel seguía usando la ruta de la APK Compose abierta justo antes. La fixture de locale de esta
corrida tuvo SHA-256 `ba133f841fab75e469189bd9ad49dfdd2458f8fefe66f974a41a213f9936e040`.

La suite también abrió y verificó una APK positiva generada dentro de la pestaña, y rechazó la APK
ZIP inválida alterada con el motivo visible. Los gates de red registraron 0 solicitudes externas de
la pestaña. La salida íntegra registra 280 comprobaciones y las cuatro nuevas aserciones Compose.

## Bundle estático y alcance de publicación

Este resultado es un candidato de revisión, no una publicación. La prueba Chromium no fue un
ensayo contra un relay WISP real ni contra Android físico. En el checkout de trabajo usado para
esta revisión no quedaron disponibles los bytes del WASM verificado, `wasm_exec.js` Go 1.24.0 ni el
JAR AOSP completo; por eso no se generó ni guardó un ZIP estático. Los SHA anteriores identifican
los artefactos comprobados durante la prueba, pero no sustituyen los bytes necesarios para formar
un bundle reproducible. Para construirlo hay que volver a materializar esos tres artefactos desde
sus fuentes/provisionamiento verificados y comprobar que coinciden exactamente antes de ejecutar
`tools/sitio.sh`. No se incluyó el APK de fixture ni ningún keystore en el candidato.

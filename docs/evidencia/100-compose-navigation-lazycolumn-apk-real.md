# §499 — Compose Navigation y LazyColumn sobre un APK compilado

Fecha: 2026-12-01.

## APK y resultado medido

Se probó el APK real `navigation-fixture.apk`, construido desde un proyecto Android Compose con Material3, Navigation Compose, `rememberSaveable`, `Scaffold`, `Button`, `ListItem` y `LazyColumn` (20 filas). SHA-256:
`fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`. El fixture y su proyecto de origen viven bajo `/tmp/apkc-onboarding/compose/`; no se versionaron.

Tras ejecutar `NavHost` y el estado inicial de `AnimatedContent`, la lambda de ruta entra en `HomeScreen`. Se añadió despacho por firma para las ranuras de `Scaffold`, para el builder de `LazyColumn` y sus `item/items`, y para que `Button`/`ListItem` publiquen sus lambdas de texto sin esperar la medición de `SubcomposeLayout`. La lista muestra como máximo ocho callbacks de fila por callsite. La segunda pasada del mismo callsite se omite para evitar duplicar todo el contenido.

```sh
sh tools/materializar-emulador.sh
cd apkc
GOCACHE=/workspace/.cache/go-build GOMODCACHE=/workspace/.cache/go-mod \
  /tmp/apkc-onboarding/go-toolchain/go/bin/go build \
  -o /tmp/apkc-onboarding/apkc-compose-current .
/tmp/apkc-onboarding/apkc-compose-current preview \
  /tmp/apkc-onboarding/compose/navigation-fixture.apk \
  > /tmp/apkc-onboarding/current-preview.json
```

Resultado inicial: `error` vacío, 175.012 pasos y 19 nodos de texto. El árbol contiene `Compose fixture`, `Pulsos: 0`, `Incrementar estado`, y las filas `Elemento 1` a `Elemento 8` con `Fila de una LazyColumn`. La raíz se publicó en 360×640; los textos quedaron en secuencia vertical.

## Interacción medida

La prueba de integración lee el APK real sin `android.jar`, ejecuta `onCreate`, valida el árbol y envía dos pulsaciones. El botón incrementa `rememberSaveable` de 0 a 1. Luego se invoca el callback real de Navigation Compose: el `NavController` agrega la entrada `details/{itemId}`, el argumento `itemId` llega como entero `7`, y el contenido del destino publicado por `ComposeNavigator` emite `Detalle 7` y `Volver`.

```sh
sh tools/materializar-emulador.sh
cd apkc
APKC_COMPOSE_APK=/tmp/apkc-onboarding/compose/navigation-fixture.apk \
  GOCACHE=/workspace/.cache/go-build GOMODCACHE=/workspace/.cache/go-mod \
  /tmp/apkc-onboarding/go-toolchain/go/bin/go test -count=1 -run \
  '^(TestComposeNavigationFixtureReal|TestBundleConstructorInitializesAndCopiesValues|TestRegexPatternQuoteEscapaLiteralJava|TestUriDecodeDesescapaArgumentoDeRuta)$' -v .
GOCACHE=/workspace/.cache/go-build GOMODCACHE=/workspace/.cache/go-mod \
  /tmp/apkc-onboarding/go-toolchain/go/bin/go build \
  -o /tmp/apkc-onboarding/apkc-compose-nav-final .
/tmp/apkc-onboarding/apkc-compose-nav-final preview \
  --pulsar 0xfd000001 --pulsar 0xfd000002 \
  /tmp/apkc-onboarding/compose/navigation-fixture.apk
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  GOCACHE=/workspace/.cache/go-build GOMODCACHE=/workspace/.cache/go-mod \
  /tmp/apkc-onboarding/go-toolchain/go/bin/go build \
  -o /tmp/apkc-onboarding/apkc-compose-nav-final.wasm .
```

Resultado observado: las cuatro pruebas focales pasan. El binario nativo procesa las dos pulsaciones y devuelve `error: null`, 231.295 pasos y `pulsaciones=["0xfd000001","0xfd000002"]`; el árbol final tiene `Detalle 7` y `Volver`. Los builds nativo y WASM terminan con código cero. La lista inicial todavía limita el contenido a ocho callbacks de fila por callsite. `go test ./...` se volvió a ejecutar; sigue sin terminar verde porque este entorno no tiene `APKC_ANDROID_JAR`/`android.jar`, JDK 17 ni `android-stub-34-full.jar`, no incluye las fixtures `APK_FDROID` requeridas por dos pruebas y varios tests escriben bajo `/home/agent/.cache/apkc-web`, que aquí es de solo lectura. Se corrigió el helper de una prueba para que la falta de SDK no convierta los siguientes casos en un panic secundario; la corrida posterior termina con fallos por esos requisitos, sin aquel panic.

## Límites que siguen abiertos

Esto demuestra que el DEX de esta APK entrega contenido Compose al modelo, actualiza estado local y entra en el destino y argumentos reales que Navigation publicó en el DEX. La transición se presenta de forma síncrona: no se ejecutan ART ni las cuatro bibliotecas nativas que declara el APK, y no hay recolector de `StateFlow`, scheduler del `Recomposer` ni animación. El preview no calcula medidas/colocación de Compose, recorte por viewport, scroll, invalidación general de snapshots ni recomposición general de Navigation; las ocho filas son un límite de trabajo, no una medida del espacio visible real. No se obtuvo captura Android de referencia ni comparación visual de píxeles. El APK es una fixture concreta, no evidencia de compatibilidad universal con apps Compose.

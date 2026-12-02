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

La prueba opcional de integración lee el APK real sin `android.jar`, ejecuta `onCreate`, valida el árbol y pulsa el `idRef` del botón. El callback incrementa el `rememberSaveable`; el preview vuelve a ejecutar las ranuras guardadas de `Scaffold` y publica `Pulsos: 1`. La corrida del binario recién construido terminó con `error` vacío, 196.553 pasos, 19 textos y `pulsaciones=["0xfd000001"]`.

```sh
APKC_COMPOSE_APK=/tmp/apkc-onboarding/compose/navigation-fixture.apk \
  /tmp/apkc-onboarding/go-toolchain/go/bin/go test \
  -run '^TestComposeNavigationFixtureReal$' -v .
```

Resultado observado: `--- PASS: TestComposeNavigationFixtureReal` y `ok github.com/ajinasokan/apkc 0.572s`. Las pruebas sintéticas que usan `dexDeFuentes` se omiten cuando falta `android.jar`; no cuentan como pases. `go test ./...` se intentó y no terminó verde: faltan `APKC_ANDROID_JAR`/`android.jar` y JDK 17 para las pruebas de compilación Java; una prueba del emisor también produjo un panic al inicializar classpath sin el SDK. La suite completa debe repetirse con esas dependencias.

`--pulsar 0xfd000002` registra el pulso, pero conserva `Pulsos: 0` y la pantalla Home. El modelo no publica un `idRef` para los textos de fila, así que esta ejecución no demuestra que `NavController` haya cambiado el destino ni que una fila sea interactiva en Studio.

## Límites que siguen abiertos

Esto demuestra que el DEX de esta APK entrega contenido Compose al modelo y que el estado local del botón se actualiza; no demuestra paridad Android completa. No se ejecutan ART ni las cuatro bibliotecas nativas que declara el APK. El preview no calcula medidas/colocación de Compose, recorte por viewport, scroll, animaciones, invalidación de snapshots ni recomposición general de Navigation; las ocho filas son un límite de trabajo, no una medida del espacio visible real. No se obtuvo captura Android de referencia ni comparación visual de píxeles. El APK es una fixture concreta, no evidencia de compatibilidad universal con apps Compose.

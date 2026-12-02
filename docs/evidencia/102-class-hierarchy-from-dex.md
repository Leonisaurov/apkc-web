# §501 — Jerarquía de clases leída del DEX

Fecha de medición: 2026-12-01. APK Compose real `navigation-fixture.apk`, SHA-256
`fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`; Go 1.24.0.

`Class.getSuperclass()` y `Class.getInterfaces()` ahora leen la jerarquía de `class_def` que ya
está cargada en el programa. Para `Object`, primitivas e interfaces se conservan los resultados
definidos por Java; las arrays tienen `Object` como superclase y `Cloneable`/`Serializable` como
interfaces. Si el tipo no tiene definición en los DEX, se conserva el aviso de aproximación en vez
de fabricar metadata.

```sh
. /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
go test -count=1 -run '^(TestClassHierarchyMethodsReadDex|TestClasesReflexionDevuelvenArregloVacio|TestClassGetAnnotationLeeAnotacionRuntimeDelDex|TestComposeLazyColumnEjecutaBuilderUnaVezPorCallsite|TestComposeNavigationFixtureReal)$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-wasm-hierarchy.wasm .
go build -trimpath -o /workspace/.cache/apkc-env/bin/apkc .
APKC_COMPOSE_APK=/workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
  /workspace/.cache/apkc-env/bin/apkc preview --pulsar 0xfd000001 --pulsar 0xfd000002 \
  /workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
  > /workspace/.cache/apkc-env/evidence/compose-navigation-preview-hierarchy.json
```

`TestClassHierarchyMethodsReadDex` comprueba la clase hija `Child extends Base implements Marker`,
un resultado vacío exacto para `Base`, una interfaz con superclase nula y los dos casos de array.
La prueba de fallback anterior sigue pasando para tipos sin `class_def`. El build WASM terminó con
código cero.

En la APK real, el preview conserva `error=null`, las dos pulsaciones, `Detalle 7` y `Volver`; los
pasos suben de 231.295 a 231.809 y desaparecen los avisos de `Class.getSuperclass` y
`Class.getInterfaces`. Al avanzar, el recorrido revela `Class.isAssignableFrom` y `Map.putAll` como
dos fallbacks nuevos; por eso el total de avisos permanece en 26. `aproximado` sigue verdadero. La
salida actual tiene SHA-256
`fae1607967fb49b9049f439bdcb6dcc60537f43b56147ce64a4f684c5ec59ddf`. Esto reduce dos fallbacks
medidos; no ofrece reflexión JVM completa ni ejecución ART.

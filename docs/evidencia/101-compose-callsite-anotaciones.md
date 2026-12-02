# §500 — Callsite de LazyColumn y anotaciones Java

Fecha de medición: 2026-12-01. Toolchain Go 1.24.0, Temurin JDK 17.0.21.1 y Android SDK 34 / Build Tools 34.0.0.

## Defectos reproducidos y corregidos

La prueba `TestComposeLazyColumnEjecutaBuilderUnaVezPorCallsite` detectó que el builder de un mismo
`LazyColumn` se atendía dos veces. Al volver de una llamada Dalvik, `pcActual` retenía la posición
del método llamado; como el callsite forma parte de la identidad de composición, el retorno parecía
un callsite distinto y duplicaba la ejecución. `ejecutaCuerpo` ahora guarda y restaura el PC junto
con la identidad del callsite. La prueba del mismo builder pasa.

La prueba de reflexión de `Class.getAnnotation` descubrió dos huecos en el compilador de fuente
Java: `@interface` se intentaba leer como una anotación de clase y `@Retention(RUNTIME)` no aceptaba
la forma abreviada de un solo elemento. El parser reconoce los tipos de anotación, baja el atajo a
`value`, conserva `default` como `AnnotationDefault` y emite `ACC_ANNOTATION`. El intérprete lee
ese valor del DEX: el fixture ahora omite `rank` y `Name.rank()` devuelve `2`. También rechaza
elementos con parámetros y comas finales inválidas.

## APK real e interacción

Se volvió a ejecutar el APK Compose con dos pulsaciones de Navigation. APK:
`/workspace/.cache/apkc-env/fixtures/navigation-fixture.apk`, SHA-256
`fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`. Salida JSON:
`/workspace/.cache/apkc-env/evidence/compose-navigation-preview.json`, SHA-256
`6e5c7f0fccac5dd3e2e91ccff626176e53cb725a5afbae5c99aaa12a98dd99c0`.

```sh
. /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
go test -count=1 -run '^(TestComposeNavigationFixtureReal|TestComposeLazyColumnEjecutaBuilderUnaVezPorCallsite|TestClassGetAnnotationLeeAnotacionRuntimeDelDex|TestAnotacionesConElementosSimples|TestLaAnotacionDefaultEsUnaAnotacionAnidada|TestCompilarEnGoDexaIgualQueJavacConUnaDependencia|TestElLdcWInternaElTipoYCoincideConD8|TestFalsificacionDelOpcodeAusenteNoEscribeNop)$' .
go build -trimpath -o /workspace/.cache/apkc-env/bin/apkc .
APKC_COMPOSE_APK=/workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
  /workspace/.cache/apkc-env/bin/apkc preview --pulsar 0xfd000001 --pulsar 0xfd000002 \
  /workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
  > /workspace/.cache/apkc-env/evidence/compose-navigation-preview.json
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-wasm.wasm .
```

La salida da `error: null`, 231.295 pasos, dos pulsaciones y un árbol con `Detalle 7` y `Volver`.
El modelo sigue marcado aproximado y enumera llamadas de framework que todavía reciben fallback;
lee cuatro DEX y registra cuatro bibliotecas `.so` con análisis ELF. No ejecuta esas bibliotecas ni
usa ART, y esto no mide geometría pixel-perfect ni una recomposición general.

## Suite y límites

Go 1.24.0 pasó ocho pruebas focales, el build WASM y el comando real del APK. La suite completa con
seis pruebas externas omitidas pasó; se omitieron solo estos casos porque sus archivos no están en
el checkout: tres requieren `APKC_STUB_JAR`, dos `APK_FDROID`, y `TestLaEvidenciaDelCuartoApk`
requiere `preview-post.json` bajo el directorio del usuario del proceso. La ejecución sin omitirlas
no está verde hasta recuperar esos artefactos. La matriz Compose permanece parcial: este APK no
demuestra compatibilidad universal ni ejecución bajo Android real.

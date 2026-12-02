# §502 — APIs Java que abre el APK Compose

Fecha de medición: 2026-12-01. APK Compose real `navigation-fixture.apk`, SHA-256
`fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`; Go 1.24.0.

`Class.isAssignableFrom` recorre superclases e interfaces disponibles en `class_def`; respeta
identidad, primitivas, arrays, covariance de arrays de referencia y los padres universales de una
array (`Object`, `Cloneable`, `Serializable`). Si una clase externa deja un tramo sin metadata, no
se inventa `false` y la API conserva su diagnóstico de fallback. `Map.putAll(Map)` copia el respaldo
de mapas modelados, sin compartirlo ni crear claves; `null` produce `NullPointerException`.

`Activity.getFragmentManager` entrega un manager sintético que devuelve el `ReportFragment` de
Lifecycle como referencia inerte. La vista previa ya despacha su propio ciclo de vida, por lo que no
ejecuta transacciones del framework; la decisión deja una aproximación tipada. `Float` y `Double`
implementan `compare` con el orden Java de NaN y cero con signo, `isNaN`, `isInfinite`, conversiones
raw/canonical de bits y sus inversas.

```sh
. /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
go test -count=1 -run '^(TestClassHierarchyMethodsReadDex|TestMapPutAllCopiesOnlyExistingEntries|TestActivityFragmentManagerKeepsLifecycleReportFragmentInert|TestFloatingPointPredicatesMatchJavaSemantics|TestFloatingPointCompareMatchesJavaOrdering|TestFloatingPointBitConversionsMatchJavaSemantics|TestComposeLazyColumnEjecutaBuilderUnaVezPorCallsite|TestComposeNavigationFixtureReal)$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-wasm-502.wasm .
go build -trimpath -o /workspace/.cache/apkc-env/bin/apkc .
APKC_COMPOSE_APK=/workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
  /workspace/.cache/apkc-env/bin/apkc preview --pulsar 0xfd000001 --pulsar 0xfd000002 \
  /workspace/.cache/apkc-env/fixtures/navigation-fixture.apk \
  > /workspace/.cache/apkc-env/evidence/compose-navigation-preview-502.json
```

El test focal pasó y el WASM compiló. La salida JSON real, SHA-256
`8c69d7d591cb726986b2c2e8fc6d8c069e4ed1a9b007a389d3915f52fd9106bf`, mantiene las dos pulsaciones,
`error=null`, 179.856 pasos, el árbol `Detalle 7`/`Volver`, cuatro DEX y cuatro `.so` inventariadas.
No quedó diagnóstico `api-no-soportada`. Sí quedan 26 avisos en total (cinco aproximaciones API
tipadas, además de avisos de reflexión, nativos y el modelo Compose); `aproximado=true`. No se
ejecutaron ART ni JNI: la prueba demuestra solo esta APK, no compatibilidad Compose general.

La suite amplia `go test ./... -skip='^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$'` terminó `ok github.com/ajinasokan/apkc 128.401s`. Omite seis pruebas que dependen de `APKC_STUB_JAR`, `APK_FDROID` o `preview-post.json` ausentes; la corrida sin exclusiones no se cuenta como verde. `node prueba.js` no se ejecutó en esta tanda.

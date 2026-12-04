# §576 — coroutines minificadas y `Context.getMainExecutor` en el AAB Watch

**Medido: 2026-12-04.** El Watch empaqueta kotlinx.coroutines con nombres R8: su `JobSupport` es
`Lt7/d1;`, el estado activo `Empty` es `Lt7/n0;` y `CompletedExceptionally` es `Lt7/q;`. El modelo
anterior buscaba los nombres completos de Kotlin y no interceptaba esa transición; `onCreate`
fallaba a los 6.103 pasos por doble completación. Se añadió detección estructural basada en el
campo `_state`, `AtomicReferenceFieldUpdater`, el estado activo de un booleano y la causa/flag del
wrapper excepcional. La prueba unitaria cubre esas formas minificadas y un estado inactivo negativo.

El siguiente corte era `Context.getMainExecutor()`: se modela como `Executor` sobre la cola lógica
única. La prueba confirma que `execute(Runnable)` lo difiere y no lo ejecuta de forma reentrante.
`TestAABConversionRuntimeConBibliotecasNativasReales` convierte el fixture público
`watch-face-from-tool.aab`, genera su APK SDK 32 y exige que el `onCreate` actual termine sin error.
Go nativo cumple la aserción; el preview llega a 5.847 pasos.

La misma corrida conserva `nodos=1`, no tiene layout XML y no publica ningún intento
`System.loadLibrary`. Las cinco `.so` solo se inventarían; esta mejora no demuestra que Watch se
represente visualmente ni que su código nativo se ejecute. El siguiente paso es seguir el flujo Wear
después de `onCreate` y encontrar qué evento/dispatcher falta para alcanzar la carga JNI.

## Comprobaciones

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  go test -run '^(TestAABConversionRuntimeConBibliotecasNativasReales|TestContextGetMainExecutorEntregaLaColaLogica|TestTransicionJobSupportR8ReconoceSuEstructuraMinificada)$' -count=1 -v .

GOOS=js GOARCH=wasm CGO_ENABLED=0 \
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/tmp/apkc-glide-fixture/libglide-webp.so \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexLoadRealGlideWebp(RegistersJNIFromAPK|DecodesByteArray)$' -count=1 -v .

GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-watch-coroutines.wasm .
```

Las dos pruebas Go nativas dirigidas pasaron; las dos pruebas Glide también pasaron bajo WASM/Node.
El WASM de producción mide 20.950.483 bytes, SHA-256
`62235e454e2b31a840d2497b19c967ee274470d83e83db051d1b2d4190898630`. `node prueba.js` y el flujo
AAB de Studio en Chromium terminaron `todo en orden` con ese WASM.

La suite Go nativa amplia terminó `ok github.com/ajinasokan/apkc 122.894s` y
`ok github.com/ajinasokan/apkc/nativearm64 0.119s`, con las seis exclusiones externas enumeradas
en el comando del traspaso (§573): `APKC_STUB_JAR`, `APK_FDROID` y `preview-post.json`.

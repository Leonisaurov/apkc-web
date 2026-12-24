# §510 — Límites y errores explícitos para JNI en Go/WASM

Fecha: 2026-12-02 (hora de Ciudad de México).

Se endureció el runtime ARM64 puro de Go que usa `apkc preview` en el navegador:

- El loader rechaza tablas RELA truncadas e índices de símbolos con el bit alto sin panic; compara
  enlaces de sección sin conversión a `int` y deja los símbolos `SHN_ABS` sin rebasing.
- Cada import ELF debe pertenecer al ABI Go/JNI que sí implementa el guest. Una biblioteca con un
  símbolo externo aún no modelado falla al cargar y nombra el import.
- Los loads escalares `LDRSB`, `LDRSH` y `LDRSW`, en formas de offset escalado y sin escalar,
  extienden signo según el registro W/X de destino.
- JNI acepta `null` y `(*floatArray)(nil)` para argumentos `float[]`, rechaza versiones
  `JNI_OnLoad` desconocidas y valida tipos de retorno antes de llamar código nativo. Las cargas
  fallidas conservan el error y no repiten constructores/`JNI_OnLoad`; descartan los registros JNI
  parciales de esa carga.
- El guest limita su heap a 1 MiB y la suma de imágenes ELF a 128 MiB. Los buffers de elementos y
  handles de arreglos JNI locales se liberan al volver de la llamada y se reutilizan en la siguiente.

La DSO AndroidX ARM64 real de §507 sigue cargando, registra los ocho métodos, y la prueba DEX/JNI
integrada conserva el resultado `[2, 3, 1.6, 2.4, 0.8, 1.2]`. También se probaron ELF truncado,
índice RELA `0x80000000`, `SHN_ABS`, imports desconocidos, agotamiento del heap, versiones JNI no
admitidas y cargas enteras con signo. Las pruebas focales pasaron en Go nativo y en Go/WASM bajo
Node.

Binario de producción Go/WASM: **19.507.370 bytes**, SHA-256
`496b02f118e15116e71a8e4985a5c920acef6b5e489d360eb2f22025e75aeeea`. El recurso comprimido servido
por el service worker en el gate de Chromium ocupó 4.857.554 bytes y su hash coincidió con el
manifiesto.
Benchmark `BenchmarkPreviewARM64ACCNativelyConic`, 100 llamadas, mismas 287 instrucciones invitadas:
mediana de **11,113 ns/op** nativo (2160 B/op, 29 allocs/op) y **63,301 ns/op** WASM/Node
(2160 B/op, 29 allocs/op), en tres corridas de un segundo. El benchmark mide una función pequeña de
AndroidX, no una app completa.

`studio/prueba-pestana.js` se ejecutó en Chromium real con este WASM, SDK 34 y las plantillas Java
`hola`/`traducido` generadas y compiladas por Go. Resultado final: **269 comprobaciones bien, 0 mal**;
el gate opcional de red externa quedó omitido. Chromium cargó el WASM de 19.507.370 bytes (hash del
manifiesto coincidente), usó OPFS, compiló y firmó APKs, volvió a compilar un proyecto con el
`android.jar` guardado, ejecutó el preview en el canvas y navegó entre dos actividades. También
compiló y verificó AAB y APK compañera. En la prueba incremental de esa pestaña, el mismo build pasó
de 1.276 ms en frío a 373 ms en caliente (el trabajo de `apkc` bajó de 870 a 137 ms); es una sola
fixture y no predice el coste de compilar proyectos grandes.
Hashes de las APK de idioma usadas por el gate: `hola` (9.183 bytes),
`8816b446fb4e4cfa5f73c5a7f3850c90dc5a248b84ca657af98fca2aa55b3f1d`; `traducido` (9.825 bytes),
`86c939cdfe5c40b4d53945d8731053fdeb9734cc407adfdbde0dff457b0e4c27`. `studio/e2e.sh` contiene
los helpers de generación y compilación de esas plantillas (`sembrar_proyecto`/`compilar_fixture`).

Comandos de reproducción en `apkc/`:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  go test . ./nativearm64 -run 'Test(DescriptoresFirmaJNI|PuenteJNICubreNulosYRechazaRetornosAntesDeEjecutar|PreviewDispatchesACCNativeIntoGoARM64Guest|DexLoadLibraryYDespachaMetodoNativoDeAPK|MalformedELFRelocationsReturnErrors|AbsoluteELFSymbolIsNotRebased|GuestRejectsELFWhenAggregateImageBudgetIsFull|LoadLibraryCachesFailureAndDoesNotRetryAValidReplacement|GuestHeapIsBoundedAndReusesDeletedArrayBuffers|GuestHeapRejectsOverflowAndUnsupportedImports|LoadLibraryRejectsUnsupportedJNIVersions|AArch64SignedByteHalfAndWordLoadsExtendCorrectly)$' -count=1
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" . ./nativearm64 \
  -run 'Test(DescriptoresFirmaJNI|PuenteJNICubreNulosYRechazaRetornosAntesDeEjecutar|PreviewDispatchesACCNativeIntoGoARM64Guest|DexLoadLibraryYDespachaMetodoNativoDeAPK|MalformedELFRelocationsReturnErrors|AbsoluteELFSymbolIsNotRebased|GuestRejectsELFWhenAggregateImageBudgetIsFull|LoadLibraryCachesFailureAndDoesNotRetryAValidReplacement|GuestHeapIsBoundedAndReusesDeletedArrayBuffers|GuestHeapRejectsOverflowAndUnsupportedImports|LoadLibraryRejectsUnsupportedJNIVersions|AArch64SignedByteHalfAndWordLoadsExtendCorrectly)$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./... -run '^$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-preview-native-final.wasm .
cd ..
sh tools/correr.sh -- env APKC_WASM=/tmp/apkc-preview-native-final.wasm \
  APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
  APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
  KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
  ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
  CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

La compilación cruzada de todos los paquetes y fuentes de test también pasó con `go test -run '^$'`
bajo `GOOS=js GOARCH=wasm`. Al ejecutar la suite completa en ese hospedador, fallan tests de
integración host-only que abren pipes de `os/exec` para `aapt2`/`dexdump`/`unzip` (`pipe: not
implemented on js`); algunos validan procesos externos que no existen dentro del navegador. Esto no
impide el build WASM de producción ni sustituye el gate de Chromium, que sí recorrió el flujo web.

La suite amplia Go se corrió por separado con los seis tests de insumos ausentes excluidos:

```sh
cd /workspace/apkc-web/apkc
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  go test ./... -count=1 -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$'
```

La suite amplia terminó `ok github.com/ajinasokan/apkc 129.235s` y `ok
github.com/ajinasokan/apkc/nativearm64`; se excluyeron seis pruebas cuyos insumos no están en este
entorno (`android-stub-34-full.jar`, `APK_FDROID` y `preview-post.json`).

**Límites abiertos:** la tabla dinámica depende de section headers y no decodifica Android APS2 ni
RELR; solo se admiten relocaciones `RELATIVE`, `GLOB_DAT`, `JUMP_SLOT` y `ABS64`. No hay dependencias
transitivas Bionic, objetos/string JNI generales, argumentos en stack AAPCS64 ni otros ABI. Chromium
validó el WASM del editor, build, preview Java/XML y navegación; no ejecutó una DSO JNI en la pestaña.
No se repitió aún la APK Compose completa con el nuevo loader y no se afirma compatibilidad con
Godot, Termux, ART ni apps nativas arbitrarias. En esta corrida §510, la DSO AndroidX solo se
ejecutó en Go/WASM bajo Node; la prueba posterior §511 la ejecuta también en Chromium con una APK
fixture específica.

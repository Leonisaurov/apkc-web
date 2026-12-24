# §572 — conversión Go/WASM de módulos AAB seleccionados

**Medido: 2026-12-04.** `aab-apk --sdk N [--incluir modulo,...]` conecta el plan de módulos, la
fusión `resources.pb` → ARSC multipaquete, la fusión de manifests y la copia de los archivos del
módulo base y de las features seleccionadas. Renumera los DEX para que la salida tenga una secuencia
continua, conserva `res/`, `assets/`, `lib/<abi>/` y ficheros raíz, elimina metadata de split, y
rechaza colisiones de ruta, asset packs seleccionados y condiciones de entrega que el perfil no
puede evaluar. Sin `--sdk`, un AAB con módulos extra sigue recibiendo un rechazo explícito.

## AAB install-time y feature on-demand

Fixture pública `install-time-permanent-modules.aab`, SHA-256
`83d7d10b6036da2f94ad34483a5c3d5a32891b08e4fd1a658165c55258bdaff2` (1.172.240 bytes). Con SDK
35 el plan selecciona `base` y `initialInstall`, deja fuera la feature on-demand `java` y el asset
pack `assets`. El test gated `TestAABConversionMultiModuloConPerfilReal` ejecuta el merge real,
comprueba la activity `com.google.android.samples.dynamicfeatures.MainActivity`,
`res/layout/activity_main.xml` y 18 nodos del preview. También comprueba que `--incluir java`
incorpora `res/layout/activity_feature_java.xml` y que seleccionar `assets` falla antes de escribir
la APK.

Salida `base + initialInstall`: 1.346.632 bytes, SHA-256
`ae840a0c9d82fa9ed1ca43df46064f50e5d5b5a9810f69ea3b1ce79866b673ce`. Salida adicional con `java`
solicitada: 1.348.935 bytes, SHA-256
`4ac3149eadf9650c004eda51f554efd0e8c59453e2b019603a9deda6764b9051`. Para las dos selecciones,
Go nativo y Go/WASM produjeron APKs byte por byte idénticas; `aapt2 dump resources --no-values` y
`aapt2 dump xmltree --file AndroidManifest.xml` aceptaron ambas.

Contra la APK universal de bundletool 1.18.3 para `base,initialInstall`, los dumps ARSC coinciden
salvo `0x7e030000 xml/splits0`, metadata que bundletool sintetiza al crear el universal. El manifest
Go conserva el contenido fusionado de app, y omite la declaración `dist:module` de la feature y las
entradas `com.android.dynamic.apk.fused.modules`/`com.android.vending.splits` que bundletool añade
al universal. No se afirma igualdad byte a byte ni equivalencia de instalación Play.

## Watch `base + runtime`, DEX y bibliotecas ELF

Fixture pública `watch-face-from-tool.aab`, SHA-256
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6` (3.720.826 bytes). El perfil
SDK 32 selecciona `base + runtime` por `max-sdk=32`; el plan mantiene `fusing=excluido`, metadata de
una feature que la conversión monolítica retira. La APK resultante mide 5.430.535 bytes, SHA-256
`939157f2c75736e1cd3c8dc60443aeb7af5280699759c579b19a667e419c8504`; trae `classes.dex`,
`classes2.dex`, `classes3.dex` y las cinco variantes de `libglide-webp.so` para `arm64-v8a`,
`armeabi-v7a`, `armeabi`, `x86` y `x86_64`.

`aapt2` acepta su `resources.arsc` y `AndroidManifest.xml`. El dump de recursos difiere de la salida
universal de bundletool solo por su `xml/splits0` sintético. El manifest fusionado conserva el
servicio `WatchFaceStudioRuntime` de la feature; al ser `fusing=false`, ese contenido no aparece en
la APK universal de bundletool que se usó como contraste. La APK fusionada no equivale al conjunto
de splits que instalaría Play.

`apkc preview --sin-ejecutar` abre el archivo: identifica el paquete y `EditorActivity`, analiza las
cinco cabeceras ELF y encuentra `DT_NEEDED`/`JNI_OnLoad` en las cinco bibliotecas bajo el límite de
1 MiB por archivo y 4 MiB por APK. La ruta legacy `armeabi` ahora se compara como ELF32 little
endian, `EM_ARM` (40). La corrida informa que no hay layout XML para esa activity y no ejecuta
ninguna `.so`; tampoco prueba el ciclo Wear/ART ni que la app Watch complete `onCreate`.

## Go/WASM y verificaciones

El WASM de producción mide 20.931.997 bytes, SHA-256
`fa2e6b07dc2256e9e1bd924a5ccdc69c39ea6ec1f804c62bb4214487a7b444e4`. El shim ejecutó la conversión
para los perfiles anteriores y `cmp` confirmó igualdad byte por byte con Go nativo en las tres
salidas (`base + initialInstall`, `base + initialInstall + java` y `base + runtime`). Las seis
comprobaciones `aapt2` de recursos/manifests terminaron con código cero.

También se firmó una copia de la APK Watch para comprobar el paso posterior. `apkc debug-keystore`
creó un JKS temporal y `apkc sign` produjo una copia de 5.499.817 bytes, SHA-256
`f6237814e72f0d63b21a0b83066bb7fb827d1cc884ce30aa79ccd33221db3f11`. `apksigner verify --verbose
--min-sdk-version 18` confirma v1, v2 y v3; `apkc verify` confirma v1, v2, v3 y v4. La clave es de
depuración y no es una identidad de publicación. El comando no instala la APK en un dispositivo.

La suite amplia terminó `ok github.com/ajinasokan/apkc 121.231s` y
`ok github.com/ajinasokan/apkc/nativearm64 0.177s`, con seis exclusiones por inputs externos
ausentes: `APKC_STUB_JAR`, `APK_FDROID` o `preview-post.json`. Incluyó los tests reales de fusión del
manifest y conversión de los dos AAB públicos. La corrida focal final `go test -run '^TestAAB'`
pasó con ambas variables de AAB configuradas: `TestAABFusionaManifiestosReales`,
`TestAABConversionMultiModuloConPerfilReal` y `TestAABConversionRuntimeConBibliotecasNativasReales`
ejecutaron sus fixtures reales. `TestAABGoSeConvierteEnAPKConElMismoModelo` se saltó porque no hay
keystore de debug en `/home/agent/.android/debug.keystore`. Una prueba AXML nueva reproduce
`android:buttonTint` y `app:buttonTint` con IDs distintos: el escritor conserva ambos nombres de pool
y sus IDs de recurso.

Comandos reproducibles desde el checkout:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc

APKC_AAB_MULTI_MODULE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab \
APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...

GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-aab-multimodule-final.wasm .
go run . aab-plan --sdk 35 /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab
go run . aab-apk --sdk 35 -o /tmp/apkc-install-selected-go.apk /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab
go run . aab-apk --sdk 35 --incluir java -o /tmp/apkc-install-selected-java.apk /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab
go run . aab-apk --sdk 32 -o /tmp/apkc-watch-sdk32.apk /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab

node /workspace/apkc-web/shim/navegador-sim.js --montar /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab:/bundle.aab --exportar /selected.apk:/tmp/apkc-watch-selected-wasm.apk /tmp/apkc-aab-multimodule-final.wasm aab-apk --sdk 32 -o /selected.apk /bundle.aab
aapt2 dump resources --no-values /tmp/apkc-watch-sdk32.apk
aapt2 dump xmltree --file AndroidManifest.xml /tmp/apkc-watch-sdk32.apk
go run . preview --sin-ejecutar /tmp/apkc-watch-sdk32.apk
go run . debug-keystore --out /tmp/apkc-watch-debug.jks
go run . sign --keystore /tmp/apkc-watch-debug.jks --storepass android --keyalias androiddebugkey --out /tmp/apkc-watch-sdk32-signed.apk /tmp/apkc-watch-sdk32.apk
apksigner verify --verbose --min-sdk-version 18 /tmp/apkc-watch-sdk32-signed.apk
go run . verify /tmp/apkc-watch-sdk32-signed.apk
```

**Límites vigentes:** la selección de módulos todavía no está expuesta en la UI de Studio; asset
packs seleccionados se rechazan; las condiciones por hardware/país no se evalúan; conflictos de
ruta entre módulos se rechazan; la conversión aplana los módulos a una APK sin firma y elimina
metadata de split. La inspección ELF no ejecuta natives y el preview sigue siendo aproximado. No se
instaló la salida en ART.

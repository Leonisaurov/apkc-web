# §498 — AAB externo, APK universal y splits multi-paquete

Fecha: 2026-12-01.

## Oráculo y conversión

Se usó el fixture `watch-face-from-tool.aab` del repositorio público `google/bundletool`, checkout
`586a43a450712a1067f3d92cf7574dee68226302`. Su SHA-256 es
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`. `bundletool` 1.18.3
(JAR SHA-256 `a099cfa1543f55593bc2ed16a70a7c67fe54b1747bb7301f37fdfd6d91028e29`) validó el bundle
con `java -jar bundletool-all-1.18.3.jar validate --bundle watch-face-from-tool.aab`, rc 0.

La conversión de referencia a universal se hizo fuera del producto:

```sh
java -jar bundletool-all-1.18.3.jar build-apks \
  --mode=universal --modules=base,runtime \
  --bundle=watch-face-from-tool.aab --output=base-runtime.apks \
  --aapt2=/workspace/.android-sdk/build-tools/35.0.0/aapt2 \
  --ks=/workspace/.userhome/.android/debug.keystore \
  --ks-pass=pass:android --ks-key-alias=androiddebugkey --key-pass=pass:android
unzip -p base-runtime.apks universal.apk > base-runtime.apk
```

`apksigner verify --verbose base-runtime.apk` confirmó firma APK v3. `resources.arsc` mide
1.204.740 bytes y el APK tiene SHA-256
`cf6840512ff4394d4d58b59cfaad3733c4f802525308e96707bdf1dd83e7db81`. `aapt2 dump resources`
identifica dos paquetes: `com.watchfacestudio.testinstall` (id `0x7f`) y
`com.samsung.android.wearable.dwf.base.runtime` (id `0x80`). El segundo contiene un chunk
`RES_TABLE_LIBRARY` y comparte ids locales de tipo y de clave con el paquete base.

## Splits dirigidos

`bundletool build-apks --mode=default` se ejecutó con estas dos especificaciones de dispositivo:

```json
{"supported_abis":["arm64-v8a"],"supported_locales":["en-US"],"screen_density":420,"sdk_version":35}
{"supported_abis":["x86_64"],"supported_locales":["es-MX"],"screen_density":160,"sdk_version":35}
```

`extract-apks --modules=base,runtime --device-spec ...` eligió seis APKs por perfil. ARM64 eligió
`runtime-arm64_v8a.apk`, `runtime-en.apk` y `runtime-xxhdpi.apk`; x86_64 eligió
`runtime-x86_64.apk`, `runtime-es.apk` y `runtime-mdpi.apk`, además de los splits base de cada
perfil. `apksigner verify` pasó para las doce APKs extraídas y la universal. Los SHA-256 de
`libglide-webp.so` dentro del AAB y del split coinciden: ARM64
`5b25b645a55841e9b8193e2a160568235316daee0864ce21d4d44211a72d6cad`, x86_64
`6d6a52d292aa3075630a5ae7fed0345dc26657a1b0fdfd627f83d6aea5f1c16e`.

## Cambio y comprobación del preview

`apkc/recursos.go` ahora acepta varios `ResTable_package`, conserva los pools locales de tipos y
claves, aplica `typeIdOffset`, resuelve recursos usando el byte de paquete del id y valida/guarda
`RES_TABLE_LIBRARY`. Se añadió una prueba sintética con ids locales repetidos y otra optativa con
el APK real:

```sh
APKC_AAB_MULTI_PACKAGE_APK=/tmp/apkc-onboarding/aab-f2-2/watch/base-runtime.apk \
  go test -count=1 -run '^(TestLectorDeTablaReproduceLoMedido|TestLeeTablaResuelvePaquetesConPoolsLocales|TestLeeBibliotecasValidaCabeceraEntradasYTamano|TestLeeTablaAABMultiPaqueteReal|TestMarcoRechaza|TestTablaPB|TestEscritor)$' .
```

Resultado: `ok github.com/ajinasokan/apkc 0.021s`. El CLI nativo abrió la APK con `apkc preview` en
69.549616 ms y el build WASM hizo lo mismo por `shim/navegador-sim.js` en 275.76192 ms. Ambos
modelos coinciden en paquete `com.watchfacestudio.testinstall`, actividad
`com.samsung.android.wearable.watchfacestudio.editor.EditorActivity`, raíz `FrameLayout` con texto
`TestInstall`, un nodo y cinco entradas nativas. El inventario encuentra `libglide-webp.so` para
cinco ABIs; `armeabi` queda `no_inspeccionada`, y las otras cuatro cabeceras se analizan.

Esta prueba confirma lectura del APK universal generado por `bundletool`, no una ruta de importación
de AAB dentro de Studio. Los splits se compararon y verificaron, pero no se fusionaron para preview
ni se instalaron. El modelo mostró un nodo: no representa la pantalla real del reloj. No hubo
Chromium, dispositivo Android, ART, carga JNI ni ejecución nativa. El AAB, APKs, JAR y salidas
permanecen en `/tmp`; no son fixtures versionados.

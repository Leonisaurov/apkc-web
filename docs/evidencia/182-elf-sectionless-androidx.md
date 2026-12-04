# §581 — carga de DSO AndroidX ARM64 sin section headers

El cargador Go ahora obtiene símbolos y relocaciones desde `PT_DYNAMIC`, con límites derivados de
`DT_HASH` o `DT_GNU_HASH`; aplica las tablas `DT_RELA` y `DT_JMPREL`. Ya no necesita que la ELF
conserve una tabla de secciones. Para la prueba se quitó de la copia de la DSO `e_shoff`,
`e_shentsize`, `e_shnum` y `e_shstrndx`; no se modificaron sus segmentos, código ni tablas dinámicas.

La entrada fue `navigation-fixture.apk`, SHA-256
`fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`, con la DSO real
`libandroidx.graphics.path.so`, SHA-256
`41e9a793c43a0f4fddb19e33f346bace464f30f888ba7b9eaf96294ea115bfb6`. El test confirma que
`debug/elf` ya no ve secciones y que el guest carga la copia: `JNI_OnLoad` devuelve `0x10006`, registra
`internalConicToQuadratics` y la DSO devuelve `2` junto con
`[2, 3, 1.6, 2.4, 0.8, 1.2]`.

Desde `apkc/`, con la DSO extraída del APK:

```sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/native-audit/libandroidx.graphics.path.so \
  go test ./nativearm64 -run '^(TestLoadRealAndroidXARM64ImageWithoutSectionHeaders|TestGoARM64RuntimeExecutesAndroidXImageWithoutSectionHeaders|TestMalformedELFRelocationsReturnErrors)$' -count=1 -v
```

Resultado Go nativo: tres pruebas pasan en 0,003 s. Go/WASM bajo Node, mismo comando con:

```sh
go_js_wasm_exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec"
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/native-audit/libandroidx.graphics.path.so \
  GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$go_js_wasm_exec" \
  -run '^(TestLoadRealAndroidXARM64ImageWithoutSectionHeaders|TestGoARM64RuntimeExecutesAndroidXImageWithoutSectionHeaders|TestMalformedELFRelocationsReturnErrors)$' \
  ./nativearm64
```

También pasa en 0,534 s. Se mantienen límites: solo AArch64 y las relocaciones RELA implementadas;
Android APS2, RELR, TLS general, versiones de símbolos, Bionic general, concurrencia y otras ABI
siguen pendientes. Esta prueba ejecuta una DSO AndroidX real concreta; no declara que cualquier ELF
o app sea compatible.

La misma ruta se ejecutó desde Chromium real en el worker Go/WASM de Studio. La APK de prueba
`/tmp/apkc-browser-sectionless.apk` contiene la DSO AndroidX sin section headers; sus SHA-256 son
`bf913acf8f128e6ec39f55a85e604d7c1d744ed60d773a081787157b9f37c355` para la APK y
`55fddc2e14519fb4b2d6a82e553028e2b4644a4a9959a9f9f85c10f49df45e77` para la DSO. El guest carga
`libandroidx.graphics.path.so` y el callback JNI entrega `2` y `1.6`. El gate completo finalizó con
270 comprobaciones correctas, cero fallos, 602 solicitudes locales y cero WebSockets; no se
inspeccionaron pixels para esta fixture. La salida también confirma OPFS y `crossOriginIsolated`.

# §580 — parser SAX DEX sobre el XML raw real del Watch

La conversión Go del AAB `watch-face-from-tool.aab` conserva el recurso `raw/watchface` y su ruta
`res/raw/watchface.xml`. La prueba abre el recurso desde el ZIP de la APK, lo procesa con
`encoding/xml` en Go y despacha sus eventos al handler DEX real. El recorrido del servicio crea el
Engine `Lg1/q0$c;`, registra y ejecuta el callback real de `SurfaceHolder`, y corre un frame DEX de
`Choreographer`.

La fixture produjo **15 elementos XML y 32 callbacks SAX DEX**, con un intento de parser sin error,
un callback de superficie, un frame y `intentos JNI=[]`. Esto prueba lectura de XML y callbacks en
este recorrido; no prueba pixels, dibujo de la carátula, ART, `ServiceManager`, una Surface del host ni
un scheduler Android concurrente. Los diagnósticos de APIs del sistema permanecen visibles.

El AAB fuente tiene SHA-256
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`.

Desde `apkc/`, prueba focal Go nativa:

```sh
APKC_STUB_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  go test -run '^TestAABConversionRuntimeConBibliotecasNativasReales$' -count=1 -v .
```

La misma prueba en Go/WASM bajo Node:

```sh
go_js_wasm_exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec"
APKC_STUB_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$go_js_wasm_exec" \
  -run '^TestAABConversionRuntimeConBibliotecasNativasReales$' -count=1 -v .
```

Ambas pasaron en 0,394 s nativo y 0,390 s WASM/Node en el árbol de esta entrega. El browser gate no
ejecuta este callback de servicio; §579 conserva el resultado Chromium 270/0 para el build y la
fixture JNI Glide separada.

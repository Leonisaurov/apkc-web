# §573 — DSO real de Glide ejecutada desde `Activity.onCreate` en Go y WASM

**Medido: 2026-12-04.** Tomé `lib/arm64-v8a/libglide-webp.so` de la APK Watch SDK 32 generada
en §572. El AAB público fuente es `watch-face-from-tool.aab` (SHA-256
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`); la APK convertida mide
5.430.535 bytes y tiene SHA-256 `939157f2c75736e1cd3c8dc60443aeb7af5280699759c579b19a667e419c8504`.
La DSO ARM64 real mide 321.880 bytes, SHA-256
`5b25b645a55841e9b8193e2a160568235316daee0864ce21d4d44211a72d6cad`.

## Ejecución Go nativa y WASM

El test gated `TestDexLoadRealGlideWebpRegistersJNIFromAPK` genera DEX de prueba, empaqueta la DSO
extraída en `lib/arm64-v8a/` y ejecuta `System.loadLibrary`; `JNI_OnLoad` registra diez métodos y la
prueba verifica `nativeDecodeByteArray`. `TestDexLoadRealGlideWebpDecodesByteArray` llama la JNI
registrada con bytes WebP y comprueba un `Bitmap` 2×2, stride 8 y cuatro píxeles RGBA rojos. Además
construye una APK con una `Activity` y un `ImageView`, llama la ruta de producción
`modeloVistaDeAPK`, y verifica que `onCreate` no falla, imprime `DECODE_OK`, informa la DSO como
`cargada` y publica esos mismos píxeles en el árbol visual.

Comandos Go nativo:

```sh
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/tmp/apkc-glide-fixture/libglide-webp.so \
  go test -run '^TestDexLoadRealGlideWebp(RegistersJNIFromAPK|DecodesByteArray)$' -count=1 -v .
```

Comandos WASM bajo Node:

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
APKC_NATIVE_GLIDE_WEBP_FIXTURE=/tmp/apkc-glide-fixture/libglide-webp.so \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexLoadRealGlideWebp(RegistersJNIFromAPK|DecodesByteArray)$' -count=1 -v .
```

Las dos pruebas pasaron en ambos targets. El test nativo del decoder tardó 0,03 s; bajo WASM/Node,
0,17 s. La corrida WASM completa tardó 1,55 s. La APK temporal exportada para probar el CLI mide
158.972 bytes, SHA-256 `ecadfbf1adc5f9fd27da797a7ac244b138cf3f567d2b8043f6931e68e1823d46`; `go run .
preview /tmp/apkc-glide-fixture/glide-runtime.apk` termina sin error en 180 pasos, carga
`libglide-webp.so` con JNI 1.4 y devuelve `DECODE_OK` junto a un `ImageView` 2×2.

## Límite de esta prueba

Esto ejecuta la biblioteca ARM64 de Glide, su `JNI_OnLoad` y su decoder WebP en una `Activity`
fixture con el guest ARM64 escrito en Go; la ruta pasó tanto en el binario Go nativo como al compilar
los tests a Go/WASM y ejecutarlos en Node. No ejecuta ART ni el `.so` de Samsung/Godot, ni demuestra
que el proceso Watch real alcance su llamada nativa. La APK completa `watch-face-from-tool` todavía
falla en `onCreate` a los 6.103 pasos: el `Job t7.l1` se completa normalmente y luego vuelve a
completarse con `t7.q`. El próximo hito sigue siendo corregir el ciclo de coroutines observado y
llevar perfil, módulos y firma AAB al flujo de Studio.

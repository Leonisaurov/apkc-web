# §545 — `CallStaticObjectMethodA` devuelve referencias de métodos DEX

Fecha: 2026-12-03. `CallStaticObjectMethodA` (slot 116) conserva `Bitmap.createBitmap` y añade la
invocación de otros métodos estáticos DEX con retorno de referencia. La llamada comprueba que el
`jclass` corresponda al owner del ID estático, valida el descriptor de retorno, decodifica los
argumentos de `jvalue[]` y ejecuta el host DEX. El valor que vuelve se convierte en un handle JNI
con su descriptor de clase e identidad; null vuelve como handle cero. Si el método DEX deja una
excepción pendiente, el guest entrega null a la DSO y mantiene la excepción para el retorno nativo.

Una APK fixture incluye una DSO ARM64 que consulta `readStaticCallbackObject()Ljava/lang/Object;` y
devuelve el `jobject` a su método nativo. DEX lo compara con el campo estático original y confirma
que mantiene la identidad. Una prueba directa también pasa un `Object` por `jvalue.l`, comprueba que
el host recibe la misma referencia y verifica el caso null. Otra prueba focal confirma que el caso
especial existente de `Bitmap.createBitmap` conserva el Bitmap 3×2.

## Verificación

- Go nativo: pruebas de objeto estático, Bitmap, fixture DEX/DSO y Glide WebP pasan.
- WASM/Node: las pruebas directas, el caso Bitmap, la fixture DEX/DSO y Glide pasan con
  `go_js_wasm_exec`.
- Suite raíz del módulo: `go test ./...` con seis exclusiones externas termina `ok
  github.com/ajinasokan/apkc 145.813s`; `nativearm64` pasa en 0.092 s. Las exclusiones corresponden
  a fixtures externos ausentes.
- Chromium: `prueba-pestana.js` termina **270 comprobaciones bien, 0 mal**, con 602 solicitudes
  locales y cero WebSockets. La APK confirma el sufijo `42, 1, 1, 2.875, 9,
  ArrayStoreException caught by DEX`.
- WASM de producción: 20.305.592 bytes, SHA-256
  `b98ba5f43c55266630e92c67656cffbb15a05214f0002f69bb50118915a35a5e`.
- Recurso WASM gzip del service worker: 5.021.839 bytes, SHA-256
  `5a200c5d6009dd00fd34b713d809d1f65f27451d079177afc19f5c1f48f3bdd3`.
- APK fixture: 23.303 bytes, SHA-256
  `ebf726ae08edf34d0c18447e233098314e93bcd9067872f2b3e9aaad27eb358d`.
- `libnative_static_object_callback_fixture.so`: 4.928 bytes, SHA-256
  `8c77056ddcdcc462dfd747c3c48982729977c6ea8450cd9db1e298797c7ce70c`.

Desde `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-static-object.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
go test ./nativearm64 -run '^TestGuestJNIStatic(ObjectMethodAUsesDEXHostAndPreservesIdentity|BitmapCreateBitmapStillUsesNativeBitmapModel)$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -trimpath -o /tmp/apkc-jni-static-object.wasm .
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  ./nativearm64 -run '^TestGuestJNIStatic(ObjectMethodAUsesDEXHostAndPreservesIdentity|BitmapCreateBitmapStillUsesNativeBitmapModel)$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  . -run '^(TestDexNativoStringConsultaLongitudUTF8PorTablaJNI|TestDexLoadRealGlideWebpDecodesByteArray)$' -count=1
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

Chromium usó `studio/prueba-pestana.js`, el WASM y la APK fixture anteriores, la APK de idiomas del
runner y el keystore de pruebas. La expectativa verificó `prueba.nativefixture.NativeActivity`, el
sufijo JNI citado arriba y una DSO cargada. Esto prueba la ruta DEX→JNI→guest Go ARM64 en el worker;
no implementa ART/Bionic general, las llamadas `V`, otras ABIs ni APIs Java externas.

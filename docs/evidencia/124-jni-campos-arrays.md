# §523 — campos JNI y acceso a arrays de referencias

El 2026-12-03, `Get/SetObjectField` y `Get/SetStaticObjectField` aceptan descriptores de array DEX,
además de `L...;`. Los handles conservan la identidad del arreglo. `GetArrayLength` consulta el
arreglo Dalvik, y los slots JNI 173/174 implementan `GetObjectArrayElement` y
`SetObjectArrayElement`, incluyendo elementos nulos. `arregloDalvik` expone este acceso al guest
ARM64 en Go; no se añadió runtime externo al binario WASM.

La APK de integración declara un campo de instancia `Object[] items`, lo llena con un objeto y
`null`, y llama una DSO ARM64 sintética. La DSO obtiene el campo, consulta que mide 2, lee el primer
elemento y lo escribe en el segundo. Después, el DEX comprueba `items[1] == payload` y muestra `2` y
`1`. La prueba directa de slots también recorre el campo de arreglo estático, conserva identidad y
escribe un elemento. El generador de ELF de las fixtures ahora desplaza `.dynsym` y las tablas
posteriores cuando el código ARM64 supera el espacio fijo; antes la fixture larga se solapaba con
`.dynsym`.

## Comprobación reproducible

Desde el repositorio, con el entorno Go del Cloud:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-browser-jni-object-arrays.apk \
  go test -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 -v .
go test ./nativearm64 -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 -v
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestGuestJNIFieldIDsAndIntLongFieldAccess$' -count=1 ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-jni-object-arrays.wasm .
go test -skip '^(TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto|TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$' -count=1 ./...
```

La APK focal pasa en Go nativo (`0.013s`) y Go/WASM/Node (`2.430s`). La prueba de slots, con
campos de instancia y estáticos, pasa en Go nativo y WASM/Node. La suite amplia pasa con las seis
pruebas dependientes de artefactos locales ausentes excluidas (`apkc 138.053s`, `nativearm64`
`0.027s`). Una corrida sin exclusiones no pasa porque faltan `APK_FDROID` y
`preview-post.json` (tres tests afectados en esta corrida); esos casos no se cuentan como verdes.

En Chromium, la batería de `studio/prueba-pestana.js` con el APK fixture terminó **270
comprobaciones bien y 0 mal**, 602 solicitudes del mismo origen y cero WebSockets. El worker aislado
publicó las 16 líneas esperadas y cargó `libnative_object_array_fixture.so` como `cargada`:

```sh
cd /workspace/apkc-web
source /workspace/.cache/apkc-env/env.sh
PREFIX=/tmp/apkc-jni-object-arrays-runtime \
APKC_WASM=/tmp/apkc-jni-object-arrays.wasm \
APK_EJEMPLO=/tmp/apkc-browser-hola/build/app.apk \
APK_FIXTURE_I18N=/tmp/apkc-browser-traducido/build/app.apk \
APK_FIXTURE_NATIVE=/tmp/apkc-browser-jni-object-arrays.apk \
APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["7","0","1","2","1","2","1","1","1","2","2","1","2","2","2","1"],"biblioteca":"libnative_object_array_fixture.so"}' \
KS_EJEMPLO=/tmp/apkc-web-debug.keystore \
ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
CHROME_BIN=/usr/bin/chromium node studio/prueba-pestana.js
```

## Artefactos y límites

- APK fixture: 5.625 bytes, SHA-256 `cec806971ddf36809fff2ecf35082942339d255b30512f860f5e4445adbe2a7f`.
- `libnative_object_array_fixture.so`: SHA-256
  `ecb07c4ae8ae952b63f31e50b86664ce53b63cc2b631ea91d5af2a066db9d947`.
- WASM de producción: 19.907.976 bytes, SHA-256
  `f8fe6d6ccf1ccda7cc98db5c32c87184ed76d3104ead82252bf4b7d42dd0d401`.

La ejecución end-to-end cubre un campo de instancia `Object[]`; la ruta de campo estático se cubre
en la prueba directa de slots. El acceso de elementos solo cubre arreglos de referencias DEX; los
arreglos primitivos requieren sus funciones JNI tipadas y no se generalizan aquí. No se verifica
asignabilidad del elemento ni se simulan `ArrayStoreException`, excepciones JNI pendientes o permisos
de acceso. La inicialización de campos estáticos DEX se amplía en §524; aquí no se reproduce su
semántica completa de ART. La DSO es sintética y usa ARM64; la prueba confirma
esta ruta del guest Go/WASM, no compatibilidad general con APKs, Bionic, ART, Compose, Termux o
Godot. Evidencia de pasos previos: §521-§522.

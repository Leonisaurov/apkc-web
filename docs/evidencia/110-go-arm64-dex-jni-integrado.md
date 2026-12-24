# §509 — Del método `ACC_NATIVE` DEX a una `.so` ARM64 en Go/WASM

Fecha: 2026-12-02 (hora de Ciudad de México).

Esta etapa conecta el runtime Go de §508 al intérprete Dalvik de `previewinterprete.go`. El cargador
de `preview.go` indexa las entradas `lib/arm64-v8a/*.so` del APK, pero solo abre y descomprime una
biblioteca cuando la app llama `System.loadLibrary` o `System.load`. El límite es 64 MiB por archivo,
coherente con el span máximo del loader ELF y con el presupuesto de memoria del guest WASM.

El compilador Go ahora acepta métodos Java `native`, los escribe con `ACC_NATIVE` y sin atributo
`Code`; el lector Dalvik conserva el flag. La máquina crea el guest ARM64 Go, ejecuta los
constructores y `JNI_OnLoad`, recoge los ocho registros de la biblioteca AndroidX de §507 y conecta
el despacho DEX a la entrada JNI registrada. El puente actual admite métodos estáticos con valores
escalares `boolean`/enteros/`long`/`float` y arrays `float[]`; conserva la identidad del array entre
llamadas y copia los cambios de vuelta al mismo objeto Dalvik. Se corrigió además `new float[n]`:
Java inicializa cada elemento primitivo a cero y la vista previa antes dejaba slots `nil`.

La prueba `TestDexLoadLibraryYDespachaMetodoNativoDeAPK` compila una clase Java con el compilador Go,
lee su DEX, crea un ZIP con la entrada real
`lib/arm64-v8a/libandroidx.graphics.path.so` y llama el `main` DEX. El `main` ejecuta
`System.loadLibrary("androidx.graphics.path")`, inicializa arrays, invoca el `ACC_NATIVE`
`internalConicToQuadratics([FI[FFF)I` y escribe los valores con `System.out.println`. El golden del
oráculo externo §507 se conserva: retorno `2`, coordenadas `[2, 3, 1.6, 2.4, 0.8, 1.2]`; el propio
DEX lee `2` y `1.6` después de volver de JNI. Esta APK de prueba se arma dentro del test: todavía no
es el APK Compose original completo ni demuestra una pantalla dibujada con ART.

Comprobaciones en Go 1.24.0:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  go test . -run 'TestDescriptoresFirmaJNI|TestPreviewDispatchesACCNativeIntoGoARM64Guest|TestDexLoadLibraryYDespachaMetodoNativoDeAPK' -count=1
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  go test ./... -count=1 -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$'
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" . \
  -run 'TestDescriptoresFirmaJNI|TestPreviewDispatchesACCNativeIntoGoARM64Guest|TestDexLoadLibraryYDespachaMetodoNativoDeAPK' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-preview-native.wasm .
```

Las pruebas focales pasaron en Go nativo y Go/WASM ejecutado por Node. La suite completa con las seis
pruebas que necesitan recursos no montados terminó `ok github.com/ajinasokan/apkc 131.112s` y
`ok github.com/ajinasokan/apkc/nativearm64`. La corrida sin exclusiones no puede considerarse verde
en este entorno: tres tests requieren `/home/agent/.cache/apkc-web/androidjar/android-stub-34-full.jar`,
dos requieren `APK_FDROID`, y uno requiere `~/.cache/apkc-web/fase-d-evidencia/preview-post.json`.

El benchmark de la llamada JNI a través del puente Dalvik (`-benchtime=100x`) ejecutó 287
instrucciones invitadas por llamada: **11.015 µs/op, 2.639 B/op y 32 allocs/op** en Go nativo; bajo
Go/WASM/Node: **90.995 µs/op**. El binario WASM de producción `go build .` mide 19.478.279 bytes y
tiene SHA-256 `c8169cf48ac0d17b91b812bd2d07a12313552be4f04de89d6ec5668553c7b435` antes de los cambios
menores posteriores de texto de diagnóstico; reconstruirlo con el comando anterior reproduce la
medición según el estado exacto del checkout.

**Límites:** todavía no hay handles generales de `jobject`, `jstring`, objetos retornados,
`double`, arrays distintos de `float[]`, `JNI_OnLoad` con imports fuera del subconjunto Go ni
resolución de dependencias transitivas. El guest es ARM64, usa un nivel API fijo de 34 y solo ejecuta
la lista explícita de instrucciones e imports de `nativearm64`; un error de ELF, símbolo o
instrucción se muestra en la ejecución. Esto no demuestra Termux, Godot, juegos, x86_64, ART ni
compatibilidad general. F6 sigue abierto; el siguiente cabo es ampliar handles JNI y linkeo/Bionic,
y repetir con una APK completa que use esta biblioteca.

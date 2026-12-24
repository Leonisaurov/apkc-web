# §508 — CPU ARM64 y JNI de Go ejecutados en WASM

Fecha: 2026-12-02 (hora de Ciudad de México).

Se tomó la misma ELF64/AArch64 AndroidX de la APK Compose fijada en §507: APK SHA-256
`fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`, `.so` SHA-256
`41e9a793c43a0f4fddb19e33f346bace464f30f888ba7b9eaf96294ea115bfb6`. `nativearm64.LoadAt`
mapa sus segmentos `PT_LOAD` en memoria invitada Go, aplica las 48 relocaciones relativas y las
siete `JUMP_SLOT`, y limita los imports a callbacks explícitos. `nativearm64.CPU` interpreta la
traza usada por esta biblioteca sin `cgo`, Unicorn ni ejecutar el ELF como código del host.

`nativearm64.Guest` proporciona tablas `JavaVM`/`JNIEnv`, arrays `float` y siete imports Bionic
acotados.
El ELF ejecutó `JNI_OnLoad` en 114 instrucciones, devolvió `JNI_VERSION_1_6` y registró los ocho
métodos; luego ejecutó `internalConicToQuadratics([FI[FFF)I` en 287 instrucciones. Resultado: retorno
`2` y `[2, 3, 1.6, 2.4, 0.8, 1.2]`, idéntico al golden del oráculo Unicorn de §507.

La misma prueba completa pasó compilada y ejecutada como Go/WASM bajo Node:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so \
  GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 \
  -run TestGoARM64RuntimeExecutesAndroidXJNIOnLoadAndConic -v ./nativearm64
```

El benchmark de una llamada JNI completa, que ejecuta 287 instrucciones invitadas e incluye las
llamadas de arrays, dio 8,57 µs/op en Go nativo y 50,29 µs/op en Go/WASM bajo Node. El binario WASM
del paquete de pruebas mide 5,4 MiB y tiene SHA-256
`6af024ee37044645a0322602c643ba23b42591499d7dbe19c8a2a26037ce6d92`.

**Límite:** esto prueba el parser ELF, una lista acotada de instrucciones y una ruta de arrays JNI; no
es aún una función de Studio. `System.loadLibrary` sigue inerte en el intérprete Dalvik y este arnés
no modela ART, el linker Android completo, dependencias transitivas, Bionic general, objetos Java
arbitrarios ni JNI completo. No se generaliza de esta biblioteca a Godot, Termux ni juegos. F6 sigue
abierto; el siguiente paso es enlazar la carga ABI de la APK, los métodos `ACC_NATIVE` y los handles
Java al mismo runtime Go/WASM, conservando el despacho actual cuando una biblioteca no se puede
resolver.

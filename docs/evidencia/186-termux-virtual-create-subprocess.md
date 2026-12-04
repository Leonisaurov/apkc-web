# §585 — `createSubprocess` real de Termux con shell Go y PTY virtual

## Alcance

La prueba usa la APK ARM64 oficial Termux 0.118.3 (`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`) y su DEX `classes14.dex` junto con `libtermux.so` real (`41fad4b73caa033dc4b3de113f743efbd0039af6889ae7dd40ecb739fef17242`). El inicializador DEX llama `System.loadLibrary("termux")`; luego el método nativo real `createSubprocess(String,String,String[],String[],int[],IIII)I` cruza DEX→JNI→ARM64.

El DEX pide `/system/bin/sh -c 'printf Termux'`. El guest Go crea el maestro PTY, y el import Bionic `fork` consume el request virtual asociado a esa llamada. El runtime no crea un proceso del host ni ejecuta la rama hija del DSO: el intérprete Go produce los bytes, los encola en la PTY, registra un PID ya completado y devuelve el PID al código nativo. La llamada retorna fd `64`, PID `1000` y salida `Termux`. Después, el DEX/DSO real configura 113×37 celdas (904×592 píxeles), `waitFor(1000)` obtiene código `0` y `close(64)` cierra el maestro PTY.

El cambio también admite argumentos enteros JNI AAPCS64 en la pila después de `x0`–`x7`; `createSubprocess` supera ocho argumentos. `strdup`, `__open_2` para `/dev/ptmx` y `/dev/pts/N`, `grantpt`, `unlockpt`, `ptsname_r`, `TIOCGPTN`, `TIOCSPTLCK` y el drenado de salida PTY se implementan con memoria/estado Go del guest. Los buffers de `GetStringUTFChars` se liberan por el puntero guest que se fijó; la DSO Termux observada pasa otra referencia String válida al liberar el buffer de cwd.

El shell solo reconoce `/system/bin/sh` y un conjunto pequeño de comandos (`printf`, `echo`, `pwd`, `cd`, `true`, `false`, `exit`, `uname`). Los operadores no implementados devuelven un error; un ejecutable desconocido devuelve 127. `sh -c ""` devuelve 0. Una sesión interactiva devuelve 127. La salida del proceso virtual es síncrona y el hijo ya está terminado cuando `createSubprocess` devuelve.

## Verificación

Las comprobaciones focales pasan:

- `go test -count=1 ./nativearm64` con fixtures ARM64 AndroidX y Termux: **PASS**, 0,119 s.
- El mismo paquete en Go/WASM/Node: `GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 ./nativearm64`: **PASS**, 0,691 s.
- `TestTermuxRealAPKLoadsItsNativeLibraryThroughDex` en Go nativo y Go/WASM/Node: **PASS**; ambos registran `pid=1000 fd=64 output="Termux"`, winsize 113×37/904×592 y `waitFor=0`.
- Suite Go amplia: **PASS**, `apkc` 137,637 s y `nativearm64` 0,151 s. Se excluyeron expresamente tres pruebas (`TestSAMDelStubSinSignatureCoincideConJavac17`, `TestFalsificacionDelStubRestauraElBloqueo`, `TestInterfazConDosAbstractosSeSigueRechazando`) porque falta `android-stub-34-full.jar`; Android API 34, `javac` 17 y las fixtures AndroidX/Termux sí estuvieron montados. No se montaron fixtures opcionales F-Droid ni JSON externo.
- WASM de producción: 21.284.086 bytes, SHA-256 `4f1a02e9c4ee31c9a1cf3a3b1c8b7a5fc7ef7c1acca0bb30efbe4306053dc217`; gzip: 5.312.846 bytes.

Comandos focales desde el repositorio:

```sh
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  go test -count=1 -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' -v .

APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go test -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec \
  -count=1 -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' -v .

ANDROID_HOME=/workspace/.android-sdk \
APKC_ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar \
JAVAC17=/workspace/.cache/apkc-env/jdk17/bin/javac \
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  sh tools/entorno.sh -- sh -c 'cd apkc && go test -count=1 -skip "TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando" ./...'
```

## Límites que siguen

Esto demuestra una llamada nativa real y un comando pequeño por el ABI Termux; no una terminal funcional completa ni compatibilidad genérica con `fork`/`exec`. La ruta normal de `TermuxActivity` todavía no alcanza esta llamada. No hay shell interactiva, filesystem de Termux, sesión reanudable, entrada de teclado desde Studio, render de la PTY en canvas, disciplina de línea, señales/`SIGWINCH`, `termios` completo, scheduler de procesos, syscall general, Bionic completa, ART, otra ABI ni soporte general para las demás bibliotecas de una app. `ReadVirtualPTYOutput` ya entrega bytes de una PTY invitada al host de la vista, pero Studio aún no lo conecta al panel.

Las pruebas focales no ejercen Chromium con esta APK; Go/WASM/Node confirma el mismo código compilado a WASM. La suite amplia Go quedó registrada arriba; no se ejecutó el gate Chromium del editor para este cambio. La integración se mantiene como **parcial**.

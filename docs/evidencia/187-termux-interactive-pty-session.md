# §586 — Sesión interactiva Go con la APK y el DSO reales de Termux

## Alcance

La prueba usa la APK ARM64 oficial Termux 0.118.3 (`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`) y su DEX `classes14.dex` más `libtermux.so` real (`41fad4b73caa033dc4b3de113f743efbd0039af6889ae7dd40ecb739fef17242`). El DEX carga la DSO con `System.loadLibrary` e invoca su `createSubprocess(String,String,String[],String[],int[],IIII)I` real con `/system/bin/sh -l`.

El guest Go crea una sesión interactiva persistente: devuelve fd `64` y PID `1000`, pero el proceso no se marca terminado. La PTY inicia con `$ `. `WriteVirtualPTYInput` entrega `printf Termux\r`; el shell conserva la sesión, hace eco de la orden, ejecuta el builtin Go y deja `Termux$ ` en la salida. Después recibe `exit 7\r`; el DEX llama `waitFor(1000)` por el método JNI ARM64 real y obtiene 7. `setPtyWindowSize` usa la misma PTY y `close` la cierra por DEX/JNI.

El shell conserva cwd y estado entre órdenes. Acepta retorno de carro y LF, omite el LF de un CRLF, hace eco de texto, soporta retroceso, limita una línea de entrada a 64 KiB y conserva colas PTY de hasta 1 MiB. `waitpid(WNOHANG)` devuelve 0 mientras el proceso está vivo sin alterar el buffer de estado; al salir escribe el estado POSIX y lo reap. La implementación es Go y compila al mismo target WASM; no crea procesos del host.

La prueba invoca el método DEX `createSubprocess` directamente. No arranca `TermuxActivity`, no conecta el control de teclado de Studio y no dibuja la PTY en el canvas. El shell sigue siendo un conjunto acotado de builtins, no hay ejecución de ELF hijo ni shell POSIX general, no se implementa el bloqueo de `waitpid`, y la disciplina de terminal, filesystem, señales y `termios` completo siguen pendientes.

## Verificación

- `go test -count=1 ./nativearm64` con la APK Termux: **PASS**, 0,089 s.
- El mismo paquete Go/WASM/Node: **PASS**, 0,464 s.
- `TestTermuxRealAPKLoadsItsNativeLibraryThroughDex` en Go nativo: **PASS**, 0,012 s.
- La misma prueba con Go/WASM/Node: **PASS**, 4,121 s; la salida registra PID 1000, fd 64, `printf Termux`, `exit 7`, winsize 113×37 / 904×592 px y `waitFor=7`.
- Suite Go amplia: **PASS**, `apkc` 135,985 s y `nativearm64` 0,144 s. Se excluyeron tres pruebas que requieren `android-stub-34-full.jar`, ausente en este entorno.
- WASM de producción: 21.310.242 bytes, SHA-256 `a6700bc59303aa859df9d3db141b82e0c0805686efc0d19ab732307b0ea7ed87`; gzip: 5.313.386 bytes.

Comandos desde la raíz del repositorio:

```sh
PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
  sh tools/entorno.sh -- sh -c 'cd apkc && go test -count=1 -run ^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$ -v .'

PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  sh tools/entorno.sh -- sh -c 'cd apkc && go test -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 -run ^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$ -v .'

PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
ANDROID_HOME=/workspace/.android-sdk JAVA_HOME=/workspace/.cache/apkc-env/jdk17 \
APKC_ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar \
JAVAC17=/workspace/.cache/apkc-env/jdk17/bin/javac \
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  sh tools/entorno.sh -- sh -c 'cd apkc && go test -count=1 -skip "TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando" ./...'

PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  sh tools/entorno.sh -- sh -c 'cd apkc && go build -o /workspace/.cache/apkc-web/runtime/apkc-termux-session.wasm .'
```

La matriz de compatibilidad registra el alcance y lo que falta para conectar la sesión a Studio.

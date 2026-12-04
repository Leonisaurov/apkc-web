# §587 — Transporte PTY de Termux por la sesión persistente de preview

## Alcance

La prueba extiende el caso de §586: usa la APK ARM64 oficial Termux 0.118.3 (SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`) y la biblioteca
`libtermux.so` de esa APK (SHA-256
`41fad4b73caa033dc4b3de113f743efbd0039af6889ae7dd40ecb739fef17242`). El DEX y la DSO reales
crean una sesión interactiva Go con PTY; la capa persistente `preview --sesion` ahora puede
transportar entrada y publicar la salida sin reiniciar la app.

La entrada se envía con `--pty-escribir FD:PID:base64`. El par FD/PID debe identificar una PTY
invitada abierta en esa misma sesión; esto rechaza una orden retrasada si el sistema ya reutilizó
el descriptor. El decodificador acepta bytes arbitrarios y limita cada carga a 1 MiB. La respuesta
JSON publica dimensiones, estado del proceso y conexión, además de `terminales[].output` UTF-8 o
`terminales[].outputBase64` cuando la salida no es UTF-8. Se conservan como máximo 1 MiB por PTY y
16 instantáneas; el texto ya leído se mantiene después de cerrar el descriptor. Las órdenes PTY se
envían en una llamada separada de los clics y de los cambios de recursos.

La prueba de integración usa el DEX real para crear `/system/bin/sh -l`, envía `printf Termux` y
`exit 7` por el mismo transporte y comprueba la salida serializada, el tamaño de terminal, el estado
de cierre y el rechazo de entrada obsoleta. El método JNI real `waitFor` devuelve 7. No se inicia
`TermuxActivity`, no hay control de teclado ni dibujo de terminal en Studio y el shell sigue
limitado a builtins Go.

## Verificación

- Pruebas focales de parser, JSON UTF-8/binario e integración DEX/DSO: **PASS** en Go nativo y en
  Go/WASM bajo Node; la prueba real registra PID 1000, fd 64, salida `printf Termux` y `exit 7`,
  tamaño 113×37 celdas / 904×592 píxeles y `waitFor=7`.
- Suite Go amplia: **PASS**, `apkc` 133,098 s y `nativearm64` 0,252 s. Se excluyeron
  `TestSAMDelStubSinSignatureCoincideConJavac17`, `TestFalsificacionDelStubRestauraElBloqueo` y
  `TestInterfazConDosAbstractosSeSigueRechazando`, porque falta `android-stub-34-full.jar`.
- WASM de producción: 21.042.249 bytes, SHA-256
  `8f2b01853463e058912d2cbd87c94dafeae1f44a59ac2836257154e7a9470af5`; gzip sin marca temporal:
  5.248.549 bytes, SHA-256
  `a7867191df97534b3354abbf133eb02573d91a6698ecf04d12b7607a940de2da`.
- Preview CLI con la APK Termux: actividad `com.termux.app.TermuxActivity`, layout
  `res/layout/activity_termux.xml`, 13 nodos, 8.060 pasos iniciales y 8.075 después de pulsar
  `id/new_session_button`, sin error. Declara dos DSO ARM64, ambas aún sin ejecutar por esa ruta.
  Duración medida: 303,234 ms inicial y 221,998 ms tras pulsar. La Activity no alcanza JNI.

Comandos desde la raíz, con las fixtures persistentes de este entorno:

```sh
PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
  sh tools/entorno.sh -- sh -c 'cd apkc && go test -count=1 -run "TestTermuxRealAPKLoadsItsNativeLibraryThroughDex|TestExtraeOrdenesEscribirPTY|TestTextoTerminalPreservesInvalidUTF8AsBase64" -v .'

PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  sh tools/entorno.sh -- sh -c 'cd apkc && go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 -run "TestTermuxRealAPKLoadsItsNativeLibraryThroughDex|TestExtraeOrdenesEscribirPTY|TestTextoTerminalPreservesInvalidUTF8AsBase64" -v .'

PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
ANDROID_HOME=/workspace/.android-sdk APKC_ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar \
JAVA_HOME=/workspace/.cache/apkc-env/jdk17 JAVAC17=/workspace/.cache/apkc-env/jdk17/bin/javac \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
  sh tools/entorno.sh -- sh -c 'cd apkc && go test -count=1 -skip "TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando" ./...'

PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  sh tools/entorno.sh -- sh -c 'cd apkc && go build -o /workspace/.cache/apkc-web/runtime/tmp/apkc-wasm.wasm .'
gzip -n -c /workspace/.cache/apkc-web/runtime/tmp/apkc-wasm.wasm > /workspace/.cache/apkc-web/runtime/tmp/apkc-wasm.wasm.gz
sha256sum /workspace/.cache/apkc-web/runtime/tmp/apkc-wasm.wasm /workspace/.cache/apkc-web/runtime/tmp/apkc-wasm.wasm.gz
```

El protocolo solo conecta la PTY al resultado JSON de la sesión. El teclado/canvas de Studio,
`TermuxActivity` y su servicio, shell POSIX general, filesystem Termux, señales, `termios` completo,
procesos ELF hijos, Bionic/ART generales y otras ABI permanecen pendientes. No demuestra ejecución
general de `.so`, compatibilidad con Godot ni una terminal de uso completo.

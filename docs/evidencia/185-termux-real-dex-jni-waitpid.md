# §584 — DEX real de Termux, JNI ARM64 y waitpid virtual

La prueba abre la APK oficial Termux 0.118.3 ARM64 y lee `classes14.dex`, que contiene
`com.termux.terminal.JNI`. El inicializador DEX real llama `System.loadLibrary("termux")`; el
loader Go/WASM extrae y carga el `libtermux.so` real de esa misma APK. Después, el intérprete DEX
despacha `setPtyWindowSize(IIIII)V`, `waitFor(I)I` y `close(I)V` a sus métodos nativos reales.

`setPtyWindowSize` configura una PTY virtual Go de 113×37 celdas y 904×592 píxeles. Para `waitFor`,
la prueba registra mediante API Go un hijo virtual ya terminado con código 37; la JNI real invoca
Bionic `waitpid`, lee el estado de salida y devuelve 37 al DEX. Esto comprueba el puente
DEX→JNI→ARM64→Bionic→guest Go y el reapado de un estado ya completado. No crea un proceso, no
ejecuta un comando y no prueba el comportamiento de `waitpid` sobre un hijo activo. `close` cierra
un descriptor invitado.

`waitpid` acepta un PID positivo o `-1`, `WNOHANG` y un puntero opcional de estado; registra
`ECHILD`, `EFAULT`, `EINVAL` y `ENOTSUP` en los casos cubiertos. Los procesos solo se pueden
registrar desde Go como ya terminados; la creación, planificación y bloqueo de procesos siguen sin
implementarse.

Comandos para la prueba DEX/JNI real y los casos del guest:

```sh
cd apkc
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  go test -run '^TestTermuxRealAPKLoadsItsNativeLibraryThroughDex$' -count=1 -v

go test ./nativearm64 -run '^(TestBionicPTYReadWriteQueuesAreBoundedAndGuestOwned|TestBionicWaitpidReapsRegisteredGuestChild)$' -count=1 -v

cd ..
PREFIX=/workspace/.cache/apkc-web HOME_APKC_WEB=/workspace APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
  sh tools/entorno.sh -- sh -c 'cd apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./... -run "^(TestTermuxRealAPKLoadsItsNativeLibraryThroughDex|TestBionicPTYReadWriteQueuesAreBoundedAndGuestOwned|TestBionicWaitpidReapsRegisteredGuestChild|TestRealTermuxARM64JNILibraryLoads|TestBionicPTYWindowSizeIoctlsUseGuestMemory)$" -count=1 -v'

cd apkc
env -u APKC_ANDROID_JAR_STUB APKC_ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar \
JAVAC17=/workspace/.jdk17/usr/lib/jvm/java-17-openjdk-amd64/bin/javac \
APKC_STUB_JAR=/workspace/.android-sdk/platforms/android-34/android.jar \
APKC_AAB_RUNTIME_NATIVE=/workspace/.cache/apkc-web/fixtures/watch-face/watch-face-from-tool.aab \
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  go test ./... -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo)$' -count=1

cd ..
HOME=/workspace/.cache/apkc-web/pty-browser/home GOROOT=/workspace/.toolchains/go1.24.0 \
XDG_CACHE_HOME=/workspace/.cache/apkc-web/pty-browser/home/.cache \
XDG_CONFIG_HOME=/workspace/.cache/apkc-web/pty-browser/home/.config \
XDG_DATA_HOME=/workspace/.cache/apkc-web/pty-browser/home/.local/share \
XDG_RUNTIME_DIR=/workspace/.cache/apkc-web/pty-browser/runtime \
PREFIX=/workspace/.cache/apkc-web/pty-browser CHROME_BIN=/usr/bin/chromium \
ANDROID_HOME=/workspace/.android-sdk ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar \
APKC_WASM=/workspace/.cache/apkc-web/apkc-termux-virtual-process.wasm \
APK_EJEMPLO=/workspace/.cache/apkc-web/fixtures/studio/traducido.apk \
KS_EJEMPLO=/workspace/.cache/apkc-web/pty-browser/keys/android-debug.p12 \
APK_FIXTURE_NATIVE=/workspace/.cache/apkc-web/fixtures/androidx-path/native-jni.apk \
  node studio/prueba-pestana.js

cd apkc
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build \
  -trimpath -ldflags='-s -w' -o /workspace/.cache/apkc-web/apkc-termux-virtual-process.wasm .
```

La prueba DEX/JNI real pasa en Go nativo (0,006 s en la corrida focal) y WASM/Node (0,16 s para el
test; los dos paquetes tardan 4,186 s y 0,631 s con su inicio WASM). Las pruebas de PTY y `waitpid`
también pasan en WASM/Node. El gate Chromium `studio/prueba-pestana.js`
termina con **270 comprobaciones correctas y 0 fallidas**, 600 solicitudes del mismo origen y cero
WebSockets; Chromium ejecuta la fixture JNI AndroidX existente (`2` y `1.6`), no este fixture DEX
de Termux. La suite amplia nativa pasa con `apkc` en 103,353 s y `nativearm64` en 0,097 s; se
excluyen dos pruebas que necesitan `android-stub-34-full.jar`, ausente, y tres aserciones opcionales
se omiten por fixtures externos no montados.

El WASM de producción mide 21.225.758 bytes, SHA-256
`356c6fd903574e6a31ef9fc2f4b7f360f0c79193bd1247634014caf4af598e1a`. No equivale a ejecutar la
Activity Termux completa: esta todavía no carga su DSO desde el ciclo normal, ni crea un shell. No
se modelan `fork`/`exec`, `openpty`, disciplina de línea, `termios` completo, señales, teclado ni
render de salida. La PTY y el hijo terminado se preparan explícitamente en la prueba.

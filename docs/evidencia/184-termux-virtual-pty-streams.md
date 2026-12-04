# §583 — Canales de bytes en la PTY virtual Bionic

La PTY virtual ahora puede abrirse como pareja de extremos maestro/esclavo. Ambos comparten
dimensiones y `c_iflag`; el extremo maestro escribe bytes que lee el esclavo y el esclavo escribe
bytes que lee el maestro. Todo vive en memoria Go del guest; no se abren ficheros ni descriptores del
host.

Los imports Bionic `read` y `write` ya se ejecutan para descriptores PTY. Cada dirección tiene una
cola limitada a 1 MiB. Una escritura que no cabe completa devuelve el número de bytes que sí cupo;
una cola llena o una lectura vacía devuelve `-1`/`EAGAIN`. Los punteros guest inválidos devuelven
`EFAULT`, los descriptores inexistentes `EBADF` y un descriptor que no sea PTY `ENOTSUP`. Una lectura
con longitud cero devuelve cero. El modelo no bloquea: no hay lector que espere a un proceso.

La prueba sintética intercambia `ls -la\r` del maestro al esclavo y `Termux virtual\r\n` del esclavo
al maestro; también comprueba `EAGAIN`, `EFAULT` en ambos sentidos, `EBADF`, `ENOTSUP`, escritura parcial
al límite de 1 MiB y rechazo cuando la cola está llena. La prueba contra la DSO oficial Termux conserva la llamada JNI real
`setPtyWindowSize(IIIII)V`, activa `IUTF8` mediante `setPtyUTF8Mode(I)V` y pasa `pwd\r` por la misma
pareja virtual. El test llama `OpenVirtualPTYPair()` explícitamente: no ejecuta `openpty`, no crea
shell ni proceso y no afirma que Termux reciba o dibuje esos bytes.

Comandos desde `apkc/`:

```sh
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
  go test ./nativearm64 -run '^(TestBionicPTYReadWriteQueuesAreBoundedAndGuestOwned|TestBionicPTYWindowSizeIoctlsUseGuestMemory|TestRealTermuxARM64JNILibraryLoads)$' -count=1 -v

go_js_wasm_exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec"
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$go_js_wasm_exec" ./nativearm64 \
  -run '^(TestBionicStandardStreamsAreOpaqueGuestDataCells|TestBionicCloseUsesOnlyGuestFileDescriptors|TestBionicPTYWindowSizeIoctlsUseGuestMemory|TestBionicPTYReadWriteQueuesAreBoundedAndGuestOwned|TestRealTermuxARM64JNILibraryLoads|TestLoadRealAndroidXARM64ImageWithoutSectionHeaders|TestGoARM64RuntimeExecutesAndroidXImageWithoutSectionHeaders)$' \
  -count=1 -v

env -u APKC_ANDROID_JAR_STUB APKC_ANDROID_JAR=/workspace/.android-sdk/platforms/android-34/android.jar \
JAVAC17=/workspace/.jdk17/usr/lib/jvm/java-17-openjdk-amd64/bin/javac \
APKC_STUB_JAR=/workspace/.android-sdk/platforms/android-34/android.jar \
APKC_AAB_RUNTIME_NATIVE=/workspace/.cache/apkc-web/fixtures/watch-face/watch-face-from-tool.aab \
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
  go test ./... -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo)$' -count=1

GOOS=js GOARCH=wasm CGO_ENABLED=0 go build \
  -o /workspace/.cache/apkc-web/apkc-termux-pty-streams.wasm .
```

Las tres pruebas focales nativas pasan en 0,013 s; las siete pruebas Go/WASM/Node pasan en 0,551 s. La suite amplia
pasa en `apkc` 92,098 s y `nativearm64` 0,098 s. Se excluyen las dos pruebas que necesitan
`android-stub-34-full.jar`, ausente; tres casos más omiten aserciones si no encuentran APK/JSON
externos. El WASM mide 21.222.294 bytes, SHA-256
`532a47f4446dcc4b1735c34be6c3c46f480633c97c9e041773ce2b5b3fcd7926`.

El gate `studio/prueba-pestana.js` pasa 270/0 con 598 peticiones locales y cero WebSockets. Desde
el worker Go/WASM de Chromium carga la DSO AndroidX real desde su APK fixture y devuelve `2` y
`1.6`; ese caso no ejecuta la DSO de Termux. La llamada Termux medida sigue siendo JNI → `ioctl` para
dimensiones y `IUTF8`, mientras que el transporte de bytes se comprueba entre los extremos Go.

La ruta normal de la APK Termux sigue sin cargar `libtermux.so`. `createSubprocess` y `waitFor`, los
imports `openpty`/`fork`/`exec`/`waitpid`, la shell, la disciplina de línea, `SIGWINCH`, la entrada de
teclas desde el panel y el render de su salida siguen pendientes. Esto tampoco añade soporte para
termios completo, APS2/RELR, otras ABI ni Bionic general.

# §588 — Perfil Android invitado y ciclo normal del servicio de Termux

La vista previa modela un perfil Android 15/API 35 arm64: `Build.VERSION`, ABI, valores de
`getprop`, separadores y propiedades Java provienen del guest Go. Se añadieron constantes POSIX
representativas de `android.system.OsConstants`, `_SC_PAGESIZE`, reflexión de campos declarados en
DEX y `ApplicationInfo.seinfo`. `Math.round` aplica el redondeo y la saturación de Java;
`TypedValue.applyDimension` usa `DisplayMetrics` del perfil mdpi. El proceso virtual de Go entrega
las mismas propiedades a `/system/bin/getprop`, incluso al pedir una clave individual.

Con la APK oficial Termux v0.118.3 ARM64 (SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`), el recorrido real de
`startService`/`bindService` crea `TermuxService`, ejecuta `onCreate`, `onStartCommand`, `onBind` y
entrega el binder DEX a `TermuxActivity.onServiceConnected`. La causa del siguiente corte ya se
conserva en `ExceptionInInitializerError`: el inicializador real de
`org.lsposed.hiddenapibypass.HiddenApiBypass` busca `sun.misc.Unsafe.getUnsafe()` mediante reflexión,
pero ese método del runtime/ART aún no está implementado en el perfil invitado. La prueba acredita
el ciclo del servicio, no una Activity funcional ni la llegada a `createSubprocess`.

Pruebas focales Go nativas: `apkc` **PASS** (0,260 s), `nativearm64` **PASS** (0,002 s). Las mismas
pruebas bajo Go/WASM/Node: `apkc` **PASS** (2,339 s), `nativearm64` **PASS** (0,077 s). Build de
producción Go/WASM: **21.247.421 bytes**, SHA-256
`9b4a33d33b7be95e0f24e1e9da571467ef794d1e5968507f927e19803ed4ebb2`.

Comandos reproducibles desde la raíz del repo:

```sh
ANDROID_HOME=/workspace/.android-sdk \
PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace \
APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  sh tools/entorno.sh -- sh -c 'cd /workspace/apkc-web/apkc && go test . -run "^(TestOsConstantsExposeValoresPOSIXAndroid|TestPerfilAndroid15InvitadoARM64|TestReflectionReadsAndWritesFieldsDeclaredInDex|TestReflectionApplicationInfoSeInfoVirtual|TestExceptionInInitializerErrorDexPreservesThrowableCause|TestRuntimeExecUsaProcesoVirtualYConservaStreamsYPID|TestJavaPropertiesLoggingAndLifecycleCallbacksHaveExplicitFallbacks|TestMathRoundRespetaLasReglasJavaFueraDeCompose|TestTypedValueApplyDimensionUsesDisplayMetrics|TestTermuxAPKIniciaYEnlazaSuServicio)$" -count=1 && go test ./nativearm64 -run "^(TestRunVirtualProcessReturnsOwnedCommandOutput|TestRunVirtualProcessGetpropUsesAndroidGuestProfile)$" -count=1'

ANDROID_HOME=/workspace/.android-sdk \
PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace \
APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  sh tools/entorno.sh -- sh -c 'cd /workspace/apkc-web/apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" . -run "^(TestOsConstantsExposeValoresPOSIXAndroid|TestPerfilAndroid15InvitadoARM64|TestReflectionReadsAndWritesFieldsDeclaredInDex|TestReflectionApplicationInfoSeInfoVirtual|TestExceptionInInitializerErrorDexPreservesThrowableCause|TestRuntimeExecUsaProcesoVirtualYConservaStreamsYPID|TestJavaPropertiesLoggingAndLifecycleCallbacksHaveExplicitFallbacks|TestMathRoundRespetaLasReglasJavaFueraDeCompose|TestTypedValueApplyDimensionUsesDisplayMetrics|TestTermuxAPKIniciaYEnlazaSuServicio)$" -count=1 && GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -run "^(TestRunVirtualProcessReturnsOwnedCommandOutput|TestRunVirtualProcessGetpropUsesAndroidGuestProfile)$" -count=1'

PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace \
APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
  sh tools/entorno.sh -- sh -c 'cd /workspace/apkc-web/apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /workspace/.cache/apkc-web/apkc-termux-activity-profile.wasm .'
```

No se ejecutó la suite completa, Chromium ni ART. Termux sigue sin alcanzar JNI desde la Activity
normal; además faltan el terminal visible y su teclado en Studio, `Unsafe`/MethodHandles de ART,
filesystem Termux, señales, `termios` general y un shell de cobertura amplia.

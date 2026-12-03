# §554 — fallos de `<clinit>` y errores JNI posteriores

## Comportamiento implementado

Una excepción Java lanzada por el inicializador estático se publica una vez como
`ExceptionInInitializerError`; la excepción original permanece en `Throwable.cause`. La clase queda
marcada como errónea y el siguiente acceso activo produce `NoClassDefFoundError`, cuya causa es el
primer error de inicialización. Ambos tipos siguen la jerarquía `LinkageError` → `Error`.

La regla se aplica al acceso estático JNI, al callback JNI estático, al `sget`/`sput` cuando el
intérprete tiene un `Throwable` Java, y a las clases que quedan erróneas por una superclase fallida.
La interfaz entre el guest ARM64 y el intérprete Go convierte una excepción del host en estado JNI
pendiente y conserva el objeto Java para que el DEX pueda observar la causa. El snapshot WASM también
serializa la referencia al objeto throwable, incluida su causa.

El preview mantiene su fallback cuando el inicializador falla por un error interno del intérprete sin
`Throwable` Java, como una API de framework aún no modelada. No se presenta esa ruta como equivalencia
con ART.

## Pruebas reproducibles

Desde el fork `apkc/`, con Go 1.24, JDK 17 y SDK 34:

```sh
go test ./nativearm64 -run 'TestGuestJNIStaticInitializationFailureBecomesPendingJavaException|TestGuestJNIPendingExceptionAllowsOnlyRecoveryCalls' -count=1
go test -run 'TestDexJNIStaticFieldPropagaExceptionInInitializerYNoClassDefFound|TestClinitFallaUnaVezYAccesosPosterioresLanzanNoClassDefFoundError|TestElEstadoConservaLaCausaDelFalloDeClinit|TestServiceLoaderEnvuelaErroresDeCargaComoServiceConfigurationError|TestClinitPerezosoLlenaLosEstaticosYLeeElMismoVariasVeces|TestComposeNavigationFixtureReal' -count=1 .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$GOROOT/lib/wasm/go_js_wasm_exec" ./nativearm64 -run 'TestGuestJNIStaticInitializationFailureBecomesPendingJavaException|TestGuestJNIPendingExceptionAllowsOnlyRecoveryCalls' -count=1
APKC_CLINIT_JNI_APK_OUT=/tmp/apkc-jni-clinit-chain.apk go test -run '^TestDexJNIStaticFieldPropagaExceptionInInitializerYNoClassDefFound$' -count=1 -v .
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-clinit-chain.wasm .
```

La suite amplia terminó `ok github.com/ajinasokan/apkc 121.433s` y
`ok github.com/ajinasokan/apkc/nativearm64 0.192s`, con seis pruebas externas excluidas. Tres
requieren `android-stub-34-full.jar`; las otras tres dependen de `APK_FDROID`/`preview-post.json`.
Las pruebas focales incluyeron el APK Compose de navegación disponible.

La APK fixture contiene un `classes.dex` Go y `lib/arm64-v8a/libclinit_failure_fixture.so`. La DSO
llama `FindClass`/`GetStaticFieldID` para `FailedStaticFields.value`; su `<clinit>` divide por un
denominador calculado en cero. El DEX comprueba la secuencia `first EIIE`,
`java.lang.ArithmeticException`, `second NCDFE`. La misma APK/DSO se ejecutó en Chromium dentro del
worker Go/WASM: **270 comprobaciones bien, 0 mal**, 595 solicitudes del mismo origen y cero
WebSockets. Se ejecutó con `ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar`.
El `node prueba.js` del Studio también terminó `prueba: todo en orden`.

## Artefactos medidos

- APK: 2.348 bytes, SHA-256 `60af732fb4a62b794a2ea1d81dde3997aea3249d766bc58e591a5ac3b75e6f07`.
- WASM de producción: 20.064.569 bytes, SHA-256
  `1dc4909151ae0ce98ac2668bead618f5f90ae34e6caf426549f0870693acbbfd`.
- Service Worker: `apkc.wasm.gz` con 4.957.797 bytes y SHA-256
  `773539e5aa3e417f12de2d18750d48331109e297cc17cc81ea9de4bbab462bad`.
- Pruebas del guest bajo WASM/Node: `nativearm64` terminó en 0.559 s.

La medición cubre clases DEX presentes, los accesos y callbacks JNI probados y el estado WASM de
esta fixture. No implementa la máquina de estados completa de ART, callbacks a APIs Java externas
ni su resolución completa desde `jmethodID`; tampoco resuelve clases externas ausentes.

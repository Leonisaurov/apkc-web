# §638 — DEX/JNI ejecuta el wrapper real `dlopen` de Bionic `libdl.so`

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## Biblioteca de sistema

Se extrajo `libc.so`, `libm.so` y `libdl.so` de la imagen Google APIs arm64 API 26 r03:
`https://dl.google.com/android/repository/sys-img/google_apis/arm64-v8a-26_r03.zip`. Su huella es
`google/sdk_gphone_arm64/generic_arm64:8.0.0/OSR1.180418.028.A3/10734686:userdebug/dev-keys`
(Android 8.0.0, API 26).

| DSO | Tamaño | SHA-256 | Build ID |
| --- | ---: | --- | --- |
| `libc.so` | 1.029.576 bytes | `76fe4fb7cfcbb6646605560cf59ecad6ec74bc56c6daa827adb8cc547bb67d85` | `4d9a799147065beb4a1398021f707f34` |
| `libm.so` | 228.656 bytes | `0e1b6e55a3aaee002d3ffa2078019cf8ee7020a5734b134f6964cb8e20c867b6` | `fed36090f38f9fc549739c1efabd55db` |
| `libdl.so` | 10.688 bytes | `edb0503592a0aa866f3464ab6083490cc4531686bb8d88cfe98f04faae7cc447` | `e9baaf8b75c4f2416bf4b77659c0a0af` |

## Ejecución

`TestDexNativeJNIExecutesRealBionicLibdlWrappersFromSystemProfile` construye una APK fixture con
DEX, un consumidor ELF ARM64 y un plugin ELF ARM64. DEX llama `System.loadLibrary`; el método JNI
del consumidor importa `dlopen` desde `libdl.so` y carga el plugin incluido en la APK. La prueba
comprueba que el `JUMP_SLOT` del consumidor contiene exactamente la dirección exportada por
`dlopen` de la imagen Bionic mapeada, no el stub Go `dlopen`. Luego ejecuta esa función Bionic y
confirma que su importación interna `__loader_dlopen` llega al puente del loader Go y mapea el
plugin.

La verificación pasa en Go nativo y WASM/Node. `sqrtf(4)=2` desde `libm.so` Bionic y la carga del
DEX/DSO oficial de Termux con PTY y `update-alternatives --help/--install` también pasan en ambos
targets. La regresión de `TermuxActivity` carga el perfil, ejecuta `printf APKC_PTY_RESUMED` por
la PTY y comprueba que Bash sigue vivo para el siguiente prompt.

El log de prueba registra `dlopen` en `0x100010c0` y su ranura de consumidor en `0x10016040`; el
test compara el valor de esa ranura con la exportación Bionic.

## Reproducción

Desde `apkc/`, con las rutas de las fixtures de este entorno:

```sh
export APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export APKC_ANDROID_PROFILE_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-web/android26api/libc.so
export APKC_ANDROID_PROFILE_BIONIC_LIBM_FIXTURE=/workspace/.cache/apkc-web/android26api/libm.so
export APKC_ANDROID_PROFILE_BIONIC_LIBDL_FIXTURE=/workspace/.cache/apkc-web/android26api/libdl.so
export APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export APKC_ANDROID_BIONIC_LIBM_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libm.so
export APKC_ANDROID_SYSTEM_PROFILE_FIXTURE=/workspace/.cache/apkc-web/artifacts/android-api26-arm64-v8a.zip
export APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk
export APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_LIBDL_REAL_DSO_FIXTURE=/workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so
export APKC_LIBDL_TERMUX_PROCESS_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives
export APKC_LIBDL_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so
export GOFLAGS=-buildvcs=false

go test -count=1 -run '^(TestDexNativeJNIExecutesRealBionicLibdlWrappersFromSystemProfile|TestDexNativeJNIImportsRealBionicSqrtfFromSystemProfile|TestTermuxRealAPKLoadsItsNativeLibraryThroughDex)$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 \
  -run '^(TestDexNativeJNIExecutesRealBionicLibdlWrappersFromSystemProfile|TestDexNativeJNIImportsRealBionicSqrtfFromSystemProfile|TestTermuxRealAPKLoadsItsNativeLibraryThroughDex)$' .

export JAVAC17=/workspace/.cache/apkc-env/jdk17/bin/javac
go test -count=1 -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$' ./...
GOMAXPROCS=1 GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -parallel=1 \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 \
  -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestTermuxBootstrapDSOExportaSuZIPPorJNI)$' ./...

go vet . ./nativearm64
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags='-s -w' -o /workspace/.cache/apkc-web/tmp/apkc-bionic-libdl-step638.wasm .
```

La suite nativa amplia pasó (`apkc` 101,722 s; `nativearm64` 0,315 s) omitiendo tres pruebas que
requieren `android-stub-34-full.jar`, ausente del entorno. La suite WASM/Node pasó (`apkc` 80,227 s;
`nativearm64` 0,649 s) con las mismas exclusiones y `GOMAXPROCS=1 -parallel=1`. Se excluyó además
`TestTermuxBootstrapDSOExportaSuZIPPorJNI` del recorrido WASM amplio: el test de arranque completo
del Activity agotó la memoria de Node/WASM al llegar a 4.235.984.896 bytes. Ese test sí pasa en
nativo. `go vet . ./nativearm64` también pasa.

El build WASM de producción mide 24.064.853 bytes; SHA-256
`dca250e389af9c3df3ff826153a37f9e038fee99702cce549b5f18564b12e092`.

## Límites

El consumidor y el plugin son ELFs fixture; la DEX también es fixture. La `libdl.so` ejecutada sí
es la ELF Bionic exacta extraída de la imagen de sistema. `ld-android.so` no se ejecuta: el guest
conecta `__loader_dlopen` al loader Go, ignora `extinfo` en el alias
`__loader_android_dlopen_ext` y deja los demás imports internos `__loader_*` como stubs explícitos
que fallan si se ejecutan. No se implementan linker64, namespaces, dlvsym, dladdr, otras API/ABI ni una APK externa que importe dlopen. §641 posterior mide refcounts, finalizadores y descarga con ELF fixtures; no prueba semántica completa de linker64. Al enviar una segunda
línea a Bash por la PTY, el siguiente corte observado es `fchownat` (syscall 54) aún no soportado.

# §634 — El guest JNI enlaza una función de libc Bionic desde el perfil del sistema

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## Cambio

El guest JNI acepta un perfil Android ARM64/API 26 antes de cargar bibliotecas. El perfil aporta
libc.so como DSO de sistema fuera de la APK; el resolver usa ese archivo para DT_NEEDED y para
símbolos que no estén cubiertos por un import Go explícito. Al activarlo, prepara TLS del hilo
principal Bionic API 26, KAB y AT_RANDOM en la pila invitada, stack guard, errno y el handler de
syscalls virtuales. La carga de libc ejecuta su inicialización antes del consumidor JNI.

La prueba crea una APK en memoria con DEX y una DSO ARM64 consumidora. DEX pide
System.loadLibrary y llama al método nativo; la DSO importa strnlen de libc.so y lo ejecuta sobre
la cadena bionic-ok. El valor 9 vuelve por JNI a DEX y aparece en la consola del preview. strnlen
no tiene stub Go en este guest, así que el resultado requiere enlazar y ejecutar el símbolo de la
libc Bionic real extraída del SDK Android.

## Verificación

- TestDexNativeJNIImportsRealBionicFromSystemProfile pasa en Go nativo y WASM/Node. El fixture
  Bionic es libc.so ARM64 del SDK Android Build Tools 34 (API 26).
- Toda la suite nativearm64 pasa en Go nativo y WASM/Node con las fixtures reales AndroidX,
  Termux y Bionic API 26.
- go vet . ./nativearm64 pasa desde apkc/.
- El build de producción Go/WASM mide 24.056.653 bytes; SHA-256
  e52d61839403d510125f675b849831eb53ce36206882f167f4c2510887ed83f4.

Comandos desde apkc/:

```sh
APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
  /workspace/.toolchains/go1.24.0/bin/go test -count=1 -run '^TestDexNativeJNIImportsRealBionicFromSystemProfile$' .

APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar \
APKC_ANDROID_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-env/android-sdk/build-tools/34.0.0/renderscript/lib/intermediates/arm64-v8a/libc.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go test \
  -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec -count=1 \
  -run '^TestDexNativeJNIImportsRealBionicFromSystemProfile$' .

GOOS=js GOARCH=wasm CGO_ENABLED=0 /workspace/.toolchains/go1.24.0/bin/go build \
  -buildvcs=false -trimpath -ldflags='-s -w' \
  -o /workspace/.cache/apkc-web/tmp/apkc-guest-bionic-profile-final.wasm .
```

Esto demuestra una función real de Bionic en un recorrido DEX/JNI de APK fixture, no compatibilidad
general. El perfil conectado al guest está limitado a API 26, arm64-v8a y libc.so; las funciones
que ya tienen stub Go conservan la semántica explícita de ese stub. No se ejecutó Chromium ni una
APK externa. Faltan ampliar el perfil a otras bibliotecas y niveles API, probar dlopen/dlsym de una
DSO del sistema desde JNI, y medir apps reales que dependan de más APIs Bionic.

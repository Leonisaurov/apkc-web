# §639 — DEX/JNI ejecuta `dlsym` real de Bionic `libdl.so`

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## Ejecución

Se amplió la APK fixture de §638 con una segunda DSO ARM64 JNI. La primera importa el wrapper real
`dlopen` de la imagen Bionic API 26 y abre el plugin empaquetado en la APK. Después DEX carga la
segunda DSO, que importa `dlsym` de esa misma `libdl.so`, resuelve `plugin_answer` mediante su
handle y devuelve la dirección a DEX. La prueba compara además el `JUMP_SLOT` del consumidor con
la exportación real de Bionic.

El test pasa en Go nativo y WASM/Node. Log nativo:

```text
executed real API 26 Bionic libdl.so dlopen at 0x100010c0 (consumer JUMP_SLOT 0x10016040); its ld-android.so import reached the Go guest loader and loaded libbionic_dlopen_plugin.so
executed real API 26 Bionic libdl.so dlsym at 0x100010ec (consumer JUMP_SLOT 0x1011d040); its ld-android.so import resolved plugin_answer at 0x1010b000
--- PASS: TestDexNativeJNIExecutesRealBionicLibdlWrappersFromSystemProfile (0.02s)
```

El test tardó 0,019 s en Go nativo y 4,330 s en WASM/Node. Las variables de perfil y las rutas de
JDK/SDK se listan en §638. Desde `apkc/`, repetir:

```sh
export APKC_ANDROID_JAR=/workspace/.cache/apkc-env/android-sdk/platforms/android-34/android.jar
export APKC_ANDROID_PROFILE_BIONIC_LIBC_FIXTURE=/workspace/.cache/apkc-web/android26api/libc.so
export APKC_ANDROID_PROFILE_BIONIC_LIBM_FIXTURE=/workspace/.cache/apkc-web/android26api/libm.so
export APKC_ANDROID_PROFILE_BIONIC_LIBDL_FIXTURE=/workspace/.cache/apkc-web/android26api/libdl.so
export JAVAC17=/workspace/.cache/apkc-env/jdk17/bin/javac
export GOFLAGS=-buildvcs=false

go test -v -count=1 -run '^TestDexNativeJNIExecutesRealBionicLibdlWrappersFromSystemProfile$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 GOMAXPROCS=1 go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 \
  -run '^TestDexNativeJNIExecutesRealBionicLibdlWrappersFromSystemProfile$' .
```

## Límites

La `libdl.so` es la ELF Bionic exacta de la imagen API 26; DEX, consumidor y plugin son fixtures.
`__loader_dlsym` se conecta al resolver Go y la prueba de §639 cubre una búsqueda exitosa por handle.
§640 ejecuta los wrappers Bionic reales `dlerror` y `dlclose`. La búsqueda fallida de `dlsym`,
refcounts efectivos, descarga de mapeos y `DT_FINI` siguen pendientes. No se ejecuta linker64 ni sus
namespaces.

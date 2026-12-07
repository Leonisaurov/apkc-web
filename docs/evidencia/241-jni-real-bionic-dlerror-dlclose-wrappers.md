# §640 — DEX/JNI ejecuta `dlerror` y `dlclose` reales de Bionic

**Medición:** 2026-12-07. Go 1.24.0; Go nativo y Go/WASM bajo Node.

## Ejecución

La misma APK fixture de §§638-639 ejecuta los cuatro wrappers de `libdl.so` Bionic API 26. Un
segundo `dlopen` solicita una biblioteca ausente y devuelve `NULL`. La DSO JNI llama el wrapper
Bionic real `dlerror`: el primer resultado es un puntero no nulo y el segundo `NULL`, verificando
que el estado de error se consume una vez. Finalmente llama el wrapper Bionic real `dlclose` y DEX
comprueba retorno `0`.

El test pasa en Go nativo y WASM/Node. Traza nativa:

```text
executed Bionic libdl.so wrappers: dlopen=0x100010c0 (JUMP_SLOT 0x10016040, loaded libbionic_dlopen_plugin.so); dlsym=0x100010ec (JUMP_SLOT 0x1011d040, plugin_answer=0x1010b000); dlerror=0x100010d8 (JUMP_SLOT 0x1012f040, error pointer consumed once); dlclose=0x10001130 (JUMP_SLOT 0x10141040, returned 0)
--- PASS: TestDexNativeJNIExecutesRealBionicLibdlWrappersFromSystemProfile (0.02s)
```

Tiempo observado: 0,018 s nativo y 4,781 s WASM/Node. Las variables de perfil y SDK están en
§638. Desde `apkc/`, repetir:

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

La ELF Bionic `libdl.so` es real; DEX, las DSOs consumidoras y el plugin son fixtures. Las
importaciones `__loader_dlerror` y `__loader_dlclose` se conectan a los puentes del guest Go. La
comprobación de error valida solo el puntero y su consumo; no compara el texto del mensaje. El
retorno de dlclose es 0; esta medición por sí sola no demuestra descarga, DT_FINI ni conteo completo de referencias. §641 posterior cubre esas propiedades con ELF fixtures. `dlsym` fallido, linker64, namespaces y APK externa siguen fuera de
esta medición.

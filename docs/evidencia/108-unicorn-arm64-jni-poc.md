# §507 — Ejecución de `.so` ARM64 y JNI con Unicorn

Fecha: 2026-12-02 (hora de Ciudad de México).

Se usó la APK Compose real `navigation-fixture.apk` (SHA-256 `fe55cf2d3f473064996bcbcf172758e283233acd124d34457d12b9721b5d1284`). Su `lib/arm64-v8a/libandroidx.graphics.path.so` mide 10.096 bytes y tiene SHA-256 `41e9a793c43a0f4fddb19e33f346bace464f30f888ba7b9eaf96294ea115bfb6`. Es ELF64 AArch64 con tres segmentos `PT_LOAD`, 48 relocs `R_AARCH64_RELATIVE`, siete `R_AARCH64_JUMP_SLOT` y siete imports Bionic: `__cxa_finalize`, `__cxa_atexit`, `__stack_chk_fail`, `__system_property_get`, `atoi`, `malloc`, `free`.

`tools/nativeprobe/run_arm64_jni.py` carga los segmentos en memoria invitada de Unicorn 2.1.2, aplica las relocaciones y resuelve solo esos imports con stubs. Le da a `JNI_OnLoad` una `JavaVM` y una `JNIEnv` mínimas: `GetEnv`, `FindClass`, `GetFieldID`, `RegisterNatives`, `DeleteLocalRef` y funciones de arrays float. A API 34 y 35, `JNI_OnLoad` devolvió `0x10006`, resolvió las clases `android/graphics/Path`, `androidx/graphics/path/PathIteratorPreApi34Impl` y `androidx/graphics/path/ConicConverter`, y registró ocho funciones nativas.

Después se llamó el puntero registrado para `ConicConverter.internalConicToQuadratics([FI[FFF)I` con dos arrays y los argumentos `3`, `0.25`, `0.5`. Retornó `2` y dejó `[2.0, 3.0, 1.6, 2.4, 0.8, 1.2]`; el probe comprueba ese resultado, las ocho funciones registradas y el retorno JNI. Reproducción: extraer la biblioteca de la APK indicada, instalar `tools/nativeprobe/requirements.txt` en `/workspace/.cache/apkc-web/nativeprobe/pydeps` y ejecutar:

```sh
PYTHONPATH=/workspace/.cache/apkc-web/nativeprobe/pydeps python3 tools/nativeprobe/run_arm64_jni.py --api 34 --call-conic /workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so
PYTHONPATH=/workspace/.cache/apkc-web/nativeprobe/pydeps python3 tools/nativeprobe/run_arm64_jni.py --api 35 --call-conic /workspace/.cache/apkc-web/nativeprobe/libandroidx.graphics.path-arm64.so
```

Esto es un prototipo externo; no usa `dlopen` del host y solo sirve como oráculo de ABI. No implementa todo el linker Android, ART, Bionic, objetos Java ni el resto de la tabla JNI; para la fixture, el probe usa relocation, import y método JNI explícitos. §508 ejecuta la misma ruta con un CPU ARM64 Go compilado a WASM; el preview de Studio todavía inventaría las `.so` sin cargarlas. F6 continúa abierto.

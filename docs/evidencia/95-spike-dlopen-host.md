# §494 — Control de ejecución nativa en host

Fecha: 2026-12-01.

Como control del paso F6.3 se ejecutó la `.so` de §493 fuera del emulador web mediante un harness
C que llama `dlopen(RTLD_NOW | RTLD_LOCAL)`, resuelve `JNI_OnLoad` y
`Java_org_example_Native_ping` con `dlsym`, los invoca y cierra la biblioteca. Salida observada:

```text
jni fixture
JNI_OnLoad=0x00010006 ping(35)=42
```

`readelf` ya había confirmado `DT_NEEDED=libc.so.6`; el loader glibc del host resolvió esa
dependencia. Esto confirma que el ELF x86-64 de prueba se puede cargar y llamar **en este host**. No
valida `JNIEnv`, una tabla JNI real, ART, Bionic, Android ni la compatibilidad del emulador. El
fixture usa punteros nulos porque las funciones ignoran `env`/`self` y no acceden a la API JNI.

El host es Linux x86-64 con GCC 14.2.0. No están disponibles `adb`, `emulator`,
`aarch64-linux-gnu-gcc` ni `qemu-aarch64`; por ello la comparación de las opciones de F6.3 y la
prueba ARM64 de F6.4 siguen abiertas. No se midió rendimiento de carga contra ART.

Reproducción con los artefactos de §493:

```sh
cc -O2 -Wall -Wextra -Werror -o host-runner host-runner.c -ldl
./host-runner libfixture.so
```

El código del harness está en `/tmp/apkc-elf-real/host-runner.c`; la biblioteca está en
`/tmp/apkc-elf-real/libfixture.so`. Ambos son artefactos temporales, no componentes del emulador.

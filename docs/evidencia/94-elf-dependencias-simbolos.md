# §493 — Dependencias y símbolos de una `.so` pequeña

Fecha: 2026-12-01.

F6 ahora analiza bibliotecas ELF con `debug/elf` después de validar la cabecera. Solo acepta para este
análisis archivos de hasta 1 MiB y reserva como máximo 4 MiB de lectura acumulada por APK. Cada
lectura usa `LimitReader(límite+1)` para detectar tamaños ZIP engañosos; el parser conserva hasta 32
dependencias y 64 símbolos Java, con nombres acotados a 256 bytes. El resultado expone `DT_NEEDED`,
presencia de `JNI_OnLoad` y nombres exportados `Java_*`. Bibliotecas grandes o que exceden el
presupuesto quedan etiquetadas como omitidas; esto no intenta cargar ELF ni ejecutar JNI.

## Oráculo binario

La biblioteca de prueba se compiló en Linux x86-64 con GCC 14.2.0 desde:

```c
#include <stdio.h>
int JNI_OnLoad(void *vm, void *reserved) {
  (void)vm; (void)reserved; puts("jni fixture"); return 0x00010006;
}
int Java_org_example_Native_ping(void *env, void *self, int value) {
  (void)env; (void)self; return value + 7;
}
```

Comando: `cc -shared -fPIC -Wl,-soname,libfixture.so -o libfixture.so fixture.c`.
SHA-256: `a40522ea447a6675d6f3b49d786e83a393bc53f02b71a7ec2bbb35705f0cc3fc`.

`readelf -d libfixture.so` reporta `NEEDED libc.so.6` y `SONAME libfixture.so`.
`nm -D --defined-only libfixture.so` reporta `JNI_OnLoad` y
`Java_org_example_Native_ping`. La prueba envuelve la biblioteca en
`lib/x86_64/libfixture.so` dentro de un ZIP, ejecuta el inventario del emulador y compara esos tres
datos más la cabecera. Resultado: `Estado: compatible`, `Analisis: completo`,
`Dependencias:[libc.so.6]`, `JNIOnLoad:true`,
`SimbolosJava:[Java_org_example_Native_ping]`.

## Verificación

- Go focal: `go test -count=1 -run '^(TestInventarioNativoInspeccionaCabecerasSinLeerCuerpo|TestAvisoNativosNoEjecutados|TestInspeccionELFRespetaPresupuestoPorAPK)$' .` → `ok`, 0.021 s.
- Oráculo real: `APKC_ELF_FIXTURE=/tmp/apkc-elf-real/libfixture.so go test -count=1 -run '^TestInspeccionMetadatosELFContraBibliotecaReal$' -v .` → PASS, 0.004 s.
- Build `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath`: código 0.
- `node prueba.js`: `prueba: todo en orden`.

El ELF de oráculo usa glibc del host, no Bionic ni un NDK Android; valida el parser de metadatos, no
la compatibilidad de esa biblioteca con un dispositivo. No hubo ejecución JNI, ART, Chromium, APK
de terceros, suite completa ni `e2e.sh`. El siguiente paso de F6 compara alternativas para ejecutar
una biblioteca JNI propia; no se debe presentar este inventario como carga nativa.

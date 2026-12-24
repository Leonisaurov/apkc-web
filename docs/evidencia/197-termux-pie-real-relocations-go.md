# §596 — El loader Go reubica las tablas del PIE real de Termux

El test de §595 ahora pasa el ELF real `bin/update-alternatives` de la APK ARM64 Termux 0.118.3 por
`InspectExecutable` y `LoadAt`. `ResolveImport` asigna cada símbolo a una dirección guest inerte
única para probar la aplicación de relocaciones sin implementar ni fingir funciones Bionic. En la
base guest `0x50000000`, el loader aplica `20 RELATIVE`, `4 GLOB_DAT` y `60 JUMP_SLOT`, descubre 64
imports únicos y no informa `RELR` ni `ABS64`. La misma metadata `PT_INTERP=/system/bin/linker64` y
`DT_NEEDED=libc.so` sobrevive a quitar la tabla de secciones.

Comando, desde la raíz de `termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
go test -C apkc ./nativearm64 -run '^TestInspectRealTermuxUpdateAlternativesPIE$' -count=1 -v
```

La prueba pasó en Go nativo y WASM/Node; también pasó la suite completa `nativearm64` con AndroidX,
`libtermux.so` y el PIE Termux inyectados. La salida focal registró 64 imports vinculados a
direcciones inertes. Esto prueba el mapeo de `PT_LOAD` y la aplicación de las tablas RELA del
ejecutable real, no prueba que existan stubs funcionales, que se cumpla el symbol versioning, que
arranque `/system/bin/linker64` ni que se ejecute una instrucción del PIE. El DSO real de libc no se
cargó. Termux todavía no puede ejecutar este binario, sus postinsts ni la PTY por la ruta normal.

Siguiente: integrar el linker de proceso en Go, respetar `PT_INTERP`, versionar/ligar imports y
reintentar el entry real con dependencias Bionic explícitas. Después modelar los syscalls de
procesos hijos (`fork`, `waitpid`, `execvp`) que requiere el binario.

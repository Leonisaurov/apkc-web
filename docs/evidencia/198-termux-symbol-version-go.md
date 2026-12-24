# §597 — El loader Go valida la versión y el proveedor de imports ELF

El loader dinámico ahora lee `DT_VERSYM`, `DT_VERNEED` y `DT_VERDEF` desde `PT_LOAD`, sin usar
section headers. `LoadAtVersioned` entrega al resolver el nombre del símbolo, nombre de versión,
archivo proveedor, índice, bit `hidden` y flags del requisito ELF. Un proveedor equivocado o un índice
de versión sin registro falla con un diagnóstico identificable. `LoadAt` conserva su adaptador
anterior por nombre para los consumidores existentes; la ruta de proceso nueva debe usar el resolver
versionado. `ImportRequirement` añade tipo, binding y visibilidad; `Image.DynamicSymbols` preserva
definiciones externas por nombre, versión, índice y bit `hidden`, con dirección, tipo, binding y
visibilidad, incluidos símbolos de datos. Así el siguiente linker puede resolver imports versionados
sin colapsar nombres homónimos. El fixture sintético verifica también una exportación de objeto versionada.

La prueba importa el `bin/update-alternatives` ARM64 oficial de Termux 0.118.3 y le quita la tabla de
secciones. Los 64 símbolos indefinidos declaran `LIBC` desde `libc.so`, versión 2. El resolver Go
solo asigna direcciones guest inertes a los requisitos que coinciden exactamente. Se aplican 20
`RELATIVE`, cuatro `GLOB_DAT` y 60 `JUMP_SLOT`; otra prueba fuerza un proveedor incorrecto y comprueba
que el ELF no queda ligado. El fixture unitario cubre a la vez `VERNEED`, `VERDEF`, el bit `hidden`
y el rechazo de un índice indefinido.

Comprobaciones con las fixtures reales del workspace:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
go test -C apkc ./nativearm64 -count=1
```

La suite `nativearm64` también pasó bajo Go/WASM/Node con las mismas fixtures:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/update-alternatives \
GOOS=js GOARCH=wasm go test -C apkc -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1
```

Build de producción `GOOS=js GOARCH=wasm`: 22.887.017 bytes, SHA-256
`057b1a1eb73214cc1aea6af3078f2678a428eacae753cc92f6587ecc058f9031`; gzip `-n -9`: 5.579.797
bytes. Se generó con `GOOS=js GOARCH=wasm go build -buildvcs=false -o /tmp/apkc-versioned-loader.wasm .`
desde `apkc/`. La ejecución versionada sigue siendo una prueba del loader, no del proceso Android: no se
carga `/system/bin/linker64` ni `libc.so`, las direcciones asociadas a imports no contienen código
Bionic, y no se ejecuta ninguna instrucción del ELF. `RunStaticPIE` continúa aceptando solo PIE
estático; la ruta no está conectada a Termux `Runtime.exec` ni a su PTY.

Siguiente: construir en Go el cargador de proceso que reúna `PT_INTERP`, `DT_NEEDED`, proveedores
con `SONAME`, versiones y relocaciones, y que falle con el símbolo/proveedor concreto que falte;
después implementar syscalls y las funciones Bionic necesarias para iniciar y ejecutar el PIE real.

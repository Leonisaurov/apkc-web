# §599 — El PIE Termux se reubica contra exports Bionic reales

El mapeador ahora conserva `DT_SONAME`, todas las entradas repetidas `DT_NEEDED` y los `DT_RUNPATH`
`DT_RPATH` desde `PT_DYNAMIC`/`DT_STRTAB`; no necesita section headers. `ResolveDynamicImport` busca
un export ya cargado por SONAME, nombre de versión, tipo y binding, y no confunde los índices de
versión que son locales a cada ELF. Rechaza proveedores, versiones y tipos incorrectos.

La prueba carga la libc AArch64/API 26 real de Android SDK Build Tools 34 en `0x20000000` (fixture,
hash y tamaño de §598), asigna sus cinco imports `libdl.so` a direcciones inertes y conserva
1.313 exports. Luego pasa el `bin/update-alternatives` real de Termux v0.118.3, sin section headers,
a `LoadAtVersioned` en `0x50000000`. Las 64 imports requeridas (`LIBC` de `libc.so`) se resuelven
contra exports de esa libc real y quedan aplicadas sus 84 relocaciones: 20 `RELATIVE`, cuatro
`GLOB_DAT` y 60 `JUMP_SLOT`. El PIE declara `DT_NEEDED=libc.so` y RUNPATH
`/data/data/com.termux/files/usr/lib`.

La suite también carga `libtermux.so` real sin section headers: conserva SONAME `libtermux.so` y sus
cuatro `DT_NEEDED` (`libc.so`, `libm.so`, `libstdc++.so`, `libdl.so`). El provider resolver tiene
regresiones para SONAME, versión y tipo de símbolo antes de ligar el PIE real.

La prueba corre dentro de `TestLoadRealAndroidBionicLibcVersions` con la variable
`APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE`; además se comprobó que `TestInspectRealTermuxUpdateAlternativesPIE`
conserva SONAME/NEEDED/RUNPATH y sigue rechazando un resolver de proveedor incorrecto. La suite
`nativearm64` nativa y WASM/Node pasa con las cuatro fixtures reales: AndroidX, `libtermux.so`, el PIE
Termux y libc del SDK. WASM de producción: 22.900.854 bytes, SHA-256
`f4f8a4b6cdb36bee9d3a21561ab4aedbb5555e84534a8258dd27022f52d76620`, gzip `-n -9` 5.586.224 bytes.

Esto resuelve de forma real el primer grafo de imports del ejecutable Termux, pero todavía no crea
un proceso ejecutable. No se carga `libdl.so` real, no se satisfacen `PT_INTERP=/system/bin/linker64`
ni se ejecutan `JNI_OnLoad`, constructores, TLS, syscalls o la entrada de `update-alternatives`.
Siguiente: completar un loader de proceso Go para el grafo, implementar las funciones Go necesarias
de `libdl.so`, construir stack/auxv e inicializar la imagen antes de ejecutar el entry.

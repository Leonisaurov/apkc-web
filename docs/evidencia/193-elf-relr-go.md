# §592 — RELR dinámico acotado en el loader ELF Go

El loader ELF ARM64 acepta ahora las tres etiquetas `DT_RELR`, `DT_RELRSZ` y `DT_RELRENT`
completas, valida el tamaño/alineación y lee la tabla desde la imagen invitada. El decodificador
aplica entradas directas y bitmaps RELR de 64 bits con comprobaciones de alineación, overflow y
límites antes de leer o escribir cada destino. La base invitada se suma al valor relativo y un
overflow del valor reubicado falla con error. Los conteos se publican tanto en `RELR` como en
`Relative`; `DT_REL` y APS2 siguen rechazados explícitamente.

La cobertura integral de carga usa un ELF `ET_DYN` sintético, sin tabla de secciones, con
`PT_LOAD`, `PT_DYNAMIC`, hash, tabla de símbolos nula y RELR directo más bitmap. Los targets
quedan reubicados a la base invitada correcta. Pruebas adicionales rechazan etiquetas dinámicas
incompletas, tamaño y entrada inválidos, tabla fuera de rango, bitmap sin entrada directa,
targets desalineados/fuera de la imagen y overflow del valor reubicado.

Comandos, desde la raíz de `termux-final`:

```sh
source /workspace/.cache/apkc-env/env.sh
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
go test -C apkc ./nativearm64 -count=1
APKC_NATIVE_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/androidx-path/libandroidx.graphics.path.so \
APKC_TERMUX_ELF_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/libtermux.so \
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
go test -C apkc -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1
```

Las dos suites pasan: Go nativo y Go/WASM/Node. Las fixtures AndroidX (`libandroidx.graphics.path.so`,
10.096 bytes, SHA-256 `41e9a793c43a0f4fddb19e33f346bace464f30f888ba7b9eaf96294ea115bfb6`) y Termux
(`libtermux.so`) comprueban que RELA y JNI existentes siguen pasando, pero no contienen una tabla
RELR. El soporte RELR aquí se demuestra con el ELF sintético; no acredita cobertura de todas las
variantes ELF de Android. APS2, TLS general, ELF ejecutables con `PT_INTERP`, linker/Bionic general,
otras ABI y carga de `SHT_RELR` en la ruta sin `PT_DYNAMIC` continúan abiertos.

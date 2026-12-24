# §575 — ABI ELF legado `armeabi` en conversión AAB

**Medido: 2026-12-04.** La ruta canónica del emulador ahora reconoce tanto `armeabi-v7a` como
`armeabi` como ELF32 little-endian `EM_ARM` (40). Se añadió una entrada sintética válida
`lib/armeabi/liblegacy.so` a la regresión del inventario ELF. El materializador quedó actualizado
para copiar 45 fuentes `preview*.go` (11 de producción y 34 de prueba), incluida la nueva lógica de
coroutines de §576.

La regresión se detectó al ejecutar el AAB Watch real: el conversor conservaba la DSO de
`lib/armeabi/`, pero el preview la publicaba como `no_inspeccionada`. La prueba del bundle ahora
convierte `watch-face-from-tool.aab` a SDK 32 y exige que las cinco bibliotecas Glide —`arm64-v8a`,
`armeabi-v7a`, `armeabi`, `x86` y `x86_64`— reporten cabecera ELF compatible. El test pasó junto con
la inspección sintética.

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  go test -run '^(TestInventarioNativoInspeccionaCabecerasSinLeerCuerpo|TestAABConversionRuntimeConBibliotecasNativasReales)$' -count=1 -v .
```

Esto valida la clasificación de cabeceras y el inventario del bundle. No ejecuta ninguna de las
cinco bibliotecas ni añade soporte de ejecución ARM32.

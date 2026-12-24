# §497 — Preview WASM de un APK real con `.so`

Fecha: 2026-12-01.

Se reutilizó el APK construido en §496 (SHA-256
`7ff82cf915dcd69751bab69f494071ae46a6ceae4c80bd2b4c7c71e403ce6ce6`) y el binario WASM del
emulador. El comando pasó el APK por el shim Node que monta archivos en el sistema de archivos del
WASM:

```sh
node shim/navegador-sim.js \
  --montar /tmp/apkc-real-apk/build/app.apk:/app.apk \
  /tmp/apkc-onboarding/apkc-wasm.wasm preview /app.apk
```

El shim informó `finished in 91.38944ms`. La salida incluyó `lib/x86_64/libfixture.so`, tamaño ZIP
15.432 bytes, `ELF64`, máquina 62, estado `compatible`, análisis `completo`, `DT_NEEDED=libc.so.6`,
`JNI_OnLoad` presente y `Java_org_example_Native_ping`. El objeto `nativos` coincide exactamente
con el de `apkc preview` nativo para el mismo APK.

Esto valida que el empaquetado se puede leer por el build WASM y que el parser serializa los mismos
metadatos. Los 91 ms son el preview completo en el shim, no el coste aislado del parser medido en
§495. No se abrió Chromium ni se instaló el APK en ART. La biblioteca depende de glibc del host y
no demuestra compatibilidad con Bionic ni ejecución JNI. El APK, WASM y JSON están en `/tmp` y no
son fixtures del repositorio.

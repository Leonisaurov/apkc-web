# §529 — JNI `char[]` y `short[]` entre DEX y ARM64

Fecha: 2026-12-03. Se implementan los slots JNI de creación, elementos, regiones y acceso crítico
para `[C` y `[S`. Ambos usan almacenamiento UTF-16 de 16 bits; el descriptor separa los tipos,
`char` conserva su valor sin signo y `short` se interpreta con signo al volver a Dalvik. Las copias
de elementos respetan `JNI_ABORT` y `JNI_COMMIT`, y los handles admiten referencias local/global.

La prueba directa `TestGuestJNICharShortArrayElementsRegionsAndCritical` verifica un `char` de
65530 y un `short` de -32760, commit/abort, regiones, acceso crítico, referencias de ambos tipos,
rechazo de referencias cruzadas, rangos fuera de límite y longitudes negativas.

La prueba de integración amplía la APK DEX/DSO que ya verificaba strings, campos y arreglos previos.
La DSO de `char[]` ejecuta `ldrh`, suma 7 a 65530 y guarda el truncado 1, mientras devuelve 65537
como `int`. La DSO de `short[]` ejecuta `ldrsh`, suma 10 a -32760 y devuelve/escribe -32750. DEX
recibe los valores finales `65537, 1, -32750, -32750`. La misma APK pasa en Go nativo, WASM/Node y
en el worker WASM de Chromium.

## Verificación

- `go test ./nativearm64 -count=1` — pasa en Go nativo.
- `GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1` — pasa en WASM/Node.
- `go test . -run TestDexNativoStringConsultaLongitudUTF8PorTablaJNI -count=1` — pasa en Go nativo.
- La misma prueba focal con `GOOS=js GOARCH=wasm` — pasa en Node.
- `studio/prueba-pestana.js` — **270 comprobaciones bien, 0 mal**; la APK DEX/DSO ejecuta en Chromium y el gate registra 632 solicitudes del mismo origen y 0 WebSockets.
- `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-jni-char-short.wasm .` — pasa.
- `go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto'` — pasa en Go nativo en 133.661 s; se excluyen las seis pruebas que requieren los artefactos externos ausentes.
- `go test ./...` sin exclusiones — no pasa por falta de `android-stub-34-full.jar`, `APK_FDROID` y `preview-post.json`.
- Suite completa de raíz bajo WASM — no pasa porque varias pruebas host-only abren pipes de `os/exec` (`pipe: not implemented on js`) y otras requieren los mismos artefactos externos. `./nativearm64` y el DEX/DSO focal sí pasan en WASM/Node.

La APK mide 10.075 bytes, SHA-256 `eb3972948778ce5fc3e7254f44ffe70a0c9ed6dc292ec30fde7e56a25770317c`. El WASM de producción mide 19.833.632 bytes, SHA-256 `bac11c680761e661ecb7a6ee92901dcea1ba1bb8e54dc81d12fee4126cc44fbc`. Las DSO extraídas de la APK son:

| Biblioteca | SHA-256 |
| --- | --- |
| `libnative_char_array_fixture.so` | `d9f34bda662fb0de8bdfb4a5e733e21f5dba81b77594ea7d209643bbf922aa12` |
| `libnative_short_array_fixture.so` | `73d7a76f463ca9afd31196c134abf40dbc626cce4561e18198fc3e8c2f656e59` |

La salida completa de la fixture contiene 32 valores; los cuatro finales son `65537`, `1`, `-32750`, `-32750`.

## Alcance

La DSO es ARM64 sintética y acredita reglas de almacenamiento y conversión en esta ruta. No prueba ART,
Bionic general ni compatibilidad de cualquier APK. El módulo `nativearm64` completo pasa en ambos
targets; la suite completa de raíz bajo WASM no es ejecutable sin filtros porque pruebas host-only
usan pipes de `os/exec` (`pipe: not implemented on js`) y varias pruebas exigen artefactos externos.
`double[]`, arrays creados/devueltos desde JNI, asignabilidad/`ArrayStoreException`, excepciones ART
y llamadas JNI generales siguen pendientes.

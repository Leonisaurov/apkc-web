# §492 — Inspección limitada de cabeceras ELF

Fecha: 2026-12-01.

F6 añade una comprobación de cabecera para las entradas ZIP con forma exacta
`lib/<abi>/<nombre>.so`. El lector pide 16 bytes de identificación y luego solo los bytes que faltan
para la cabecera ELF32 (52 bytes en total) o ELF64 (64 en total). Comprueba magic, clase, endian,
versión, `e_type=ET_DYN`, tamaño declarado de cabecera y máquina frente a la ABI de la ruta:
`armeabi-v7a` → ELF32/ARM, `arm64-v8a` → ELF64/AArch64, `x86` → ELF32/386 y `x86_64` →
ELF64/x86-64. El modelo publica `elf.estado`, campos básicos y motivo; usa `compatible`, `mismatch`,
`malformada` o `no_inspeccionada`. `compatible` solo califica esos campos de cabecera y la etiqueta
ABI del directorio. No valida carga, dependencias, relocaciones, Bionic ni JNI.

La fixture ZIP incluye ELF32/ELF64 válidos, clase/endian/máquina/tipo discordantes, magic inválido,
cabecera truncada y ABI desconocida. El cuerpo de un ELF64 se corrompe después del byte 64 sin tocar
el directorio central: leer la entrada completa detecta el CRC roto y la inspección publicada sigue
siendo `compatible`. La prueba también comprueba que los archivos fuera de la forma exacta no entran
al inventario y que un APK sin `lib/` no publica `nativos`.

Verificación ejecutada:

- `go test -count=1 -run '^(TestInventarioNativoInspeccionaCabecerasSinLeerCuerpo|TestAvisoNativosNoEjecutados)$' .` en `apkc/`: `ok`, 0.004 s.
- `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -o /tmp/apkc-onboarding/apkc-wasm.wasm .` en `apkc/`: terminó con código 0.
- `node prueba.js` en `studio/`: `prueba: todo en orden`.

El panel muestra el estado de cabecera y aclara que no se validó la carga. No se abrió una APK real,
no se llamó a JNI, no se ejecutó ART ni Chromium y no se corrieron la suite completa, el gate o
`e2e.sh`. El siguiente slice F6 sigue siendo el análisis acotado de `DT_NEEDED`, `JNI_OnLoad` y
símbolos `Java_*` sobre una biblioteca propia.

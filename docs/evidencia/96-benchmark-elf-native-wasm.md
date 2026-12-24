# §495 — Coste del análisis ELF en nativo y WASM

Fecha: 2026-12-01.

Se añadió un benchmark optativo sobre la biblioteca real de §493. Mide `inspeccionaDetallesELF` con
la entrada ZIP almacenada, incluye la lectura acotada, `DT_NEEDED`, la tabla de símbolos y los límites
de salida. El archivo de 15,432 bytes produce 194 asignaciones y alrededor de 76 KB de memoria
transitoria por análisis.

Nativo (Go 1.24, Linux amd64, `-benchtime=100x -count=3`):

```text
40,296 ns/op   76,775 B/op   194 allocs/op
37,402 ns/op   76,767 B/op   194 allocs/op
35,881 ns/op   76,327 B/op   194 allocs/op
```

WASM/Node (`GOOS=js GOARCH=wasm`, `-benchtime=20x -count=3`):

```text
240,166 ns/op   76,304 B/op   194 allocs/op
135,232 ns/op   76,304 B/op   194 allocs/op
132,122 ns/op   76,304 B/op   194 allocs/op
```

Estos son tiempos del parser de metadatos de una `.so` pequeña, no del arranque de una app ni de la
carga JNI. El presupuesto acumulado es de 4 MiB por APK; bibliotecas que lo exceden se omiten. El
resultado no mide presión máxima de memoria en una APK grande.

También se intentó habilitar ART local: `sdkmanager` delegó en Android CLI y quedó sin progreso por
nueve minutos; no aparecieron paquetes `emulator`, `platform-tools` ni `system-images`. El proceso
se detuvo tras comprobar que seguía activo sin crear artefactos. El host carece de `/dev/kvm`, `adb`,
`emulator`, cross-compiler ARM64 y QEMU. Por tanto, la comparación práctica de JNI con ART/Bionic
sigue pendiente. `dlopen`/`dlsym` del host (§494) solo confirma el ELF glibc x86-64.

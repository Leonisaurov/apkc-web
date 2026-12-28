# §644 — Grafo de dependencias observado para el compilador Java Go

Fecha: 2026-12-28. Rama dedicada: `perf/go-incremental-source-proof`. El cambio parte del
manifiesto de salida en `00c113922930e2cdea002711c3bf8ca2993864ba`; esta continuación
añade grafo y cierre transitivo conservador, y deja la emisión selectiva sin habilitar.

## Grafo probado

El manifiesto v2 agrega aristas fuente dependiente → fuente proveedora al cruzar las
referencias de clase que `readClass` observa en las salidas reales del emisor con su
propietario registrado por el emisor. Guarda también por fuente las referencias que no
pertenecen al conjunto de clases compiladas. El lector valida nodos y destinos, y la
serialización sigue siendo determinista. `invalidatedGoJavaSources` recorre en ambas
direcciones del historial y el nuevo grafo; informa recompilar la fuente cambiada y sus
dependientes transitivos. Un cambio de classpath, esquema, emisor o conjunto de fuentes
exige compilación completa.

El fixture real de tres fuentes establece `B → A` y `C → B`. Cambiar el cuerpo de A
produce el conjunto invalidado `{A, B, C}`. Una fuente desconocida o una fuente añadida
activa la decisión de compilación completa. Estas aristas provienen de referencias de
clase del bytecode, así que son evidencia útil de dependencias emitidas; por sí solas no
prueban todos los efectos de resolución del compilador ni autorizan saltar parseo,
registro o emisión.

La escritura del manifiesto queda optativa mediante
`APKC_EXPERIMENTAL_JAVA_MANIFEST=1`: el build normal no recorre ni vuelve a leer todos
los `.class` para mantener la prueba. El opt-in solo guarda metadatos después del compile
completo; tampoco activa compilación selectiva.

## Verificación

Comando con Go 1.24 y el stub SDK local usado por los fixtures:

```sh
GOCACHE=/tmp/apkc-i4/go-cache \
GOMODCACHE=/tmp/apkc-i4/gomod \
GOPATH=/tmp/apkc-i4/gopath \
GOTMPDIR=/tmp/apkc-i4/gotmp \
APKC_ANDROID_JAR=/tmp/apkc-i4/android-stub-min/android-stub-34.jar \
/tmp/go1.24.0/go/bin/go -C apkc test -count=1 \
  -run 'TestGoJavaManifest|TestEtapasDeBuildEnGo|TestCompilarEnGoReutilizaLasClasesSinFuentesCambiados' .
```

Resultado: `ok github.com/ajinasokan/apkc 0.099s`. Incluye build real, reload JSON,
propiedad de clases anidadas y múltiples clases por fuente, cambio de cuerpo/firma/
constante, alta/baja de clase, daño/ausencia de manifiesto y salidas, clase extra,
classpath distinto, aristas transitivas y la comprobación de que el manifiesto se omite
en el build normal.

El build de producción Go/WASM también compila:

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
GOCACHE=/tmp/apkc-i4/go-cache \
GOMODCACHE=/tmp/apkc-i4/gomod \
GOPATH=/tmp/apkc-i4/gopath \
GOTMPDIR=/tmp/apkc-i4/gotmp \
/tmp/go1.24.0/go/bin/go -C apkc build -o /tmp/apkc-i4/apkc-incremental-graph.wasm .
```

SHA-256: `de69999f3bc465670dee005467e4ecf6c7c4583e8d07613185b7712ebabe591a`.
Esto comprueba compilación WASM, no ejecución del fixture en Chromium.

No se ejecutó Chromium/OPFS en este cambio: no existe todavía una ruta selectiva que
medir allí. Para habilitarla faltan pruebas de resolución global y efectos sintéticos
(`access$`, constructores, anónimas/anidadas, imports y sobrecargas), y comparar el
resultado completo de la emisión candidata con un build limpio. Hasta entonces la ruta
predeterminada sigue con compilación completa.

# §644 — Grafo de dependencias observado para el compilador Java Go

Fecha: 2026-12-28. Rama dedicada: `perf/go-incremental-source-proof`. El cambio parte del
manifiesto de salida en `00c113922930e2cdea002711c3bf8ca2993864ba`; añade grafo y cierre
transitivo conservador, más una ruta de emisión selectiva experimental y optativa.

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

La ruta selectiva solo se activa con `APKC_EXPERIMENTAL_JAVA_SELECTIVE=1`; por defecto
no cambia el build. Solo admite una fuente modificada con una clase superior sin imports,
campos, herencia, interfaces, clases interiores, clases anónimas ni anotaciones, y con un
método `int` sin parámetros cuyo cuerpo es un `return` literal. La ruta conserva el
registro global de todos los AST y la preparación global del emisor. Comprueba además el
roster y las huellas del estado anterior, y que ABI, constantes, referencias y propietario
de la clase emitida sigan iguales. Si se detecta un accesor sintético, un cambio o una
incertidumbre, emite el proyecto completo.

El emisor ahora expone en `claseEmitida.sinteticos` las obligaciones `access$` y los
marcadores de constructor observados durante emisión. Una prueba con clase anidada que
lee un campo privado exterior confirma que el gate ve esa obligación y rechaza la ruta
selectiva para AST anidados.

La construcción del manifiesto sigue siendo optativa mediante
`APKC_EXPERIMENTAL_JAVA_MANIFEST=1` y también se activa al habilitar el experimento
selectivo. El build normal no recorre ni vuelve a leer todos los `.class`.

## Verificación

Comando con Go 1.24 y el stub SDK local usado por los fixtures:

```sh
GOCACHE=/tmp/apkc-i4/go-cache \
GOMODCACHE=/tmp/apkc-i4/gomod \
GOPATH=/tmp/apkc-i4/gopath \
GOTMPDIR=/tmp/apkc-i4/gotmp \
APKC_ANDROID_JAR=/tmp/apkc-i4/android-stub-min/android-stub-34.jar \
/tmp/go1.24.0/go/bin/go -C apkc test -count=1 \
  -run 'TestGoJavaSelective|TestGoJavaEmitterReportsSyntheticAccessorsForSelectiveGate|TestGoJavaManifest|TestEtapasDeBuildEnGo|TestGoJavaManifestRecordingIsOptIn|TestCompilarEnGoReutilizaLasClasesSinFuentesCambiados' .
```

Resultado: `ok github.com/ajinasokan/apkc 0.143s`. El fixture independiente de dos
fuentes emite una clase en modo selectivo frente a dos en el build completo. Las clases
combinadas y el DEX son byte a byte iguales al build limpio. Los negativos de firma,
visibilidad de API, constante, anidadas/anónimas, manifest ausente/corrupto, salida
corrupta, classpath distinto y cambio de roster caen al build completo.

El build de producción Go/WASM también compila:

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
GOCACHE=/tmp/apkc-i4/go-cache \
GOMODCACHE=/tmp/apkc-i4/gomod \
GOPATH=/tmp/apkc-i4/gopath \
GOTMPDIR=/tmp/apkc-i4/gotmp \
/tmp/go1.24.0/go/bin/go -C apkc build -o /tmp/apkc-i4/apkc-incremental-graph.wasm .
```

WASM final compilado: SHA-256 `8679f15726cdfd8d4721c9541cf3394e08e478f03958c22a7e499d2b20f53183`.
WASM usado para la prueba de navegador: SHA-256 `c7aa92e5d44bf2d008188057fe3f0e3155d4337049bf1f28f327f3997b6ca6ba`.

## Chromium y OPFS

Se ejecutó `studio/prueba-pestana.js` en Chromium con `APKC_I4_PERF=1` y una fixture
determinista de 100 clases. El primer intento no pudo arrancar la página porque el
servidor tomó un `go` incompatible; al fijar Go 1.24 el worker y OPFS arrancaron. En tres
pares de edición/limpio, los hashes de entradas APK coincidieron y el dexer reutilizó
203/205 `code_item` en los builds editados, con fallback de caché corrupta byte a byte
igual al limpio. Sin embargo, los builds reportaron `manifest unavailable or invalid` y
el campo de clases emitidas selectivamente quedó `null`, aun pasando las banderas de
experimento en una copia temporal del worker. Por eso esa corrida Chromium **no
verifica emisión selectiva ni sus tiempos**; la comparación selectiva verificada sigue
siendo el test nativo focal anterior. La secuencia de harness y sus métricas no se usa
como cierre de rendimiento de la ruta Java.

La ruta selectiva existe como experimento optativo y el fixture nativo prueba el
subconjunto literal descrito arriba. La corrida Chromium/OPFS no llegó a activarla: el
worker informó manifiesto ausente o inválido incluso al pasar ambas banderas en una
copia temporal del hospedador. Por ello no se afirma una medición de rendimiento ni una
cualificación del camino selectivo en navegador. La ruta predeterminada sigue con
compilación completa; para ampliar el subconjunto aún faltan pruebas de resolución
global y efectos sintéticos (`access$`, constructores, anónimas/anidadas, imports y
sobrecargas).

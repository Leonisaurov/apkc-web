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

WASM compilado antes de la corrección diagnóstica: SHA-256 `8679f15726cdfd8d4721c9541cf3394e08e478f03958c22a7e499d2b20f53183`.

## Chromium y OPFS

El primer build completo se ejecuta sin manifiesto previo y cae al compilador completo por
`open build/java-incremental-manifest.json: no such file or directory`; esa es la ruta de
arranque esperada. Ese mismo build escribe el manifiesto validado en OPFS. Las ediciones
siguientes lo leen y emiten selectivamente: no había un fallo de fsync, rename ni persistencia.
El servidor local sí necesita `GOROOT` explícito en este entorno porque el `go` de PATH no
acepta `go env`; sin él no sirve `wasm_exec.js` y la página no inicializa el hospedador.

El runner focal `tools/prueba-java-selective-opfs.mjs` crea una copia temporal del worker de
Studio, activa allí los dos flags experimentales y añade lectura de hashes al fixture ya
existente de Chromium/OPFS. No toca el submódulo Studio. Con un `APKC_I4_CLASSES=100`, el
fixture produce 104 clases poseídas. En tres ediciones de método literal, el emisor reportó
`1 de 104 salidas de clase emitidas`; el manifiesto de 104 clases persistió. Para cada par,
los hashes de todas las clases del manifiesto y todas las entradas APK (incluido DEX) fueron
iguales al build limpio. Una caché DEX corrompida avisó, cayó al camino completo y quedó
byte a byte igual al limpio.

Comando reproducido con Go 1.24, Chromium y el stub SDK 34 local generado desde AOSP:

```sh
APKC_WASM=/tmp/apkc-i4/apkc-selective-browser.wasm \
APK_EJEMPLO=/tmp/apkc-i4/project/build/app.apk \
KS_EJEMPLO=/tmp/apkc-i4/debug.keystore \
ANDROID_JAR=/tmp/apkc-i4/android-stub-min/android-stub-34.jar \
GOROOT=/tmp/go1.24.0/go APKC_I4_CLASSES=100 \
node tools/prueba-java-selective-opfs.mjs
```

WASM de la corrida: SHA-256 `c4762b42cc8f2480e6d329d7780dc6b5d83bf69fc8ac1f79700177784e92512b`.
Pares `edición/limpio` (ms), pared total: `8209.5/5017.8`, `8638.1/4333.0`,
`8315.7/7997.3`; mediana `8315.7/5017.8`. Etapa dex: `953/773`, `713/747`, `1003/1224`.
La emisión selectiva redujo trabajo del emisor, pero el tiempo total de edición fue mayor en
esta corrida; no se afirma una mejora de rendimiento web.

La ruta continúa optativa y limitada al AST literal descrito. El primer fallback por ausencia
de manifiesto y el fallback por caché DEX dañada están distinguidos en el log; cualquier
estado ausente, corrupto o incompatible sigue llevando al build completo.

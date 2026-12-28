# §642 — El generador API 34 recibe el grafo completo de fuentes fijadas

Fecha: 2026-12-28 UTC.

## Alcance y causa

Rama local `fix/androidjar-sdk-graph6-notice`, creada desde el checkpoint
`work/dots/final-20261224-compiler-sdk-source` en
`171d7965a584c5c33c93a9b14fa55c09d4b1a7be`. Ese checkpoint conserva el
generador de SDK graph6 y no se toma como una composición certificada.

El log del job `159206080004` del run `51515298030` confirma que las pruebas
del generador acabaron bien y que el paso de generación terminó con
`androidjar: open .../aosp/NOTICE-appsearch: no such file or directory`.
El workflow descargaba solo las entradas de framework, libcore y recursos,
pero API 34 también lee las firmas y atribuciones fijadas de Bluetooth,
AppSearch y Wi-Fi. La ausencia se deriva del propio código del generador y de
`tools/androidjar/aosp/34.sha256`.

## Corrección

`.github/workflows/android-jar.yml` obtiene las firmas y ficheros de
atribución faltantes desde Gitiles oficial bajo `refs/tags/android-14.0.0_r75`
y copia `NOTICE-bluetooth` y `NOTICE-appsearch` al artifact con los tres avisos
ya provisionados. No se quitan módulos, avisos ni comprobaciones. No se usan
JAR de la SDK de Google ni cambia ninguna petición del runtime web.

La misma revisión encontró que el paso `verificar` aún esperaba 4.873 clases,
el conteo de una medición anterior. Se actualizó la aserción a 5.124, que es
el número del JAR completo producido por este grafo; no se debilitó ni quitó
la comprobación.

## Verificación reproducible

Se descargaron al directorio temporal `/tmp/apkc-web-androidjar-graph6` las
entradas de API 34 siguiendo las mismas rutas de Gitiles del workflow. Desde
ese directorio:

```sh
sha256sum -c /workspace/apkc-web/tools/androidjar/aosp/34.sha256
```

Resultado: 16 de 16 entradas `OK`. La licencia Apache-2.0 descargada de
`https://www.apache.org/licenses/LICENSE-2.0.txt` coincide con el SHA-256
`cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30` fijado
también en el manifiesto de API 34.

Con Go 1.24.0 linux/amd64 (archivo oficial verificado contra SHA-256
`dea9ca38a0b852a74e81c26134671af7c0fbe65d81b0dc1c5bfe22cf7d4c8858`), se
ejecutó:

```sh
GOCACHE=/tmp/apkc-web-gocache GOTOOLCHAIN=local \
  /tmp/go1.24.0/go/bin/go -C tools/androidjar test ./...
```

Resultado: `apkc-web/androidjar` y `apkc-web/androidjar/signaturemeta` pasan;
`cmd/signaturemeta` no contiene tests.

Se ejecutaron las dos invocaciones `go run .` del paso «Generar el jar
completo y el mínimo» del workflow con esas mismas entradas y parámetros. El
generador produjo el completo (5.124 clases) y el mínimo (1.042 clases), ambos
con 3.758 recursos y 1.897 atributos; `unzip -t` terminó sin errores para los
dos JAR. SHA-256:

- `android-stub-34-full.jar`: `747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674`
- `android-stub-34-min.jar`: `5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`

Se comprobó que el directorio de salida contiene los cinco `NOTICE-*` y
`LICENSE`; los hashes de cada aviso coinciden con el manifiesto de entrada.
`git diff --check` pasó.

## Workflow oficial y límite pendiente

Se publicó únicamente `fix/androidjar-sdk-graph6-notice`. El workflow se
disparó por el cambio de `.github/workflows/android-jar.yml`; no requiere
secretos de producción ni publica un release o despliegue. El run
`52222808049`, sobre el commit de código `34a02ac6dc451d22d410c0f387270018559824fc`,
terminó `generar` con éxito. Los hashes reportados por el job coinciden con el
replay local:

- `android-stub-34-full.jar`: `747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674`
- `android-stub-34-min.jar`: `5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`
- Artifact `android-stub-34`, 5.968.590 bytes: SHA-256
  `e6f44708246c925cf4d7157d76561ec8d61e2f7de99fba01c4a308a583107880`

En `verificar`, la SDK de Google se instaló solo como oráculo. Compilar `apkc`,
crear y construir el proyecto de prueba, comparar `.class`, DEX y
`resources.arsc` usando el SDK, el JAR mínimo y el completo pasaron. El job
falló en `TestMarco` porque Go no pudo compilar tests ajenos a esta reparación:
`n5_virtualfs_test.go` requiere `filesystemVirtualDalvik.Readlink`,
`n8_classloader_test.go` requiere `maquinaDalvik.InvokeJNIClassLoaderMethod` y
`n9_assets_test.go` requiere `maquinaDalvik.ReadJNIAsset`; esos métodos no
existen en el checkout WIP fijado por el run. El paso de auditoría y firma
posterior quedó `skipped`. Este bloqueo de composición del compilador no se
corrigió dentro del arreglo acotado del workflow SDK, y no se declara verde el
job `verificar` completo.

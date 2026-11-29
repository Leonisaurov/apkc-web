## §461

**Fecha:** 2026-11-29. **Ámbito:** F0 del plan `.so` (modelo nativo aún en revisión). Sin gate, `e2e.sh`, publicación ni push.

### Qué se mide

El coste de hashear un `.so` grande con la forma exacta que usaría el modelo nativo:

```go
h := sha256.New()
io.Copy(h, bytes.NewReader(datos))
h.Sum(nil)
```

`datos` es un `[]byte` de **69.790.576 B** generado en memoria (el tamaño de un `.so` real del banco), relleno con `datos[i] = byte(i)` fuera del temporizador. El benchmark se llama `BenchmarkHashNativo`, lleva `b.ReportAllocs()` y `b.ResetTimer()` antes del bucle `for i := 0; i < b.N; i++`. Se añadió de forma temporal al fichero **existente** `studio/apkc-emulador/previewfirma_test.go` (no un `preview*.go` nuevo: la guarda de `tools/materializar-emulador.sh:34-38` exige 35 ficheros) y se materializó a `apkc/` con `sh tools/materializar-emulador.sh`. El cambio queda **sin commitear en el submódulo** para no tocar el pin `cb95f313…` ni el gitlink; el orquestador decide si se retira o se commitea.

### Comandos literales y salidas

Nativo (directorio `apkc/`):

```sh
tcr -c 3 -m 2G -- env GOTOOLCHAIN=local PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH go test -run '^$' -bench BenchmarkHashNativo -benchtime=3x -count=3 .
```

```
goos: linux
goarch: amd64
pkg: github.com/ajinasokan/apkc
cpu: AMD Ryzen 3 7335U with Radeon Graphics
BenchmarkHashNativo-8   	       3	  60127263 ns/op	     208 B/op	       3 allocs/op
BenchmarkHashNativo-8   	       3	  59774711 ns/op	     208 B/op	       3 allocs/op
BenchmarkHashNativo-8   	       3	  77121799 ns/op	     208 B/op	       3 allocs/op
PASS
ok  	github.com/ajinasokan/apkc	1.129s
```

Wasm — técnica del repo (`go test -exec=$GOROOT/lib/wasm/go_js_wasm_exec` con `env -i` para no exceder el límite de longitud de entorno, documentado en `AGENTS.md`). Se fijan `TMPDIR`/`GOTMPDIR` en disco por la regla 12:

```sh
tcr -c 3 -m 2G -- env GOTOOLCHAIN=local PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH TMPDIR=/home/leonisauro/.cache/apkc-web/gotmp GOTMPDIR=/home/leonisauro/.cache/apkc-web/gotmp GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec='env -i HOME=/home/leonisauro PATH=/usr/bin:/bin:/home/leonisauro/.local/share/pnpm/bin /home/leonisauro/sdk/go1.24.0/lib/wasm/go_js_wasm_exec' -run '^$' -bench BenchmarkHashNativo -benchtime=3x -count=3 .
```

```
goos: js
goarch: wasm
pkg: github.com/ajinasokan/apkc
BenchmarkHashNativo 	       3	 834112597 ns/op	     208 B/op	       3 allocs/op
BenchmarkHashNativo 	       3	 685500501 ns/op	     208 B/op	       3 allocs/op
BenchmarkHashNativo 	       3	 684856235 ns/op	     208 B/op	       3 allocs/op
PASS
ok  	github.com/ajinasokan/apkc	14.339s
```

Muestra ampliada del mismo comando con `-count=5` (para descartar el valor frío de abajo):

```
goos: js
goarch: wasm
pkg: github.com/ajinasokan/apkc
BenchmarkHashNativo 	       3	 786196565 ns/op	     208 B/op	       3 allocs/op
BenchmarkHashNativo 	       3	 687773867 ns/op	     208 B/op	       3 allocs/op
BenchmarkHashNativo 	       3	 684701867 ns/op	     208 B/op	       3 allocs/op
BenchmarkHashNativo 	       3	 683912363 ns/op	     208 B/op	       3 allocs/op
BenchmarkHashNativo 	       3	 687507797 ns/op	     208 B/op	       3 allocs/op
PASS
ok  	github.com/ajinasokan/apkc	21.472s
```

**Valor frío (reportado por honestidad, no usado como media).** La primera ejecución, con `-benchtime=1x -count=1`, dio `5055830784 ns/op` (5,06 s) con el mismo `208 B/op / 3 allocs/op` (`ok … 5.945s`). No se aisló la causa; hipótesis: coste de la primera ejecución del código de sha256 en wasm (JIT / crecimiento de memoria lineal). Las nueve muestras siguientes con `-benchtime=3x` se estabilizan en 0,684–0,834 s y la de `-count=5` en 0,684–0,786 s, así que el valor frío se trata como *outlier* de arranque, no como coste sostenido.

### Resultado y decisión

| Medio | ns/op (estable) | B/op | allocs/op |
| --- | --- | --- | --- |
| nativo (`linux/amd64`) | 59,8–77,1 M (0,060–0,077 s) | 208 | 3 |
| wasm (`js/wasm`, sostenido) | 683,9–834,1 M (0,684–0,834 s) | 208 | 3 |
| wasm, primera ejecución | 5.055,8 M (5,06 s, *outlier*) | 208 | 3 |

El perfil de asignaciones es idéntico en los dos medios (208 B/op, 3 allocs/op): el coste es cómputo puro de SHA-256, no basura.

**¿Caben dos ABI en 1 s en wasm? No.** Un solo `.so` de 69.790.576 B cuesta 0,684–0,834 s en wasm en régimen estable: dos ABI suman 1,37–1,67 s, por encima del presupuesto de 1 s. Y un solo ABI ya consume casi todo el segundo, sin margen; la primera ejecución puede llegar a 5,06 s. La vía para el modelo nativo es **no hashear `.so` grandes dentro de wasm** (o hacerlo fuera de la ruta crítica / una sola vez y reutilizar la huella). Decisión pendiente de que el orquestador acepte el plan; aquí solo se mide.

**Recuento vigente:** 431 entradas / 432 filas con cabecera. Sin gate, `e2e.sh`, publicación ni push.

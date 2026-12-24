# §568 — Importación Go/WASM del módulo base de un AAB

**Medido: 2026-12-04.** `apkc aab-apk -o salida.apk entrada.aab` convierte en Go el módulo base:
lee el manifest y `resources.pb` protobuf, los vuelve AXML/ARSC y copia DEX, assets, bibliotecas
nativas y ficheros raíz. El APK resultante no se firma y sirve para el preview. El importador rechaza
un AAB con cualquier módulo adicional antes de escribir la salida: incluir solo `base` ocultaría
clases, recursos o bibliotecas que la app necesita.

Los comandos `go run .` y `go test` se ejecutan desde `/workspace/apkc-web/apkc`; las pruebas
JavaScript se ejecutan desde `/workspace/apkc-web/studio`.

## AAB base de Studio y oráculo bundletool

Fixture generada por la compilación Go de Studio (`com.hola.apkcstudio/build/app.aab`): 5.932 bytes,
SHA-256 `8b4634ae2aa0e3c40f43da2e3173587e8c27de38b552a13a5ae2473c1c4765e0`.

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar build-apks \
  --bundle=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.aab \
  --output=/tmp/apkc-f2-aab-reference.apks --mode=universal --overwrite
unzip -p /tmp/apkc-f2-aab-reference.apks universal.apk > /tmp/apkc-f2-aab-reference.apk
go run . aab-apk -o /tmp/apkc-convertido-final.apk \
  /tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.aab
go run . preview --sin-ejecutar /tmp/apkc-convertido-final.apk > /tmp/apkc-aab-preview.json
go run . preview --sin-ejecutar /tmp/apkc-f2-aab-reference.apk > /tmp/apkc-f2-reference-preview.json
cmp /tmp/apkc-aab-preview.json /tmp/apkc-f2-reference-preview.json
```

`bundletool` 1.18.3 generó una APK universal de 4.586 bytes (SHA-256
`7b756b8e8274f8d1a919dd1d7f831a785c494eb0e7e14926161cb2bd3a9ebda0`). La salida de Go fue
4.076 bytes (SHA-256 `5fbe608d3f2f371e2f0b9a50a0cbe1ed4f7a5262115cf49a2911d46645755759`). Los bytes
del ZIP difieren, pero `cmp` confirma que `apkc preview --sin-ejecutar` produce el mismo JSON en
ambas APKs (SHA-256 `394b6ac6f21c68ed601a4cbface5cc2bbe7d2daf30aad30b48a11daa5196aed1`). El modelo
identifica `com.hola.apkcstudio`, actividad `.MainActivity` y `res/layout/main.xml`.

## Ejecución en Go/WASM y Studio

Build de producción:

```sh
cd /workspace/apkc-web/apkc
source /workspace/.cache/apkc-env/env.sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/apkc-aab-import-final.wasm .
```

→ 20.269.962 bytes, SHA-256
`48c0609e7d6367fc305d62c6a2515e5f06fa8eee3257c52a086ce80e33a3f6d2`. El hospedador simulado
monta el AAB, ejecuta la conversión dentro de ese WASM y exporta un APK cuyo SHA-256 coincide con
el de Go nativo; el preview Go/WASM da el mismo JSON de referencia.

```sh
node /workspace/apkc-web/shim/navegador-sim.js \
  --montar /tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.aab:/entrada.aab \
  --exportar /salida.apk:/tmp/apkc-aab-wasm-final.apk \
  /tmp/apkc-aab-import-final.wasm aab-apk -o /salida.apk /entrada.aab
```

Chromium ejecutó esta misma fixture en el flujo del selector:

```sh
CHROME_BIN=/usr/bin/chromium STUDIO_TEST_TMP=/tmp/apkc-studio-browser \
  APKC_WASM=/tmp/apkc-aab-import-final.wasm \
  AAB_IMPORT_FIXTURE=/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.aab \
  node prueba-navegador.js
```

Resultado: `navegador: todo en orden`. El flujo del selector llama
`abrirAABSoltado`, convierte con el comando Go/WASM y abre `/previa-soltada/apk-soltado.apk`.
La salida del navegador registra paquete `com.hola.apkcstudio`, actividad `.MainActivity` y layout
`res/layout/main.xml`. `node --check previa-panel.js`, `node --check prueba-navegador.js` y
`node prueba.js` terminan correctamente (`prueba: todo en orden`).

## AAB externos multi-módulo

Los dos fixtures públicos de bundletool 1.18.3 pasan `validate`; el importador Go hace rechazo
explícito y conserva el nombre de cada módulo:

- `watch-face-from-tool.aab`, SHA-256 `6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`: rechaza `runtime`.
- `install-time-permanent-modules.aab`, SHA-256
  `83d7d10b6036da2f94ad34483a5c3d5a32891b08e4fd1a658165c55258bdaff2`: rechaza `assets`,
  `initialInstall` y `java`.

Reproducción del rechazo del bundle Watch y validación de ambos AAB externos:

```sh
source /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar validate \
  --bundle=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab
go run . aab-apk -o /tmp/watch-face-reject.apk \
  /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar validate \
  --bundle=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab
go run . aab-apk -o /tmp/install-time-reject.apk \
  /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab
```

El segundo comando termina con código 1 y `el AAB contiene módulos adicionales (runtime); la
conversión Go actual solo empaqueta base y no los omite`. También se validó el fixture
`install-time-permanent-modules.aab`; su rechazo nombra `assets, initialInstall, java`. Ninguna
salida APK parcial sustituye el archivo solicitado.

## Pruebas y frontera

- Pruebas focales desde `/workspace/apkc-web/apkc`: `go test ./... -run 'TestAABGoSeConvierteEnAPKConElMismoModelo|TestAABImportador|TestLectorProtobuf' -count=1` → pasan (`apkc` 0.025 s; `nativearm64` sin tests coincidentes).
- Suite amplia desde `/workspace/apkc-web/apkc`: `go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...` → `apkc` 121.228 s y `nativearm64` 0.096 s. Se excluyen seis pruebas por falta de `android-stub-34-full.jar`, `APK_FDROID` o `preview-post.json`.
- Coste en esta máquina y para este AAB de 5.932 bytes: cinco conversiones nativas tomaron 6.40, 3.99, 5.49, 3.25 y 8.89 ms, máximo RSS del proceso 8.772 KiB. Una conversión del proceso Node/WASM tomó 274.83 ms de pared y máximo RSS 88.564 KiB. Incluye el arranque del proceso Node, y no se extrapola a bundles grandes ni a memoria de un navegador móvil.

El muestreo se hizo con Python 3 `time.perf_counter()` y `resource.getrusage(RUSAGE_CHILDREN).ru_maxrss`, cinco procesos Go y un proceso Node. El comando fue:

```sh
cd /workspace/apkc-web/apkc
source /workspace/.cache/apkc-env/env.sh
go build -trimpath -o /tmp/apkc-aab-cli .
python3 - <<'PY'
import resource, subprocess, time
cmd = ['/tmp/apkc-aab-cli', 'aab-apk', '-o', '/tmp/apkc-aab-bench.apk', '/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.aab']
times = []
for _ in range(5):
    start = time.perf_counter()
    p = subprocess.run(cmd, capture_output=True, text=True)
    times.append((time.perf_counter() - start) * 1000)
    if p.returncode:
        raise SystemExit(p.stderr + p.stdout)
print('native ms:', ', '.join(f'{x:.2f}' for x in times))
print('native child max RSS KiB:', resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)
PY
python3 - <<'PY'
import resource, subprocess, time
cmd = ['node', '/workspace/apkc-web/shim/navegador-sim.js', '--montar', '/tmp/apkc-onboarding/tmp/studio-e2e-java/com.hola.apkcstudio/build/app.aab:/entrada.aab', '--exportar', '/salida.apk:/tmp/apkc-aab-wasm-bench.apk', '/tmp/apkc-aab-import-final.wasm', 'aab-apk', '-o', '/salida.apk', '/entrada.aab']
start = time.perf_counter()
p = subprocess.run(cmd, capture_output=True, text=True)
print('WASM wall ms:', round((time.perf_counter() - start) * 1000, 2))
print('WASM child max RSS KiB:', resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)
if p.returncode:
    raise SystemExit(p.stderr + p.stdout)
PY
```
- El importador impone 512 MiB por entrada, 1 GiB descomprimido en total y 100.000 entradas. El navegador limita la entrada a 512 MiB.

Studio quedó en `0d7a003ab836d3b6a363b55f6d22cda3bf85a1df`; el pin del emulador Go bajo
`studio/apkc-emulador` se mantiene en `5a7622ba57fad2de3c9ab722055b90fc9473a5b0`.

El corte actual solo admite un módulo base, un paquete de recursos y el subconjunto de configuraciones
y tipos protobuf soportado por el conversor. No selecciona ni fusiona splits de ABI, densidad o
idioma; no incorpora features install-time/on-demand. La salida está sin firmar y no se instala bajo
ART. Copiar una `.so` al APK solo conserva el fichero: no prueba su carga ni su ejecución desde este
flujo AAB. F2.2 sigue abierto.

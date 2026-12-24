# §569 — Metadata de entrega de módulos AAB en Go/WASM

**Medido: 2026-12-04.** El importador lee el manifest protobuf de cada módulo adicional antes de
rechazar su contenido. Informa si es `feature` o `asset pack`, su modalidad (`install-time`,
condicional, `on-demand` o `fast-follow`), los nombres y valores de sus condiciones, `fusing` y los
nombres declarados por `uses-split`. No extrae el DEX, los recursos, los assets ni las bibliotecas de
esos módulos. La lectura queda acotada a 8 MiB por manifest y 64 MiB sumados.

## Oráculo bundletool y fixtures

Se usaron los dos AAB públicos validados por bundletool 1.18.3 en §568:

- `watch-face-from-tool.aab`, SHA-256 `6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`.
  Su manifest de `runtime` mide 15.643 bytes y declara `install-time`, `max-sdk` con valor `32` y
  `fusing include=false`.
- `install-time-permanent-modules.aab`, SHA-256
  `83d7d10b6036da2f94ad34483a5c3d5a32891b08e4fd1a658165c55258bdaff2`.
  Declara `assets` como asset pack on-demand, `initialInstall` como feature install-time y `java`
  como feature on-demand; los tres declaran `fusing include=true`.

Comprobación con el manifest de distribución decodificado por bundletool:

```sh
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar dump manifest \
  --bundle=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  --module=runtime | rg 'dist:module|dist:delivery|dist:install-time|dist:max-sdk|dist:fusing|dist:include'
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar dump manifest \
  --bundle=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab \
  --module=assets | rg 'dist:module|dist:delivery|dist:on-demand|dist:fusing|dist:include'
unzip -Z1 /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  | rg 'module\.pb' || true
```

No hay `module.pb` en el AAB Watch: el nombre se toma del prefijo ZIP (`runtime`) y la entrega del
manifest `dist:module`. El AAB de módulos permanentes contiene los manifests `assets`,
`initialInstall` y `java`; sus tamaños son 1.683, 2.084 y 2.076 bytes.

## Rechazo Go/WASM con la metadata observada

Build de producción: `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o
/tmp/apkc-aab-modules-final.wasm .` desde `apkc/` → 20.312.894 bytes, SHA-256
`a8f4f0b58241021dc858c5df523666b24f5020af0dc63c02912803c319aa1357`.

El hospedador simulado cargó ambos AAB reales en ese WASM. Los dos comandos devuelven código `1` y
no generan la salida APK, pero el motivo ya conserva lo leído desde cada manifest:

```sh
node /workspace/apkc-web/shim/navegador-sim.js \
  --montar /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab:/entrada.aab \
  /tmp/apkc-aab-modules-final.wasm aab-apk -o /salida.apk /entrada.aab \
  > /tmp/watch-wasm-info.txt 2>&1
watch_rc=$?
node /workspace/apkc-web/shim/navegador-sim.js \
  --montar /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab:/entrada.aab \
  /tmp/apkc-aab-modules-final.wasm aab-apk -o /salida.apk /entrada.aab \
  > /tmp/install-wasm-info.txt 2>&1
install_rc=$?
rg 'metadatos:|exit status' /tmp/watch-wasm-info.txt /tmp/install-wasm-info.txt
test "$watch_rc" -eq 1 && test "$install_rc" -eq 1
```

Salida relevante de Go/WASM:

```text
runtime: feature; install-time condicional; condiciones: max-sdk=32; fusing excluido
assets: asset pack; on-demand; fusing incluido
initialInstall: feature; install-time; fusing incluido
java: feature; on-demand; fusing incluido
```

El conversor no confunde la descripción con soporte: las cuatro unidades siguen rechazadas antes
de escribir `salida.apk`.

## Pruebas del árbol

- Las pruebas de `apkc/aab_import_test.go` cubren manifiesto condicional y su valor, dependencias,
  `fusing`, asset pack on-demand, fast-follow, sintaxis de entrega duplicada y límite de profundidad.
- Suite amplia repetida el 2026-12-04: `go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...` → `apkc` 117.439 s y `nativearm64` 0.108 s. Las seis exclusiones requieren `android-stub-34-full.jar`, `APK_FDROID` o `preview-post.json` ausentes.
- Chromium con el mismo WASM, AAB base-only y `AAB_IMPORT_FIXTURE` que en §568 → `navegador: todo en orden`; el selector abre `com.hola.apkcstudio/.MainActivity`, layout `res/layout/main.xml`. `node prueba.js` también pasa.

El análisis de manifiestos no representa la evaluación de condiciones para un perfil Android ni
instala módulos dynamic feature. La siguiente pieza es una selección por perfil y dependencias, y
una representación del DEX/recursos seleccionados dentro del intérprete. F2.2 sigue abierto.

# §570 — plan Go/WASM de selección de módulos AAB

**Medido: 2026-12-04.** `apkc aab-plan --sdk N [--incluir modulo,...] app.aab` escanea nombres y
manifests sin extraer contenido y emite un JSON versionado. Incluye siempre `base`; evalúa
`min-sdk`/`max-sdk` para módulos install-time; deja on-demand y asset packs `fast-follow` fuera salvo
solicitud explícita; cierra transitivamente `uses-split` y rechaza dependencias ausentes, ciclos y solicitudes
que el perfil no puede satisfacer. El JSON conserva `fusing`; una condición de hardware, país u otra
que aún no se evalúa queda sin seleccionar con su razón. El plan no fusiona DEX, recursos, assets,
bibliotecas ni manifiestos.

## Oráculo de bundletool: Watch, SDK 32 y 33

Fixture pública de bundletool 1.18.3, SHA-256
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`; `runtime` declara
`install-time` y `max-sdk=32` (§569). Se generaron paquetes por perfil y se extrajeron los APKs
que bundletool considera aplicables:

```sh
cat > /tmp/device-sdk32.json <<'EOF'
{"supportedAbis":["arm64-v8a"],"supportedLocales":["en"],"screenDensity":160,"sdkVersion":32}
EOF
cat > /tmp/device-sdk33.json <<'EOF'
{"supportedAbis":["arm64-v8a"],"supportedLocales":["en"],"screenDensity":160,"sdkVersion":33}
EOF
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar build-apks \
  --bundle=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  --output=/tmp/watch-sdk32.apks --device-spec=/tmp/device-sdk32.json --overwrite
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar extract-apks \
  --apks=/tmp/watch-sdk32.apks --output-dir=/tmp/watch-sdk32-extracted \
  --device-spec=/tmp/device-sdk32.json
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar build-apks \
  --bundle=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  --output=/tmp/watch-sdk33.apks --device-spec=/tmp/device-sdk33.json --overwrite
java -jar /tmp/apkc-onboarding/bundletool-all-1.18.3.jar extract-apks \
  --apks=/tmp/watch-sdk33.apks --output-dir=/tmp/watch-sdk33-extracted \
  --device-spec=/tmp/device-sdk33.json
find /tmp/watch-sdk32-extracted -type f -printf '%f\n' | sort
find /tmp/watch-sdk33-extracted -type f -printf '%f\n' | sort
```

`extract-apks` returned `base-master.apk`, `base-mdpi.apk` and the four `runtime-*` splits at SDK
32. At SDK 33 it returned only `base-master.apk` and `base-mdpi.apk`. (The first `build-apks`
archives contain targeting alternatives for both profiles; inspecting their ZIP members alone does
not show which set is selected.)

The native Go CLI produced:

```sh
go build -trimpath -o /tmp/apkc-aab-plan .
/tmp/apkc-aab-plan aab-plan --sdk 32 /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab
/tmp/apkc-aab-plan aab-plan --sdk 33 /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab
```

SDK 32 selected `["base","runtime"]`; SDK 33 selected `["base"]` with reason `SDK 33 mayor que
max-sdk=32`. The output is version 1 JSON and contains the condition and reason per module.

## Dependencies and explicit delivery

On `install-time-permanent-modules.aab` (SHA-256
`83d7d10b6036da2f94ad34483a5c3d5a32891b08e4fd1a658165c55258bdaff2`), `--sdk 35` selects `base` and
`initialInstall`, and leaves `assets` and `java` out as on-demand. Adding `--incluir java` selects
`java`; its dependencies are closed if present. The JSON lists each module's delivery, `fusing`,
dependency names, selection state and reason. Synthetic tests also cover the inclusive `min-sdk`
boundary, restrict `fast-follow` to asset packs, and reject missing dependencies, cycles,
incompatible conditional dependencies, invalid profile SDK and unsupported device conditions.

## Go/WASM and tests

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' \
  -o /tmp/apkc-aab-plan.wasm .
node /workspace/apkc-web/shim/navegador-sim.js --montar /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab:/watch.aab \
  /tmp/apkc-aab-plan.wasm aab-plan --sdk 32 /watch.aab
node /workspace/apkc-web/shim/navegador-sim.js --montar /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab:/watch.aab \
  /tmp/apkc-aab-plan.wasm aab-plan --sdk 33 /watch.aab
node /workspace/apkc-web/shim/navegador-sim.js --montar /tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/install-time-permanent-modules.aab:/modules.aab \
  /tmp/apkc-aab-plan.wasm aab-plan --sdk 35 --incluir java /modules.aab
```

The WASM returned the same three selected-module sets as native Go in 37–51 ms per command. The
Chromium AAB base-only → preview flow also passes with the same WASM (`navegador: todo en orden`).
Build: 20.368.475 bytes, SHA-256
`d01ea799cac5a9ce158db6dccaf5449ee4b0e3bfcf1362805968a1997bd683ae`.

Focal tests: `go test -count=1 -run '^TestAAB' .` passes after the final JSON field was added. Broad suite:
`go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...` → `apkc` 121.827 s and `nativearm64` 0.163 s. Six external-fixture exclusions remain: `android-stub-34-full.jar`, `APK_FDROID` and `preview-post.json` are absent.

This adds a Go/WASM planning contract, not a Studio selector or a module installer. F2.2 still must
merge selected manifests, resource tables, DEX, assets and native libraries before conversion can
claim to represent a multi-module bundle.

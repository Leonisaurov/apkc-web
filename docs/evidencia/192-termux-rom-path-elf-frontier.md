# §591 — Termux ejecuta postinst Go y resuelve el primer ELF ARM64 del PATH

Fecha: 2026-12-04. APK oficial Termux 0.118.3 ARM64, SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`.

El guest Go ahora busca comandos en `PATH` usando solo `Stat` de la ROM. El límite es 4.096 bytes y
32 directorios. La prueba sintética verifica que `PATH=/system/bin:/vendor/bin` no salga de la ROM
privada y que un PATH sobredimensionado aborte con 124. Un archivo ELF reconocido no entra al
dispatcher de DSO ni a un proceso del host: termina con 126 y sin stdout de éxito.

La prueba de integración carga el DEX y la DSO `libtermux-bootstrap.so` reales desde la APK; `getZip`
produce 29.388.903 bytes y 3.490 entradas. El AST Go acepta los 17.225 bytes del script real
(`termux-bootstrap-second-stage.sh`, 230 sentencias y 1.540 nodos). El proceso usa UID invitado
10000; ejecuta `id -u`, el lock `ln -s`, la tubería de versión `dpkg --version | head -n 1 | sed -E`,
el glob ROM, `chmod u+x`, `cd /` sintético y el `nano.postinst` real como hijo Go.

`nano.postinst` mide 338 bytes, SHA-256
`43d8fc7d41a65081057c8daa9445109eb30390c73fa554a6f6419ade0f127c76`, con shebang
`/data/data/com.termux/files/usr/bin/sh`. Su siguiente comando se resuelve en
`/data/data/com.termux/files/usr/bin/update-alternatives`: ELF AArch64, modo `0700`, 42.480 bytes,
SHA-256 `48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`, intérprete ELF
`/system/bin/linker64`. El guest lo rechaza explícitamente como `guest ELF execution is not
implemented`, status 126. Termux elimina `usr` y `usr-staging`; no queda instalado ni se afirma
arranque de terminal.

Desde `apkc/`, con `source /workspace/.cache/apkc-env/env.sh`, los dos tests de APK/DSO pasan en Go
nativo (`4.189 s`) y WASM/Node (`14.159 s`); los focales de shell pasan (`0.072 s`). `bash -n` del
script oficial, `go mod tidy -diff` y `git diff --check` terminan sin diferencias. El build
optimizado GOOS=js/GOARCH=wasm mide 22.336.117 bytes, SHA-256
`4216d0306dea6152efec57bdb46e355ce49b40d718678f7e97e2d0dfbd462c22`; `gzip -n -9` mide 5.462.742
bytes, SHA-256 `3a104a5c21f5a5b034efdc4bcaa6d262947e12e40e994b1d16f916f06989efa2`.

```sh
cd /workspace/.cache/apkc-web/worktrees/termux-integration/apkc
source /workspace/.cache/apkc-env/env.sh
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk go test . -run 'TestTermuxAPKIniciaYEnlazaSuServicio|TestTermuxBootstrapDSOExportaSuZIPPorJNI' -count=1 -v
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" . -run 'TestTermuxAPKIniciaYEnlazaSuServicio|TestTermuxBootstrapDSOExportaSuZIPPorJNI' -count=1 -v
go test ./nativearm64 -run 'TestVirtualBash(For|Chmod|CD|ExecutesOnlyExecutableGuestSHChildren|GuestShellScriptExecutionStopsAtDepthLimit|GuestShellChildRejectsOversizedSource|PATHFindsROMELF|LN|TestDirectory|DpkgVersionPipeline|PipelineEnforcesStageLimit)|TestVirtualSubprocessValidation' -count=1
bash -n /workspace/.cache/apkc-web/bootstrap-audit/termux-bootstrap-second-stage.sh
go mod tidy -diff
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o /workspace/.cache/apkc-web/termux-path.wasm .
gzip -n -9 -c /workspace/.cache/apkc-web/termux-path.wasm > /workspace/.cache/apkc-web/termux-path.wasm.gz
git diff --check
```

La integración Studio se prueba con `node prueba.js`, `node prueba-fs-fragmento.js`, ambos
`node --check` y Chromium con APK nativa AndroidX y AAB Watch: **95 comprobaciones, 0 fallos**;
388 peticiones del origen y cero WebSockets. Chromium confirma OPFS aislado, conversión/importación
del AAB Watch a APK monolítica de 5.430.535 bytes (SHA-256
`939157f2c75736e1cd3c8dc60443aeb7af5280699759c579b19a667e419c8504`), guardado y reapertura desde
el launcher, y la DSO AndroidX devuelve `2`/`1.6`. Esta prueba de Chromium no ejecuta el bootstrap
Termux; el bootstrap real pasa en el hospedador Go/WASM bajo Node. No se ejecuta el ELF
`update-alternatives`, ni se instala Termux, ni se prueba ART/Bionic general.

```sh
cd /workspace/.cache/apkc-web/worktrees/studio-notice
node prueba.js
node prueba-fs-fragmento.js
node --check fs-fragmento.js
node --check prueba-fs-fragmento.js
source /workspace/.cache/apkc-env/env.sh
keytool -genkeypair -alias androiddebugkey -keyalg RSA -keysize 2048 -validity 10000 -keystore /workspace/.cache/apkc-web/termux-test-keystore.jks -storetype JKS -storepass android -keypass android -dname 'CN=Android Debug,O=Android,C=US' -noprompt
CHROME_BIN=/usr/bin/chromium APKC_WASM=/workspace/.cache/apkc-web/termux-path.wasm APK_EJEMPLO=/workspace/.cache/apkc-web/fixtures/studio/traducido.apk KS_EJEMPLO=/workspace/.cache/apkc-web/termux-test-keystore.jks APK_FIXTURE_NATIVE=/workspace/.cache/apkc-web/fixtures/androidx-path/native-jni.apk AAB_PREVIEW_EJEMPLO=/workspace/.cache/apkc-web/fixtures/watch-face/watch-face-from-tool.aab node prueba-pestana.js
```


# §589 — Termux alcanza la segunda etapa del bootstrap con filesystem invitado Go

La ruta normal de la APK oficial ARM64 v0.118.3 ya supera la inicialización de
`HiddenApiBypass`: su `<clinit>` termina con los metadatos invitados de `Unsafe`, el servicio real
se enlaza y `TermuxActivity.onServiceConnected` recibe el binder DEX. `ProgressDialog.show()` ahora
crea un objeto que `dismiss()` cierra; `ArrayList.toArray(String[])` conserva el tipo del arreglo
solicitado, por lo que `Runtime.exec` recibe `String[]` y arranca el ejecutor de proceso Go.

El proceso abre el script de segunda etapa desde la ROM privada mediante su shebang
`#!/data/data/com.termux/files/usr/bin/bash`. `filesystemVirtualDalvik` lee únicamente nodos de la
ROM y resuelve enlaces invitados; no cae al filesystem del host. El parser Go reconoce que todavía
no implementa redirecciones Bash y devuelve salida 2 con
`bash: shell operator '>' is not implemented` al encontrar `2>&1` en `id -u 2>&1`. Termux termina la
instalación fallida y limpia `usr` y `usr-staging`; no queda un prefijo instalado y no se declara
Termux funcional.

La misma APK y su `libtermux-bootstrap.so` ARM64 se cargan en el guest Go. Su export JNI real
`getZip` devuelve un ZIP válido de **29.388.903 bytes y 3.490 entradas**. La prueba de Activity
verifica el servicio, la llamada de la segunda etapa por ruta invitada, el error exacto del parser y
la limpieza posterior.

Pruebas focales nativas: `apkc` **PASS**; las pruebas WASM ejecutadas por Node: `apkc` **PASS**
(15,497 s) y `nativearm64` **PASS** (0,107 s). La suite nativa restante pasó en `apkc` 41,672 s y
`nativearm64` 0,148 s al excluir 111 pruebas cuyo oráculo no existe en este entorno: JDK 17 (`javac`)
y `android-stub-34-full.jar`. La suite sin filtro no queda verde ni se presenta como tal. Build de
producción Go/WASM: **21.460.503 bytes**, gzip **5.354.553 bytes**, SHA-256
`98f1249322faf584b17b2e96a958266d50f879f03bd2137808e613c7ff41c98e`. No se ejecutaron Chromium ni
ART.

Comandos focales reproducibles desde la raíz:

```sh
ANDROID_HOME=/workspace/.android-sdk \
PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace \
APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  tools/entorno.sh -- sh -c 'cd /workspace/apkc-web/apkc && go test . -run "^(TestTermuxAPKIniciaYEnlazaSuServicio|TestTermuxBootstrapDSOExportaSuZIPPorJNI)$" -count=1 -v'

ANDROID_HOME=/workspace/.android-sdk \
PREFIX=/workspace/.cache/apkc-web/runtime HOME_APKC_WEB=/workspace \
APKC_GOROOT=/workspace/.toolchains/go1.24.0 \
APKC_TERMUX_APK_FIXTURE=/workspace/.cache/apkc-web/fixtures/termux-0.118.3-arm64/termux-app_v0.118.3_arm64.apk \
  tools/entorno.sh -- sh -c 'cd /workspace/apkc-web/apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec . -run "^(TestFilesystemVirtualDalvikResuelveEnlacesSoloEnLaROM|TestListToArrayPreservaTipoDelArregloSolicitado|TestProgressDialogShowEntregaUnDialogCerrable|TestServicioDeclaradoEjecutaCicloStartBindYCallback|TestInertesSinCargaNativaNiRedEnElCodigo|TestTermuxAPKIniciaYEnlazaSuServicio|TestTermuxBootstrapDSOExportaSuZIPPorJNI)$" -count=1 && GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec=/workspace/.toolchains/go1.24.0/lib/wasm/go_js_wasm_exec ./nativearm64 -run "^(TestVirtualSubprocessExecutionRetainsBoundedGuestDiagnostics|TestRunVirtualProcessDispatchesGuestScriptShebangInGo|TestRunVirtualProcessGetpropUsesAndroidGuestProfile)$" -count=1'
```

El siguiente hito es un parser de shell basado en AST Go y tuberías virtuales Go. El paquete
`mvdan.cc/sh/v3/interp` evaluado usa `os.Pipe` para tuberías/sustituciones, que no funciona en el
hospedador WASM de este proyecto; no se añadió como dependencia ni se habilitó el fallback al host.
Después hay que completar operaciones de filesystem invitado, comandos reales del bootstrap y
ejecución de binarios ARM64 antes de que pueda quedar instalado Termux.

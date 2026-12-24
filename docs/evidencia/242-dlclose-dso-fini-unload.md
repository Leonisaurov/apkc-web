# §641 — dlclose libera grafos DSO y ejecuta finalizadores

**Medición:** 2026-12-07. Go 1.24.0; Linux x86_64, Go nativo y Go/WASM bajo Node.

## Comportamiento medido

El guest conserva metadatos de DT_FINI y DT_FINI_ARRAY al cargar una imagen. Cada handle de
dlopen/RTLD_NOLOAD retiene el grafo de dependencias completo; cerrar un handle reduce esa
cuenta, y el último cierre ejecuta DT_FINI_ARRAY en orden inverso y después DT_FINI. Los
objetos dinámicos que llegan a cero se retiran del mapa, de RTLD_DEFAULT, de la tabla de
símbolos y del presupuesto de imágenes. Las bibliotecas del sistema, el grafo abierto por
System.loadLibrary y los objetos RTLD_NODELETE permanecen fijados. Un cierre duplicado falla
con -1 y dlerror; RTLD_NODELETE omite finalizadores y conserva el mapeo.

Las fixtures nativearm64 verifican refs repetidas, referencias obtenidas por RTLD_NOLOAD, la
retención del grafo de dependencias, descarga solo tras el último dlclose, la retirada de
símbolos globales, DT_FINI_ARRAY/DT_FINI, el pin de JNI, RTLD_NODELETE y handles inválidos.
La DSO fixture escribe marcadores en memoria invitada para comprobar el orden de los finalizadores.

La APK DEX/JNI de §§638-640 vuelve a ejecutar los cuatro wrappers Bionic reales de libdl.so API
26: abre el plugin, resuelve plugin_answer, consume dlerror y cierra el handle. La traza ahora
confirma que el plugin se descargó al cerrar; las ranuras JUMP_SLOT siguen apuntando a las
exportaciones de Bionic. El consumidor, el plugin y el DEX son fixtures, y __loader_dlclose sigue
conectado al runtime Go.

## Comprobaciones

Desde apkc/:

- go test -count=1 ./nativearm64 → PASS, 0,128 s.
- GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" -count=1 ./nativearm64 → PASS, 0,615 s.
- go test -count=1 -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando)$' ./... → PASS, 101,895 s; se excluyeron las tres pruebas que necesitan android-stub-34-full.jar, ausente en este entorno.
- go vet . ./nativearm64 → PASS.
- TestDexNativeJNIExecutesRealBionicLibdlWrappersFromSystemProfile pasa en Go nativo (0,022 s) y WASM/Node (3,958 s). Sus variables reproducibles están en §640.
- Build de producción GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /workspace/.cache/apkc-web/apkc-dlclose-step641.wasm .: 24.094.497 bytes, SHA-256 ccb172f547110b0d8067083c13c8bddcf6b7229f25c38177e984e86376eb526c.

## Límites

La vida útil y los finalizadores se prueban con ELF fixtures; la APK que ejecuta las funciones Bionic
no demuestra DT_FINI de una biblioteca Android externa. Las bibliotecas de System.loadLibrary
continúan fijadas para la vida del guest, y RTLD_NODELETE también impide descarga. El perfil
Bionic medido es API 26/arm64; ld-android.so/linker64 y sus namespaces no se ejecutan. No se
midieron Chromium, una APK de terceros que use ciclos de carga/cierre, TLS de DSO descargables,
concurrencia del linker, otras ABI ni cierre seguro mientras un hilo ejecuta código de la DSO.
fchownat (syscall 54), el siguiente corte observable al escribir una segunda línea de Bash en la
PTY de Termux, sigue pendiente.

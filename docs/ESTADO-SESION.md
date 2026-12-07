# ESTADO-SESION — traspaso para una sesión limpia (2026-12-07)

Este fichero resume el estado publicado para continuar en otro chat. La evidencia reproducible está
en docs/evidencia.md y docs/evidencia/242-dlclose-dso-fini-unload.md; el plan activo está en
docs/plan-emulador-integral.md, y la matriz parcial en docs/matriz-compatibilidad-emulador.md.
No se afirma compatibilidad universal ni fidelidad total.

## Actualización al 2026-12-07

### Avance actual: §641 — ciclo de vida de dlclose en el guest Go

El loader Go conserva DT_FINI y DT_FINI_ARRAY, cuenta referencias de cada grafo cargado por dlopen
y RTLD_NOLOAD, ejecuta los finalizadores al último cierre y retira las DSO dinámicas de memoria y
del ámbito global. RTLD_NODELETE, las bibliotecas de sistema y el grafo cargado desde JNI permanecen
fijados. Un cierre duplicado devuelve error. Hay fixtures ARM64 que comprueban dependencias,
refcounts, orden inverso de DT_FINI_ARRAY, DT_FINI y visibilidad de símbolos.

La APK fixture DEX/JNI de la cadena Bionic API 26 vuelve a pasar en Go nativo y WASM/Node: ejecuta
los wrappers reales dlopen/dlsym/dlerror/dlclose de libdl.so y confirma que el plugin ya no está
mapeado tras el cierre final. La suite nativearm64 pasa en nativo y WASM/Node, go vet pasa, y la
suite Go amplia pasa con tres exclusiones por android-stub-34-full.jar ausente. El build de
producción Go/WASM mide 24.094.497 bytes, SHA-256
ccb172f547110b0d8067083c13c8bddcf6b7229f25c38177e984e86376eb526c. Comandos, límites y detalle:
[§641](evidencia/242-dlclose-dso-fini-unload.md).

### Estado Git publicado

Se publicaron los repositorios anidados en la rama codex/emulador-audit:

- apkc-emulador: b3456a93d93017c60fc581d5456fe18ab90e57a6 — la prueba de integración comprueba que
  dlclose del wrapper Bionic descarga el plugin.
- apkc-studio: 7333393a6403f2f892d7e98b2c530a37aef1ddbe — gitlink actualizado al commit anterior.
- El repo raíz es Leonisaurov/apkc-web, rama codex/termux-final; contiene el loader Go, fixtures,
  documentación y evidencia de este hito.

## Qué falta para continuar

El siguiente bloqueo comprobable es fchownat (syscall 54): la segunda línea Bash enviada por la PTY
de Termux llega a esa syscall y se detiene. Reproducir el mismo input, capturar los argumentos
invitados y el resultado esperado, implementar la semántica mínima correcta sobre la ROM/VFS y
añadir tests nativos/WASM más la regresión de la APK Termux. No responder a la syscall con éxito
artificial si la ruta, flags o permisos no son válidos.

Después de esa falla:

1. Completar linker/libdl por contratos observables: imports __loader_* restantes, búsqueda fallida
   de dlsym, texto de dlerror, namespaces y símbolos versionados; validar la descarga segura frente
   a hilos activos y el TLS de DSO descargables.
2. Ampliar perfiles Bionic, Android API y ABI y ejecutar más DSO de apps reales. Solo están medidos
   API 26/arm64 y varios fixtures; el linker64 real no se ejecuta.
3. Continuar el terminal: termios, señales y grupos de procesos, parser VT/ANSI, edición de línea,
   manejo de procesos concurrentes y syscall/file mapping según lo que pida Termux.
4. AAB externo: cerrar módulos dinámicos, asset packs y condiciones de dispositivo; convertir a APK
   no equivale a instalarlo o ejecutarlo bajo ART.
5. Kotlin/Compose, apps F-Droid/ApkShare/file explorer y Godot/juegos necesitan fixtures fijadas,
   recorridos repetibles, diagnósticos y comparación con un Android real. La compilación general
   Kotlin/Compose y la ejecución general de Godot siguen abiertas.

El motor, las APIs modeladas, DEX, JNI, ELF y CPU invitada deben seguir en Go y correr como WASM en
el navegador. JavaScript se limita a la UI y al puente con APIs del navegador. El objetivo de
compatibilidad amplia sigue abierto: el preview es un intérprete parcial, no ART, y una pantalla
inicial no demuestra fidelidad de navegación, persistencia ni ejecución nativa.

Comandos base para el siguiente turno: desde apkc/, go test -count=1 ./nativearm64; para WASM,
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test con go_js_wasm_exec; suite amplia con las tres
exclusiones descritas en §641; y go vet . ./nativearm64. La integración JNI necesita el perfil
Bionic/API 26 cuyas variables se documentan en §§638-640.

### Contexto previo: §609 — Termux real carga su DSO en Chromium Go/WASM

El linker dinámico recibe `AndroidGuestSystemProfile` por API/ABI y carga sus bibliotecas desde
memoria separada de la ROM de la app. La prueba real de Termux deja una libc falsa en el RUNPATH de
la app y confirma que el perfil API 26 la ignora. El mismo perfil viaja por el método JNI real
`createSubprocess`: la PTY ejecuta el PIE `update-alternatives`, guarda estado/log/enlace en la ROM
privada, y `waitFor` recibe 7. Se confirma que `<usr>/lib/libc.so` no está en esa ROM. Go nativo y
WASM/Node pasan; el bootstrap sin perfil conserva su fallback Go.

Studio importa un ZIP seleccionado por el usuario a OPFS y lo entrega al preview clásico y a la
sesión Go/WASM. En Chromium, la APK Termux 0.118.3 ARM64 abre
`com.termux.app.TermuxActivity` con API 26 y carga `libtermux-bootstrap.so` (29.392.992 bytes) por
`System.loadLibrary`. La corrida completa de `prueba-pestana.js` terminó **97/0**, con 390
solicitudes locales y cero WebSockets. El WASM reconstruido mide 22.900.292 bytes (gzip 5.585.225).
Evidencia: [§608](evidencia/209-android-system-profile-preview-go-wasm.md) y
[§609](evidencia/210-termux-apk-bionic-dso-chromium.md).

El ZIP no se versiona ni se distribuye y contiene solo `libc.so` API 26. Chromium aún no muestra una
PTY para Termux; el proceso real `createSubprocess`/`waitFor` solo está probado en Go y Go/WASM bajo
Node. Faltan los demás DSO Bionic, `dlopen`/`dlsym` reales, stdin y salida intercalada por PTY.
Siguiente: hacer que el servicio de la Activity cree el shell y conecte su PTY al panel del navegador;
después obtener y medir un perfil completo desde una fuente reproducible. Límites:
[§609](evidencia/210-termux-apk-bionic-dso-chromium.md).

### Entrega anterior: §603 — Escritura del proceso ARM64 a la ROM invitada

La capacidad de escritura conserva `EROFS` para VFS de solo lectura y limita operaciones y bytes.
La prueba del PIE sintético escribe `written.txt`; el fixture real aún retornaba `Usage` en aquella
medición. El diagnóstico y la ejecución completa de `--install` quedaron registrados después en
[§604](evidencia/205-termux-process-install-go.md); el detalle histórico está en
[§603](evidencia/204-termux-process-vfs-write-go.md).

### Entrega anterior: §602 — VFS de lectura para procesos ARM64

El runner conserva `Filesystem` y `WorkingDirectory` hasta el despacho de syscalls. `openat`, `read`,
`lseek`, `close`, `fstat` y `newfstatat` ya leen desde el ROM guest, con hasta 128 MiB por archivo y
128 MiB agregados por descriptor; `read` limita cada llamada a 64 KiB. La VFS concreta entrega
archivos del ROM privado y metadatos de tamaño/tipo/permisos; el shell conserva su presupuesto de
1 MiB por fuente. Un PIE dinámico sintético lee `hello guest` desde una ruta guest y lo escribe a
stdout. El ejecutable Termux real conserva el pase de `--help` (39.628 instrucciones, salida 0); esa
ayuda no abre archivos. Suites completas `nativearm64` pasan en Go nativo y WASM/Node; las pruebas
focales del adaptador pasan. Build WASM de producción: 22.925.189 bytes, SHA-256
`75773d87d921e5e9f4128c5ed215e47da99fe39135d51640b35242fbe6c2e690`, gzip `-n -9` 5.590.604 bytes.
La suite Go amplia termina en 127.434 s con tres fallos únicamente por
`android-stub-34-full.jar` ausente. Mutaciones siguen en `EROFS`; no hay mmap file-backed, directorios,
`libdl`, constructores, procesos hijos ni conexión a `Runtime.exec`/PTY. Evidencia:
[§602](evidencia/203-termux-process-vfs-go.md). Pin del emulador `d88265693f9b62f11bfaa7f43739c32e7a8622f3`;
gitlink de Studio `7fc62b419a5df941c22d9387be568cf24a28e010`; commit raíz de implementación
`760cce664f1bed9530314f1be0a50e7e46d74ca7`.

### Entrega anterior: §601 — El linker Go inicia un PIE real de Termux

`update-alternatives --help` del paquete Termux 0.118.3 ahora corre como PIE dinámico real: el
linker Go carga `libc.so` Android ARM64/API 26, aplica relocaciones, despacha la entrada del proceso
y sale con código 0 tras 39.628 instrucciones, con 2.429 bytes de ayuda y stderr vacío. El arranque
crea stack/auxv y TLS Bionic mínimo de un solo hilo. `UMULH`, `SHL`/`ADD`/lógica SIMD, `UMOV` y
`RBIT` se añadieron al interpretar el asignador real. `mmap` contabiliza rangos activos tras
`munmap`/`MAP_FIXED`. `nativearm64` completo pasa en Go nativo y WASM/Node con las cuatro fixtures
reales. WASM de producción: 22.922.675 bytes, SHA-256
`69ae204631a1e2c483eef075ff80b67bea578dc484e25ce56dae3e6dadf47e59`, gzip `-n -9` 5.590.097.
La suite amplia de `apkc` se corrió con cuatro fallos de entorno: tres pruebas requieren
`android-stub-34-full.jar` ausente y `TestElBinarioDexa` falla por VCS stamping en el worktree; esa
prueba focal pasa con `GOFLAGS=-buildvcs=false`. `nativearm64` sí pasó dentro de la suite amplia.
El proceso aún no es una terminal ni ejecuta
instalaciones: faltan VFS/escritura, `libdl` funcional, constructores, procesos hijos y conexión a
`Runtime.exec`/PTY. Evidencia: [§601](evidencia/202-termux-process-entry-go.md).

### Entrega anterior: §600 — La CPU Go ejecuta memoria Bionic real

Además de `strlen`, `strcmp` y `strcpy` (§598), ahora se ejecutan los bytes reales ARM64 de `memcpy`,
`memmove`, `memset` y `memcmp` desde la libc SDK API 26. Se comprueban 34 bytes copiados, el caso
solapado, el patrón `0xa5` y comparaciones iguales/distintas sobre memoria guest. Esto corrigió el
trato de `PRFM` como hint. Las suites `nativearm64` completas pasan nativas y WASM/Node con AndroidX,
Termux, el PIE real y libc Bionic. WASM de producción: 22.901.072 bytes, SHA-256
`c78ac081423bae11393936d20e70acfa58d34c93d82c9cb237d0d0ccc6f84d25`, gzip `-n -9` 5.586.611 bytes.
El §601 posterior supera el linking del proceso y ejecuta `--help` del PIE real, aunque aún no
implementa la ruta de instalación ni una shell interactiva. Evidencia: [§600](evidencia/201-termux-bionic-memory-functions-go.md).

### Entrega anterior: §599 — El PIE Termux se reubica contra exports Bionic reales

`Image` ya conserva SONAME, cada `DT_NEEDED` y las rutas RPATH/RUNPATH desde `PT_DYNAMIC`. La prueba
carga libc Android 26 real con 1.313 exports versionados y luego liga las 64 imports de
`update-alternatives` real contra esos exports por `libc.so`, `LIBC` y tipo. Se aplican 20 `RELATIVE`,
cuatro `GLOB_DAT` y 60 `JUMP_SLOT`; el RUNPATH real de Termux se preserva sin section headers.
`nativearm64` pasa en nativo y WASM/Node con AndroidX, Termux, el PIE real y la libc del SDK. WASM de
producción: 22.900.854 bytes, SHA-256
`f4f8a4b6cdb36bee9d3a21561ab4aedbb5555e84534a8258dd27022f52d76620`, gzip `-n -9` 5.586.224 bytes.
No se ejecuta el PIE: falta integrar el loader de proceso, `linker64`, `libdl` funcional, TLS y syscalls.
Evidencia: [§599](evidencia/200-termux-bionic-export-linker-go.md).

### Entrega anterior: §598 — El CPU Go ejecuta funciones de Bionic desde un `.so` real

Se carga la `libc.so` ARM64/API 26 real del SDK (hash en §598), se aplican sus 1.848 relocaciones
y se preservan 1.313 exports versionados. Los cinco imports `libdl.so` quedan en direcciones guest
inertes. El CPU Go ejecuta `strlen("bionic-go")` → 9 en 20 instrucciones, `strcmp` (igualdad y
orden) y `strcpy` (10 bytes). La traza de código real encontró y corrigió el cálculo de `BICS`, y
añadió `REV`/`CLZ`. `nativearm64` pasa en nativo y WASM/Node con las cuatro fixtures reales. WASM de
producción: 22.890.601 bytes, SHA-256
`26193b4cdd793be201849fc5735426a82df192e92366665d68b233c51eea60b8`, gzip `-n -9` 5.583.344 bytes.
No se ejecuta el proceso de Termux ni se inicializan TLS/syscalls/constructores; §598 demuestra estas
tres rutinas autocontenidas. Siguiente: integrar el cargador de procesos y resolver los imports Bionic
con funciones Go reales. Evidencia: [§598](evidencia/199-termux-bionic-string-functions-go.md).

### Entrega anterior: §597 — El loader exige versión y proveedor exactos para imports ELF

El parser lee `DT_VERSYM`, `DT_VERNEED` y `DT_VERDEF` desde `PT_LOAD` sin section headers.
`LoadAtVersioned` recibe nombre, versión, proveedor, índice, flags, tipo, binding y visibilidad. El `update-alternatives` real
de Termux declara 64 imports `LIBC` desde `libc.so`; el loader acepta solo requisitos exactos,
reporta un proveedor incorrecto y `Image.DynamicSymbols` conserva exports versionados con tipo,
binding y visibilidad para el próximo linker. Pasan `nativearm64` nativo y WASM/Node, y se construye
el WASM de producción: 22.887.017 bytes, SHA-256
`057b1a1eb73214cc1aea6af3078f2678a428eacae753cc92f6587ecc058f9031`, gzip `-n -9` 5.579.797 bytes.
El binario sigue sin ejecutarse: no se carga linker64/libc y las direcciones guest son inertes.
Próximo corte: cargar `PT_INTERP`/`DT_NEEDED` con proveedores explícitos en Go, reportar cada
dependencia que falte y modelar Bionic para la entrada real. Evidencia: [§597](evidencia/198-termux-symbol-version-go.md).

### Entrega anterior: §596 — El loader mapea el PIE real de Termux y aplica sus RELA

La fixture `update-alternatives` pasa `InspectExecutable` y `LoadAtVersioned` con imports asignados a
direcciones guest inertes: 20 `RELATIVE`, cuatro `GLOB_DAT` y 60 `JUMP_SLOT`, con 64 nombres
únicos. La suite completa `nativearm64` pasa en Go nativo y WASM/Node con AndroidX, `libtermux.so`
y el PIE real. Esto solo valida mapeo y relocaciones; no ejecuta instrucciones, no carga `linker64`
ni ofrece funciones Bionic. El siguiente corte implementará el linker y resolverá los imports con
semántica guest antes de ejecutar el entry. Evidencia: [§596](evidencia/197-termux-pie-real-relocations-go.md).

### Entrega anterior: §595 — El runner Go inicia un PIE sintético y despacha write/exit

`nativearm64` ya carga un PIE `ET_DYN` estático, forma una pila `argc/argv/envp/auxv` y ejecuta un
fixture ARM64 de ocho instrucciones. El fixture escribe `guest\n` por `write` y termina con estado
7 por `exit`; los syscalls están despachados en Go, con stdout/stderr limitados y fallo cerrado
para otras llamadas. Pasan las suites `nativearm64` nativa y WASM/Node con las DSO AndroidX,
Termux y el `update-alternatives` real como fixture de metadatos. El runner rechaza expresamente
`PT_INTERP=/system/bin/linker64`; no está conectado a la shell ni a `Runtime.exec`.

El WASM de producción mide 22.822.014 bytes, gzip `-n -9` 5.571.290, SHA-256
`f7539333cbef7b473a7ca1f6043c7f8a8ffa55cd912785896d39f7adce26deb1`. En `navegador-sim.js` el
WASM devolvió el contrato v2 de Termux, 13 nodos y los metadatos de ambas `.so`, siempre
`--sin-ejecutar`. No se ejecutaron Chromium ni ART. Siguiente: resolver el PIE dinámico real,
primero el linker invitado y relocaciones/imports `libc.so`; luego procesos hijos para
`fork`/`waitpid`/`execvp`. Evidencia: [§595](evidencia/196-elf-static-pie-process-go.md).

### Entrega anterior: §594 — El ELF Termux real necesita linker64

La APK oficial devuelve `bin/update-alternatives` desde el ZIP de `getZip` JNI. Su ELF ARM64 tiene
42.480 bytes, SHA-256 `48f05e7daa2a947e063bdc6d478eede77619ac7d5aa2114c5bc92cf9c04d43ce`, es PIE
`ET_DYN` con entry `0x5b50` y `PT_INTERP=/system/bin/linker64`. Importa `libc.so`, declara 24
relocaciones `.rela.dyn` (20 `RELATIVE`, cuatro `GLOB_DAT`) y 60 `JUMP_SLOT`; además usa
`fork`/`waitpid`/`execvp`. La prueba JNI exporta la fixture mediante
`APKC_TERMUX_UPDATE_ALTERNATIVES_OUT`; `readelf -h -l -d -r` valida el inventario. No se ejecutó.

§594 conserva los detalles del binario real y el siguiente corte que se definió entonces. §595 ya
ejecuta el primer proceso sintético dentro de Go; el PIE real continúa bloqueado por linker64.

### Entrega anterior: §593 — Termux completa la segunda etapa con applets Go acotados

La APK ARM64 oficial Termux 0.118.3 pasa el script de segunda etapa real con el AST Go y las
operaciones ROM acotadas `update-alternatives --install`, `mkdir -p`, `rm -f` y `cp -a`. El estado
es 0, la salida contiene `The termux bootstrap second stage completed successfully`, `usr` persiste
y `usr-staging` no. Se crean los enlaces/estado de `editor` y se copia byte a byte el preload DSO
de 53.432 bytes (`d5b6b3c4…9a717353`). El contexto `/proc/self/attr/current` está modelado como
vacío, así que Termux deja `system_linker_exec_enabled=false`; ni el ELF `update-alternatives` ni el
preload se ejecutan.

La suite `nativearm64` pasa en Go nativo y WASM/Node con las DSO reales AndroidX y Termux inyectadas;
los tests focales del paquete `apkc` verifican el APK completo en Go nativo. El build de producción
Go/WASM mide 22.820.052 bytes, gzip `-n -9` 5.570.856, SHA-256
`5db7db1f39fc2f16102692d3bc28885702d6a7eaa9038a8ed57c2948b4fbe236`; se usó `-buildvcs=false`
porque el sello VCS de este entorno ejecuta Git desde `/workspace`, fuera del checkout. No se
ejecutaron Chromium ni ART; la terminal de la APK no está conectada al DOM. El mismo WASM produjo
en `navegador-sim.js` el contrato v2 de la APK Termux real: layout, 13 nodos y metadatos de ambas
.so, con `--sin-ejecutar`; no interpretó DEX ni ejecutó código nativo.

§592 añade RELR dinámico a `PT_DYNAMIC`, demostrado con un `ET_DYN` sintético sin section headers;
las bibliotecas AndroidX y Termux reales continúan pasando por RELA. APS2 sigue pendiente y aún no
hay una fixture de tercero con RELR.

El detalle de §593 sigue siendo el límite de la ruta de instalación: el bootstrap termina, pero
Termux no inicia aún su linker, el preload ni una terminal en el DOM. Véase el nuevo corte §594 para
el orden de implementación del runner PIE.

### Entrega anterior: §591 — Termux llega al primer ELF del PATH ROM

### Entrega anterior: §590 — Studio presenta sesiones PTY

El editor y la vista Pantalla muestran las PTY del modelo, salida acotada y un formulario para enviar
texto UTF-8 más retorno de carro mediante FD/PID. La UI limita una entrada a 64 KiB y la salida en
pantalla a 131.072 unidades; el helper de protocolo admite hasta 1 MiB. `node prueba.js` y Chromium
pasan para modelo, límites y navegación entre pestañas. No prueban el envío a una PTY real desde el
navegador. Evidencia: [§590](evidencia/191-studio-terminal-pty.md).

### Entrega anterior: §589 — Termux alcanza el script real de segunda etapa

El perfil invitado ahora informa Android 15/API 35 arm64 de forma coherente en `Build`, `getprop` y
`System.getProperty`; además se cubren constantes POSIX, `sysconf(_SC_PAGESIZE)`, reflexión de campos
DEX, `Math.round` Java, `TypedValue.applyDimension` mdpi y causas de `ExceptionInInitializerError`.
`Runtime.exec` y `ProcessBuilder` usan exclusivamente el proceso shell Go virtual.

La APK Termux oficial ejecuta `startService`/`bindService`, crea `TermuxService`, supera el
`<clinit>` real de HiddenApiBypass con metadatos invitados y entrega el binder DEX a
`TermuxActivity.onServiceConnected`. `Runtime.exec` ya conserva `String[]` desde
`ArrayList.toArray(String[])`, y el ejecutor Go lee el script real de segunda etapa por shebang desde
la ROM privada. Termux limpia `usr` y `usr-staging` cuando el parser se detiene en `2>&1` porque aún
no se implementan redirecciones Bash; el prefijo no queda instalado.

La APK oficial `libtermux-bootstrap.so` ARM64 ejecuta su JNI real `getZip`: ZIP válido de 29.388.903
bytes y 3.490 entradas. Focales nativos y WASM/Node pasan. La suite restante pasa en nativo al
excluir 111 pruebas que requieren JDK 17 o `android-stub-34-full.jar`, ausentes aquí; la suite sin
filtro no queda verde. WASM de producción: 21.460.503 bytes (gzip 5.354.553), SHA-256
`98f1249322faf584b17b2e96a958266d50f879f03bd2137808e613c7ff41c98e`. No se ejecutaron Chromium ni
ART. Evidencia: [§589](evidencia/190-termux-bootstrap-shell-runtime.md).

§591 avanza más allá de `2>&1`: las operaciones de UID, enlace, pipeline de versión, glob, chmod,
`cd /` y el hijo `nano.postinst` ya pasan en Go. El próximo corte real es el ELF
`update-alternatives`; ver §591 para tamaño/hash y resultado 126.

### Entrega anterior: §588 — perfil Android invitado y ciclo normal del servicio

El perfil Android 15/API 35 arm64, las constantes POSIX, la reflexión DEX y `Runtime.exec` virtual
quedaron medidos. La corrida de §588 llegaba al bind de Termux y fallaba en `Unsafe.getUnsafe`; §589
resuelve esa inicialización con metadatos invitados y sigue hasta el script bootstrap real. Evidencia:
[§588](evidencia/189-termux-activity-service-runtime.md).

### Entrega anterior: §587 — transporte de terminal en `preview --sesion`

La sesión persistente acepta `--pty-escribir FD:PID:base64`, comprueba que la identidad de PTY siga
abierta y publica bytes, dimensiones y estado en JSON. Cada carga y transcripción está limitada a
1 MiB; se retienen como máximo 16 sesiones recientes. `printf Termux` y `exit 7` cruzan la PTY con el
DEX y `libtermux.so` reales; el cierre conserva salida y rechaza FD/PID obsoletos. No conecta todavía
los controles de Studio con la Activity.

Evidencia: [§587](evidencia/188-termux-preview-session-pty-transport.md); fixtures persistentes en
`/workspace/.cache/apkc-web/fixtures/`.

### Entrega anterior: §586 — sesión interactiva Go con DEX/DSO reales de Termux

La APK Termux oficial ejecuta su método DEX/DSO real `createSubprocess` con `/system/bin/sh -l`.
El proceso Go conserva la sesión viva, acepta `printf Termux` y `exit 7` por una PTY y devuelve el
código 7 a través del `waitFor` JNI real; luego `close` cierra la PTY. No se crea ningún proceso del
host. La integración y todo `nativearm64` pasan en Go nativo y Go/WASM/Node.

La suite amplia pasa: `apkc` en 135,985 s y `nativearm64` en 0,144 s; se excluyeron tres pruebas
por faltar `android-stub-34-full.jar`. WASM de producción: 21.310.242 bytes,
SHA-256 `a6700bc59303aa859df9d3db141b82e0c0805686efc0d19ab732307b0ea7ed87`; gzip: 5.313.386 bytes.

Evidencia: [§586](evidencia/187-termux-interactive-pty-session.md); fixtures persistentes en
`/workspace/.cache/apkc-web/fixtures/`.

Siguiente corte: conectar `WriteVirtualPTYInput` y `ReadVirtualPTYOutput` al control de terminal de
Studio y pintar la salida; después conducir la ruta normal de `TermuxActivity` hasta JNI. Aún no se
declara una terminal completa ni soporte general de `.so`.

### Entrega anterior: §583 — I/O acotado entre extremos de PTY virtual

`read` y `write` Bionic ahora transfieren bytes entre maestro y esclavo de una PTY creada por el
guest Go. Cada dirección conserva como máximo 1 MiB; las escrituras parciales devuelven su tamaño,
colas vacías/llenas devuelven `EAGAIN`, punteros inválidos `EFAULT` y fds inválidos `EBADF`. No hay
espera bloqueante, disciplina de línea ni proceso asociado.

La prueba pasa `ls -la\r` al extremo esclavo y `Termux virtual\r\n` de regreso. La DSO real de Termux
configura la misma PTY con winsize e `IUTF8`; una llamada de test transporta `pwd\r`. Esto sigue
usando `OpenVirtualPTYPair()` directamente: no ejecuta `createSubprocess`, no crea shell y la APK
Termux continúa sin cargar la biblioteca desde su flujo normal.

Tres pruebas focales nativas 0,013 s; siete pruebas Go/WASM/Node 0,551 s; suite amplia `apkc`
92,098 s y `nativearm64` 0,098 s, con dos exclusiones por `android-stub-34-full.jar` ausente y tres aserciones
omitidas por fixtures externos. Chromium pasa 270/0 con 598 peticiones locales, cero WebSockets y
JNI AndroidX `2`/`1.6` en su worker. WASM: 21.222.294 bytes, SHA-256
`532a47f4446dcc4b1735c34be6c3c46f480633c97c9e041773ce2b5b3fcd7926`.

Evidencia y fixtures persistentes: [§583](evidencia/184-termux-virtual-pty-streams.md),
`/workspace/.cache/apkc-web/fixtures/`.

Siguiente: conectar lectura/escritura con un proceso guest, implementar el mínimo de
`createSubprocess`/`waitFor` dentro del runtime Go y conducir la JNI desde el flujo de la APK. No
abrir procesos del host ni declarar una terminal completa antes de probar comandos en la PTY.

### Entrega anterior: §582 — DSO JNI de Termux y PTY virtual Bionic

La APK oficial ARM64 Termux 0.118.3 (35.106.607 bytes; SHA-256
`72fdb596045116bf5ba1b5bdf5b26fddb9acc0bd074ad9f2da9eb0ae85e83a4e`) contiene `libtermux.so`, una
DSO de 9.008 bytes. El guest ahora resuelve el import global `stderr` con una celda y un `FILE`
opaco en memoria Go; no comparte punteros con libc anfitrión. La biblioteca carga en Go nativo y
Go/WASM/Node, reubica 3 `RELATIVE`, un `GLOB_DAT` y 32 `JUMP_SLOT`, y expone los cinco métodos JNI
del paquete Termux.

La llamada JNI `close` ejecuta seis instrucciones ARM64 reales y cierra el descriptor virtual 64
en una tabla Go del guest. Repetir el cierre devuelve `-1` y publica `EBADF` por `__errno` en el TLS
invitado. La DSO real también ejecuta `setPtyWindowSize(IIIII)V`: `TIOCSWINSZ` guarda filas,
columnas y píxeles en una PTY virtual Go; `TIOCGWINSZ` devuelve el mismo struct. `setPtyUTF8Mode(I)V`
lee `c_iflag` con `TCGETS` y activa `IUTF8` con `TCSETS`; el resto de `termios` no está modelado.
Las peticiones ioctl restantes responden `ENOTTY`; no hay I/O, `SIGWINCH`, shell ni proceso. La APK
completa todavía solo entrega la pantalla aproximada de `TermuxActivity` (13 nodos); pulsar
`id/new_session_button` suma 15 pasos (8.075) pero no cambia la pantalla ni carga la DSO desde su
recorrido normal.

Seis pruebas de guest AndroidX/Termux pasan en WASM/Node (0,506 s), incluidas las dos llamadas JNI
de PTY. La suite amplia pasa en `apkc` 128,969 s y `nativearm64` 0,106 s, con dos pruebas del stub
Lambda excluidas porque falta su fixture `android-stub-34-full.jar`; tres pruebas más omiten
aserciones al faltar APK/JSON externos. El WASM de producción mide 21.214.036 bytes, SHA-256
`458bfecddfea1ca14fd78540c438ae4d3fb9a4ea740b259dd62c93d05b06f24c`.

Se inyectó `APKC_TERMUX_ELF_FIXTURE` para ejecutar el test contra la DSO real. La fixture F-Droid y
`preview-post.json` siguen sin montarse. Evidencia:
[§582](evidencia/183-termux-bionic-stdio-jni.md).

El gate Chromium 284/0 pasó con 607 peticiones locales y cero WebSockets; repitió la DSO AndroidX
sin section headers con el WASM actual de §582. La llamada Termux `setPtyWindowSize` queda cubierta
en WASM/Node, no en Chromium ni en la ruta normal de la APK. §581 ejecuta
`JNI_OnLoad` de AndroidX (`0x10006`) y devuelve `2` y `[2, 3, 1.6, 2.4, 0.8, 1.2]`; §580 registra
15 elementos XML y 32 callbacks SAX DEX del Watch, sin pixels ni intentos JNI en el servicio.

En ese corte APS2/RELR seguía pendiente; §592 añade RELR dinámico con cobertura sintética, mientras
APS2 continúa pendiente. El barrido anterior encontró RELA en las 50 bibliotecas APK/AAB montadas y
ninguna tabla comprimida. También
siguen abiertos Bionic general, TLS, versiones de símbolos, concurrencia, otras ABI, F-Droid,
ApkShare, explorador, Godot y los bordes de entrega/asset packs AAB. No se afirma compatibilidad
universal ni equivalencia con ART.

### Entrega anterior: §581 — ELF dinámico sin tabla de secciones

El guest lee `.dynsym` y relocaciones desde `PT_DYNAMIC`, con límite de símbolos por `DT_HASH` o
`DT_GNU_HASH` y aplicación de `DT_RELA`/`DT_JMPREL`. La copia de la DSO AndroidX real pierde solo
los campos de tabla de secciones; `JNI_OnLoad` devuelve `0x10006` y el callback conic devuelve `2` y
`[2, 3, 1.6, 2.4, 0.8, 1.2]` en Go nativo y WASM/Node. Chromium cargó la misma ruta desde el worker
WASM: gate 270/0, 602 peticiones locales y cero WebSockets. La suite de aquel corte pasó en 132.751 s
con dos exclusiones por el JAR personalizado ausente. Evidencia:
[§581](evidencia/182-elf-sectionless-androidx.md).

### Entrega anterior: §571 — fusión de tablas de recursos AAB por módulo

Go fusiona `resources.pb` en una tabla ARSC multipaquete. En el AAB público
`install-time-permanent-modules.aab`, cotejé con bundletool 1.18.3 y `aapt2`: los 1.998 recursos
comunes coinciden en ID, nombre, configuración y valores; bundletool sintetiza `xml/splits0` al
crear el universal. La tabla también pasa `aapt2` para el AAB Watch. Suite amplia: `apkc` 120.712 s,
`nativearm64` 0.139 s, seis exclusiones por fixtures externas ausentes. Build WASM: 20.442.116 bytes,
SHA-256 `55f89198cbac4add28ffc322f11b0c3ec91ce5f4cedfb3a3058ebf4ca5aa1a8a`. El helper aún no está
conectado al conversor; la APK multipaquete sigue pendiente de merge de manifests y selección de
DEX, assets, recursos y bibliotecas. Evidencia: [`docs/evidencia/172-aab-resource-table-module-fusion.md`](evidencia/172-aab-resource-table-module-fusion.md).

### Entrega anterior: §570 — plan de selección de módulos AAB

`apkc aab-plan --sdk N [--incluir modulo,...]` emite JSON versión 1 con módulos, `fusing`, motivos,
condiciones y dependencias. En el AAB Watch real el plan selecciona `runtime` para SDK 32 y lo
excluye para SDK 33; `bundletool extract-apks` confirma esas dos selecciones. Para el AAB de
módulos permanentes selecciona `initialInstall` por install-time y `java` solo cuando se solicita.
La ejecución Go/WASM devuelve los mismos módulos. Chromium repitió el flujo base AAB→preview con
`navegador: todo en orden`. Suite amplia repetida: `apkc` 121.827 s, `nativearm64` 0.163 s; seis
exclusiones por fixtures externas ausentes. WASM de producción:
20.368.475 bytes, SHA-256 `d01ea799cac5a9ce158db6dccaf5449ee4b0e3bfcf1362805968a1997bd683ae`.
El plan no extrae ni fusiona contenido; el importador sigue siendo base-only y la UI de Studio aún
no expone el plan. Evidencia: [`docs/evidencia/171-aab-module-selection-plan.md`](evidencia/171-aab-module-selection-plan.md).

### Entrega anterior: §569 — clasificación de módulos AAB

El importador Go/WASM lee los manifests protobuf de módulos extra y diagnostica tipo, delivery,
condiciones/valores, `fusing` y dependencias `uses-split`. Repetí la suite amplia: `apkc`
117.439 s y `nativearm64` 0.108 s, con seis exclusiones por artefactos externos ausentes. WASM de
producción: 20.312.894 bytes, SHA-256 `a8f4f0b58241021dc858c5df523666b24f5020af0dc63c02912803c319aa1357`.
Los AAB Watch y install-time reales pasan por Go/WASM, exponen los metadatos correctos y siguen
rechazándose antes de generar APK. Chromium informa `navegador: todo en orden` y `node prueba.js`
informa `prueba: todo en orden`. F2.2 no fusiona aún DEX/recursos/splits ni firma o instala el
resultado. Evidencia: [`docs/evidencia/170-aab-module-delivery-metadata.md`](evidencia/170-aab-module-delivery-metadata.md).

### Entrega anterior: §568 — conversión AAB base-only Go/WASM

Studio acepta `.aab` por selector y arrastre, ejecuta `apkc aab-apk` en Go/WASM y abre el APK sin
firma en preview. El fixture de 5.932 bytes produjo la misma salida JSON que la APK universal de
bundletool 1.18.3: paquete `com.hola.apkcstudio`, `.MainActivity`, `res/layout/main.xml`. APK Go
4.076 bytes (`5fbe608d…`); JSON `394b6ac6…`; WASM `20.269.962` bytes (`48c0609e…`). Chromium y
`node prueba.js` pasan. Dos AAB externos multi-módulo validados por bundletool reciben rechazo
expreso que enumera módulos (`runtime`; `assets, initialInstall, java`). Suite amplia `121.228 s`
con seis exclusiones por fixtures externas ausentes. No convierte splits/features, no firma ni
instala; F2.2 sigue abierto. Evidencia: [`docs/evidencia/169-aab-base-go-wasm-preview.md`](evidencia/169-aab-base-go-wasm-preview.md).
Studio: `0d7a003ab836d3b6a363b55f6d22cda3bf85a1df`; pin de `apkc-emulador`:
`5a7622ba57fad2de3c9ab722055b90fc9473a5b0`.

### Entrega anterior: §567 — callback JNI a `String.regionMatches`

Se añadieron ambos overloads de `regionMatches`, con límites y comparación en unidades UTF-16,
región vacía, longitud negativa de Java 17, null y case folding en puntos suplementarios. La DSO
ARM64 llama `regionMatches(ZILjava/lang/String;II)Z` con `CallBooleanMethodA`; DEX devuelve `1,1,0`
para sigma, I/dotless-i y diferencia. El fallo inicial confirmó que el método externo no estaba
implementado; una corrección del código ARM64 de la fixture reparó la longitud que llegaba en los
`jvalue`. Focal nativa 0.011 s; WASM/Node 1.835 s; suite amplia 138.495 s con seis exclusiones;
Chromium 270/0, 604 solicitudes locales y cero WebSockets. `node prueba.js` y build WASM pasan. APK
`9fa3441b…`, DSO `a3e547b4…`, WASM `04ff474c…`. El emulador queda fijado en
`5a7622ba57fad2de3c9ab722055b90fc9473a5b0` y Studio en
`1af9e113b43dc26ab4defd3ffa8605c6a88138ed`. Evidencia:
[`docs/evidencia/168-jni-string-regionmatches-callback.md`](evidencia/168-jni-string-regionmatches-callback.md).

En el corte de §568 seguían pendientes selector de perfil/módulos, firma/verificación integradas y
una representación segura de asset packs y condiciones hardware/país. §§574-§576 avanzaron el
selector y el arranque Watch; el estado vigente queda resumido al inicio de este traspaso.

### Entrega anterior: §564 — callback JNI a `String.lastIndexOf(String)`

Se añadieron las sobrecargas String a `lastIndexOf(int)`: la DSO invoca `lastIndexOf(String)` por
`CallIntMethodA`; DEX confirma el punto de `leeme.txt`, emoji en unidades UTF-16, no encontrado y
aguja vacía (`1,1,1,1`). Pruebas directas cubren `fromIndex`, null y la sobrecarga int. Focal nativa
0.027 s; grupo JNI WASM/Node 1.653 s; suite amplia 132.281 s con seis exclusiones; Chromium 270/0,
574 solicitudes locales y cero WebSockets. APK `3c364ca3…`, DSO `3417f9bf…`, WASM `d5204cb1…`.
El emulador queda fijado en `b9dc3e1495573d06762f22f9519c9075155baaf5` y Studio en
`931134808a752e7815de039b6cabd4b70be3645b`. Evidencia:
[`docs/evidencia/165-jni-string-lastindexof-callback.md`](evidencia/165-jni-string-lastindexof-callback.md).

### Entrega anterior: §563 — callback JNI a `String.contains(CharSequence)`

Una DSO ARM64 llama a `contains(CharSequence)Z` por `CallBooleanMethodA` con un `jstring`; el
descriptor de interfaz llega al stub, que busca en unidades UTF-16, incluye el caso vacío y lanza
NPE para null. El test directo incluye un `StringBuilder`. Focal nativa 0.043 s; grupo JNI
WASM/Node 2.003 s; suite amplia 133.520 s con seis exclusiones; Chromium 270/0, 603 solicitudes
locales y cero WebSockets. APK `1144b368…`, DSO `0d5f9e40…`, WASM `0fbc1746…`. El emulador queda
fijado en `63432a125aa523d8b5bbb570e3bd82a9dd45ac44` y Studio en
`b00640c37e4e98b5ddde959c85862847b75a2b03`. Evidencia:
[`docs/evidencia/164-jni-string-contains-callback.md`](evidencia/164-jni-string-contains-callback.md).

### Entrega anterior: §562 — callback JNI a `String.compareTo(String)`

Una DSO ARM64 llama `String.compareTo(String)I` por `CallIntMethodA`; DEX verifica ambos órdenes,
igualdad y la comparación de pares sustitutos (`1,1,1,1`). La prueba directa cubre prefijos, UTF-16 y
NPE. Grupo JNI WASM/Node: 1.760 s; suite amplia: 131.149 s con seis exclusiones; Chromium: 270/0,
601 solicitudes locales y cero WebSockets. APK `7fca005a…`, DSO `194315b4…`, WASM de producción
`73cdc9de…`. El emulador queda fijado en `90de0cde46d3f89046798d9d149acd75c520f138` y Studio en
`fb219dc276c80829c2f9c3c974e557a703b71617`. Evidencia:
[`docs/evidencia/163-jni-string-compareto-callback.md`](evidencia/163-jni-string-compareto-callback.md).

### Entrega anterior: §561 — callback JNI a `String.concat(String)`

Una DSO ARM64 pasa un `jstring` a `String.concat(String)` por `CallObjectMethodA`; el objeto devuelto
regresa a DEX y `equals` valida concatenación con ñ, emoji y receptor vacío (`1,1,1`). Go nativo,
callbacks String en WASM/Node, suite amplia, build WASM, `node prueba.js` y Chromium pasan. La suite
termina en 129.664 s con seis exclusiones; Chromium da 270/270, 596 solicitudes locales y cero
WebSockets. El emulador está fijado en `fbaaaf8b277c7291eb8a7ed76d93c8883272a3b1`; el gitlink de
Studio en `d205476da18a7fb8a43e5163962547641ba01fc9`. Detalles y hashes:
[`docs/evidencia/162-jni-string-concat-callback.md`](evidencia/162-jni-string-concat-callback.md).

### Entrega anterior: §560 — retorno objeto String por JNI

Focal WASM/Node 1.595 s; suite amplia 131.828 s; Chromium 270/0, 602 solicitudes locales y cero
WebSockets. Evidencia:
[`docs/evidencia/161-jni-string-substring-object-callback.md`](evidencia/161-jni-string-substring-object-callback.md).

### Entrega anterior: §559 — callback JNI a `String.indexOf(String)`

Focales Go 0.040 s y WASM/Node 1.731 s; suite amplia 130.722 s; Chromium 270/0, 580 solicitudes
locales y cero WebSockets. Evidencia:
[`docs/evidencia/160-jni-string-indexof-callback.md`](evidencia/160-jni-string-indexof-callback.md).

### Entrega anterior: §558 — callback JNI a `String.startsWith(String)`

Focales Go 0.036 s y WASM/Node 1.600 s; suite amplia 117.628 s con seis exclusiones; Chromium
270/0, 587 solicitudes locales y cero WebSockets. Evidencia:
[`docs/evidencia/159-jni-string-startswith-callback.md`](evidencia/159-jni-string-startswith-callback.md).

### Entrega anterior: §557 — callback JNI a `String.equals(Object)`

La APK DEX/DSO prueba `CallBooleanMethodA` con igualdad, diferencia, emoji y null (`1,0,1,0`).
Suite amplia 131.787 s con seis exclusiones; Chromium 270/0, 593 solicitudes locales y cero
WebSockets. Evidencia: [`docs/evidencia/158-jni-string-equals-callback.md`](evidencia/158-jni-string-equals-callback.md).

### Entrega anterior: §554 — cadena de errores de `<clinit>` por JNI

El primer fallo Java de un inicializador ahora sale como `ExceptionInInitializerError`, con la causa
original preservada; los accesos siguientes producen `NoClassDefFoundError`. El guest ARM64 instala
la excepción del host como pendiente JNI y el snapshot WASM conserva la referencia y la causa. La APK
con DSO ARM64 confirma en DEX `first EIIE`, `java.lang.ArithmeticException` y `second NCDFE`.
Pruebas focales Go, WASM/Node, Compose Navigation real y suite Go amplia pasan. La suite termina en
121.433 s con seis exclusiones por fixtures externos ausentes. Chromium termina **270/0**, 595
solicitudes locales y cero WebSockets. WASM: 20.064.569 bytes (`1dc49091…`); APK: 2.348 bytes
(`60af732f…`). Esto no certifica la máquina de estados completa de ART; errores internos del
intérprete sin `Throwable` Java conservan el fallback tolerante del preview. Evidencia:
`docs/evidencia/155-jni-clinit-error-chain.md`.

### Entrega anterior: §555 — callback JNI a `String.length()` externa

El guest adapta un `jstring` al modelo de cadenas y despacha el método Java ya modelado desde una
DSO ARM64. La APK fixture usa `GetObjectClass` → `GetMethodID` → `CallIntMethodA`; DEX verifica
`"Hola ñ"` = `6` y `"A😀"` = `3` unidades UTF-16. La suite amplia Go pasa en 132.734 s con seis
exclusiones externas; el WASM de producción compila y Chromium termina **270/0**, con 570 solicitudes
locales y cero WebSockets. APK 2.027 B, DSO 4.928 B y WASM 20.069.625 B. Solo está probada
`String.length()` y los demás métodos externos requieren stub existente. Evidencia:
`docs/evidencia/156-jni-string-method-callback.md`.

### Entrega más reciente: §556 — callback JNI a `String.charAt()`

Una DSO ARM64 llama `String.charAt(I)C` por `GetMethodID` y `CallCharMethodA`. DEX compara la
unidad `ñ` y las dos unidades UTF-16 del emoji; salen `1, 1, 1`. La focal pasa en Go y WASM/Node; la
suite amplia termina en 122.545 s con seis exclusiones externas; Chromium termina **270/0**, 586
solicitudes locales y cero WebSockets. APK 2.110 B, DSO 4.928 B y WASM 20.069.625 B. La prueba no
declara cobertura externa general. Evidencia: `docs/evidencia/157-jni-string-charat-callback.md`.

### Entrega anterior: §553 — asignabilidad de retornos de objeto JNI

Los callbacks JNI de objeto ahora verifican que la clase dinámica devuelta sea asignable al
descriptor declarado en `jmethodID`, tanto para métodos de instancia como estáticos. Subtipos DEX
pasan; clases incompatibles y jerarquías desconocidas fallan y limpian la referencia local creada.
Las pruebas directas cubren ambos tipos de callback, `null`, incompatibilidad y desconocimiento; la
APK fixture usa dos DSOs ARM64 y DEX confirma el campo heredado `91` y el override virtual `2`.
Pruebas focales Go y WASM/Node, APK/DSO y suite amplia pasan. Suite: 130.769 s, seis exclusiones;
Chromium **270/0**, 583 solicitudes locales y cero WebSockets. WASM: 20.052.841 bytes
(`fe15299b…`); APK: 31.961 bytes (`3f146d32…`). Evidencia:
`docs/evidencia/154-jni-object-return-assignability.md`.

### Entrega más reciente: §552 — política de llamadas JNI con excepción pendiente

El guest bloquea imports `JNIEnv` ordinarios cuando una excepción está pendiente y conserva la
excepción original. Permite consulta/limpieza, borrado de referencias y liberación de buffers JNI
que ya tienen semántica. La prueba directa verifica rechazo de `GetVersion` y recuperación; la APK
fixture recorre `ArrayStoreException` → `ExceptionCheck` → `ExceptionClear` desde una DSO ARM64.
Pruebas focales Go y WASM/Node, APK/DSO y suite amplia pasan. Suite: 135.721 s, con seis exclusiones;
Chromium termina **270/0**, 596 solicitudes locales y cero WebSockets. WASM: 20.046.591 bytes
(`7b17a2ce…`); APK: 30.432 bytes (`01762a03…`). Evidencia:
`docs/evidencia/153-jni-pending-exception-policy.md`.

### Entrega más reciente: §551 — constructores JNI `NewObject`, `NewObjectV` y `NewObjectA`

Los slots 28/29/30 ya crean instancias DEX con argumentos de registros variádicos, `va_list` y
`jvalue[]`. Tres DSOs ARM64 construyen `NativePayload(int)` y DEX lee `73` en cada ruta. Pruebas
focales pasan en Go nativo y WASM/Node; la suite amplia termina en 134.879 s con seis exclusiones
por fixtures externos ausentes. Chromium termina **270/0**, con 582 solicitudes locales y cero
WebSockets. WASM: 20.041.963 bytes (`7b194c8f…`); APK: 30.432 bytes (`01762a03…`); las tres DSOs
miden 4.928 bytes. Evidencia: `docs/evidencia/152-jni-new-object-variadic.md`.

### Entrega anterior: §550 — creación de objetos DEX con `NewObjectA`

El slot 30 crea un objeto con `jvalue[]`, ejecuta el `<init>` DEX y devuelve una referencia local.
Una APK con DSO ARM64 lee `73` desde el campo escrito por el constructor. Pruebas focales pasan en
Go nativo y WASM/Node; la suite Go amplia termina en 145.862 s con seis exclusiones por fixtures
externos ausentes. Chromium termina **270/0**, con 602 solicitudes locales y cero WebSockets. WASM:
20.037.875 bytes (`227ca933…`); APK: 29.170 bytes (`6e6a7f03…`); DSO: 4.928 bytes
(`6b79ae20…`). En el corte de §550 faltaban `NewObject`/`NewObjectV`, que §551 implementa; esta
fixture no certifica ART ni apps nativas generales. Evidencia: `docs/evidencia/151-jni-new-object-a.md`.

### Entrega anterior: §549 — callbacks DEX primitivos de instancia en sus tres formas

Las nueve familias JNI primitivas de instancia aceptan `Method`, `MethodV` y `MethodA`. Las pruebas
directas cubren los 27 slots, registros ARM64, `va_list`, promociones de `float`, valores estrechos,
64 bits y retornos FP. La APK usa dos DSOs nuevos para recuperar `37` por `CallIntMethod` y
`CallIntMethodV`; Chromium confirma **270/0**, 575 solicitudes y cero WebSockets. WASM:
20.017.144 bytes (`38c6e47b…`); APK: 28.501 bytes (`26d73bb3…`). La suite raíz con seis exclusiones
termina en 142.062 s y `nativearm64` en 0.122 s. Evidencia:
`docs/evidencia/150-jni-instance-primitives-variadic.md`.

### Entrega anterior: §548 — callbacks DEX de objeto de instancia en sus tres formas

`CallObjectMethod`, `CallObjectMethodV` y `CallObjectMethodA` ejecutan métodos DEX de instancia con
retorno objeto y conservan identidad. La prueba directa decodifica el mismo objeto argumento en las
tres convenciones; la APK usa dos DSOs nuevas y confirma `==` para los tres resultados. Go nativo y
WASM/Node pasan. Chromium termina **270/0**, 592 solicitudes locales y cero WebSockets. WASM:
20.024.654 bytes (`19b787f0…`); APK: 27.251 bytes (`8d8c3955…`). La suite raíz con seis exclusiones
termina en 146.081 s; `nativearm64` en 0.390 s. Evidencia:
`docs/evidencia/149-jni-instance-object-variadic.md`.

### Entrega anterior: §547 — callbacks estáticos DEX de objeto en sus tres formas

`CallStaticObjectMethod`, `CallStaticObjectMethodV` y `CallStaticObjectMethodA` ejecutan métodos
DEX de retorno objeto y conservan la identidad al volver a la DSO. La prueba directa pasa el objeto
por las tres convenciones; la APK usa dos DSOs y confirma `==` para los tres resultados. El modelo
especial de `Bitmap.createBitmap` conserva su Bitmap 3×2. Go nativo y WASM/Node pasan. Chromium
termina **270/0**, 581 solicitudes locales y cero WebSockets. WASM: 20.025.648 bytes
(`7708c63d…`); APK: 25.953 bytes (`867a7181…`). Evidencia:
`docs/evidencia/148-jni-static-object-variadic.md`. La suite raíz con seis exclusiones termina
en 148.075 s; `nativearm64` pasa en 0.167 s.

### Entrega anterior: §546 — llamadas JNI estáticas primitivas en sus tres formas

Las nueve familias `CallStatic*Method`, `CallStatic*MethodV` y `CallStatic*MethodA` validan el
retorno DEX y respetan los bancos ARM64 separados, la promoción C de `float` y la estructura AArch64
`va_list`. Pruebas directas cubren `x3–x7`, `v0–v7`, spills a pila y `jvalue[]`; dos DSOs devuelven
`42` por las variantes base y `V`. Go nativo y WASM/Node pasan. Chromium termina **270/0**, 610
solicitudes locales y cero WebSockets; la suite raíz con seis exclusiones termina en 152.690 s y
`nativearm64` en 0.123 s. WASM: 20.024.106 bytes (`c7931276…`); APK: 24.594 bytes
(`f07575a3…`). Evidencia: `docs/evidencia/147-jni-static-primitive-variadic.md`.

### Entrega anterior: §545 — callback de objeto estático DEX desde una DSO

`CallStaticObjectMethodA` (slot 116) conserva el caso Bitmap y ahora ejecuta métodos estáticos DEX
que devuelven objetos. Una APK hace round trip de un objeto `java.lang.Object`; DEX compara la
referencia nativa con el campo estático y confirma la misma identidad. Las pruebas directas también
cubren `jvalue.l`, retorno null y `Bitmap.createBitmap`. Pasa en Go nativo, WASM/Node, Chromium y la
suite raíz con seis exclusiones: `ok github.com/ajinasokan/apkc 145.813s`; `nativearm64` en 0.092 s.
Chromium termina **270/0**, 602 solicitudes locales, cero WebSockets. WASM: 20.305.592 bytes
(`b98ba5f4…`); APK: 23.303 bytes (`ebf726ae…`); DSO: 4.928 bytes (`8c77056d…`). Evidencia:
`docs/evidencia/146-jni-static-object-callbacks.md`.

### Entrega anterior: §544 — callbacks DEX estáticos para los nueve retornos primitivos

`GetStaticMethodID` se amplía a `CallStaticBoolean/Byte/Char/Short/Int/Long/Float/Double/VoidMethodA`
(slots 119, 122, 125, 128, 131, 134, 137, 140 y 143). El guest valida el descriptor y escribe los retornos en X0, S0 o D0 con el ancho
JNI correspondiente. Tres DSOs de la APK llaman métodos DEX reales y confirman `1`, `2.875` y la
mutación estática `9`; las pruebas directas cubren los nueve tipos y rechazan un descriptor
incompatible. Go nativo, WASM/Node y Chromium pasan. Chromium termina **270/0**, con 602 solicitudes
locales y cero WebSockets. La suite raíz con seis exclusiones termina `ok github.com/ajinasokan/apkc
142.058s`; `nativearm64` pasa en 0.111 s. WASM: 20.298.253 bytes (`bb581451…`); APK: 22.610 bytes
(`3d1dcfbd…`); las tres DSOs: 4.928 bytes cada una. Evidencia:
`docs/evidencia/145-jni-static-primitive-callbacks.md`.

### Entrega anterior: §543 — callback DEX estático `int` desde una DSO

`GetStaticMethodID` (slot 113) y `CallStaticIntMethodA` (slot 131) invocan `sumStatic(II)I` en DEX;
el DSO pasa `11,31` en `jvalue[]` y recibe `42`. Go nativo, WASM/Node y Chromium terminan bien.
Evidencia: `docs/evidencia/144-jni-static-int-callback.md`.

### Entrega anterior: §542 — callbacks DEX `byte`, `char` y `short` desde DSO

`CallByteMethodA` (slot 42), `CallCharMethodA` (slot 45) y `CallShortMethodA` (slot 48) validan sus
descriptores y aplican extensión con signo para `byte`/`short` y sin signo para `char`. DEX entrega
`-128`, `65535` y `-32768`. Pasa en Go nativo, WASM/Node y Chromium. Chromium termina **270/0**, con
602 solicitudes locales y cero WebSockets. WASM: 20.296.507 bytes (`8a2ff2f9…`); APK: 19.951 bytes
(`5e80bd0c…`); cada DSO: 4.928 bytes. La suite raíz con seis exclusiones termina
`ok github.com/ajinasokan/apkc 155.133s`. Evidencia:
`docs/evidencia/143-jni-byte-char-short-callbacks.md`.

### Entrega anterior: §541 — callback DEX `float` desde una DSO

`CallFloatMethodA` (slot 57) invoca `readCallbackFloat()F` y retorna `1.625` en `S0`, interpretando
los bits IEEE-754 de 32 bits de `return`. Pasa en Go nativo, WASM/Node y Chromium. Chromium termina
**270/0**, con 610 solicitudes locales y cero WebSockets. WASM: 20.291.735 bytes (`24b22b77…`);
APK: 18.048 bytes (`75b2ced6…`); DSO: 4.928 bytes (`9d661489…`). La suite raíz con seis
exclusiones externas termina `ok github.com/ajinasokan/apkc 155.725s`. Evidencia:
`docs/evidencia/142-jni-float-callbacks.md`.

### Entrega anterior: §540 — callback DEX `double` desde una DSO

`CallDoubleMethodA` (slot 60) invoca `readCallbackDouble()D` y retorna `3.125` en `D0`. El puente
interpreta el patrón IEEE-754 que DEX devuelve por `return-wide` como `int64`. Pasa en Go nativo,
WASM/Node y Chromium. Chromium termina **270/0**, con 583 solicitudes locales y cero WebSockets.
WASM: 20.288.673 bytes (`016d8616…`); APK: 17.389 bytes (`9946e254…`); DSO: 4.928 bytes
(`43ce93b8…`). La suite raíz con seis exclusiones externas termina `ok github.com/ajinasokan/apkc
150.317s`. Evidencia: `docs/evidencia/141-jni-double-callbacks.md`.

### Entrega anterior: §539 — callback DEX `long` desde una DSO

`CallLongMethodA` pasa `1099511627786` en `jvalue.j`; DEX suma 7 y retorna `1099511627793` sin
truncarlo. Pasa en Go, WASM/Node y Chromium. La matriz de Chromium termina **270/0**, con 588
solicitudes locales y cero WebSockets. WASM: 20.284.943 bytes (`0c4ea5c9…`); APK: 16.739 bytes
(`e6b4ebeb…`); DSO: 4.928 bytes (`f36d179c…`). La suite raíz con seis exclusiones externas
termina `ok github.com/ajinasokan/apkc 142.059s`; `nativearm64` pasa en 0.063 s. Evidencia:
`docs/evidencia/140-jni-long-callbacks.md`.

### Entrega anterior: §538 — retorno booleano por callback JNI

`CallBooleanMethodA` invoca `isPositive(int)` en DEX y confirma `1, 0` para entradas positiva y cero.
La suite raíz termina en 141.420 s con seis exclusiones; Chromium 270/0 con 603 solicitudes locales
y cero WebSockets. Evidencia: `docs/evidencia/139-jni-boolean-callbacks.md`.

Los callbacks estáticos primitivos y de objeto, y todos los callbacks de instancia DEX medidos,
cubren `Method`, `MethodV` y `MethodA`. Siguen pendientes callbacks a APIs Java externas y la
resolución completa de IDs.

### Entrega anterior: §537 — retorno de objeto por callback JNI

`CallObjectMethodA` devuelve a DEX el objeto de `readPayload()` con su identidad preservada. La APK
compara el resultado con la instancia original e imprime `1`. Pasa en Go, WASM/Node y Chromium 270/0;
la suite raíz termina en 136.678 s con seis exclusiones. Evidencia:
`docs/evidencia/138-jni-object-callbacks.md`.

### Entrega anterior: §536 — callbacks Java desde DSO

Una DSO ARM64 usa `GetObjectClass`/`GetMethodID`, invoca `recordNative(int)` por
`CallVoidMethodA` y recupera el campo actualizado mediante `CallIntMethodA`. DEX y Chromium confirman
`37, 37`; la APK termina además en `ArrayStoreException caught by DEX`. La prueba focal DEX/DSO pasa
en Go, WASM/Node y Chromium 270/0, con 571 solicitudes locales y cero WebSockets. WASM:
20.277.138 bytes (`f8a8d555…`); APK: 14.790 bytes (`928017b9…`); DSO callback: 4.928 bytes
(`8f9a143b…`). La suite raíz con seis exclusiones externas termina
`ok github.com/ajinasokan/apkc 138.477s`; `nativearm64` pasa en 0.060 s. Evidencia:
`docs/evidencia/137-jni-callbacks-java-desde-dso.md`.

Límite: solo se implementan `CallVoidMethodA` y `CallIntMethodA` para métodos disponibles en DEX y
receptores `objetoDalvik`; las otras familias `Call*Method`, variantes V y APIs externas siguen
pendientes.

### Entrega anterior: §535 — excepciones JNI pendientes

El guest guarda `ArrayStoreException` cuando una escritura JNI en `Object[]` no es asignable.
`ExceptionCheck`, `ExceptionOccurred` y `ExceptionClear` exponen y limpian el estado; `Throw` y
`ThrowNew` tienen pruebas focales. Al volver de la DSO, el puente entrega la excepción al intérprete
DEX y el `catch (ArrayStoreException)` la captura. Una APK fixture ARM64 pasa en Go nativo,
WASM/Node y Chromium. Chromium termina 270/0, con 597 solicitudes locales y cero WebSockets; la APK
verifica `4.125` y termina con el marcador `ArrayStoreException caught by DEX`. WASM: 20.253.945
bytes (`3ace9414…`); APK: 14.032 bytes (`7eece404…`). La suite raíz con seis exclusiones
por fixtures externos termina `ok github.com/ajinasokan/apkc 137.487s`; `nativearm64` pasa en 0.064 s.
Evidencia: `docs/evidencia/136-jni-excepciones-pendientes-arraystore.md`.

Los límites incluyen excepciones JNI/ART generales, la política de JNI mientras una excepción está
pendiente, constructores/stack traces de Throwable y familias JNI no cubiertas.

### Entrega anterior: §534 — asignabilidad de arrays JNI

El guest conserva la clase dinámica de las referencias en arrays y consulta las superclases e
interfaces del DEX antes de crear o mutar `Object[]`. La APK DEX/DSO escribe `Child` en `Base[]` y
`Marker[]`; una escritura incompatible de `Object` en `String[]` falla sin mutar el slot. La
covarianza anidada permite `String[][]` donde se requiere `Object[][]`. `nativearm64`, la APK y la
suite raíz pasan en Go nativo; las pruebas focales de guest y APK pasan también en WASM/Node. La suite
raíz termina `ok github.com/ajinasokan/apkc 143.542s`, con seis exclusiones por fixtures externos.
Chromium: 270/0, 602 solicitudes locales y cero WebSockets. WASM: 19.931.999 bytes
(`7fc0fbba…`); APK: 13.245 bytes (`e2a65818…`); DSO: 4.928 bytes (`db8fce49…`). Evidencia:
`docs/evidencia/135-jni-arrays-asignabilidad-runtime.md`.

§534 está publicado en el emulador (`dcbfc39cbc9a516638eaadfaeb02f9649922a004`) y Studio
(`a29772a12fd561bfd4677cc27ec368b5b9b55079`); el commit de este padre registra ese gitlink, la
implementación Go y su evidencia. F0 permanece abierto.

### Entrega anterior: §533 — escalares JNI `float`/`double`

AAPCS64 transporta argumentos `float`/`double` mezclados por V0–V7. La DSO recibe `1.5f` y `2.625`,
retorna `4.125` en D0 y DEX verifica el resultado. `nativearm64`, la APK y la suite raíz con seis
exclusiones pasan en Go; la APK también pasa en WASM/Node y Chromium. Chromium termina 270/0, 597
solicitudes locales y cero WebSockets. WASM: 19.922.115 bytes (`49cd4558…`); APK: 12.505 bytes
(`380665f9…`); DSO: 4.928 bytes (`a801e2b8…`). Evidencia:
`docs/evidencia/134-jni-double-escalar.md`. Publicado en el emulador
(`3da465aad8a5cb38b2acbbbeef13a9e666192df6`) y Studio (`3941b98644e895d7d913ad37fd4e88205a290b4c`),
y en el padre (`a7f8489c34e16c79c1a83861a51b5d3e13f85ff3`).

### Entrega anterior: §532 — `NewObjectArray`

`NewObjectArray` crea arrays con tipo y longitud, propaga el elemento inicial y registra el handle en
el frame local. La APK DEX/DSO devuelve `String[]`; DEX verifica longitud 2 e identidad compartida.
`nativearm64`, WASM/Node, suite raíz y Chromium pasan. Evidencia:
`docs/evidencia/133-jni-object-arrays-newobjectarray.md`. Publicado en el emulador (`529f992…`),
Studio (`6162ca2…`) y padre (`27d2dad…`).

### Entrega anterior: §529

`char[]` conserva valor sin signo y `short[]` extiende el signo al volver al DEX; la APK verifica
`65537, 1, -32750, -32750`. Véase `docs/evidencia/130-jni-char-short-arrays.md`. §529 está publicado
en el emulador (`7230530011a2a595eaf44e2fe7124464fbfc16d1`) y en el gitlink de Studio
(`10c37cb97454b611fa14aa107af6cbc63fb3467a`).

### Entrega anterior: §528

`boolean[]` usa el descriptor `[Z`, distinto de `byte[]`, y normaliza cualquier valor JNI no cero a
`JNI_TRUE`. La APK/DSO copia un elemento y DEX confirma el retorno y la mutación. Chromium pasó
270/0 con 602 solicitudes locales y cero WebSockets. Véase `docs/evidencia/129-jni-boolean-arrays.md`.

### Entrega anterior: §527

El guest implementa creación, elementos, regiones y acceso crítico de `long[]`; el puente DEX
mantiene la identidad y copia de vuelta sus cambios. Una APK fixture envía `{4,1099511627786,2}` a
una DSO ARM64: suma 7 con instrucciones de 64 bits y DEX lee `1099511627793` tanto en el retorno
como en el elemento modificado. Las pruebas focales pasan en Go nativo y WASM/Node; Chromium termina
270/0, 588 solicitudes locales y cero WebSockets. WASM: 20.026.189 bytes (SHA-256
`998a3b872c3e35dd25b6366cdb84fde655bb2ecad2794babf6e25c19f6a345c9`); APK: 8.208 bytes (SHA-256
`1412e24cf0a2ed3f5909c02805abe086ad451005e249b91ef52cb448ae12fb3f`). Faltan los otros tipos de
arreglos primitivos, arrays creados/devueltos desde JNI y excepciones ART. Evidencia:
`docs/evidencia/128-jni-long-arrays.md`.

§527 está publicado en el emulador (`e458564fe15fd1ffef77a31171982049cd54c5e5`) y en el gitlink de
Studio (`1fca2d945b32fb3fb830733e060172346bf94f10`).

### Entrega anterior: §526

El guest añade las APIs JNI de `int[]`: creación, longitud, elementos, regiones y acceso crítico.
El puente comparte la misma matriz entre DEX y la DSO ARM64, y copia sus cambios de regreso. La
fixture APK recibe `{4,10,2}`, suma 7 al índice 1 y entrega `17` como retorno y como lectura DEX
posterior. Las pruebas focales pasan en Go nativo y WASM/Node; Chromium termina 270/0, 575
solicitudes del mismo origen y cero WebSockets. El WASM de producción mide 19.981.038 bytes
(SHA-256 `9baf95aa0c0ba92ea46e9622c5432ba388a1fd7d4f5ad60af921145cf9370831`); la APK mide 7.581
bytes (SHA-256 `96a6c26360ad3852682ede090db0cefc251682c2506a1654e3c1460e60db8e7d`). La integración
solo cubre `int[]`; los otros arreglos primitivos, arrays creados/devueltos por JNI y excepciones ART
siguen pendientes. Evidencia: `docs/evidencia/127-jni-int-arrays.md`.

§526 está publicado en el emulador (`03b0feac0102f1bde5ba8d58e9ef93a4548e34d3`) y en el gitlink de
Studio (`24e2701377e806927a9804e2ccfab5f8fd8c8cfe`).

### Entrega anterior: §525

El guest instala `Get/SetBooleanField`, `ByteField`, `CharField`, `ShortField`, `FloatField` y
`DoubleField` en slots de instancia y estáticos. Los tests directos verifican los seis tipos en ambos
modos, con signo, truncado y bits IEEE-754. La APK DEX integra una DSO ARM64 que incrementa el
campo `byte` desde 126: devuelve `127, -128` y conserva el wrap al leerlo desde DEX. Go nativo y
WASM/Node pasan los tests directos y la fixture integrada. Chromium termina 270/0, 632 solicitudes
del mismo origen y cero WebSockets. El WASM de producción mide 19.939.644 bytes (SHA-256
`93b3fcf180f7957e222eacf48349b3adb0719969c589e66858abf5daac693f9e`); la APK mide 6.964 bytes
(SHA-256 `0ce6dbcb0ec15f736617bb44d4a52573fda5b3683e58b0606719446c830d8f23`). La suite Go amplia
no se repitió para este slice. La DSO de APK solo cubre `byte` de instancia; el resto se prueba por
slots directos. Las APIs de arreglos primitivos, llamadas JNI generales y excepciones ART siguen
pendientes. Evidencia: `docs/evidencia/126-jni-campos-primitivos.md`.

§525 está publicado en el emulador (`6dffd1f097539deac8487b3f2c527c968cbece65`) y en el gitlink de
Studio (`1ba67fafaa528124cfb152f03a18e579b05e18c5`).

## Actualizaciones anteriores al 2026-12-01

### Entrega más reciente: §498

Se convirtió como oráculo externo un fixture AAB público de `google/bundletool` 1.18.3. `bundletool`
validó el bundle, creó una APK universal y extrajo splits para dos perfiles; apksigner verificó las
trece APKs y los hashes de las `.so` ARM64/x86_64 coincidieron con el AAB. El lector Go ahora soporta
varios paquetes ARSC, pools locales, `typeIdOffset` y `RES_TABLE_LIBRARY`; los previews nativo/WASM
de la universal devolvieron el mismo modelo (un nodo, cinco `.so`). Esto no integra la importación
directa de AAB ni ejecuta ART/JNI. Evidencia: `docs/evidencia/99-aab-externo-multipaq.md`.

### Entrega anterior: §497

La misma APK de §496 se leyó por el preview WASM a través del shim Node. El objeto `nativos` coincide
con el preview nativo y el shim informó 91.38944 ms para la operación completa. Esto no ejecuta JNI,
no usa Chromium y no prueba carga en ART/Bionic. Evidencia: `docs/evidencia/98-wasm-preview-apk-real-nativa.md`.

### Entrega anterior: §496

Se generó un APK temporal con `apkc build --linker go --compiler go --signer go`, dentro de él se
empaquetó la `.so` C real y se verificaron firmas v1–v4. `apkc preview` publicó los metadatos
esperados; el hash de la biblioteca extraída coincide con el binario. APK SHA-256
`7ff82cf915dcd69751bab69f494071ae46a6ceae4c80bd2b4c7c71e403ce6ce6`. Evidencia:
`docs/evidencia/97-apk-real-con-lib-nativa.md`. La biblioteca usa glibc de Linux, no Bionic, y no se
instaló ni ejecutó bajo ART.

### Entrega anterior: §495

Medí el análisis de metadatos de la `.so` real de §493: 35.9–40.3 µs nativo y 132–240 µs en WASM,
con 194 asignaciones y ~76 KB por corrida (§495). El test es optativo y usa
`APKC_ELF_FIXTURE=/tmp/apkc-elf-real/libfixture.so`. Intenté instalar emulator/platform-tools/imagen
Android 34; el nuevo `android-cli` quedó nueve minutos sin progreso ni paquetes y se detuvo. No hay
KVM, adb, emulator, cross-compiler ARM64 ni QEMU disponibles, así que ART queda pendiente.
Evidencia: `docs/evidencia/96-benchmark-elf-native-wasm.md`; pin emulador
`a7220d3f545726db9c9199c897bd82cf2180802f`, Studio `25183109dffc2cefb14018f01f3fe3ef1cfe0766`.

### Entrega anterior: §494

El control de F6.3 cargó la `.so` de prueba con `dlopen`, encontró ambos símbolos mediante `dlsym`
y ejecutó las funciones en el host: `JNI_OnLoad=0x00010006`, `ping(35)=42`. Esto verifica el ELF y
su dependencia glibc en Linux x86-64 solamente; no ejecuta Android, ART, Bionic ni un `JNIEnv` real.
Evidencia: `docs/evidencia/95-spike-dlopen-host.md`. F6.3 sigue en curso: falta comparar las tres
arquitecturas de runtime y medir en Android; F6.4 requiere ARM64, pero el entorno no tiene
`adb`/`emulator`, cross-compiler ni QEMU.

### Entrega anterior: §493

F6 inspecciona `DT_NEEDED`, presencia de `JNI_OnLoad` y símbolos `Java_*` de bibliotecas pequeñas.
El tope es 1 MiB por archivo y 4 MiB acumulados por APK; nombres y listas también están acotados.
Una `.so` C de host dio `libc.so.6`, `JNI_OnLoad` y `Java_org_example_Native_ping`, coincidiendo
con `readelf` y `nm`. Evidencia: `docs/evidencia/94-elf-dependencias-simbolos.md`; emulador
`35cbd831267ae78637428b4438c9000d88969d8b`, Studio `6fdeebb4fdfa2d382ece5c8cb2e5195ee303e774`.

Pasaron Go focal, prueba opcional con el ELF real (`0.004 s`), build WASM y `node prueba.js`. La
biblioteca de oráculo usa glibc y no es una `.so` Android; el parser no carga ni ejecuta JNI. No se
probaron APK reales, ART, Chromium, la suite completa, el gate ni `e2e.sh`. El siguiente paso de F6
es evaluar opciones de ejecución JNI con una biblioteca mínima y medir su coste y límites.

### Entrega anterior: §492

F6 agrega una inspección limitada de las cabeceras ELF que vienen en `lib/<abi>/*.so`: lee como
máximo 64 bytes, comprueba clase, endian, máquina, versión, tamaño de cabecera y `ET_DYN`, y publica
`compatible`, `mismatch`, `malformada` o `no_inspeccionada`. Registro distingue esos estados y aclara
que coincidir con la ABI de la ruta no valida que Android pueda cargar la biblioteca. Evidencia:
`docs/evidencia/93-cabecera-elf-abi.md`; emulador
`8202ce261b4da3d5f6219962ddae11ab72f7232f`, Studio `11d5920a4d25d4c0a6e625574d75989b9303b2c4`.

Pasaron la prueba Go focal (0.004 s), el build WASM y `node prueba.js`. La fixture incluye ZIP con
CRC roto después del header y ELF32/ELF64 que cubren coincidencias, clase/endian/máquina/tipo
discordantes, formato malformado y ABI desconocida. No se abrió una APK real ni se ejecutó JNI, ART,
Chromium, la suite completa, el gate o `e2e.sh`. El siguiente paso F6 es inspeccionar de forma
acotada dependencias y símbolos de una biblioteca propia; F0, Compose general, Kotlin fuente y AAB
ajeno siguen abiertos.

### Entrega anterior: §491

F0: Studio deja de filtrar todos los diagnósticos y cortes por cada aviso. Un índice `Map` agrupa
los diagnósticos por mensaje y conserva la categoría y callers distintos; un `Set` identifica avisos
de corte. El coste esperado del pintado pasa de recorridos aviso×diagnósticos/cortes a pasadas
lineales sobre las listas y búsquedas por clave. Evidencia:
`docs/evidencia/92-index-diagnosticos-panel.md`; emulador `5ac7cb16432d0f0cd4368e9711a6a683fe07dee9`, Studio `b2593aa975b2d799f891a8379105e57c93e050e5`.

`node prueba.js` pasa con el control de categoría, dos callers y duplicado de contexto, más un lote
sintético de 24.576 diagnósticos. No se ejecutó Chromium ni una sesión Android real; no se corrieron
gate, `e2e.sh` ni publicación. F0 sigue abierto por fixtures reales; F3 Kotlin/Compose, F2.2 AAB
ajenos y F6 JNI siguen pendientes.

### Entrega anterior: §490

F0 corrige la atribución de avisos API: el origen ahora es el owner del `method_id` DEX aunque el
stub se encuentre al recorrer la jerarquía del receptor. La falsación con una llamada heredada de
`LifecycleOwner.getLifecycle()` fallaba antes con `MainActivity` como origen y pasa con el owner
correcto. Los avisos de proveedores `ServiceLoader` conservan el descriptor del proveedor.
Evidencia: `docs/evidencia/91-diagnostico-owner-api.md`; emulador `5ac7cb16432d0f0cd4368e9711a6a683fe07dee9`, Studio `eda345635abc76dde59d36a483017c264f8d7648` y
gitlink anidado alineado.

Pasaron Go focal de Lifecycle/SavedState/ServiceLoader (`0.012s`) y build WASM; el control negativo
falló antes de la corrección como se esperaba. El fixture es DEX sintético: no se repitió contra la
APK real de F-Droid y no hubo ART, captura, Chromium, suite completa, gate ni `e2e.sh`. F0 sigue
abierto hasta tener artefactos reales repetibles; F3 Kotlin/Compose, F2.2 AAB ajenos y F6 JNI siguen
pendientes.

### Entrega anterior: §489

F7 sube el contrato de preview a v2 y publica perfil visual, pantalla 360×640 dp, 160 dpi, locale,
runtime del modelo y `nivelApi: null`; Studio conserva v0/v1, valida v2 y rechaza versiones futuras.
Evidencia: `docs/evidencia/90-preview-configuracion-v2.md`; emulador `30b177b086f064997c16fea2cea31e5261ff7e99`,
Studio `07de15553b21216c0bb6e5dbf930114ec45f8785` y gitlink anidado alineado.

Pasaron Go focal (`0.021s`), build WASM y `node prueba.js`. `node prueba-pestana.js` no arrancó por
faltar `APK_EJEMPLO` y `KS_EJEMPLO`; no cuenta como pasada. No hay dispositivo Android en el entorno
(`adb`/`emulator` no instalados), así que no hubo ART ni captura. Siguiente en F7: contrato de
resultado de build y perfiles seleccionables; para F4 sigue pendiente comparar los slices XML con ART.
F0, Compose general, Kotlin fuente, AAB ajeno y JNI siguen abiertos.

### Entrega anterior: §488

F4 agrega al lector de drawables el item sin `state_*` de un selector XML cuando contiene un
`<shape><solid>`. Ese color llega al JSON como `fondo`; los items condicionados no se toman como
predeterminados. Se conserva el `<shape>` de raíz. Evidencia:
`docs/evidencia/89-selector-shape-default.md`; emulador
`dfcc4ef757b34c0dd2d920d66d53bda7698603e5`, Studio `35e63091a198dc7c1df8846d0eddadc7b685ad02`,
con el gitlink anidado alineado.

El test JSON con item `pressed` rojo y fallback verde pasó junto al control de `<shape>` raíz y la
decodificación JPEG/WebP (`0.029s`); el build WASM pasó. El control negativo falló como se esperaba
cuando se desactivó el selector. No hay captura ART ni prueba de estados dinámicos, suite completa,
Chromium, gate, `e2e.sh`, publicación web o push. Siguiente en F4: comparar los slices XML con ART y
capturas reales; después ampliar los estados del selector. F7 conserva el contrato de resultado de
build y el perfil del dispositivo, F2.2 los AAB ajenos y F0 sigue abierto.

### Entrega anterior: §487

F4 añade la regla `RelativeLayout android:layout_alignParentBottom`: coloca el borde del hijo
descontando el padding inferior del padre y el margen inferior del hijo. El fixture sintético espera
`{X: 8, Y: 607, Ancho: 40, Alto: 20}` para un padre 360×640 con padding 8 y margen 5. Evidencia:
`docs/evidencia/88-relative-align-parent-bottom.md`; emulador
`529d4f2916c80b5f25763af326ee162492993cf6`, Studio `4a0ae1d2373410a5254e60ff8a5940c3254dd330`,
con el gitlink anidado alineado.

Pasaron los tests geométricos focales (`0.007s`) y el build WASM; no se comparó con ART ni se generó
captura real, así que la regla no se da por visualmente equivalente a Android. No se corrieron la
suite completa, Chromium, gate, `e2e.sh`, publicación web ni push. Siguiente en F4: selector XML con
`<shape>` predeterminado, con oráculo Android pendiente; F7 conserva pendiente versionar resultados
de build y perfil del dispositivo, y F2.2 investigar AAB ajeno y splits. F0 sigue abierto.

### Entrega anterior: §486

F7 añade `contractVersion: 1` a todos los modelos de preview y los errores de sesión. Studio reconoce
los modelos v1, mantiene el JSON histórico sin versión como v0 y rechaza versiones futuras que no
conoce. La interfaz del modelo aún no separa build results ni fija API/configuración del dispositivo.
Evidencia: `docs/evidencia/87-preview-contrato-versionado.md`; emulador `9f87c0437564ca211e5668e96d847974e350dbe8`,
Studio `45a2c3801d1af8f53857f43c2ef8a8d0bf7b551f`, con el gitlink anidado actualizado en ese commit.

La verificación pasó: Go focal (`0.010s`), suite Go filtrada `182.121s` (seis casos con fixtures
ausentes excluidos), WASM, `node prueba.js` y Chromium (`269 comprobaciones bien, 0 mal`, 623
peticiones locales, cero WebSockets). La corrida sin filtrar sigue bloqueada por el stub AOSP
completo, el APK real de F-Droid y el JSON histórico de evidencia. F2.1 sigue medido en §485:
construye la APK compañera del AAB propio y la ofrece al preview. El onboarding está en revisión 5 y
requiere revisión/publicación desde configuración; no se aplicó ni publicó. No hubo gate, `e2e.sh`,
publicación web ni push. F0 permanece abierto. Siguiente trabajo: versionar resultados de build y
perfil del dispositivo (F7), y medir conversión de AAB ajenos y sus splits (F2.2).

### Entrega anterior: §485

F2.1 añade `--aab-apk` y una casilla en Studio para generar `build/app-companion.apk` desde el mismo
plan Go que `app.aab`. La compañera conserva caché incremental separada y no pisa `build/app.apk`;
Studio verifica y ofrece ambos paquetes, guarda la compañera como última APK y la abre en preview.
Go confirma DEX igual y manifiesto/recursos derivados de las mismas entradas compiladas; Chromium
pasó `269/0`. Evidencia: `docs/evidencia/86-aab-apk-companera.md`; Studio
`a8783bb72b090bdb375ee12800e7a1e08817afa8`.

### Entrega anterior: §484

El slice de ServiceLoader valida proveedores DEX, ejecuta el constructor, conserva causas Java y
protege inicialización, snapshots y hot swap. Evidencia:
`docs/evidencia/85-serviceloader-proveedores.md`; emulador
`4f787c280ebc6baf303e8e0b08f14c5c38182b16`, Studio `98d0f74e41a3b59a0e1f930a5b06d9fcc12b7fcf`.

La iteración local tipa rechazos explícitos (`api-rechazada`) y aproximaciones de metadatos JVM y
Lifecycle/SavedState (`api-aproximada`); Registro muestra firma, actividad y caller. Evidencia
§481-§483: emulador `93f2588c5ae0064be6dce8246d5201980b4d4f27`, Studio
`bf195d585fa524a2f25ec3419b77b5a206a92399`; el padre actualiza su gitlink en esta misma iteración.
Go focal pasó (`0.005s`), `node prueba.js` terminó en orden, WASM construyó y Chromium terminó en
`267 comprobaciones bien, 0 mal`. La corrida previa `264/3` sigue sin detalle conservado ni
reproducción; se mantiene abierta como posible intermitencia del harness. F0 sigue abierto para las
demás aproximaciones, rechazos y fixtures/hashes de APKs reales; no se ejecutó el gate general ni se
hizo push.

## 1. Repos, SHAs y estado

Comandos ejecutados sobre `/home/leonisauro/Develop/Go/apkc-web` (padre) y sus submódulos:

```
git rev-parse --short HEAD                  → 3a5f557 (al cortar; desde entonces hay commits locales sin empujar; ver git status -sb)
git status -sb                              → ## web...origin/web
git rev-list --count @{u}..HEAD             → 0 (al cortar; ver git status -sb para el recuento actual)
git ls-tree HEAD studio                     → 160000 commit 4a17f84	studio
git ls-tree HEAD apkc-emulador              → (vacío; el padre no guarda pin espejo, regla 14)
git -C studio rev-parse --short HEAD        → 4a17f84
git -C studio status -sb                    → ## emulador-sin-topes...origin/emulador-sin-topes
git -C studio rev-list --count @{u}..HEAD   → 0
git -C studio ls-tree HEAD apkc-emulador    → 160000 commit 4117a8f6d4cdbab896e82b6f89b29a2cc00d54f6 apkc-emulador
git -C apkc-emulador rev-parse HEAD         → (histórico §356/§357: 563e991…; hoy no aplica, directorio retirado)
git -C apkc-emulador status -sb             → (histórico §356/§357: ## HEAD (no branch))
git -C apkc-emulador rev-list --count @{u}..HEAD → (histórico: fatal … rc 128; hoy no aplica)
git -C studio rev-parse --short HEAD:apkc-emulador → 4117a8f

# estado verificado antes del commit documental de §368 (2026-11-25), ejecutado aquí:
git rev-parse --short HEAD                        → 5b9d5e4
git ls-tree HEAD studio                           → 160000 commit 6cf42c1d50409fab5426715d96d7bc383ae6fb8b	studio
git -C studio rev-parse --short HEAD              → 6cf42c1
git -C studio status -sb                          → ## HEAD (no branch)
git -C studio ls-tree HEAD apkc-emulador          → 160000 commit a2a6c29111783ee09f6e74729c4b303b0dd8242d	apkc-emulador
git -C studio rev-parse HEAD:apkc-emulador        → a2a6c29111783ee09f6e74729c4b303b0dd8242d
```

El emulador está en `HEAD` desconectado y sin rama, así que no tiene `@{u}`: su «ahead» es
**incierto** por diseño, no un fallo. Las líneas del bloque que conservan `563e991` son el registro
histórico de §356/§357: en §356 el pin del emulador era `563e991`; tras §358 el gitlink anidado de
`studio` apunta a `4117a8f` (regla 14) y el padre no guarda pin espejo.

Actualización (§358, push ejecutado): el pin de entonces pasó a `4117a8f`
(`git -C studio rev-parse --short HEAD:apkc-emulador`), subido en el mismo commit que el emulador.
Los rangos empujados fueron emulador `563e991..4117a8f` → `origin/emulador-modulo`, studio
`e30d3ad..4a17f84` → `origin/emulador-sin-topes` y padre `8ea01c3..3a5f557` → `origin/web`; padre
y studio quedan con `rev-list --count @{u}..HEAD` a cero.
Actualización (§368, sin push en esa sesión; registro histórico): el pin vigente entonces era
`a2a6c29111783ee09f6e74729c4b303b0dd8242d`, subido en el mismo commit del emulador al integrar
C → B → D → E; los rangos de §358 quedan como registro del push anterior.
Actualización (familia de red, commit `3dbf574`): el pin pasó a `c448442…`; la nota de §368 queda
como registro histórico. Guardia ejecutada aquí: `git -C studio rev-parse HEAD:apkc-emulador` →
`c4484424140b13baef66d5d72f54bc4b2ec886cd` (y `git -C studio ls-tree HEAD apkc-emulador` →
`160000 commit c4484424140b13baef66d5d72f54bc4b2ec886cd apkc-emulador`).
Actualización (lote integrado, commit `1e1bb03` en `web`, `d592102` en `studio`): el pin pasó a
`6a207cdc7204256bb6fc2da2701320dfad603056`, guardia ejecutada aquí con
`git -C studio rev-parse HEAD:apkc-emulador`. La nota de la familia de red queda como registro
histórico. Actualización (integración final, commit `688a7ad`): el pin pasó a
`a83ebcd5654475c00bc2f52c134497e64190b646`, guardia ejecutada aquí con
`git -C studio rev-parse HEAD:apkc-emulador`; hoy es registro histórico. Actualización (esquema de
colores de Termux, commit `84a7b90`): el pin pasó a
`bf7477e7feef577a9ea554120a5b07d824274dde`, con cherry-pick del mismo SHA en
`studio/apkc-emulador`, gitlink de studio `ed39a58f29f89f445b45f4a0181fcbbb813b774f` y guardia
`git -C studio rev-parse HEAD:apkc-emulador` → `bf7477e…`. La nota de la integración final queda como
registro histórico fechado.
Actualización (lote Boolean/gestor, commit `c179a0b`): el pin pasó a
`2a42a846a87df44d66178ca9000aabdc764d9a04`, con los cherry-picks `f33bfdb`, `7213e25`, `6d84fcf` y
`2a42a84` en `studio/apkc-emulador`, el gitlink de studio
`a4d8f434988bf55391d5c647613e709e6199f82c` y la guardia `git -C studio rev-parse HEAD:apkc-emulador`
→ `2a42a84…`. La nota del esquema de colores queda como registro histórico fechado.
Actualización (filas del gestor, commit `69e798c`): el pin pasó a
`0c01986d356c6eeb20a20809e5b96c74468d34ae`, con el cherry-pick del mismo SHA del commit `fd1e5ac`
sobre `2a42a84` en `studio/apkc-emulador`, el gitlink de studio
`a7e5ec847b934678aa3ab096a9d8cac077157555` y la guardia `git -C studio rev-parse HEAD:apkc-emulador`
→ `0c01986…`. La nota del lote Boolean/gestor queda como registro histórico fechado.
Actualización (LayoutParams de Termux, commit `acc7d44`): el pin pasó a
`c54e55114568b05947170a879f989e550b6766ee`, con el cherry-pick del mismo SHA del commit `0c17130`
sobre `0c01986` en `studio/apkc-emulador`, el gitlink de studio
`b54a0b4342356657ecafbdf3d7e19293a332a6dc` y la guardia `git -C studio rev-parse HEAD:apkc-emulador`
→ `c54e551…`. La nota de las filas del gestor queda como registro histórico fechado.
**Pin vigente hoy**: `5ac7cb16432d0f0cd4368e9711a6a683fe07dee9`, con el gitlink `HEAD:studio`
`b2593aa975b2d799f891a8379105e57c93e050e5`, según la guardia de la regla 14 (`AGENTS.md`). Todo lo
anterior en este bloque es registro histórico fechado, no estado vigente.

## 2. Hecho y verificado (en su capa: node, Go y sitio empaquetado)

- **Separación del emulador (§350)**: 59 commits importados con `subtree split --ignore-joins`, 34
  ficheros `preview*.go`, wasm byte a byte con el del árbol anterior y el mismo JSON de `preview`
  (`pasos: 22`). `docs/evidencia/23-emulador-modulo.md:1-94`.
- **Materialización gobernada (§351)**: `sh tools/materializar-emulador.sh` da «materializados 34
  ficheros preview*.go»; los 34 `cmp` mudos, seis hooks y la falsación que falla en el byte 121.
  `docs/evidencia/23-emulador-modulo.md:95-146`.
- **Pestaña intacta (§352)**: `go test -count=1 ./...` → `ok github.com/ajinasokan/apkc 260.651s`,
  wasm compilado con `GOOS=js GOARCH=wasm CGO_ENABLED=0` y `node prueba.js` → «prueba: todo en orden».
  `docs/evidencia/23-emulador-modulo.md:147-177`.
- **Cambio de propietario del gitlink (§356)**: la fuente canónica pasa a `studio/apkc-emulador`, el
  padre conserva el pin espejo, un único resolvedor sirve a los nueve guiones de `banco/`, los 34
  `cmp` siguen intactos, la suite Go da `248,739 s`, el wasm servido es `1c2f521b…` y el sitio
  empaquetado no lleva `*.go`, `.gitmodules` ni el directorio del submódulo. El push a `apkc-studio`
  (`e9274dd..a4e983c`) fue autorizado y ejecutado. `docs/evidencia/24-studio-emulador-submodulo.md:3`.
- **Fidelidad F0-F4 (§334-§339)**: medición propia en node y Go, `gofmt -l` sin salida, siete
  `node --check` mudos y `prueba: todo en orden`, con los focales `TestElPreviewPintaDosNotas`,
  `TestElPreviewPintaUnaListaConSuAdaptador` y los de sesión en verde (`rc=0`).
  `docs/evidencia/21-emulador-fiel.md:238-264`. La mitad CDP y Droidloom sigue en verificación
  (`docs/plan.md:66`).
- **Paneles flotantes (§340-§347)**: los seis commits del submódulo (`19d92b9`, `e31b073`, `08e747b`,
  `c0727b6`, `c2215f2`, `b0d16c9`) y la persistencia (`12b98f9`); sobre el árbol final, tres
  `node --check` mudos y `prueba: todo en orden`, código 0. `docs/evidencia/22-panels-flotantes.md:69-98`.
- **CAs oficiales de WISP (§349)**: bundle extraído del `cacert.pem` de curl con `curl -fSL`, 3487 B
  y sha256 `c2b67c490da9b82d68b77f88c924288faa78fcc66077088c530921053ff19a2c`, fijado en
  `studio/cas-wisp.js`. La licencia se confirmó por escrito: MPL 2.0 según la sección «CA certificate
  store license» de `curl.se/docs/caextract.html` y Mozilla Root Store Policy v3.1, sección 1; ambas
  son licencias libres. `docs/evidencia/23-wisp-cas-oficiales.md:214-248`.
- **Hot swap Go+JS (§238, §249, §295)**: identidad y estado conservados al cambiar el método, firma
  automática que deriva `MainActivity$1.onClick` (commit del submódulo `677af8e`), puente
  `apkcWisp/1` en wasm y proxy página-worker; timeline medido `["Pulsos: 0","1","2","3","4","4","9"]`.
  `docs/situacion.md:731-746`.
- **Cronómetro y reloj en sesión (§212, §291-§292, §333, §348)**: reloj lógico sin `Thread.sleep`,
  `--avanzar` y bombeo del cronómetro en la matriz D6 reejecutada sobre `a41db75`; navegación viva
  entre actividades en `6496918` (`fix(sesion): navega entre actividades y publica el recorrido de
  pantallas`). `docs/situacion.md:776-788` y `docs/situacion.md:822-840`.
- **D7 (§348)**: la corrección de `6496918` y su CDP de 247 comprobaciones bien, 0 mal, sobre
  `~/.cache/apkc-web/tmp/cdp-d7.log:262`; el reclamo del «40» sigue sin reproducción y no se cuenta
  como cerrado. `docs/situacion.md:832-840`.
- **Lienzo, selectores y ApkShare (§256-§258, §287, §298, §310)**: el dex de las seis clases de
  ApkShare byte a byte, la numeración de anónimas cerrada, el lienzo con coordenadas y colores reales
  y ApkShare compilando con `--compiler go --linker go`, con y sin `--inc` (21 clases, dex de 16504 B
  idéntico, APK `apksigner verify` con v1/v2/v3 `true`). `docs/situacion.md:759` y §256-§258.
- **D2-D6 (§329-§333)**: coste real de `check`, asignación cualificada, columna del parser, decisión
  de sesión persistente incierta y matriz Java/XML; las filas 1-7 de la matriz medidas en node sobre
  el árbol reconciliado y la 8 `incierto` en CDP. `docs/plan.md:57` y `docs/evidencia/11-emulador-check.md:1439`.
- **Corrección del `jarindice`**: el commit `a46c2fe` repara el fixture que medía 416 frente a 414.
  Verificado ahora con (`cwd=…/apkc`, Go 1.24.0 fijado):
  `PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH GOROOT=/home/leonisauro/sdk/go1.24.0 tcr -c 2 -m 1536M -r 256M -- go test -count=1 -run TestIndiceDelJarSeReutilizaYSeInvalida -v .`
  → `--- PASS: TestIndiceDelJarSeReutilizaYSeInvalida (0.00s)` / `PASS` /
  `ok  	github.com/ajinasokan/apkc	0.007s`.
- **Fase A de dex reales (§355)**: tuplas byte a byte extraídas de los APK — valor `0x17` con índice
  little-endian `0b 7e` (`_COROUTINE`), cola de `SpacerKt` (4 valores para 8 campos) rellena con
  `VALUE_NULL`, y sustituto suelto `ed a0 80` convertido en un solo `U+FFFD` (MUTF-8 18/20)—. Tests
  focales y suite en verde, escritor de dex con el mismo SHA; los tres `preview` pasan de
  `pasos:0` a **292, 286 y 207**. `docs/evidencia/15-apps-reales.md:71-177`.
- **Registro de §358, §365 y §366**: apuntan, no re-miden. §358 cierra el opcode 0x1d/0x1e en los tres
  APK, §365 fija la capa wasm final (0 FAIL/871 PASS/30 SKIP, rc 0) y §366 la línea base pre-D del
  cuarto APK; ninguna de las cuatro apps se da por funcionando y §366 no se fusiona con §361.
  Índice en `docs/evidencia.md:365-367`; fuentes en `docs/evidencia/15-apps-reales.md` y
  `docs/evidencia/14-banco-wisp-lienzo.md`.
- **Quinta APK registrada como caso negativo (§367)**:
  `org.quentin_bettoum.librememorygame_9.apk` (sha256 `df049866…`) queda en el corpus con `pasos:333`,
  `nodos=2`, `layout=res/layout/custom_dialog.xml` y `ejecucion.error` con
  `Thread.getStackTrace sobre un objeto nulo`; etiqueta «solo envoltorio, sin lógica Godot». No se da
  por funcionando ni se cuenta como app cubierta. Índice en `docs/evidencia.md`; medición en
  `docs/evidencia/15-apps-reales.md`.
- **C, B, D y E integrados (§359-§362, §368)**: C `98cedf1` (lanzadora y layout del manifiesto,
  centinela `sin-layout-xml:`), B `28c22de` (`classes2.dex`/`classes20.dex` con descriptor del
  manifiesto), D `376def6` (12 stubs, avisos de familia 12 → 0 en el cuarto APK) y E1 `77dc8e5` /
  E2 `a2a6c29` (tema por id de atributo, en `preview.go:1019-1071`), con `4d4dbd9` y `6cf42c1` en
  `studio`. Los conflictos se resolvieron conservando los cinco frentes. Cada frente tiene su
  medición en `docs/evidencia/15-apps-reales.md`; las cifras de suite son propias de cada frente
  (`460.631s`, `210.695s`, `438.144s` y `505.205s`).
- **Suite integrada en verde (§368)**: re-ejecutada con `-count=1` sobre el HEAD integrado
  `5b9d5e4`, `go test -count=1 ./...` → `ok github.com/ajinasokan/apkc 196.940s`, rc 0, 0 `FAIL`,
  0 `FAIL`. Los cinco JSON de la corrida están en `~/.cache/apkc-web/integracion/`: F-Droid con
  `org.fdroid.MainActivity`/`layout=''`/centinela, NewPipe con `res/v9.xml`/6 nodos, Termux con
  `activity_termux.xml`/13 nodos, el gestor con `error=None`/0 avisos de familia/`res/R5.xml`/30
  nodos y Libre Memory Game con el mismo error de `§367`/`layout=''`/1 nodo/6 avisos. Ninguna de las
  cinco APK se da por funcionando. El preview local sirve el HEAD integrado (wasm `dc29af669c…`);
  el valor concreto se lee en `~/.cache/apkc-web/preview-automatica/vigilante.log`. CDP, gate y
  publicación siguen sin ejecutar.

## 3. En verificación o no hecho

- CDP y chromium: no ejecutados en el frente de paneles ni en el de fidelidad; `prueba-pestana.js` y
  `prueba-sitio.js` no corrieron en §347/§352; `docs/plan.md:66` y `docs/plan.md:67`.
- `studio/e2e.sh`: **en verificación** en `docs/plan.md:60`; la corrida sobre el árbol final dio
  `e2e: 1 problemas` con `253 comprobaciones bien, 3 mal`, sin `TypeError` en el log del gate
  (§299). La prueba focal dejó `256 comprobaciones bien, 0 mal`, pero el gate completo no se repitió.
- `tools/entorno.sh gate`, CI y `surge . publish`: sin ejecutar; sitio público de este árbol **no
  publicado**. `empaquetar no es publicar` (regla 11).
- Fidelidad 1:1 del emulador (§334-§339) y separación en su mitad CDP/gate: **en verificación** en
  `docs/plan.md:66-67`. D5 y la fila 8 de D6 siguen `incierto` en `docs/plan.md:57`.
- Ninguna de las cinco APK reales se da por funcionando. Las tres primeras dejaron los layouts
  falsos de `§354` atrás: tras integrar C y E, F-Droid declara `sin-layout-xml:` con un solo
  `FrameLayout` (§359), NewPipe da `res/v9.xml` de 6 nodos y Termux
  `res/layout/activity_termux.xml` de 13 (§368); las cuatro y quinta APK dan `res/R5.xml`/30 nodos
  y `layout=''`/1 nodo respectivamente. C, B, D y E están hechos en capa Go/node (§359-§362), pero
  CDP, gate y publicación siguen sin ejecutar (regla 11).

## 4. Frente en marcha ahora (2026-12-01): F0, F2 y F7

El frente activo es completar **F0**, sin afirmar que el emulador ya cubre cualquier APK. §476-§480
añadieron inventario DEX, metadatos `.so`, causas estructuradas de corte, diagnósticos de API sin
stub e intentos `System.load*` relacionados con nombres y ABI. El último cambio conserva callers,
actividad y estado no cargado en Registro, instantáneas y sesiones vivas; pasó cinco tests Go focales,
`node prueba.js`, build WASM y Chromium (`265 comprobaciones bien, 0 mal`). F2.1 ya genera y
previsualiza una APK compañera de AAB propio (§485), y F7 versiona el preview (§486). F0 sigue abierto
por categorías de aproximación/rechazo y fixtures/hash repetibles. Las siguientes fronteras son la
conversión de AAB ajenos/splits y el contrato versionado del resultado de build; Kotlin, Compose y la
semántica Java/Dalvik siguen pendientes de medición con fixtures reales.

El pin vigente de la regla 14 **en aquel momento** era `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac`
(`git -C studio rev-parse HEAD:apkc-emulador` → `6e85f44…`, ejecutado y anotado), vigente tras integrar ApkShare; hoy es registro histórico y el vigente se da al final de este bloque; `b7854d6ad010518676e42f0090914c53eba89fda` queda como registro histórico fechado; `bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, `3627870852d551d954c59039de25c6c4b89048c0`, `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, `c0e60ca39ee746abb5350fe4d6533de683d7467f` y `9a6ec572fc72dcb374e692d094b627b1960c8efc` quedan como registros históricos fechados. Actualización (familia de red, commit `3dbf574`): el pin pasó a `c448442…`; la nota de
§368 queda como registro histórico. Actualización (lote integrado, commit `1e1bb03`): el pin pasó a
`6a207cd…`. Actualización (integración final, commit `688a7ad`): el pin pasó a `a83ebcd…`.
Actualización (esquema de colores de Termux, commit `84a7b90`): el pin pasó a `bf7477e…`.
Actualización (lote Boolean/gestor, commit `c179a0b`): el pin pasó a `2a42a84…`. Actualización (filas
del gestor, commit `69e798c`): el pin pasó a `0c01986…`. Actualización (LayoutParams de Termux,
commit `acc7d44`): el pin pasó a `c54e551…`. Los pins `563e991`, `4117a8f`, `a2a6c29`, `c448442`,
`6a207cd`, `ec842d4`, `a83ebcd`, `bf7477e`, `2a42a84` y `0c01986` quedan como registros históricos
fechados.
Actualización (getLifecycle, fecha 2026-11-26): el pin pasó a `83560681816604d0445ae365c506e453196fff41`, vigilado con la guardia de arriba; `c54e55114568b05947170a879f989e550b6766ee` queda como registro histórico fechado.
Actualización (saved state, fecha 2026-11-26): el pin pasó a `996ca07ea35735234713faaa4fc9ee8388720d02`, vigilado con la guardia de arriba; `83560681816604d0445ae365c506e453196fff41` queda como registro histórico fechado.
Actualización (mLifecycleRegistry, fecha 2026-11-26): el pin pasó a `9a6ec572fc72dcb374e692d094b627b1960c8efc`, vigilado con la guardia de arriba; `996ca07ea35735234713faaa4fc9ee8388720d02` queda como registro histórico fechado. Actualización (FragmentActivity/getSavedStateRegistry, fecha 2026-11-26): el pin pasó a `c0e60ca39ee746abb5350fe4d6533de683d7467f`, vigilado con la guardia de arriba; `9a6ec572fc72dcb374e692d094b627b1960c8efc` queda como registro histórico fechado. Actualización (desreferencia de recursos, fecha 2026-11-26): el pin pasó a `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, vigilado con la guardia de arriba; `c0e60ca39ee746abb5350fe4d6533de683d7467f` queda como registro histórico fechado. Actualización (split de dos argumentos, fecha 2026-11-26): el pin pasó a `3627870852d551d954c59039de25c6c4b89048c0`, vigilado con la guardia de arriba; `26cf94ae33a85da82b05d7fc60e30a0307643ea6` queda como registro histórico fechado.
Actualización (integración final de -trimpath, Services y SplashScreen, fecha 2026-11-26): el pin pasó a `bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, vigilado con la guardia de arriba; `3627870852d551d954c59039de25c6c4b89048c0` queda como registro histórico fechado.
Actualización (servicios sin `os`, fecha 2026-11-26): el pin pasó a `8156934eb63d6e709d8a7f233be78634b981d015`, vigilado con la guardia de arriba; `bc4946ad599be3a986b4364b6d45a7c23ed7acd2` queda como registro histórico fechado.
Actualización (seis familias ausentes, fecha 2026-11-26): el pin pasó a `b7854d6ad010518676e42f0090914c53eba89fda`, hoy registro histórico; `8156934eb63d6e709d8a7f233be78634b981d015` queda como registro histórico fechado.
Actualización (altura de la lista y texto de ApkShare, fecha 2026-11-26): el pin pasó a `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac`, vigilado con la guardia de arriba; `b7854d6ad010518676e42f0090914c53eba89fda` queda como registro histórico fechado.
Actualización (§484, ServiceLoader): el pin pasó a `4f787c280ebc6baf303e8e0b08f14c5c38182b16`,
con gitlink de Studio `98d0f74e41a3b59a0e1f930a5b06d9fcc12b7fcf`. Actualización (§486, contrato de
preview v1): el pin pasó a `9f87c0437564ca211e5668e96d847974e350dbe8`, con gitlink de Studio
`45a2c3801d1af8f53857f43c2ef8a8d0bf7b551f` y guardia `git -C studio rev-parse HEAD:apkc-emulador`
→ el mismo SHA.
Actualización (§487, `layout_alignParentBottom`): el pin pasó a `529d4f2916c80b5f25763af326ee162492993cf6`,
con gitlink de Studio `4a0ae1d2373410a5254e60ff8a5940c3254dd330` y guardia
`git -C studio rev-parse HEAD:apkc-emulador` → el mismo SHA.
Actualización (§488, selector XML con shape incondicional): el pin pasó a
`dfcc4ef757b34c0dd2d920d66d53bda7698603e5`, con gitlink de Studio
`35e63091a198dc7c1df8846d0eddadc7b685ad02` y guardia
`git -C studio rev-parse HEAD:apkc-emulador` → el mismo SHA.
Actualización (§489, contrato preview v2): el pin pasó a
`30b177b086f064997c16fea2cea31e5261ff7e99`, con gitlink de Studio
`07de15553b21216c0bb6e5dbf930114ec45f8785` y guardia
`git -C studio rev-parse HEAD:apkc-emulador` → el mismo SHA.
Actualización (§490, origen API de diagnóstico): el pin pasó a
`5ac7cb16432d0f0cd4368e9711a6a683fe07dee9`, con gitlink de Studio
`eda345635abc76dde59d36a483017c264f8d7648` y guardia `git -C studio rev-parse HEAD:apkc-emulador` → el mismo SHA.
Actualización (§491, índice de diagnósticos por aviso): el pin del emulador sigue en
`5ac7cb16432d0f0cd4368e9711a6a683fe07dee9`, con gitlink de Studio `b2593aa975b2d799f891a8379105e57c93e050e5` y guardia `git -C studio rev-parse HEAD:apkc-emulador`
→ el mismo SHA.
Actualización (§492, cabecera ELF comparada con ABI): el pin del emulador pasó a
`8202ce261b4da3d5f6219962ddae11ab72f7232f`, con gitlink de Studio `11d5920a4d25d4c0a6e625574d75989b9303b2c4` y guardia `git -C studio rev-parse HEAD:apkc-emulador`
→ el mismo SHA.
Actualización (§493, dependencias y símbolos ELF acotados): el pin pasó a
`35cbd831267ae78637428b4438c9000d88969d8b`, con gitlink de Studio `6fdeebb4fdfa2d382ece5c8cb2e5195ee303e774` y guardia `git -C studio rev-parse HEAD:apkc-emulador`
→ el mismo SHA.
Actualización (§495, benchmark del parser ELF): el pin pasó a
`a7220d3f545726db9c9199c897bd82cf2180802f`, con gitlink de Studio `25183109dffc2cefb14018f01f3fe3ef1cfe0766` y guardia `git -C studio rev-parse HEAD:apkc-emulador`
→ el mismo SHA.
**Pin vigente al 2026-12-03**: `bc4c054f29d3562c3932aabab67318562c837c19` (`AGENTS.md`, regla 14),
con el gitlink `HEAD:studio` `53cb78f9877e14fa1f52e607b4df5d9556c2242c`. El pin del corte anterior
§555 `c2ae849225a1fc1a382a42bda4c01a9e47975a3f` y su gitlink `a38a1d3ce861946a0a742d835d7595397f5ea8c7`, además del pin §554 `fdce39180acc13fa2a21c458aa2199a778a7bc88` y su gitlink `71b5d2fc0dd05075e8d767edb5c7417791385858`, quedan como registros históricos. El pin anterior
`35cbd831267ae78637428b4438c9000d88969d8b` y el gitlink `6fdeebb4fdfa2d382ece5c8cb2e5195ee303e774`, el pin anterior
`8202ce261b4da3d5f6219962ddae11ab72f7232f` y el gitlink `11d5920a4d25d4c0a6e625574d75989b9303b2c4`, el pin anterior
`5ac7cb16432d0f0cd4368e9711a6a683fe07dee9` y el gitlink `b2593aa975b2d799f891a8379105e57c93e050e5`, el pin anterior
`f2d366f3e851ddd208de1e9921add2e2439fcfd1` y el gitlink `94dfab7f19c09057111bbf45e8b577fd56824e6a`,
el pin anterior `a28d627b0d7ce47ce888bd55a7ef0fa2411eefc7` y el gitlink `bce502242c6d5ccf490c5d34ee0ef1ecc129c849`, el pin anterior `ffb1638b6c802fae9d363ffb536ff238aa9bfd1f` y el gitlink `41917a7d933e7c540258af8b4f2ee91b32001ee0`, y los gitlinks anteriores
`3914ef110e559ff742e5684f6de69021bc463f38` y `1f8b7910a0d3c3e600f32bf7707bf6296e6690cc`, los pins `6c1e1acd6a9f98297da5a6dcb6b1b79ee117a0bc` y `379d97f9d0f23cbc4ec6a7b2b3403f4513269f64`, y el gitlink `aa63368b1807ece46fb91311819a0bf3f653369f`
quedan como registro histórico fechado, no como estado vigente.
El gitlink anidado de `studio` es el único sitio donde vive; el padre no guarda pin espejo. Los tres rangos empujados en §358 quedan como registro del
push anterior. Al corte de esta nota del 2026-12-01 no había push nuevo, y el
recuento de `ahead` lo da `git status -sb` al leer este fichero (antes del commit documental de
§368 era `[ahead 6]` y sube con cada commit local).

El frente del esquema de colores de Termux está integrado y medido sobre ese pin: suite
`go test -count=1 ./...` → `ok github.com/ajinasokan/apkc 170.448s`, 0 `FAIL`, y focales
`ok … 0.041s`. Termux pasa de 4784 a **6599 pasos**, con `ejecucion.error` en
`setTerminalToolbarView`: se leyó el campo `android.view.ViewGroup$LayoutParams.height` de un objeto
nulo, y desaparece `Set.iterator` en `TerminalColorScheme.updateWith`. Las otras cuatro APK siguen
byte a byte idénticas a `integracion-final/`; el JSON está en
`~/.cache/apkc-web/integracion-color/termux.json` (§372). CDP, gate y publicación siguen fuera.

El orden del plan de apps se mantiene: C → B → D → E hechos, F `§363` en diseño y G `§364` sin
ejecutar (`docs/evidencia.md:401`). Ninguna de las cinco APK se da por funcionando;
`tools/entorno.sh gate`, CDP, publicación y `studio/e2e.sh` siguen sin ejecutar o en verificación.

## 5. Vista previa local vigente

- Vista previa viva: `curl -s -D - -o /dev/null http://127.0.0.1:8791/` → `HTTP/1.1 200` con
  `Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Embedder-Policy: require-corp` y
  `Cache-Control: no-store`. El puerto fijo del preview es 8791 (`AGENTS.md:25`); el `8787` de
  `studio/servidor.js:30` es solo el valor por defecto del código, no el puerto del preview vivo.
  Los `8801`/`8813` que aparecen en mediciones anteriores (§396, §399, §406) fueron pruebas puntuales.
- Procesos vivos: `node servidor.js 8791` y `sh tools/preview-automatica.sh`.
- `head-construido` = `git rev-parse HEAD` del padre; se comprueba en
  `~/.cache/apkc-web/preview-automatica/head-construido`. No se fija aquí un SHA ni un recuento de
  `ahead`: ambos cambian con cada commit; para el estado del árbol, `git status -sb`, y para el
  historial de construcciones, `~/.cache/apkc-web/preview-automatica/vigilante.log`.
- El wasm servido es byte a byte idéntico al de `~/.cache/apkc-web/preview/apkc.wasm`, verificado con
  `sha256sum` de la respuesta de `http://127.0.0.1:8791/apkc.wasm` frente al fichero de disco. El
  valor concreto cambia con cada reconstrucción y se lee en `vigilante.log` («wasm actualizado»).
- Lo que sigue **sin medir**: el reinicio automático al cambiar los guiones del vigilante
  (`preview-local.sh` / `preview-automatica.sh`). El guion no tiene detector de cambios de esos
  ficheros, así que esa cuestión concreta no se da por medida.

## 6. Decisiones del usuario que no se pueden perder

- No medir temperatura como bloqueo. Los `§` que citan umbrales `Tctl` (p. ej.
  `docs/evidencia/22-panels-flotantes.md:65,96`) conservan el texto histórico de la medición, pero
  se aclaró al retomar que el motivo vigente para no correr CDP es solo la falta de autorización
  expresa; lo mismo dicen ahora `docs/situacion.md` (§348) y `docs/plan.md:66`.
- No empujar sin autorización; la autorización posterior al push de todo fue ejecutada (padre y studio
  a `rev-list --count @{u}..HEAD` cero). Los futuros pushes vuelven a necesitar autorización.
- Quiere **un solo** `apkc-emulador`, dentro de `studio/` (frente en marcha del apartado 4).
- Prefiere licencias libres: por eso se verificaron MPL 2.0 y Mozilla Root Store Policy v3.1 antes de
  usar el bundle de CAs (§349).
- Quiere todo documentado en disco para empezar en sesión limpia: este fichero y
  `docs/plan-compatibilidad-apps-pausado.md`.

## 7. Comandos canónicos de verificación

```sh
sh tools/materializar-emulador.sh
cd apkc && go test ./...
cd apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o "$TMP/apkc-wasm.wasm" .
node shim/navegador-sim.js --montar …/app.apk:/app.apk "$TMP/apkc-wasm.wasm" preview /app.apk
cd studio && node prueba.js
git ls-tree HEAD studio apkc-emulador
git -C studio rev-parse HEAD && git -C studio ls-tree HEAD apkc-emulador
```

## 8. Actualización 2026-12-05: ELF por el proceso Java virtual

El runner ARM64 Go ya entra por `Runtime.exec`, `ProcessBuilder.start` y comandos ELF invocados desde
Bash. Con el PIE real `update-alternatives` y la Bionic ARM64/API 26 real del SDK en una ROM guest
temporal, `--help` devuelve 2.429 bytes y `--install` termina en 142.910 instrucciones, código 0,
escribiendo estado, log y dos enlaces en `m.rom`. Las suites completas `nativearm64` pasan nativa y
WASM/Node; la prueba Studio del proceso Java también pasa nativa y WASM/Node. Evidencia y comandos:
[`docs/evidencia/206-termux-process-runtime-exec-go.md`](evidencia/206-termux-process-runtime-exec-go.md).

La prueba no instala Termux ni usa una fuente automática para Bionic del sistema; el test coloca la
libc del SDK en la ROM temporal. `libdl` aún carece de handles, `dlopen`/`dlsym` y constructores, y
el PIE no está conectado a la PTY interactiva. Los siguientes pasos son habilitar bibliotecas del
perfil Android como guest files, cubrir llamadas libdl/constructores que observe un binario real y
conectar los streams del runner con la PTY. §605 queda parcial, no declara Termux completo.

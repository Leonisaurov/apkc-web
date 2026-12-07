# Plan integral del emulador y la cadena Android

**Estado: activo.** Este plan sustituye la idea de que el emulador ya terminó. La cadena de
compilación web tiene capacidades medidas; la vista previa todavía es un intérprete parcial y no
es ART. El objetivo es cerrar brechas con cambios pequeños, medidos y visibles en Studio. No se
declara compatibilidad por el nombre de una app: cada recorrido debe probarse con su APK/AAB y
quedar clasificado como completo, parcial o no soportado.

Fecha de revisión: 2026-12-07.

## Objetivo y contrato

Mejorar en orden la compilación, la conversión de artefactos y la vista previa para proyectos Java,
Kotlin y Compose, APK con bibliotecas nativas y AAB. El usuario debe poder ver qué se ejecutó, qué
se aproximó y qué API impidió continuar. El resultado del emulador debe ser determinista y no debe
presentar una pantalla aproximada como si fuera la pantalla real de Android.

**Restricción de implementación y entrega:** el motor del emulador, sus APIs Android modeladas, el
intérprete DEX, la CPU/ABI invitada, JNI, ELF, el renderer de preview y las herramientas de
conversión deben implementarse en Go. La entrega de Studio corre ese código como Go/WASM en el
navegador; JavaScript queda como UI y puente de navegador, no como runtime de APK ni como sustituto
del guest nativo. El modo nativo sirve para CLI, oráculos y comparación de rendimiento, pero no
define una segunda implementación. No se incorporará un runtime externo de Java, Android, ARM o
Compose como atajo del producto. Cada avance del core debe conservar pruebas Go nativas y
`GOOS=js GOARCH=wasm CGO_ENABLED=0`, y medir tamaño comprimido/sin comprimir, memoria y latencia
cuando afecte al camino caliente. Las fixtures externas se pueden usar como oráculo de resultados,
no como dependencia de ejecución del producto.

“Fiel al 100 % para cualquier app” no es un criterio que se pueda prometer con el intérprete actual:
ART, Bionic, servicios del sistema, drivers, Google Play Services, aceleración gráfica y APIs de
dispositivo no están dentro de él. La ruta de trabajo apunta a ampliar cobertura de forma sostenida,
sin ocultar estas diferencias. Si una etapa exige un runtime externo, otra arquitectura o nuevas
dependencias, primero debe mostrar su coste y su impacto en la ejecución local y sin red que ya
ofrece Studio.

## Línea base verificada por la auditoría

- **Compilación web:** `apkc build --linker go --compiler go` compila fuentes Java, enlaza recursos,
  empaqueta y firma APK en el navegador. El backend Go también ensambla y firma AAB; Studio ya
  ofrece el selector y verifica/descarga `app.aab` (F1, cerrada).
- **Kotlin y Compose:** no hay una ruta general de compilación Kotlin/Compose en el modo Go de la
  pestaña. `preview` tiene recorridos Compose medidos, pero no incorpora el runtime ni el renderer
  general de Compose.
- **Vista previa:** `apkc preview` lee manifiesto, recursos, layouts y DEX; carga `classes.dex`,
  `classes2.dex`, etc., y ejecuta un subconjunto de Dalvik y de las APIs Android. Los layouts y
  widgets se dibujan como un modelo de Studio, no como vistas Android.
- **Bibliotecas nativas:** el preview abre bajo demanda bibliotecas ARM64, mapea una ELF ET_DYN con
  secciones dinámicas presentes y relocaciones AArch64 acotadas, carga recursivamente `DT_NEEDED`
  desde el APK y resuelve imports dentro del grafo de dependencias (§514). Ejecuta constructores en
  orden de dependencia y `JNI_OnLoad` para la biblioteca solicitada, o resuelve símbolos JNI
  exportados `Java_*` si no existe registro (§512); despacha métodos estáticos y de instancia
  `ACC_NATIVE` (§513). La ruta de instancia implementa identidad básica de `jobject`, referencias
  locales, `IsSameObject`, `GetObjectClass`, `DeleteLocalRef` y alias de `float[]`; fixtures devuelven
  `[1,0,1]` y `42` en Go nativo, Go/WASM/Node y Chromium. También se ejecuta una DSO AndroidX real.
  Esto no es ART ni una implementación general de Bionic.
  §520 añade IDs JNI de campos estables y cacheados, acceso de instancia `int`/`long` compartido con
  los campos del objeto Dalvik y una APK ARM64 fixture que muta ambos tipos desde dos `.so`; Go,
  WASM/Node y Chromium comprueban la salida `7, 0, 1, 2, 1, 2`. §521 añade `GetObjectField` y
  `SetObjectField` para campos `L...;`; una APK con cuatro DSO comprueba escritura, lectura e
  identidad Dalvik en Go, WASM/Node y Chromium, con salida `7, 0, 1, 2, 1, 2, 1, 1`.
  §522 añade los slots `Get/SetStatic*Field` para `int`, `long` y objetos `L...;`, conectados al
  mapa estático DEX; la APK confirma en Chromium que `sget` lee lo que escribió JNI. §523 admite
  arrays de referencias en campos JNI y los slots 171/173/174 consultan la longitud y leen/escriben
  elementos de `Object[]`; el DEX observa la misma identidad después de la DSO. §524 conecta el
  acceso de campo estático JNI con `<clinit>` y la jerarquía DEX: la APK mide que una clase calcula
  un entero una vez antes de que una DSO lo lea. §525 implementa los accesores de campos `boolean`,
  `byte`, `char`, `short`, `float` y `double` estáticos y de instancia; el test directo cubre todos
  y la APK confirma el wrap de un `byte` de instancia a través de DEX/JNI. §526 añade creación,
  elementos, regiones y acceso crítico para `int[]`; una DSO ARM64 cambia un elemento y el DEX
  recibe el valor actualizado en Go nativo, WASM/Node y Chromium. §527 añade el mismo puente para
  `long[]`; una APK prueba que la DSO suma 7 a un valor mayor que 2^32 y DEX recupera los 64 bits.
  §528 añade `boolean[]` con descriptor `[Z`, distinto de `[B`; la APK verifica normalización de
  valores JNI y copia del booleano de vuelta al DEX. §529 añade `char[]` y `short[]` con almacenamiento
  compartido de 16 bits, pero descriptor, signo y API host diferenciados; una APK DEX/DSO confirma
  `65537, 1, -32750, -32750` en Go nativo, WASM/Node y Chromium. §530 implementa `double[]` con
  elementos, regiones, acceso crítico y una APK que comprueba `4.0 → 2.0` al volver al DEX en los
  tres targets. §531 devuelve arrays primitivos creados por JNI; §532 devuelve `String[]` y conserva
  identidad; §533 transporta argumentos escalares `float`/`double` mezclados y retorna `double` desde
  D0 en una APK/DSO. §534 valida superclases e interfaces presentes en DEX, conserva clases dinámicas
  de elementos y soporta covarianza de arrays anidados antes de escribirlos. §535 comunica
  `ArrayStoreException` pendiente desde JNI, permite consultarla/limpiarla en la DSO y la despacha a
  handlers DEX; `Throw`/`ThrowNew` tienen pruebas focales. Siguen pendientes jerarquías externas
  incompletas, semántica completa de excepciones JNI/ART, aplicación general de restricciones JNI
  durante una excepción pendiente e inicialización concurrente, validación ART de tipos/accesibilidad
  y JNI completo; tampoco equivale a ejecutar una app real completa. §536 conecta `CallVoidMethodA`
  y `CallIntMethodA` con métodos de instancia DEX mediante `GetMethodID`, preserva el receptor y
  convierte excepciones DEX en estado pendiente del guest. §537 añade `CallObjectMethodA`: una DSO
  llama a `readPayload()Ljava/lang/Object;`, retorna el mismo `jobject` al DEX y la APK confirma la
  identidad. §538 añade `CallBooleanMethodA` con argumento `int`, normaliza
  `isPositive(5)`/`isPositive(0)` a `1, 0` y lo confirma en Chromium. §548 completa las variantes
  `CallObjectMethod` y `CallObjectMethodV`; §549 completa `Method` y `MethodV` para las nueve
  familias primitivas de instancia. Siguen pendientes callbacks a APIs Java externas, covarianza de
  retorno y resolución completa de IDs. §539 añade `CallLongMethodA` con argumento y retorno de 64 bits: la APK verifica
  `1099511627786 + 7 = 1099511627793` en los tres targets. §540 añade `CallDoubleMethodA`, decodifica
  los bits IEEE-754 que DEX entrega por `return-wide` y retorna `3.125` en `D0`; §541 añade
  `CallFloatMethodA`, conserva `1.625` en los 32 bits de `S0` y valida el patrón DEX `return` en Go,
  WASM/Node y Chromium. §542 añade `CallByteMethodA`, `CallCharMethodA` y `CallShortMethodA` con
  extensión de signo/ancho verificada por APK/DSO: `-128`, `65535` y `-32768`. §543 añade
  `GetStaticMethodID`/`CallStaticIntMethodA`: `sumStatic(11,31)` se ejecuta en DEX y devuelve `42`.
  §544 extiende las llamadas estáticas `A` a los nueve retornos primitivos: DEX/DSO verifican
  boolean, double y void; pruebas directas cubren también byte, char, short, int, long y float.
  §545 amplía `CallStaticObjectMethodA` a métodos DEX de retorno de referencia: una DSO recupera el
  mismo objeto estático por JNI y DEX confirma su identidad; `Bitmap.createBitmap` conserva su ruta.
  §546 completa las nueve familias estáticas primitivas en `Method`, `MethodV` y `MethodA`: pruebas
  directas verifican los bancos ARM64 y `va_list`, y dos DSOs recuperan `42` por las variantes sin
  sufijo y `V` desde DEX en Go, WASM/Node y Chromium.
  §547 extiende los retornos estáticos de objeto a `Method` y `MethodV`; pruebas directas y dos DSOs
  confirman el round trip y la misma identidad DEX. `Bitmap.createBitmap` conserva su modelo.
  §548 completa `CallObjectMethod`, `CallObjectMethodV` y `CallObjectMethodA`: dos DSOs ejercitan
  los slots 34/35 y la APK verifica la identidad con el argumento DEX; pruebas directas cubren
  registros, `va_list`, descriptor, receptor y alcance de referencias locales.
  §549 completa las variantes base y `V` de `CallBoolean/Byte/Char/Short/Int/Long/Float/Double/VoidMethod`;
  pruebas directas cubren 27 slots, bancos ARM64, `va_list`, promoción `float` y retornos, y dos DSOs
  verifican que DEX reciba `37` por `CallIntMethod` y `CallIntMethodV`.
  La ruta de callbacks a APIs Java externas aún cubre un subconjunto de `String` (§555-§567), no
  la resolución general del framework. Matrices aparte de `float[]`, dependencias de sistema no
  modeladas, APS2, TLS, imports ajenos a la lista Go y otros ABI también siguen pendientes. §592
  añade lectura y aplicación acotadas de RELR por `PT_DYNAMIC`; su cobertura usa un ELF sintético,
  no una biblioteca Android de terceros con RELR.
  §581 carga la DSO ARM64 AndroidX sin section headers cuando `PT_DYNAMIC` ofrece `DT_HASH` o
  `DT_GNU_HASH` y tablas RELA; ELF sin límites dinámicos de símbolos, otras relocaciones y variantes
  de empaquetado todavía requieren soporte. §582 carga la DSO JNI ARM64 real `libtermux.so`, resuelve
  su `GLOB_DAT(stderr)` con una celda de datos invitada y localiza los cinco exports JNI; `JNI_close`
  ejecuta seis instrucciones y cierra un fd virtual Go. `JNI_setPtyWindowSize` ejecuta `ioctl`
  `TIOCSWINSZ` y la PTY virtual devuelve las dimensiones por `TIOCGWINSZ`; ioctl ajeno responde
  `ENOTTY`. `JNI_setPtyUTF8Mode` modifica `c_iflag` mediante `TCGETS`/`TCSETS`, incluido `IUTF8`;
  el resto de `termios` sigue fuera. `close` inválido devuelve `EBADF` por `__errno`. §583 añade
  `read`/`write` sobre una pareja PTY creada por Go, con colas por dirección de 1 MiB, escritura
  parcial, `EAGAIN`, `EBADF`, `EFAULT` y `ENOTSUP`. §584 ejecuta desde la APK Termux real el `<clinit>`
  DEX que carga la DSO real; `setPtyWindowSize`, `waitFor` y `close` cruzan DEX→JNI→ARM64, con un
  hijo de prueba ya completado. §585 ejecuta `createSubprocess` con `/system/bin/sh -c 'printf
  Termux'`. §586 deja vivo `sh -l` en un estado de sesión Go: la entrada PTY hace eco, ejecuta
  `printf Termux`, conserva el cwd entre órdenes y `exit 7` llega por el `waitFor` DEX/JNI real.
  §589 perfila Android 15/API 35 arm64, supera el `<clinit>` de HiddenApiBypass con metadatos Go,
  completa `startService`/`bindService` y entrega el binder a `TermuxActivity.onServiceConnected`.
  `TermuxInstaller` alcanza el script bootstrap real por shebang desde la ROM privada; la DSO ARM64
  real devuelve el ZIP de 29.388.903 bytes/3.490 entradas. §593 procesa la segunda etapa hasta su
  mensaje de éxito con el AST Go y operaciones ROM acotadas para `update-alternatives`, `mkdir`,
  `rm` y `cp`; conserva `usr`, instala los enlaces de `editor` y copia el DSO preload. No ejecuta
  ese DSO ni los binarios ELF `update-alternatives`/`getprop`; el registro de `system_linker_exec`
  sigue en `false` por el contexto SELinux vacío modelado en `/proc/self/attr/current`. El parser
  Go cubre solo las construcciones y comandos medidos, no Bash completo. En el corte de §590 Studio
  mostraba PTY, pero aún no conducía la APK Termux real desde el DOM; §626 ya inicia la instancia
  persistente de la APK real en Chromium y envía un `printf` desde el formulario a Bash. Faltan
  terminal VT/ANSI, entrada por tecla, resize, señales, `SIGWINCH`, `termios` completo, scheduler y
  procesos arbitrarios. §592 implementa RELR
  dinámico con carga ET_DYN sintética sin section headers; el barrido de 50 bibliotecas reales no
  encontró RELR ni APS2. APS2 continúa pendiente.
  §594 inspecciona el ELF real `bin/update-alternatives`: es PIE `ET_DYN`, entra en `0x5b50`, usa
  `/system/bin/linker64`, necesita `libc.so` y tiene 84 relocaciones RELA, además de imports
  `fork`/`waitpid`/`execvp`. No se ejecutó; el test exporta la misma fixture por una variable de
  entorno para que `readelf` mida el binario extraído por JNI.
  §595 inicia una imagen PIE estática sintética en Go, arma `argc/argv/envp/auxv` y despacha
  `write`/`exit` en Go; el test pasa nativo y WASM/Node. El binario real que pide linker64 se
  rechaza expresamente y no se conecta a `Runtime.exec`.
  §596 carga el PIE real de Termux con `LoadAt` a una base guest y aplica sus 84 entradas RELA
  frente a 64 direcciones guest inertes. No ejecuta el entry, no interpreta symbol versions ni
  carga linker64/libc con funciones reales.
  §597 lee `DT_VERSYM`/`DT_VERNEED`/`DT_VERDEF` sin section headers y valida los 64 imports del
  binario real como versión `LIBC` provista por `libc.so`; `Image.DynamicSymbols` preserva exports
  por versión, dirección, tipo, binding y visibilidad. No carga el proveedor ni ejecuta el ELF.
  §598 carga `libc.so` real Android 26 del SDK, aplica 1.848 relocaciones y ejecuta `strlen`,
  `strcmp` y `strcpy` en el CPU Go. Cinco imports de `libdl.so` usan direcciones inertes; no es el
  proceso linker, no llama syscalls y no ejecuta `update-alternatives`.
  §599 resuelve las 64 imports del PIE `update-alternatives` real contra exports/versiones de esa
  libc real; `SONAME`, `DT_NEEDED` y RUNPATH salen de `PT_DYNAMIC`. `libdl`, el entry y el proceso
  completo siguen sin ejecutarse.
  §600 ejecuta además `memcpy`, `memmove`, `memset` y `memcmp` de esa libc en buffers guest; al
  recorrer el código real se corrigió `PRFM` para que no lea memoria. Esto no amplía la cobertura a
  otras versiones Bionic. §601 carga con el linker Go el PIE real Termux `update-alternatives`, usa
  libc Bionic Android 26 y TLS mínimo de un hilo, y ejecuta `update-alternatives --help`: 39.628
  instrucciones, 2.429 bytes de ayuda y salida 0. También corrige instrucciones ARM64 SIMD/producto
  alto observadas en Bionic y el conteo de mapas activos. No ejecuta linker64, constructores ni
  `libdl` real; la ayuda no prueba acceso a archivos ni `--install`. §602 conecta la VFS privada al
  runner y verifica con un PIE ARM64 sintético `openat`/`read`/`lseek`/`close` y metadata de archivo
  (`fstat`/`newfstatat`); los datos conservan límites de ruta, 128 MiB por archivo y 128 MiB de
  caché abierto. §603 añade `O_CREAT`/`O_TRUNC`/`O_APPEND`, `O_WRONLY`/`O_RDWR`, `write`, modos con
  `umask` y escrituras al ROM privado con checks de symlink y directorio; un PIE sintético crea
  `written.txt` y verifica bytes y modo. §604 ejecuta el `--install` real con libc Bionic, `getdents64`,
  `getrandom`, metadata, enlaces y renombrados; tras 142.910 instrucciones queda estado y log en la
  VFS de prueba y el proceso sale 0. §605 conecta ELF con el shell, `Runtime.exec` y
  `ProcessBuilder.start`. §606 conecta la PTY de `createSubprocess` DEX/JNI real de Termux con el
  shell AST Go: el PIE `update-alternatives --help` escribe su salida en el maestro, `--install`
  escribe estado/log/enlace en esa ROM y `exit 7` llega a `waitFor`. La libc Bionic API 26 sigue
  inyectada como archivo guest en esa medición. §607 la resuelve desde `AndroidGuestSystemProfile`
  en memoria Go y confirma que no está en la ROM privada; la fixture es API 26 aunque el preview
  anuncia API 35. No se arranca `TermuxActivity`, no se ejecuta linker64 y la PTY mezcla stdout antes
  que stderr al terminar cada ELF síncrono. La prueba no es una instalación APK completa.
- **AAB:** se puede construir, firmar y verificar. `aab-apk --sdk` convierte módulos feature
  seleccionados en una APK sin firma por Go/WASM (§572); el CLI puede abrirla en preview. Studio
  ofrece selector SDK/features y preview para AAB base y multi-módulo (§574). La salida importada
  no se instala en ART; asset packs, condiciones de dispositivo y firma UI siguen pendientes.
- **Arquitectura:** el materializador copia los ficheros `preview*.go` de
  `studio/apkc-emulador/` al fork de `apkc/`; hoy dependen de tipos no exportados compartidos. El
  editor visual XML y el renderer viven en Studio y el emulador Go.

La evidencia existente y sus límites están en [la fase de emulación](plan-emulacion.md),
[la fase Compose](plan-fase-h-paridad-compose.md), [el inventario](plan.md) y
[la evidencia reproducible](evidencia.md). Este plan no convierte hipótesis en resultados.

## Dependencias de trabajo

F0 sigue reuniendo fixtures, hashes y diagnósticos, pero no bloquea cada avance de build: la APK
compañera de un AAB propio (F2.1) y la prueba de viabilidad de Kotlin (F3.1) pueden avanzar con sus
propias fixtures mientras F0 conserva una base mínima de regresión. Cada entrega sigue siendo un
cambio pequeño, con su resultado medido y sus límites escritos.

## Prioridad acordada para las siguientes entregas

1. **Ejecución ELF/`.so`:** ampliar el cargador y la CPU ARM64 con una brecha por entrega, usando
   bibliotecas reales y fixtures reproducibles. Un inventario de bibliotecas no cuenta como ejecución.
2. **JNI:** avanzar después por las llamadas entre DEX y DSO, incluyendo registros, referencias,
   errores y APIs nativas necesarias para las apps objetivo. Mantener explícito el subconjunto medido.
3. **AAB:** completar selección/fusión de módulos y la entrega segura a APK/preview, verificando cada
   resultado contra bundletool y artefactos reales.
4. **Compatibilidad de apps:** volver a F-Droid, Termux, ApkShare, exploradores, Compose y Godot con
   APKs fijadas; publicar solo el alcance probado de cada recorrido.

La prioridad ordena el trabajo, no declara cerrada ninguna fase: siguen vigentes los criterios y
dependencias de F0–F7.

Después de avanzar ELF/`.so` y el puente JNI prioritarios, adelantar el primer corte arquitectónico
de F7: acordar un resultado de build que distinga APK/AAB y un sobre de preview versionado que Studio
pueda consumir sin depender de tipos privados de Go. Esto fija la frontera entre el emulador, el
editor y cada toolchain; la separación en paquetes y la retirada del materializador quedan para
después de medir paridad nativa y WASM.

## Orden de implementación

### F0. Matriz y diagnósticos de compatibilidad

**Estado: en curso.** La primera [matriz](matriz-compatibilidad-emulador.md) fija resultados
históricos, límites y comandos conocidos para las apps objetivo. Todavía faltan hashes/fixtures para
la mayoría de APKs reales y una repetición contra el pin actual; por ello no se considera cerrada.
Antes de añadir stubs al azar, cada recorrido debe tener un APK fijado, un comando reproducible, el
resultado esperado y el límite actual.

1. Crear una matriz para Java/XML, Kotlin, Compose, navegación, recursos, APIs Android, permisos,
   DEX multidex, ABIs y `.so`, AAB, instalación y ejecución.
2. Añadir escenarios representativos: una app F-Droid pequeña, ApkShare, un explorador de archivos,
   Termux, una app Compose propia, un juego Godot y una app JNI de prueba. Registrar por separado
   compilación, instalación/conversión, primera pantalla, interacción, persistencia y errores.
3. Hacer que el diagnóstico de preview identifique actividad alcanzada, stub invocado, ABI y
   bibliotecas presentes, llamada JNI intentada y causa de corte. `dexCargados` publica las
   entradas DEX parseadas en orden (§476); Studio muestra el inventario `.so` como no ejecutado
   (§477); `ejecucion.cortes` identifica los límites de pasos, tareas y pantallas (§478); y
   `ejecucion.diagnosticos` publica destino y caller para el fallback de API sin stub (§479); los
   avisos atribuyen el origen a la clase declarada en el `method_id`, no al receptor (§490), y
   Studio agrupa sus callers por mensaje en tiempo lineal (§491); los rechazos que pasan por
   `rechaza` llevan categoría, código, destino y caller (§481). Las
   aproximaciones de metadatos JVM (`getStackTrace`, `getInterfaces`, `getDeclaredMethods`) llevan
   contexto tipado (§482), al igual que los accesos modelados de Lifecycle/SavedState (§483); el
   slice de ServiceLoader valida e instancia proveedores DEX con errores Java capturables, inicializa
   superclases/interfaces por orden y protege snapshots/hot swap (§484). Falta cubrir las demás
   aproximaciones y revisar rechazos que no pasan por esa función. `System.load*`
   publica nombre, actividad, caller y estado (`cargada`, `no_encontrada`, `rechazada` o `fallida`);
   Registro lo cruza con nombres y ABI del
   inventario (§480), cuya cabecera se inspecciona hasta 64 bytes (§492). F6 analiza además
   metadatos dinámicos en bibliotecas pequeñas, con tope de 1 MiB por `.so` y 4 MiB por APK (§493);
   F6 puede cargar bajo demanda ARM64 y ejecutar el subconjunto medido; no hashea las bibliotecas.
   En el APK Compose fijado, `Class.isAssignableFrom`,
   `Map.putAll`, el acceso de Lifecycle al `FragmentManager` y las conversiones `Float`/`Double` ya
   no producen diagnóstico `api-no-soportada` (§502); aún hay 26 avisos y la ejecución permanece
   aproximada, así que F0 no se cierra.
   La regresión contra la APK universal On Demand de Google corrigió enteros DEX compactos con
   signo, `VALUE_BOOLEAN.value_arg` y herencia de estilos ARSC entre paquetes (§503). AppCompat
   conserva el tema del manifiesto y alias (incluida la herencia al target si falta override), y
   `TypedArray` resuelve valores directos/`style` del AXML, estilo explícito y defaults; el
   `AttributeSet` ofrece getters comunes boolean, int, resource y string por nombre o índice, además
   de `getStyleAttribute`; respeta tipos/defaults y las excepciones de índice inválido/`TYPE_NULL`, y convierte los
   valores tipados si falta `raw`. El `Rect` sintético
   lanza NPE correcto para `set(null)`. `onCreate` publica 18 nodos y 12
   listeners, pero conserva 18 diagnósticos y 25 avisos; pulsar «Install all now» no produce
   transición visible ni demuestra instalación de dynamic features. §504 añade soporte acotado
   para COWSet, errores de coroutines, Looper/Runtime, colecciones, reflexión de Kotlin y
   `String.replace`; la APK watch supera el campo Fragment nulo, pero ahora falla por doble
   finalización de un `Job` durante `onCreate`. Las `.so` de Compose/watch solo están
   inventariadas y no se ejecutan. F0 sigue abierto.
4. Separar el veredicto en `ejecutado`, `aproximado`, `ignorado con aviso` y `fallido`. Cada API
   desconocida debe aparecer en una lista ordenada y reproducible.

**Criterio de cierre:** matriz versionada con fixtures y hashes; cada celda tiene comando y estado;
los avisos nuevos no alteran el resultado de los escenarios ya medidos. Pruebas enfocadas del
preview y su serialización JSON.

### F1. Salidas APK y AAB en Studio

**Estado: cerrada el 2026-12-01.** El backend AAB ya existía, pero el editor solo ofrecía APK y
siempre descargaba, verificaba y enviaba `build/app.apk` al emulador. Studio ahora deja elegir
formato, construye/verifica/descarga el bundle y mantiene intacta la APK y la vista previa.

1. Exponer selector APK/AAB, activar `--aab --signer go`, descargar la salida correcta y verificarla.
2. Mantener APK como única entrada de vista previa y hot swap. El AAB no debe reemplazar la última
   APK estable ni mostrarse con el enlace `.apk`.
3. Completar prueba de Chromium que compruebe el ZIP del AAB, la firma v1, el enlace correcto, la
   APK preservada y la ausencia de preview/hot swap.

**Criterio de cierre:** build debug AAB dentro de Chromium, bundle con config, manifiesto, recursos
y DEX; descarga `app.aab`; `apkc verify` confirma firma v1; no se ofrece APK/idsig obsoletos, no
cambia la APK anterior ni se invoca `preview`/hot swap. La compilación APK mantiene sus
comprobaciones, firma v4 y preview. Resultado más reciente: `studio/prueba-pestana.js`, 267
comprobaciones, 0 fallos (§484). Release comparte el mismo camino de `compilarCon` y conserva su
keystore de release.

### F2. Convertir bundles en artefactos ejecutables

**Estado: en curso.** F2.1 ya ofrece una APK compañera opcional para el AAB propio. `--aab-apk`
requiere `--linker=go --signer=go`; genera `build/app-companion.apk` desde el plan Go sin tocar
`build/app.apk` ni sus registros incrementales. Studio ofrece la casilla al elegir AAB, verifica y
descarga ambos artefactos, guarda la compañera como última APK y la abre en preview. La prueba Go
comprueba que manifest y recursos del AAB derivan de las mismas entradas compiladas que incluye la
compañera; Chromium comprueba DEX idéntico, firmas v1/v2, APK estable intacta y preview del código
nuevo (§485). Esto no convierte un AAB arbitrario ni equivale a instalar el bundle en ART.

Como oráculo externo, §498 midió `bundletool` 1.18.3 sobre `watch-face-from-tool.aab`: valida,
produce una APK universal y selecciona splits base/runtime para perfiles ARM64/inglés/420 dpi y
x86_64/español/160 dpi; se verificaron las trece APKs y las bibliotecas seleccionadas. §568 añade
el primer importador propio en Go/WASM: convierte el módulo base de un AAB a APK sin firma, y Studio
abre el resultado en preview. El modelo JSON coincide byte por byte con el APK equivalente de
bundletool para un AAB de 5.9 KiB compilado por Studio. §569 lee manifests protobuf; §570 planifica
módulos por SDK, solicitudes y dependencias; §571 fusiona `resources.pb` en ARSC multipaquete.
§572 integra esas tres piezas con `aab-apk`: combina los manifests seleccionados, los recursos, DEX,
assets, archivos raíz y bibliotecas, y valida la APK con `aapt2`. Para install-time y Watch, Go y
WASM generan los mismos bytes. §574 expone en Studio el SDK y la selección de features que admite la
conversión; el perfil global del preview sigue fijo.

1. **F2.1 completada:** preservar la APK compañera producida por el mismo plan de recursos y DEX,
   aislar su estado incremental y ofrecerla a preview sin recompilar fuentes.
2. **Corte Go/WASM base-only medido (§568):** empaquetar AXML, ARSC, DEX, assets, bibliotecas y
   ficheros raíz del módulo base. Studio acepta `.aab` por selector y arrastre; el resultado va al
   preview temporal, sin guardarlo como APK instalada. Sin perfil se rechazan bundles con módulos extra.
3. **Clasificación del manifest medida (§569):** el nombre viene del prefijo ZIP; el AAB Watch no
   trae `module.pb`. Go lee `dist:module`/`dist:delivery`, condiciones y `dist:fusing`, más
   dependencias `uses-split`. Cubre feature, asset pack, install-time, condicional, on-demand y
   fast-follow, y sirve de entrada al planificador de módulos.
4. **Plan base Go/WASM (§570):** `aab-plan --sdk N [--incluir modulo,...]` imprime JSON versionado
   con el grafo de `uses-split`, `fusing`, razones por módulo, reglas `min-sdk`/`max-sdk` y
   solicitudes explícitas de `on-demand`/`fast-follow` de asset packs. Cierra dependencias y detecta
   ciclos, nombres ausentes y conflictos de SDK. Las condiciones de hardware/país que aún no evalúa
   quedan sin seleccionar y reciben un rechazo explícito en conversión; Studio expone SDK/features
   seleccionables desde §574.
5. **Fusión ARSC Go validada e integrada (§571-§572):** `resources.pb` de varios módulos se
   convierte en una tabla multipaquete. Para el AAB de módulos permanentes, `aapt2` confirma los
   1.998 recursos compartidos; el único extra del universal es `xml/splits0`, que bundletool genera.
6. **Conversión multi-módulo Go/WASM medida (§572):** fusiona manifests y tabla de recursos,
   renumera DEX, copia `res/`, assets, bibliotecas y archivos raíz, y detecta referencias inválidas
   y colisiones. Se comprobaron una feature on-demand seleccionada y una feature condicional real con
   cinco `.so` en cinco ABI. §575 confirma las cinco cabeceras, incluida `armeabi` (ELF32
   little-endian, EM_ARM). Asset packs y condiciones hardware/país se rechazan antes de escribir.
7. `preview` abre las APKs convertidas y publica sus límites. §573 ejecuta en una Activity fixture la
   Glide ARM64 real de ese AAB, registra diez natives, decodifica WebP y publica los píxeles desde
   Go/WASM. §576 adapta JobSupport minificado por R8; §577 añade la feature Samsung y publica
   `config_activity_main.xml` con cuatro nodos. §578 corrige la identidad de Activity tras
   `check-cast` y la inicialización de clase para `invoke-static`; el DEX real de Glide y su DSO
   decodifican WebP en una Activity fixture tanto en Go como en Chromium. La Activity Watch real
   termina sin error, pero aún no solicita JNI en este recorrido. La salida importada no se firma ni
   instala en ART.

**Criterio de cierre:** Studio permite elegir perfil y módulos, convierte un AAB propio y al menos un
AAB externo a APK firmado y verificable, y ofrece la salida al preview. Los manifests, recursos y DEX
seleccionados se comparan con artefactos de `bundletool`, incluidos los metadatos sintetizados que
hoy faltan. La instalación ART se registra por separado; una conversión que solo abra en preview no
cierra la fase.

### F3. Kotlin y compilación Compose

1. Inventariar exactamente qué acepta `apkc` hoy: fuentes `.kt`, bytecode Kotlin precompilado,
   dependencias AndroidX, plugin Compose, kapt/KSP, desugaring y niveles de API. Distinguir el CLI
   con JVM de la ruta Go/WASM de Studio.
2. Elegir un compilador Kotlin distribuible y ejecutable sin red en navegador, o declarar una ruta
   local separada. La evaluación debe incluir tamaño, licencia, actualización de Kotlin y Compose,
   memoria, tiempo frío/caliente y capacidad para compilar dependencias reales.
3. Implementar primero un proyecto Kotlin sin Compose y después `@Composable` con el plugin
   compatible. No convertir silenciosamente `.kt` en DEX vacío ni ocultar errores del plugin.
4. Mantener una compilación Kotlin mínima en cada escenario browser y nativo; validar con `d8`,
   `apksigner` y ejecución en ART del dispositivo de referencia.

**Criterio de cierre:** proyecto Kotlin sencillo y un proyecto Compose con navegación compilan en
la pestaña desde fuentes; el DEX resultante coincide semánticamente con una compilación de
referencia y el APK arranca en Android real. Si el compilador no cabe o su licencia no encaja, la
fase produce una frontera concreta y una propuesta revisada antes de integrarlo.

### F4. Motor de Compose y fidelidad visual

1. Reemplazar casos especiales por lectura del árbol que produce Compose o por un modelo de
   composición estable. Las reglas no pueden depender del nombre de la app o de textos de ejemplo.
2. Implementar estado, recomposición, modificadores, medidas, alineación, filas/columnas, listas,
   imágenes, tipografía, tema y eventos en etapas pequeñas.
3. Conectar el modelo al editor visual XML existente sin mezclar sus datos: el preview debe indicar
   si la pantalla viene de XML, de Compose o de una aproximación.
4. Comparar capturas con una app Android real mediante `tools/metricas-visual.py`, con viewport,
   densidad, fuente y tema fijados. Agregar resultados de interacción aparte del diff visual.
5. Mantener una línea XML separada del renderer Compose. `layout_alignParentBottom` resta padding y
   margen en fixture sintético (§487). El modelo publica el color del `<shape>` raíz y del item sin
   `state_*` de un selector XML, con control en JSON (§488). A ambos slices les falta comparación con
   ART y captura Android real; los estados pulsado/seleccionado, vectores y otras formas siguen
   pendientes.

**Criterio de cierre:** cada componente aprobado tiene fixture visual, interacción repetible y
métrica; ningún componente no implementado se pinta como control funcional.

### F5. Semántica Dalvik y APIs del framework

1. Priorizar el corpus de F0: excepciones, reflexión, colecciones, strings, threads, callbacks,
   ciclo de vida, widgets y acceso a recursos.
2. Por cada familia, añadir una prueba DEX pequeña con oráculo ART y prueba de vista previa. Medir
   opcode, excepción, retorno, cambio de UI y diagnóstico.
3. Construir stubs de forma modular y versionada por API. No devolver cero en silencio: cada stub
   declara si se emula, aproxima o rechaza.
4. Tratar permisos, red, almacenamiento, cámara, ubicación y servicios como servicios configurables
   con perfiles deterministas. Medir los riesgos de permitir I/O y conservar el modo sin red por
   defecto.

**Criterio de cierre:** cobertura y límites por API y versión; pruebas ART/preview para cada
comportamiento; fallos con stack y método de DEX identificables.

### F6. JNI, ELF y apps nativas

1. **Implementado en §492.** Inspeccionar solo la cabecera ELF con una lectura limitada a 64 bytes.
   Comparar clase, endian y máquina con el ABI declarado en la ruta; distinguir `compatible`,
   `mismatch`, `malformada` y `no_inspeccionada`. Se comprueba `ET_DYN`, pero eso tampoco demuestra
   que la biblioteca se pueda cargar.
2. **Implementado en §493.** Leer `DT_NEEDED`, detectar `JNI_OnLoad` y enumerar símbolos `Java_*`
   en bibliotecas pequeñas, con límites por archivo/APK y prueba ZIP. La comparación con una `.so`
   propia coincide con `readelf` y `nm`; build/verify/preview de APK con esa biblioteca se midió en
   §496. No afirma carga ni ejecución.
3. **Control de host (§494-§497).** Un harness C usa `dlopen`/`dlsym` con una `.so` x86-64 ligada a
   glibc; no prueba Android. El parser de metadatos cuesta 35.9–40.3 µs nativo y 132–240 µs en
   WASM (§495); el preview WASM del APK real produjo el mismo inventario que el nativo en 91.39 ms
   con shim Node (§497).
4. **Oráculo externo (§507).** Unicorn ejecuta la `.so` Android ARM64 real de Compose y fija el
   golden de `JNI_OnLoad`, los ocho registros y una conversión JNI de arrays. Python/Unicorn se usa
   solo para descubrir y comparar ABI; no forma parte del runtime.
5. **CPU Go y WASM probados (§508).** `nativearm64.LoadAt` mapea la ELF y aplica las relocaciones;
   el CPU ARM64 Go ejecuta la misma ruta de `JNI_OnLoad` y `internalConicToQuadratics`, con el mismo
   golden en Go nativo y bajo Go/WASM/Node. Esta etapa cubre un subconjunto trazado de instrucciones,
   imports y JNI.
6. **Integración inicial al preview (§509).** El lector abre de forma perezosa `lib/arm64-v8a/*.so`
   desde la APK; `System.loadLibrary` crea el proceso invitado Go, ejecuta constructores y
   `JNI_OnLoad`; el compilador Go emite declaraciones Java `native` como `ACC_NATIVE` sin `Code`, y
   Dalvik despacha los métodos `RegisterNatives`. Un método de fixture ejecuta una conversión real
   de arrays `float[]` y devuelve el resultado al mismo DEX, tanto en nativo como en WASM/Node.
   También se corrige la inicialización en cero de arrays primitivos de `new-array`. §510 añade
   límites de memoria, validaciones ELF/JNI y errores estables. §511 ejecuta esa misma ruta desde una
   APK fixture con la DSO AndroidX real dentro del worker Go/WASM de Chromium: native y Chromium
   capturan `2` y `1.6`. §512 agrega resolución JNI por símbolo para una APK fixture cuyo ELF ARM64
   no contiene `JNI_OnLoad`: el DEX compila `ACC_NATIVE`, `Java_*` devuelve `42` en Go nativo y en el
   worker de Chromium; la prueba también corre con Go/WASM/Node.
7. **Implementado parcialmente en §§515-518.** Métodos nativos de instancia reciben `jobject`; los handles
   opacos mantienen identidad de objeto y referencias locales/globales, y los method IDs son handles
   estables. La APK sintética de §513 valida `IsSameObject`, `GetObjectClass`, `NewLocalRef`,
   `DeleteLocalRef` y retorno del receptor. `JNI_OnLoad` de Glide real obtiene method IDs y registra
   diez métodos en §515. §516 ejecuta `nativeDecodeByteArray`, que devuelve un `Bitmap` NDK; §517
   conserva esa referencia al pasar por `ImageView.setImageBitmap` y publica los píxeles en el modelo.
   §573 repite ese recorrido con la DSO ARM64 extraída del AAB Watch: una Activity fixture carga
   Glide, decodifica WebP y publica el `ImageView` en Go nativo y Go/WASM bajo Node. §578 añade el
   DEX Glide original y prueba la misma llamada en Chromium. La Activity Watch real completa
   `onCreate` y muestra su layout, pero aún no solicita esa DSO ni recorre su servicio.
   `setImageBitmap(null)`, `setImageResource(0)` y un Drawable opaco también reemplazan el `src` XML.
   §518 implementa `NewString`, `NewStringUTF`, longitudes UTF-16/modified-UTF-8 y las vistas
   `GetString*Chars` con liberación; la APK fixture consulta `GetStringUTFLength` desde una DSO en
   Chromium. §519 añade `GetStringCritical`/`ReleaseStringCritical` y las dos regiones de strings.
   §§520-523 implementan `GetFieldID` cacheado, acceso a campos de instancia `int`/`long` y
   referencias `L...;` mediante `Get/SetObjectField`; una APK con cuatro `.so` ARM64 verifica
   cambios de valores e identidad de objeto en Chromium. §522 conecta campos estáticos `int`, `long`
   y objeto; una APK con dos DSO verifica cambios `int`/`long` visibles desde DEX en Chromium. §523
   añade `Get/SetObjectArrayElement` y `GetArrayLength`: una APK con una DSO comprueba que un
   elemento de `Object[]` escrito por JNI conserva identidad al volver al DEX, también en Chromium.
   §524 hace que `GetStaticFieldID` y los accesos de campo inicialicen la clase DEX; la APK verifica
   que una DSO lea un campo calculado una sola vez por `<clinit>`. §525 implementa los accesores de
   campos primitivos `boolean`/`byte`/`char`/`short`/`float`/`double` estáticos y de instancia; una
   APK con DSO prueba el wrap `byte` en DEX/JNI, y los slots de todos los tipos pasan tests directos.
   §526 implementa las operaciones JNI de creación, elementos, regiones y acceso crítico para
   `int[]`; §527 las añade para `long[]` y la APK prueba el retorno exacto de 64 bits al DEX.
   §528 añade los elementos, regiones y acceso crítico para `boolean[]`; una DSO modifica un slot y
   DEX observa el booleano normalizado. §529 cubre `char[]`/`short[]` y sus reglas de signo en la APK.
   §530 añade `double[]` y verifica el intercambio IEEE-754 de 64 bits en APK/DSO. §531 hace que
   las ocho APIs `New*Array` creen referencias locales y convierte el array primitivo devuelto por
   JNI a un arreglo Dalvik con descriptor, signo y ancho preservados; una DSO crea `[D` y DEX
   comprueba longitud y elementos en Go, WASM/Node y Chromium. §532 implementa `NewObjectArray`
   (slot 172) y el retorno de `String[]`: DEX confirma descriptor, longitud e identidad compartida
   entre elementos en Go, WASM/Node y Chromium. §533 transporta argumentos escalares `float`/`double`
   mezclados por V0–V7 y retorna `double` por D0; la APK fixture verifica `4.125` en los tres
   targets. §534 conecta la asignabilidad de clases/interfaces del DEX con los arrays JNI y prueba
   la covarianza `String[][]`→`Object[][]`; un store inválido se rechaza sin alterar el slot. §535
   instala `ArrayStoreException` JNI pendiente con observación/limpieza nativa y captura desde DEX.
   §536 conecta `CallVoidMethodA`/`CallIntMethodA` con métodos de instancia del DEX: la APK incrementa
   un campo por callback JNI y recupera el valor mediante otra llamada. §537 conecta
   `CallObjectMethodA` y conserva la identidad al volver un objeto DEX a través de la DSO. §538
   implementa `CallBooleanMethodA` con argumentos `jvalue.i` y normaliza el retorno DEX a `jboolean`;
   §539 implementa `CallLongMethodA` para `jvalue.j` y conserva los 64 bits de extremo a extremo;
   §540 añade `CallDoubleMethodA` y conserva el resultado IEEE-754 de DEX a `D0`; §541 añade
   `CallFloatMethodA` y conserva el retorno IEEE-754 de DEX a `S0`; §542 añade los retornos JNI
   estrechos `B`, `C` y `S`, incluida la extensión correcta de `byte`, `char` y `short`; §543 conecta
   `GetStaticMethodID`/`CallStaticIntMethodA` con un método estático DEX. §544 implementa los nueve
   `CallStatic*MethodA` primitivos, con validación exacta del descriptor y registros de retorno
  enteros/FP; la APK verifica `boolean`, `double` y `void`. §545 conecta `CallStaticObjectMethodA`
  con métodos DEX y conserva identidad de objeto. §546 implementa las variantes `Method`, `MethodV`
  y `MethodA` de las nueve familias primitivas estáticas; §547 añade esas tres formas para callbacks
  estáticos DEX con retorno de objeto. Las APK ejercitan `CallStaticIntMethod` y
  `CallStaticIntMethodV`, y las pruebas directas cubren bancos ARM64 mixtos, promociones `float` a
  `double`, `va_list`, spills a la pila y retorno de referencia. §550 añade `NewObjectA` (slot 30),
  y §551 completa `NewObject`/`NewObjectV` (slots 28/29): tres DSOs ARM64 solicitan `<init>(I)V`
  por argumentos `jvalue[]`, registros variádicos y `va_list`; la capa DEX ejecuta el constructor
  y la APK lee `73` en Go, WASM/Node y Chromium. §552 aplica una lista de recuperación a las llamadas
  `JNIEnv` cuando hay una excepción pendiente: la APK/DSO recorre `ExceptionCheck`/`ExceptionClear`
  tras `ArrayStoreException`, y el test directo comprueba que `GetVersion` se rechace sin sustituir
  la excepción. La semántica completa de ART y algunos recovery slots todavía no están modelados.
  §553 valida los retornos de objeto de callbacks de instancia y estáticos contra su descriptor con
  la jerarquía DEX; la APK comprueba `CovariantChild` devuelto como `CovariantBase` y conserva el
  despacho virtual. §554 implementa la cadena de fallo de `<clinit>` para excepciones Java: primer
  acceso `ExceptionInInitializerError`, accesos posteriores `NoClassDefFoundError`, jerarquía
  `LinkageError` y causa preservada por JNI/DEX/WASM y al restaurar el estado. La APK fixture con
  DSO verifica la causa aritmética en Chromium. §555 abre un callback a una API Java externa acotada: `GetMethodID` y `CallIntMethodA` llevan
  `String.length()` al stub existente, y DEX valida longitudes UTF-16 en Chromium. §556 comprueba
  `String.charAt(I)C` con `CallCharMethodA`: una DSO pasa el índice y DEX valida `ñ` y los dos
  sustitutos UTF-16 de un emoji en Go, WASM/Node y Chromium. §557 prueba
  `String.equals(Object)Z`, el paso de un argumento `jstring`, el retorno booleano y `null`. §558
  implementa y prueba `String.startsWith(String)Z` por JNI, con comparación UTF-16, prefijo vacío y
  `NullPointerException` para null. El próximo corte prueba `String.indexOf(String)I` para comprobar
  retorno entero e índices UTF-16 por callback. §559 cubre `String.indexOf(String)I`, conserva
  `fromIndex`, devuelve posiciones en unidades UTF-16 y maneja null/cadena vacía. El siguiente corte
  prueba `String.substring(I)String` y el retorno de un objeto String desde el callback JNI. §560
  comprueba que la referencia `GuestString` se convierte de vuelta a objeto DEX; la APK valida el
  contenido con `equals`, incluso para un emoji y cadena vacía. El siguiente corte prueba
  `String.concat(String)String` para combinar argumento `jstring` y retorno objeto. §561 verifica
  `CallObjectMethodA`, contenido Unicode y cadena vacía con objeto String de vuelta en DEX. El
  §562 cubre `String.compareTo(String)I`: `CallIntMethodA` y DEX verifican orden lexicográfico
  UTF-16, prefijos, igualdad, null y pares sustitutos en Go nativo, WASM/Node y Chromium. El
  §563 verifica `String.contains(CharSequence)Z` por `CallBooleanMethodA`, incluye el descriptor
  interfaz, cadenas vacías, UTF-16 y NPE para null. §564 añade `lastIndexOf(String)` y
  `lastIndexOf(String,int)`; la DSO busca el punto de `leeme.txt` y DEX verifica el último emoji,
  y el test directo comprueba `fromIndex`. §565 añade `String.endsWith(String)Z` con callback
  booleano y pruebas de UTF-16, vacío y null en Go, WASM/Node y Chromium. §566 añade
  `String.equalsIgnoreCase(String)Z`; §567 añade ambos overloads de `String.regionMatches`, con
  DEX/DSO para la forma case-insensitive. Los índices siguen unidades UTF-16; la región negativa
  coincide con Java 17, y los casos `I`/`ı`, sigma y Deseret usan mapeos simples. Las tablas Unicode
  de Go pueden divergir de Java 17 en caracteres nuevos. Siguen pendientes la resolución general de
  métodos externos y la equivalencia de inicialización con ART.
  Los fallos internos sin `Throwable` Java conservan el fallback tolerante del preview para no romper apps que
  llaman APIs de framework aún no modeladas.
8. **Implementado parcialmente en §§515, 581.** El resolver de la APK busca nombres exactos bajo
   `lib/arm64-v8a/`, rechaza basenames duplicados y carga el grafo `DT_NEEDED` de forma recursiva.
   Primero prepara y reubica todas las ELF; luego mapea, registra símbolos y corre constructores en
   orden de dependencia. Los imports se buscan solo en las dependencias de cada DSO o en stubs Go
   explícitos; faltantes, ciclos, símbolos sin proveedor y proveedores ambiguos dan error. La APK
   fixture llama desde un método JNI exportado al símbolo de la DSO proveedora y obtiene `42` en Go,
   WASM/Node y Chromium (§514). §515 además carga una DSO real de Glide WebP desde una APK fixture,
   corre su `.init_array` y `JNI_OnLoad` bajo Go nativo, Go/WASM/Node y Chromium, y registra diez
   natives. Las claves pthread representan un solo hilo; los imports conocidos sin semántica fallan
   con un trap al ejecutarse. La CPU suma `LDR`/`LDRSW` literal y selección condicional, usada por la
   DSO real. §§516-517 decodifican por Glide un WebP lossless RGBA_8888 y conectan su Bitmap a un
   `ImageView`; el JSON muestrea como máximo 4096 píxeles. Siguen pendientes el linker Android
   general, la mayoría de APIs Bionic, concurrencia, otros formatos y rutas de bitmap, símbolos
   versionados, APS2, TLS general y selección de ABI. §581 obtiene `.dynsym` y relocaciones de
   `PT_DYNAMIC`, usa `DT_HASH` o `DT_GNU_HASH` y carga la DSO AndroidX real aun sin section headers;
   §592 suma RELR. El formato RELR se validó con fixture sintética, mientras que la AndroidX real
   sigue usando RELA; APS2 y formatos no cubiertos siguen pendientes. §633 incorpora `dlopen`,
   `dlsym`, `dlclose` y `dlerror` al guest JNI Go: una APK fixture ejecuta
   DEX→`System.loadLibrary`→método JNI→`dlopen` y obtiene el handle del plugin incluido en esa APK,
   en Go nativo y WASM/Node. La misma medición corrige `DT_NEEDED` y constructores en ELF sin
   section headers. El plugin y el consumidor son sintéticos; ninguna APK externa de las probadas
   importa `dlopen`. §634 conecta el guest JNI a libc Bionic API 26/arm64 desde el perfil del
   sistema y ejecuta el símbolo real `strnlen` desde una DSO cargada por una APK fixture. Los
   imports ya modelados por stubs Go conservan ese camino; el resto puede resolver contra los
   exports del perfil. §635 abre `libc.so` del perfil con `dlopen`, busca `strnlen` con `dlsym` y ejecuta el símbolo Bionic real desde DEX/JNI en Go nativo y WASM/Node. Las DSOs llamadoras y los stubs libdl son fixtures/Go. §636 carga el DEX `classes14.dex` y `libtermux.so` oficiales en el guest JNI con ese perfil; ejecuta PTY y comandos Termux en Go nativo y WASM/Node. §638 añade la `libdl.so` Bionic API 26/arm64 real: el `JUMP_SLOT` de la DSO JNI apunta a su `dlopen` exportado y el wrapper carga un plugin APK por el puente `__loader_dlopen`→Go. El test es DEX/DSO fixture, no ejecuta linker64 y deja otros `__loader_*` como traps explícitos. §639 ejecuta el wrapper real `dlsym` y resuelve `plugin_answer` por `__loader_dlsym`→Go en nativo/WASM; §640 ejecuta también los wrappers reales `dlerror`/`dlclose` y confirma consumo único del puntero de error y retorno `0`. §641 demuestra descarga y DT_FINI con ELF fixtures. El perfil medido contiene `libc.so`, `libm.so` y `libdl.so`; bibliotecas ausentes se
   rechazan. El loader reubica RTLD_LAZY eager y solo expone a RTLD_DEFAULT el grupo global; §641 retira del ámbito dinámico los objetos descargados. No implementa versionado/namespace completo, TLS general
   ni concurrencia. La ruta sigue siendo un subconjunto ARM64 con límites explícitos.
9. Resolver shell, filesystem, señales, syscalls, memoria y concurrencia por hitos explícitos. §586
   mantiene una sesión Go y mueve entrada/salida por PTY; §587 conecta el transporte al protocolo
   persistente WASM con FD/PID y transcripción limitada; §589 llega desde la APK real a
   `onServiceConnected`, ejecuta el DSO `getZip` y lee el script por shebang desde la ROM privada.
   §590 presenta PTY en Studio. §591 interpreta el AST real, ejecuta `nano.postinst` como hijo Go y
   busca `update-alternatives` solo en PATH de la ROM. La ruta llega a su ELF AArch64 real y se
   detiene con 126 porque aún no existe ejecución de ELF ejecutable; Termux limpia el prefijo.
   §593 completa el segundo stage de la APK Termux en Go con applets ROM acotados; no usa el runner
   ELF ni el DSO preload. Chromium verifica AAB/OPFS y JNI AndroidX. La integración de Termux real
   desde el DOM se cerró en §626: Studio inicia la sesión Go/WASM y ejecuta `printf` por la PTY; aún
   faltan terminal VT/ANSI, entrada por tecla, resize y señales.
   El parser/evaluador AST, command substitution y los comandos Go `id`, `ln`, `dpkg`, `head`, `sed`,
   `chmod` y `cd` solo cubren las operaciones probadas del perfil apt; no constituyen Bash completo.
   El FS invitado modela lecturas, metadatos, enlaces, glob y permisos acotados; no proporciona una
   raíz Android general.
   §601 enlaza el PIE real y ejecuta `update-alternatives --help`; §602 añade lectura y metadata de
   archivos a un PIE sintético con límites; §603 añade escritura; §604 completa el `--install` del
   PIE real en una VFS mínima; §605 conecta el runner con `Runtime.exec`; §606 ejecuta el mismo PIE
   desde el PTY DEX/JNI real de Termux y conserva su estado en la ROM privada; §607 define y conecta
   un perfil Go de sistema API/ABI, con libc Bionic en memoria y fuera de esa ROM. §608 importa un
   ZIP de perfil desde Studio/OPFS y propaga su API al preview Go/WASM. §609 abre la APK real Termux
   en Chromium y carga `libtermux-bootstrap.so` con Go/WASM. §610 ejecuta en Go/WASM/Node los ELFs
   reales `update-alternatives`, `mkdir`, `rm` y `cp` desde la APK con libc Bionic API 26; el segundo
   stage termina, conserva el DSO preload y la Activity crea `TerminalSession` FD 64. §611 mantiene
   Bash en el prompt; §612 reanuda esa PTY con input real en Go nativo y WASM/Node, pero Bionic
   aborta al liberar el búfer de línea (`ifree`/`je_free`, `free` de dirección no asignada, estado
   134). §613 pone `AT_RANDOM` en la pila inicial, modela `FUTEX_WAKE_PRIVATE` sin waiters y ejecuta
   las tres entradas `DT_INIT_ARRAY` de libc en una prueba aislada con KAB y SP Linux. `dlopen` de
   `libnetd_client.so` ausente se hace retornar `NULL` solo en esa prueba. Después, `malloc/free` de
   hasta 65.536 bytes pasa; la medición histórica de `free` de 1 MiB cae en `arena_run_heap_remove`
   con `x10=0`, pero el test actualizado de §633 libera 1 MiB tras inicializar libc. §614 corrige
   TLS slot 5: Bionic API 26 reserva `TLS+40` para stack guard y `TLS+8` para el hilo; el canario
   ahora procede de `AT_RANDOM`. §615 fija la tabla dentro de `pthread_internal_t`, construye el KAB
   y modela la identidad inicial/`set_tid_address`. §616 lleva preinit y constructores del grafo
   precargado a `RunLinkedProcess`, y `libdl` resuelve handles/símbolos de esos objetos. §617 deja
   el `DT_INIT_ARRAY` principal al `__libc_init` que invoca el entrypoint Bionic y evita una doble
   llamada desde el runner. El linker todavía no ejecuta `linker64` ni llama
   `__libc_init_main_thread`; §632 permite `dlopen` de DSOs nuevas en `LinkedProcess`, y §633 lo
   conecta con el guest JNI Go mediante el resolver de la APK. Ambos mantienen los mapeos y no
   ejecutan `DT_FINI`; TLS sigue limitado a un hilo. §618 añade `statfs`/`fstatfs` sobre la VFS y
   `getsockname`/`getpeername` para AF_UNIX. §619
   inicializa el puntero Bionic `alternate_signal_stack` y modela `sigaltstack(132)` con guardia sin
   mapear, tamaño mínimo AArch64, estado heredable al clonar y limpieza del TID principal al salir; la
entrega de señales no existe.
   La APK real completa bootstrap y crea TerminalSession FD 64/PID 1000 en nativo y WASM/Node. Antes de §623,
   Bash abortaba con 134 al liberar 0x72c27870. §620 localizó en cero el mapbit consultado por free;
   §621 corrigió el offset TPIDR_EL0, defecto de ABI independiente; §622 ubicó el puntero en el
   tcache y siguió el refill hasta la página 39. §623 encontró el error causal en MNEG: calculaba
   +13*96 en vez de -13*96 y desplazaba metadata de la página 13 a la 39. La instrucción quedó
   corregida. §624 procesa `LD_PRELOAD` desde el filesystem invitado, busca símbolos preloaded antes
   de dependencias/builtins y ejecuta sus constructores. Un ELF sintético verifica la interposición;
   la APK real carga el DSO de Termux. El test pasa en Go nativo y WASM/Node: printf se ejecuta por
   PTY y Bash permanece vivo. §625 corrige el `ASR` de 64 bits de Bionic que hacía que Bash recibiera
  `argv` como `envp`; la APK real completa ahora el probe `coreutils` con código 0 y sigue viva en
  la PTY, en Go nativo y WASM/Node. §626 inicia esa APK desde el Terminal de Studio en Chromium y
  ejecuta un `printf` por el formulario DOM; sigue pendiente un terminal VT/ANSI con entrada por
  tecla, resize y señales. Mantener hijos y filesystem dentro de límites medidos. `termios`,
  concurrencia y x86_64 siguen parciales; Godot y un
   juego son pruebas de estrés, no supuestos de compatibilidad. Este host no tiene ART, adb,
   emulator ni KVM.


**Criterio de cierre:** la primera prueba mínima ya pasa con la APK fixture Glide de §§516-517: la
DSO real decodifica una imagen y la actividad la entrega al `ImageView` del preview. El cierre de F6
aún requiere que una app con dependencias ausentes informe el símbolo, ABI o syscall que falta y que
las rutas de bitmap restantes se cubran. Godot/Termux solo pasan cuando sus pruebas funcionales
completas y su salida visual lo demuestran. Un inventario de `.so` no cuenta como ejecución nativa.

### F7. Arquitectura y rendimiento

**Estado: en curso.** El contrato de preview v2 publica configuración explícita del perfil visual
fijo (360×640 dp, 160 dpi, locale y runtime del modelo) y `nivelApi: null`. Studio mantiene v0/v1,
valida los campos obligatorios de v2 y rechaza versiones futuras (§489). §608 añade un ZIP opcional
de sistema cuyo API se refleja en la configuración del preview y en `Build.VERSION`; el fixture
solo aporta `libc.so` API 26, así que no representa un sistema Android completo. El contrato de
resultado de build, perfiles completos y reproducibles, paquete público y retirada gradual del
materializador siguen pendientes.

1. Extender el contrato versionado a resultados de build y hacer seleccionable el perfil del preview:
   API objetivo, densidad, pantalla, locale, árbol, eventos, diagnósticos y causa de corte. Studio no
   debe inferir compatibilidad por ausencia de campos.
2. Después definir un paquete público de preview con tipos de APK, manifiesto, recursos, árbol,
   eventos y resultados de ejecución. Sustituir el acoplamiento por tipos no exportados entre Studio
   y el emulador.
3. Hacer que `tools/materializar-emulador.sh` genere un módulo/import estable o integrar el
   emulador como dependencia del fork con un solo camino de build; retirar copias duplicadas solo
   después de tener paridad nativa/WASM.
4. Separar lector ZIP/APK, motor DEX, APIs Android, layout, Compose, renderer y transporte de UI.
   Mantener el formato JSON versionado para que Studio no dependa de estructuras internas de Go.
5. Añadir benchmarks de APK chico, APK multidex, APK con recursos grandes, `.so` grande y pantalla
   Compose; registrar memoria, latencia y tamaño WASM. Optimizar solo cuellos medidos.

**Criterio de cierre:** resultados idénticos para el corpus anterior, comandos nativo/WASM en verde,
sin compilación de código duplicado y con una mejora medida en tamaño, memoria o latencia.

## Reglas para cada cambio

1. Una sola brecha por entrega, con prueba que falla antes y pasa después.
2. Leer primero la evidencia existente y reutilizar fixtures; no volver a medir algo cerrado sin una
   pregunta nueva.
3. Ejecutar pruebas enfocadas durante el trabajo. Ejecutar la suite completa y el gate al cerrar
   una fase, no como sustituto de pruebas locales.
4. Registrar latencia/memoria para cambios de parser, ZIP, DEX y renderer. Evitar lecturas o hashes
   completos de `.so` si no son necesarios.
5. Actualizar la tabla de límites y la guía del editor junto con el código que cambia la capacidad.
6. No publicar ni hacer push como parte de una entrega sin solicitud expresa.

## Siguiente entrega

§634 conecta el guest JNI al perfil Bionic y ejecuta strnlen real; §635 abre libc.so desde JNI y
resuelve ese símbolo por dlsym. §636 carga la APK oficial Termux, su classes14.dex y libtermux.so
con el perfil API 26/arm64 también conectado al guest JNI. §637 amplía el perfil medido con libm.so
Bionic y ejecuta sqrtf(4)=2 desde DEX/JNI; Termux crea PTY y ejecuta update-alternatives
--help/--install con libc+libm, guardando estado/log/enlace en Go nativo y WASM/Node. Las suites
nativearm64, go vet y el build de producción pasan. §638 ejecuta desde DEX/JNI el wrapper real
`dlopen` de `libdl.so` Bionic API 26/arm64; el `JUMP_SLOT` se compara con la dirección exportada y
el plugin se carga por el puente Go. El test de Activity también confirma que `printf` sale por la
PTY y Bash sigue vivo. §639 añade la ejecución del wrapper Bionic real `dlsym`: compara su `JUMP_SLOT` y resuelve `plugin_answer` del plugin por el puente `__loader_dlsym`→Go, en nativo y WASM/Node. No se arrancó TermuxActivity en Chromium para estas mediciones.

§640 cerró la ejecución JNI de los cuatro wrappers Bionic dlopen/dlsym/dlerror/dlclose; §641 ya mide conteos del grafo, ejecución de DT_FINI_ARRAY/DT_FINI y descarga al último cierre con ELF fixtures. El próximo bloqueo observable es modelar fchownat (syscall 54) para que la segunda línea Bash pueda volver a la PTY, manteniendo explícitos los imports del linker que aún no se soportan. Después siguen símbolos versionados/namespaces, TLS/concurrencia, otras bibliotecas/API/ABI y validación visual en Chromium. AAB multi-módulo, Compose completo y la matriz con F-Droid,
ApkShare, explorador, Termux, Godot y juegos siguen abiertos; cada app requiere APK fijada y prueba
propia. F0/F4/F7 siguen abiertos. Evidencia §641: [242-dlclose-dso-fini-unload.md](evidencia/242-dlclose-dso-fini-unload.md).

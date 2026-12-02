# Matriz de compatibilidad del emulador

**Estado: línea base parcial de F0; no es una certificación de compatibilidad.** Actualizada el
2026-12-01 para el árbol del proyecto actual. Separa construcción de artefactos de la vista previa:
que un proyecto compile o que `apkc preview` devuelva JSON no significa que la app corra en Android.
El preview es un modelo propio, aproximado y determinista para las rutas implementadas.

## Cómo leer esta matriz

- **Medido** significa que la referencia citada contiene un comando y una salida observada.
- **Parcial** significa que se midieron componentes, pantallas o interacciones concretas, no la app
  completa.
- **No soportado** significa que existe un rechazo o una frontera explícita en el código o en la
  medición.
- **Pendiente** significa que no hay evidencia reproducible suficiente en el repositorio actual.
- Las APK reales no están guardadas en Git. F-Droid, NewPipe, Termux y Godot sí tienen hashes
  históricos en §354/§367; el dato identifica aquella medición, pero no convierte el archivo en un
  fixture disponible ni certifica el pin actual. Una fila solo es reproducible al recuperar el APK
  fijado y volver a medirlo.

## Superficies técnicas

| Superficie | Construcción / empaquetado | Vista previa / interacción | Estado actual y evidencia reproducible |
| --- | --- | --- | --- |
| Java con layouts XML | El camino Go compila Java, enlaza recursos y firma APK en navegador con `apkc build --linker go --compiler go`; el ejemplo de Studio tiene build completo medido (§44, §202). El subconjunto de fuente ahora incluye `@interface`, `@Retention(RUNTIME)`, elementos `default` y anotaciones de un solo valor (§500). | El modelo lee manifiesto, recursos, XML y ejecuta una parte del DEX; layouts y API Android son aproximaciones. `Class.getAnnotation` expone valores explícitos y valores por omisión (§500); `getSuperclass`/`getInterfaces` leen `class_def` cuando la clase está en los DEX (§501), `isAssignableFrom` consulta esa misma jerarquía sin afirmar resultados si falta un padre externo (§502). Se miden eventos concretos con `apkc preview <apk>` y `--pulsar` (§201-§213). | **Parcial, medido en fixtures propias.** No certifica cualquier app Java ni todas las APIs. Reproducción de producto: `cd studio && APKC=<binario> sh e2e.sh`; evidencia: [`docs/evidencia/04-clase-java-y-pagina.md`](evidencia/04-clase-java-y-pagina.md), [`docs/evidencia/10-fronteras-deuda.md`](evidencia/10-fronteras-deuda.md) §201-§203, [`docs/evidencia/11-emulador-check.md`](evidencia/11-emulador-check.md) §205-§213. |
| Kotlin fuente | `--compiler go` detecta fuentes `.kt` y termina con `--compiler go no compila Kotlin`; implementación en `apkc/compilar.go:143-154`. | No hay una ruta general para generar DEX desde fuente Kotlin. El DEX precompilado puede alcanzar solo las APIs que el intérprete reconoce. | **No soportado como fuente en la ruta Go/WASM.** Reproducción mínima pendiente de fijar como fixture en F0: añadir un `.kt` a un proyecto y ejecutar `apkc build --linker go --compiler go`. |
| Jetpack Compose | La ruta Go/WASM no compila Kotlin con plugin Compose ni resuelve el build Gradle de una app Compose. | Modelo propio probado en un APK compilado con Material3 y Navigation: emite Scaffold, ocho filas LazyColumn y estado inicial; el botón cambia `rememberSaveable` de 0 a 1 y Navigation abre `details/7` con `itemId=7`, `Detalle 7` y `Volver` (§499). La regresión del callsite quedó corregida (§500); la reflexión DEX y APIs de Lifecycle/Compose avanzaron (§501-§502). Con dos pulsaciones, la regresión actual conserva `error=null`, `Detalle 7`/`Volver`, cuatro DEX, cinco diagnósticos aproximados y 26 avisos (§504). Cuatro `.so` solo inventariadas, no ejecutadas; filas sin `idRef`, no son runtime ni renderer Android. | **Parcial; navegación y texto medidos, geometría y ciclo de recomposición general pendientes.** Go 1.24.0, build WASM y suite con seis fixtures externos omitidos pasan (§504). Evidencia: [`docs/evidencia/100-compose-navigation-lazycolumn-apk-real.md`](evidencia/100-compose-navigation-lazycolumn-apk-real.md), [`docs/evidencia/101-compose-callsite-anotaciones.md`](evidencia/101-compose-callsite-anotaciones.md), [`docs/evidencia/102-class-hierarchy-from-dex.md`](evidencia/102-class-hierarchy-from-dex.md), [`docs/evidencia/103-compose-runtime-apis.md`](evidencia/103-compose-runtime-apis.md), [`docs/evidencia/104-dex-signed-values-appcompat.md`](evidencia/104-dex-signed-values-appcompat.md), [`docs/evidencia/105-watch-runtime-y-regresion.md`](evidencia/105-watch-runtime-y-regresion.md). No se generaliza a otras APK Compose. |
| AAB propio y de entrada | Studio permite elegir AAB propio y, opcionalmente, generar `build/app-companion.apk` con `--aab-apk`; la opción requiere enlazador Go y firmante Go. La prueba Go comprueba que manifest y recursos derivan de las mismas entradas compiladas que incluye la compañera; Chromium confirma DEX idéntico, firmas v1/v2 y APK anterior intacta (§485). Un fixture AAB externo se validó y convirtió fuera del producto con bundletool 1.18.3 (§498). | Preview recibió el APK universal generado por bundletool; el lector ahora procesa su tabla ARSC de dos paquetes, `typeIdOffset` y `RES_TABLE_LIBRARY`. Los splits por ABI/locale/densidad se extrajeron y verificaron por separado, pero no se fusionan ni se seleccionan desde Studio. | **AAB propio y compañera: medido. AAB externo: oráculo bundletool medido y parser universal compatible; importación/conversión directa y selección de splits en producto pendientes.** No se afirma instalación ART ni paridad visual del fixture. Evidencia: §485 y §498; [`docs/plan-emulador-integral.md`](plan-emulador-integral.md) F1-F2. |
| DEX multidex | El compilador reparte y empaqueta varias clases DEX; AAB multidex también se midió con `bundletool` (§223, §228-§230). | El preview carga `classes.dex`, `classes2.dex`, etc. y resuelve llamadas entre DEX (§360). El APK real Google On Demand con 3 DEX completa `onCreate` con 18 nodos; tras arreglos a runtime conserva 11 diagnósticos en la última salida, y no equivale a ejecutar ART (§504). | **Parcial, medido en fixtures.** Reproducción On Demand: `apkc preview /workspace/.cache/apkc-env/fixtures/ondemand-universal.apk`; detalle/hash: [`docs/evidencia/105-watch-runtime-y-regresion.md`](evidencia/105-watch-runtime-y-regresion.md). El banco de build y bundle consta en [`docs/evidencia/11-emulador-check.md`](evidencia/11-emulador-check.md) §223-§230. |
| Contrato del preview | JSON versionado en v2. | Studio acepta los modelos históricos sin versión (v0), v1 y v2; v2 exige una configuración explícita de perfil fijo, pantalla 360×640 dp, 160 dpi, locale y runtime del modelo. `nivelApi` se declara `null`, no se simula ART (§489). | **Parcial, medido en Go/WASM/Node.** El perfil todavía no es seleccionable y no describe un aparato Android real. `prueba-pestana.js` requiere una APK de ejemplo y keystore no preparados en este entorno; no se ejecutó Chromium. |
| Framework Android y layouts | Recursos y referencias de framework se compilan contra el `android.jar` elegido. | El intérprete implementa un subconjunto de Dalvik y stubs. AppCompat consulta el tema del manifiesto con `TypedArray.hasValue/getBoolean`, incluidos atributos directos y `style` del AXML, estilo explícito y defaults `defStyleAttr/defStyleRes`; `AttributeSet` modela getters boolean, int, resource y string por namespace/nombre y por índice, además de `getStyleAttribute`. Respeta el tipo AXML en getters tipados, convierte valores enteros, booleanos, floats, dimensiones, fracciones, colores y referencias sin `raw` en `getAttributeValue` y lanza `IndexOutOfBoundsException` para índices inválidos o valores `TYPE_NULL`. El launcher `activity-alias` conserva su tema o hereda el del target. `ContentFrameLayout` mantiene su `Rect` de padding en memoria y `Rect.set(null)` lanza NPE (§503); reflexión puntual de Kotlin y `String.replace` avanzan en §504. Otros getters de `AttributeSet` y el ciclo de inflación completo siguen fuera. `LinearLayout`, `FrameLayout` y siete reglas de `RelativeLayout` siguen descritas. `ConstraintLayout`, estados de selector, ciclo de vida completo, servicios de sistema y otras APIs quedan fuera; Watch ya supera el campo nulo de Fragment, pero sigue fallando dentro de su coroutine de `onCreate` y no publica una pantalla. | **Parcial, medido en fixtures.** On Demand muestra su pantalla; conserva diagnósticos y aproximaciones. `layout_alignParentBottom` verifica padding/margen (§487) y selector su fallback sin estado (§488); no se mide ART ni captura pixel-perfect. Límites: [`docs/evidencia/104-dex-signed-values-appcompat.md`](evidencia/104-dex-signed-values-appcompat.md), [`docs/evidencia/105-watch-runtime-y-regresion.md`](evidencia/105-watch-runtime-y-regresion.md) y [`docs/plan-emulacion-integral.md`](plan-emulador-integral.md). |
| `.so`, JNI y Bionic | El empaquetado conserva `lib/<abi>/*.so`; el modelo reporta ruta, ABI, tamaño ZIP, cabecera ELF (hasta 64 bytes) y, para archivos pequeños, `DT_NEEDED`, presencia de `JNI_OnLoad` y símbolos `Java_*`. | Tope de 1 MiB leído por biblioteca y 4 MiB acumulados por APK. Distingue clase, endian, máquina, `ET_DYN` y estados de análisis; no carga ELF, no llama JNI ni ejecuta código nativo. `System.loadLibrary` y `System.load*` siguen inertes. La `.so` C de prueba coincidió con `readelf`/`nm` (§493); el mismo APK dio idénticos metadatos en preview nativo y WASM por shim Node (§497). “Compatible” no valida dependencias transitivas, relocaciones, Bionic ni carga. | **Cabecera y metadatos ELF medidos; ejecución no soportada.** Aserciones focales: `TestInventarioNativoInspeccionaCabecerasSinLeerCuerpo`, `TestInspeccionELFRespetaPresupuestoPorAPK`, `TestInspeccionMetadatosELFContraBibliotecaReal` y `TestInertesSinCargaNativaNiRedEnElCodigo`; límites: [`docs/evidencia/93-cabecera-elf-abi.md`](evidencia/93-cabecera-elf-abi.md), §493. |
| Instalación/ejecución Android real | La salida es un APK firmado; AAB se valida como bundle. | El preview no instala ni arranca la APK bajo ART. Las ejecuciones en aparato citadas son oráculos externos puntuales, no una capacidad del canvas. | **Fuera de la ejecución del emulador web.** Comparación real vs preview requiere dispositivo y comandos `adb`; no se marca una APK como compatible por abrirla en el aparato. |

## Apps objetivo

| App / fixture registrada | Construcción | Vista previa e interacción medida | Clasificación y reproducción |
| --- | --- | --- | --- |
| Google Play Core On Demand Sample | El AAB fuente no está en este entorno; la fixture es el APK universal ya convertido. | En 3 DEX termina `onCreate` con 18 nodos y 12 listeners tras 5.476 pasos. Muestra acciones Kotlin, Java, assets y native. Se pulsó «Install all now», pero no hubo transición visible ni evidencia de instalación. La salida actual tiene 11 diagnósticos y 25 avisos (§504). | **Parcial, pantalla inicial aproximada.** SHA-256 `65de84771847765b9068e49ef6319d6224f8412f2564fd4694ac3dd60f58cd31`; reproducir con `apkc preview /workspace/.cache/apkc-env/fixtures/ondemand-universal.apk`. Detalle: [`docs/evidencia/105-watch-runtime-y-regresion.md`](evidencia/105-watch-runtime-y-regresion.md). No demuestra AAB→APK dentro de Studio. |
| F-Droid | No se midió su compilación desde fuentes en esta auditoría. | Se midieron componentes de la portada Compose y tres pulsaciones sobre navegación (§457). La última corrida completa registrada de F-Droid avanzó de 7272 a 7530 pasos; ServiceLoader dejó de cortar en `iterator`, pero el preview se detuvo después en `String.startsWith` sobre nulo (§391). El cambio actual valida e instancia proveedores DEX y tiene cobertura sintética (§484); todavía no se repitió contra el APK real. | **Parcial en componentes; app completa no funcional en la última corrida.** `apkc preview <F-Droid.apk>`; SHA-256 histórico `dac55a0d17b1edf7e7286b48cfbd70c7c52fbb32a00af062c68830a437c47959` (§354), APK ausente del checkout y reejecución pendiente. |
| Termux | No se midió un build desde fuentes en esta auditoría. | §377: `apkc preview <termux.apk>` produjo `activity_termux.xml`, 13 nodos y 25 avisos visibles más `avisos-recortados: 40`; cortó en `bindService() failed`. El inventario incluye bibliotecas nativas, pero el shell, PTY, servicios y binarios no se ejecutan. El APK de esa medición tiene SHA-256 `89416397b70f9ff67a0044e8abe6ef82487cd48fcf543e2d23e02688cc541cf0`. | **No funcional; frontera medida.** El comando literal y la salida constan en [`docs/evidencia/15-apps-reales.md`](evidencia/15-apps-reales.md) §377. Hace falta recuperar la APK y repetir sobre el pin actual antes de usarla como fixture de regresión. |
| Leonisaurov/ApkShare | Compila con `--compiler go --linker go` en la medición de §310; eso valida el camino de build para esa revisión del proyecto, no la ejecución de la app. | En Chromium se midieron 6 nodos y el texto «Cargando paquetes», con el área de lista vacía (§396). La instalación/oráculo real posterior corrigió un `VerifyError`, pero existe divergencia entre las APK y la lista de paquetes (§397). | **Compilación medida; preview e interacción parciales.** Build: `apkc build --linker go --compiler go`; preview: `apkc preview <apk>`. El comando de §310 es nativo y en hospedador WASM, no prueba por sí solo una sesión de navegador. Recuperar revisión fuente, APK/hash y repetir build/browser/oráculo. |
| Simple File Explorer, `com.martinmimigames.simplefileexplorer` 4.18 | No se midió el build desde fuentes. | Con ROM de prueba, permiso concedido y tres pulsaciones, se midieron 32 nodos, 3595 pasos y sin `ejecucion.error`; el modelo es aproximado y usa un filesystem sembrado, no el del aparato (§388, §395). | **Recorrido de navegación parcial medido.** Comando exacto: `apkc preview --rom studio/apkc-emulador/rom.json --permiso android.permission.READ_EXTERNAL_STORAGE --pulsar id/menu_quick_switch --pulsar id/drive_list:0 --pulsar id/list:4 <apk>`. El registro no fija SHA-256; recuperar fixture y repetir. |
| Godot Libre Memory Game 1.2.0 | No se midió el build del juego desde fuentes. | APK real con 5.18 MB DEX y bibliotecas `arm64-v8a`/`armeabi-v7a` de 69.8/75.2 MB. La primera medición es solo el envoltorio Java; el juego no corre (§367). En la posterior, el preview llegó a 1 nodo y cortó en `Window.getDecorView` (§393-§395). SHA-256 de la APK inicial: `df04986688906d73ad7680b9e2ffe00773e2e27ae3132169885c273642331236`. | **No soportado como juego; límite JNI/Godot medido.** Comando de la línea base: `apkc preview <org.quentin_bettoum.librememorygame_9.apk>`; detalles y SHA: [`docs/evidencia/15-apps-reales.md`](evidencia/15-apps-reales.md) §367. Recuperar APK y repetir sobre pin actual. |
| Samsung Watch Face Studio editor | No se midió su build desde fuentes; APK instalada solo como fixture de ejecución. | La APK real carga tres DEX. El modelo anterior fallaba en `FragmentManager` por un campo nulo; ahora llega a 6.039 pasos y falla dentro de `onCreate` por doble finalización de `Job`. Publica un nodo sin layout XML; cinco `.so` solo se inventarían, no se ejecutan (§504). | **Fallida; no representa la pantalla ni el runtime Wear.** SHA-256 `cf6840512ff4394d4d58b59cfaad3733c4f802525308e96707bdf1dd83e7db81`; comando y salida: [`docs/evidencia/105-watch-runtime-y-regresion.md`](evidencia/105-watch-runtime-y-regresion.md). |

## Primera entrega de diagnóstico (2026-12-01)

El preview publica `dexCargados` solo con los DEX que abrió y validó, en orden numérico. Studio
muestra el total en el encabezado de Registro y las rutas (`classes.dex`, `classes2.dex`, …) como
una línea de diagnóstico. Esto confirma carga y parseo; no afirma que cada método se haya ejecutado.
El modelo también publica ruta, ABI, tamaño ZIP e inspección de hasta 64 bytes de la cabecera ELF de
`lib/<abi>/*.so`; en bibliotecas de hasta 1 MiB puede leer `DT_NEEDED`, `JNI_OnLoad` y símbolos
`Java_*`, con presupuesto acumulado de 4 MiB por APK (§493). Registro lo marca explícitamente como
“nativa no ejecutada”. El estado `compatible` solo confirma que los campos básicos de la cabecera
coinciden con la ABI de la ruta; el análisis dinámico no valida carga, dependencias transitivas,
relocaciones ni Bionic. No ejecuta esas bibliotecas (§492-§493). El parser ARSC acepta paquetes múltiples,
pools de nombres locales, `typeIdOffset` y `RES_TABLE_LIBRARY`; el preview nativo/WASM coincide para
la universal generada desde el AAB externo (§498), sin agregar todavía conversión AAB directa. `ejecucion.cortes` describe los límites
de pasos, tareas y pantallas con conteos y el
contexto que se alcanzó; `ejecucion.diagnosticos` tipa el fallback de API sin stub con firma destino,
actividad y método caller, y Studio agrupa callers bajo el mismo aviso legacy mediante un índice lineal (§491). Los rechazos
explícitos que pasan por `rechaza` también tienen categoría, código, destino y caller (§481). El
origen de los avisos de API es el owner que declara el `method_id`, aunque el receptor sea una
subclase (§490).
`Throwable.getStackTrace`, `Class.getInterfaces` y `Class.getDeclaredMethods` ahora publican
aproximaciones tipadas con firma y caller (§482); el resto de aproximaciones aún usa avisos libres.
Los accesos modelados a `Lifecycle` y `SavedStateRegistry` también publican contexto tipado (§483).
El slice de `ServiceLoader` comprueba proveedores DEX y fallos capturables con tests sintéticos (§484);
la APK real de F-Droid sigue ausente y requiere repetición antes de atribuirle avance.
`System.load*` publica nombre, caller y estado no
cargado; Registro relaciona el nombre `.so` con rutas y ABI del inventario, sin cargarlo (§480).
`--sin-ejecutar` y APK sin DEX no publican la lista DEX. Las pruebas Chromium sintéticas y el build
de la plantilla verifican estos contratos en §476-§484 de
[`docs/evidencia.md`](evidencia.md).

## Huecos que siguen abiertos en F0

1. Guardar fixtures legales/reproducibles o un procedimiento de obtención, SHA-256 y versiones de
   cada APK objetivo. Los hashes de F-Droid, NewPipe, Termux y Godot son históricos; falta disponer
   de esos archivos y confirmar que la descarga reproduce cada hash.
2. Repetir la matriz en el pin actual con comandos en un script por escenario y guardar JSON,
   stdout/stderr, tiempo y código de salida. Las mediciones históricas tienen hashes de pin distintos.
3. Registrar por separado: build, conversión/instalación, actividad inicial, pulsos, persistencia,
   avisos recortados, error y llamadas nativas. «Abrió» no cierra las columnas posteriores.
4. En F0, completar categorías para aproximaciones y los rechazos explícitos que aún no pasan por
   `rechaza`. Los metadatos JVM y los accesos modelados de Lifecycle/SavedState ya publican
   aproximaciones con categoría, código, destino y caller (§482-§484); los rechazos cubiertos por
   `rechaza` ya incluyen contexto (§481).
   Los intentos de `System.load*` conservan nombre, actividad y caller, y Registro los relaciona con
   rutas/ABI del inventario sin cargar ni ejecutar `.so` (§480, §492). El fallback de API sin stub conserva destino y
   contexto (§479);
   los cortes están tipados para pasos, tareas y pantallas (§478), el inventario nativo se ve en
   Registro (§477) y los DEX se publican en orden (§476). La primera etapa ELF solo lee hasta 64 bytes
   de cabecera (§492); el análisis de símbolos puede leer bibliotecas de hasta 1 MiB, con tope de
   4 MiB por APK (§493). No hashear ni cargar `.so`.

Hasta cerrar esos cuatro puntos, esta matriz es una **base de trabajo**, no una declaración de
compatibilidad. F0 sigue pendiente por aproximaciones, rechazos y fixtures/hashes repetibles; F2
añadirá la APK compañera del AAB propio y abordará la conversión de AAB ajenos.

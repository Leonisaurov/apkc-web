# Plan — compilar una app Android en el navegador con apkc

## Objetivo y definición de éxito

**Éxito**: abrir una página en el navegador, escribir o pegar el fuente de una app mínima
(`Activity` + layout), y obtener un `app.apk` **instalable y verificado**, sin server, sin SDK, sin
JDK instalados en la máquina del usuario **y sin conexión**: todo lo que compila y empaqueta viaja en
el propio origen de la página. Comprobable: ninguna petición fuera del origen (`evidencia.md` §15),
ningún runtime de terceros. Se demuestra con tres hechos, todos comprobables con
oráculos ajenos a apkc:

1. `apksigner verify --verbose` (en otra máquina) dice v1 y v2 correctos.
2. El apk se instala en un teléfono real y la actividad arranca. *(HECHO el 2026-11-01 con `rish`, el shell de
   Shizuku, en Android 15, sobre el apk que escribe chromium: instala, arranca, y dos y cuatro pulsos sobre el
   botón dejan `content-desc="pulsos 2"` y `"muchos 4"` sin un solo `FATAL` —`evidencia.md` §55—.)*
3. El `classes.dex` producido en el navegador es **idéntico byte a byte** al que produce `d8`
   nativo sobre los mismos `.class` (o diferido con motivo escrito).

**No es éxito**: empaquetar y firmar algo que ya se compiló en otro sitio. Eso es lo único que hoy
funciona del lado cliente y está documentado, pero no es el objetivo.

## Reglas de orden (por qué este orden y no otro)

- **El orden lo marca ahora el oráculo más barato, no la dependencia técnica.** 2G se puede validar
  byte a byte contra `d8` sin teléfono y sin licencia; 3 se valida con `aapt2 dump` y con el
  dispositivo; 1G con `javap`. Por eso 2G va primero.
- **No se abre 1G hasta que 2G emita un dex que el sistema lea.** De nada sirve un compilador Java
  cuyo output no se puede convertir en nada instalable.
- **Nada de este repo entra en `../apkc`** salvo la Fase 0, que es trabajo de la herramienta en sí.
- **Ninguna fase se declara "imposible" sin el texto del error y el comando que lo produjo.** El
  muro de esta ambición se encontró así: `aapt2 compile never started: pipe: not implemented on js`.

## Estado

| Fase | Estado | Evidencia |
| --- | --- | --- |
| 0.1 mensajes de herramienta | **hecha** (apkc `e7bfd01`) | `[build] aapt2 compile never started: pipe: not implemented on js` |
| 0.2.1 `apkc sign` | **hecha** (apkc `a909214`) | `docs/evidencia.md` §7 y §8: `apksigner`, `zipalign -c -p`, `jarsigner` y `zipcheck.py` sobre el apk re-firmado, y el mismo apk firmado **dentro de wasm** en 1,20 s |
| 0.2.2 `apkc verify` | **hecha** (rama `web`): lee el paquete desde el `fs` y comprueba las dos firmas con lectores propios, sin `apksigner` ni `jarsigner` | `docs/evidencia.md` §47: ocho casos cotejados con `apksigner`, mismo veredicto y mismo código de salida, incluidos dos casos que apkc no escribió |
| 1 y 2 (runtime JVM prestado) | **cerradas por decisión del usuario el 2026-10-27**: sin conexión y sin terceros. `d8` sobre una JVM wasm **nunca se probó**, y ya no se probará así | `docs/evidencia.md` §15: la pestaña no hace ni una petición fuera de su origen |
| 2G | **hecha** (rama `web`): lector y escritor de dex en Go, **con `debug_info_item` desde el §56**. El objetivo medido eran 2844 bytes de `d8`; `apkc dex` da **el mismo fichero byte a byte** sobre las `.class` de javac que sobre las que escribe este fork, y lo que separa nuestro fichero del de `d8` ya no es el debug sino el bloque de anotaciones y su marca de origen. `d8` lee el nuestro y lo re-dexa con `rc 0`, y ART del aparato lo verifica y lee sus líneas | `docs/evidencia.md` §13, §20 a §23, §41, §42, §56 |
| 3 recursos sin `aapt2` | **hecha**: `arscwriter.go`, `axmlwriter.go`, `r.go`, `marco.go`, `enlazar.go` + `arbol.go` + `valores.go` enlazan desde los ficheros de texto; `build --linker go` produce un apk que `apksigner`, `zipalign`, `zipcheck.py` y `aapt2 dump` aprueban | `docs/evidencia.md` §28 a §38 |
| 1G Java -> `.class` en Go | **hecha para el subconjunto del `studio/` y algo más**: `javafuente.go`, `javaemisor.go`, `compilar.go`; oráculo doble (`javap -c -p` y el dex idéntico) y rechazo por nombre de lo no medido. El subconjunto llega a campos con modificadores, variables locales, `checkcast`, aritmética entera y el `if`/`else`, la concatenación con `StringBuilder` y la anónima que toca un campo del exterior | `docs/evidencia.md` §40 a §43, §49 a §52 y §53-§54 |
| 4.1 etapas como interfaz | **logrado por otro camino**: no hay interfaz con dos implementaciones, hay banderas (`--linker go`, `--compiler go`) que eligen el módulo de Go en vez del proceso, y `sinProcesos()` se salta el sondeo del SDK. El `os/exec` de siempre sigue ahí para el camino nativo, que es el que funciona con SDK completo | `docs/evidencia.md` §38, §44, §45 |
| 4.2 hospedador de navegador | **hecha**: OPFS + worker + chromium, conducido y verificado por fuera (`docs/evidencia.md` §11, 16 comprobaciones). **Frontera (§452) cerrada sobre el árbol integrado**: el gate final (`1fad569`) da `pestaña: 269 comprobaciones, apk firmada dentro de chromium de 10262 bytes y verificada` y `e2e: todo en orden`; sustituye el gate rojo anterior (41 mal) sobre el árbol final. Por regla 11 esa corrida no revalida ni invalida §11, medido en otro árbol | `studio/prueba-pestana.js` y `docs/evidencia.md` §11 y §452 |
| 4.3 la página | **hecha**: el editor crea, **compila** (`build --linker go --compiler go`, sin procesos), dexa, firma y descarga; sin conexión y sin CDN. **Frontera (§452)**: el gate final sobre el árbol integrado (`1fad569`) está en verde con `pestaña: 269 comprobaciones` y `e2e: todo en orden`, y sustituye el gate rojo anterior (41 mal, con fallos de `idioma app` sobre una fixture sin bloque `es-rMX`); por regla 11 no revalida ni invalida §44/§45. `--locale` queda **en verificación** en su fila: el gate verde corrió sin la fixture traducida | `docs/evidencia.md` §44, §45 y §452 |
| 4.4 empaque y tamaño | `apkc.wasm` **12,78 MB** en el sitio, **3,37 MB** comprimido con gzip y descomprimido en el navegador (§173); el `android.jar` entra por el propio origen (**26361808 bytes**, una vez, guardado en OPFS) | `docs/evidencia.md` §45, §155 y §173 |
| 5 cerrar el subconjunto (Java y recursos) | **cerrada con las fronteras que se enumeran al final**: el núcleo Java y los recursos de la app de cierre están cerrados, y la firma de release ya entra por la pestaña; quedan fronteras menores de recursos (`nodpi`/`tvdpi`, `sw600dp`, `layout-v1`, valores compuestos de `protectionLevel`) —el `try` con `catch` que cruza una salida se cerró en §167—. **Hechos 5.24 a 5.27**, el `invokestatic` sin argumentos, **5.10 (`while`, `for`, `do-while`, `break`/`continue`, §63, §69 y §70)**, **5.12 (`switch` y la caída al siguiente brazo, §64 y §129)**, **5.23 (`StackMapTable`, §65)**, **5.11 (arreglos, `main(String[])`, `new T[] {…}` y los arreglos anchos, §66, §73, §84 y §85)**, **5.1 (`++`/`--` y `+=`/`-=`, §67 y §68)**, **5.9 (`try`/`catch`, `throw`, los dos `catch`, el `finally`, el multi-catch y el `continue` que sale, §71, §75 y §132)**, **5.5 (`private`/`protected` y `access$…`, §72)**, **5.8 entera (§74, §77, §80-§85 y §130)**, **5.4 (`/from16` y `invoke-*/range`, §86 y §90)**, **5.2 (`char`, sus escapes, `caload`/`castore`, `i2c`, `aget-char`/`aput-char` y `sget-char`/`sput-char`, §87)**, **5.3 (`X.class`, `const-class` 0x1c y `==` entre referencias con `if_acmp*`, §89)** y **5.13 (`instanceof T[]` y la forma negada, §131 y §134)**, **5.7 (constructores propios, `super`/`this` y los dos `code_item` de una sobrecarga, §91)** y **5.6 (`throws`, interfaces propias, abstractos e `invokeinterface`, §92)**, **5.16 (PNG en `drawable`/`mipmap` y `roundIcon`, §93)** y **5.17 (`values-xx`, `layout-land` y `drawable-hdpi`, §94 y §103)**; están cerrados el control de flujo, los números, el `char`, los literales de clase, las llamadas de seis palabras, los constructores, `throws`/interfaces, el icono y los dos idiomas, 5.18 completa (§96, §105, §106 y §135), 5.19 completa (§97 y §102), 5.20 completa para API 27-35 (§98), 5.14 completa (§99 y §100), 5.15 (`Signature`, §101) y 5.17 completa (§94, §103 y §107). **5.21 completa, 5.28 hecha, 5.29 hecha, 5.30 hecha, 5.31 hecha, 5.32 hecha, 5.33 hecha, 5.34 hecha y 5.35 hecha** (§104, §108, §117, §118, §119, §121, §123, §124, §126 y §128: v3 escrito y verificado; la pestaña acepta un keystore de release con contraseña, alias y certificado; un `.aab` se firma como JAR v1 y se ensambla en Go sin `bundletool`; la v4 se escribe y se verifica; la rotación v3.1 se escribe con linaje y v4 de dos firmantes; las claves EC P-256/P-384 firman y verifican; el `minSdk` no cambia el firmante v3 sin rotación; la v1 SHA-1 está escrita para `minSdk < 18`) y **5.22 completa** (§109-§116: lambdas estáticas con o sin capturas, `this`, `this::m`, `Tipo::m`, el SAM genérico, el borrado a una cota, `altMetafactory` serializable y con marcadores y la concatenación dinámica de JDK 9, desugrados y ejecutados en ART; los puentes de `altMetafactory` y las constantes dinámicas se rechazan por nombre), §104, §108 y §109-§136. La **app de cierre** (bucle, `switch`, `try`/`catch`, icono y dos idiomas) ya compila y firma con el camino todo-Go (§95, 9861 bytes, `apksigner` y `zipalign` correctos); **instalada y arrancada** en la pantalla secundaria con `virtual_screen` (§136): etiqueta «Cierre ES» y `total 203` en pantalla, tras corregir el `invokevirtual` de un `static` y la firma del constructor. **Después** (2026-11-24): ApkShare compila entero con `rc=0` y 21 clases y su APK queda firmado (§269); las 21 clases salen **byte a byte en dex por clase** contra javac 17, con `classes.dex` de 16504 B = oráculo y APK verificado v1/v2/v3 (§286, medición **del builder**, sin verificación de crítica del artefacto); la capa wasm se re-ejecutó con 0 `FAIL` / 871 `PASS` / 30 `SKIP` (§365) y la casilla `#inc-compilar` permite forzar una compilación completa (§285); la fase sigue en verificación hasta el gate final (regla 11). **Criterio de desempate**: «cerrada con las fronteras» describe el núcleo de esta fase y «en verificación» se refiere solo a las fronteras que no tienen gate propio; cuando esta celda y una fila concreta difieran, manda la evidencia propia de esa fila sobre el árbol final (regla 11), no el estado genérico de la fase. El gate final y la publicación corrieron en verde sobre el árbol integrado (§452, fila 6); sigue fuera la CI remota | la sección «Fase 5» de este plan y §269, §284, §285, §286 y §452 |
| el apk en un teléfono real (hecho 2 del objetivo) | **HECHO, y sobre el apk que escribe chromium** —sin `adb`, con `rish` (el shell de Shizuku) en Android 15—: `pm install -r` `Success`; `am start -W -S` `Status: ok`, `LaunchState: COLD`, `TotalTime: 316`; dos `input tap` sobre `com.myapp:id/pulsar` dejan `content-desc="pulsos 2"` y cuatro `"muchos 4"`; `Toast` en `SurfaceFlinger` y `FATAL EXCEPTION` 0 veces; `pm compile -f` `Success` con `[status=verify]`. El camino hasta ahí destapó cuatro defectos de layout que `d8` no veía (§55) | — |
| 6 sitio publicado en Surge | **hecha sobre el árbol final**: `sitio/` se genera con `sh tools/correr.sh sitio` (**76 ficheros**, versión `243ba75925fe`, `sitio.zip` de **11670060 bytes**) con el `apkc.wasm` del HEAD, y `surge . publish` publica esa misma versión en **`https://apkc-studio.surge.sh/`**. Verificación en el host real sobre el árbol final (§452, párrafo final): **16 comprobaciones bien, 0 mal**, `103 peticiones, 0 fuera`, apk de **9187 bytes** verificada por `apksigner` v1/v2/v3. El service worker sigue poniendo COOP/COEP donde el host no los da y la página se recarga una vez. **Registro fechado**: sobre la build congelada anterior el host dio **10/10 con HTTP/2** (§155), compilaba, firmaba, `apksigner` verificaba v1/v2/v3, cero peticiones fuera del origen y el hash del gz servido era idéntico al local; aquello era estado vigente entonces, hoy es histórico | `docs/evidencia.md` §153-§155 (host real, build anterior, registro fechado) y §452 (publicación y verificación sobre el árbol final); §184, §196, §198 y §242 (gate final de su árbol); §252 no se cita aquí: mide la asignación como expresión, no el host |
| mejoras posteriores (P3 → P2 → P1) | **hechas**: doce mejoras (A1-A4, B1-B4 y C1-C4), 12/12 de la cola del plan, con evidencia §156-§175; la cola adicional Alta/Media/Baja de §164-§175 se cuenta aparte. Verificadas en Chromium y con gate en verde (Firefox queda con la frontera del §173) | `docs/evidencia.md` §156-§175 y `docs/plan-mejoras.md` |
| segunda tanda de mejoras y robustez (§176-§198) | **hecha salvo las fronteras de §194**: tres temas visuales, PWA/idioma/paleta, Trusted Types, firma/AAB/Java/recursos, ART en la Blackview, progreso y respaldo de caché, verificación del wasm publicado. Gate rc=0 con 87 comprobaciones de pestaña; host real 10/10 con HTTP/2. Varargs y TWR múltiple cerrados en §199; quedan ART/Safari reales en CI, el host/truncamiento y un advisory del detector (contraste calculado; §197). **Después**: la verificación de ART se amplió a ocho casos en el aparato —`dexdump -a` igual a `d8`, `install`/`am start` y `logcat` en verde— (§236), y la inyección de shell por `package`/actividad y las «zip bombs» se cerraron con sus falsificaciones (§237); las colas de esa auditoría —la CSP que nombra la política de Trusted Types, el temporal de `os.CreateTemp` y el `--ks-pass file:`— se cerraron en `d5efe3d` y están documentadas en `§237` | `docs/evidencia.md` §176-§199, §236 y §237, `docs/situacion.md` y `INFORMA-SEGURIDAD.md` |
| 7 vista previa y emulador en el editor | **hecha y cerrada con §203**: `apkc preview` lee el apk y devuelve el modelo (661 B sin ejecutar, 897 B con ejecución) y el intérprete corre `onCreate`, los clics que se le mandan y los `android:onClick` del layout. La página lo enseña con el mismo modelo en dos modos —**Vista previa** (el `res/layout` del editor dibujado, sin compilar, con **modo editar**: lápiz, paleta de cinco tipos, arrastre que escribe márgenes o reordena y `Supr` para borrar) y **Emulador** (pantalla de la app con **cuatro secciones con pestañas** —Pulsar, Registro, Consola de `println`/`Log.*` y Terminal PTY separadas de la consola de compilación; la Terminal ya inicia sesiones Go/WASM, acepta teclado común, sincroniza el winsize y actualiza `TIOCGWINSZ` en ejecuciones enlazadas (§626-§629)—, y el clic se entrega en el canvas del panel y en el de Pantalla)— en el panel del editor y en la vista **Pantalla**, con los dos redimensionables. El editor de layout
tiene además ficha de propiedades (id, texto, color, fondo, tamaños, gravity, márgenes), raíz
configurable y paleta de 18 tipos (los no dibujados se marcan). Gate en verde (`pestaña: 184
comprobaciones` sobre el árbol reconciliado). No se porta WineDroid (GPL): implementación propia MIT sobre los lectores AXML/arsc/DEX del fork, declarada en `studio/NOTICE.md`. El intérprete ganó el **hot swap** como primitiva en §238 (`e5af669`): identidad y estado conservados y despacho al método nuevo, y su UI cerrada en §249 (`9a61a23`): el campo de firma, el botón por panel y el arrastre de un `.dex`. **Después** (§287): el emulador se midió contra Droidloom en el cell con captura real (fondo `#FFFFFF`, texto `#30323A`, botón 88×48 dp con `textAllCaps`), el hot swap pasó a casilla visible sin selector y la compilación quedó en un clic con API visible. No se ejecutó CDP por temperatura en aquel momento: la crítica del hot swap aprobó **con condición CDP**; la compilación en un clic y la API visible quedan **cerradas en navegador con el matiz** (§401), con CDP real sobre chromium headless y el wasm sha `e42ee478…`, aunque el clic abre el panel, selecciona Compilar y enfoca `#compilar-debug` —la compilación la dispara el segundo clic, no se afirma «un clic compila»— y `apksigner`/`zipalign` sobre el APK resultante quedan `incierto`. Siguen abiertas las deudas del emulador —geometría (radio, acento, recorte) cerrada en §293; siguen abiertas la densidad de renderizado, la barra de estado y el tema— y del hot swap; nada más de esto se da por verificado en navegador | `docs/evidencia.md` §201, §202, §203, §238, §249, §287, §401 y §627, `docs/plan-vista-previa.md` |
| 8 diagnóstico del editor (D1 → D6) | **D1 hecha** (§200): `check --proyecto` enlaza la `R` en memoria y `setContentView(R.layout.main)` deja de dar un falso error; los errores llevan `archivo:línea:columna` y subrayan el token. **D3 hecha** (§202): autocompletado de recursos y del `android.jar` en Java y de etiquetas, atributos y valores en XML, con dos contextos que no se cruzan, más un linter de XML local cuyas filas dicen su origen en el panel de Diagnóstico. **D2 medida (§329) y D4 hecha (§330) sobre el árbol reconciliado en `1a60875`; D5 y D6 en verificación**: la sonda nativa con 11 repeticiones da un rango de 7,3–28,5 ms con `R` (28,5 ms los midió el auditor) frente a 187,5–261,6 ms enlazando `res/`; la aserción frágil `<30 ms` se sustituyó por `conR < sinR/2`. Las cinco cifras CDP son anteriores a la reconciliación. La asignación cualificada sale a cero errores con el dex byte a byte contra javac 17. §331 da columna al error del parser con su falsación. §332 deja la decisión de sesión persistente **incierta** (medianas CDP 24,3 % / 10,1 % / 67,7 % frente al 1/3, no re-medidas tras `6496918`) y no cierra D5; §333 reejecuta en node las siete primeras filas de la matriz sobre el submódulo `a41db75` (matriz D6 + cronómetro), y deja la octava **`incierto`** en CDP: la corrección prohíbe chromium y `6496918` arregla D7, pero no hay medición suya en este árbol. `docs/plan-incremental-web.md` mide por qué el `--inc` de apkc no sirve dentro de la pestaña (I1-I5: I4 con gate pendiente, I5 por debajo del criterio). Sin gate final, CDP, publicación ni red externa | `docs/plan-diagnostico.md` (D4 hecha, D5 y D6 en verificación), `docs/plan-incremental-web.md` (I1-I4 hechas, I5 medida) y `docs/evidencia.md` §200, §202 y §329-§333 |
| dependencias `jar/` en el compilador Go | **hecha y cerrada** (2026-11-23): `apkc compile/build --compiler go` consume `jar/*.jar` y `classes.jar` de los `.aar` desde disco u OPFS, sin red y sin `apkc-deps` en runtime. El jar real `android-support-v4.jar` se dexa entero —520 clases en dos dex, firma v1/v2/v3, `zipalign` y `dexdump` en verde— y el inventario de rechazos queda en **0** (§225); además están medidos el reparto de 70 000 métodos (§223), la clase duplicada entre jars (§224), `goto/32` (§226), el `check` con todos los fuentes (§227), el dex de la app (§228) y el `.aab` multi-dex con `bundletool` (§229). El gate final de ese árbol sale `e2e: todo en orden` (§230). Siguen fuera `invokedynamic`/`condy` y API < 21 | `docs/plan-deps-red.md` y `docs/evidencia.md` §223-§230 |
| diez plantillas compilan y se emulan | **hechas** en el submódulo (`096aee7`…`b5ff4d9`): las diez plantillas del selector compilan con el compilador Go de `apkc` y su emulación queda fijada con `apkc preview` | `docs/evidencia.md` §291 (las diez plantillas compilan y se emulan con `apkc preview`) y §292 (`e2e.sh` en un solo gate); commits `096aee7`…`b5ff4d9` del submódulo `studio/` |
| `e2e.sh` sobre las diez plantillas | **en verificación**: el guion compila y emula las diez (`5cfb5b5`, `fb69a51`), pero la corrida sobre el árbol final (`f91e5fe`) dejó `e2e: 1 problemas` con `FALLO: la pestaña con apkc.wasm` y `253 comprobaciones bien, 3 mal`; el `TypeError: Cannot read properties of null (reading 'buffer')` se reprodujo después en pruebas de pestaña independientes (`docs/evidencia/14-banco-wisp-lienzo.md:1772-1790`), y la causa del `null` sigue **en verificación** (§299). La suite Go completa está en verde (`ok github.com/ajinasokan/apkc 184.017s`, §299). El builder del WISP dejó la prueba focal en `256 comprobaciones bien, 0 mal`, el gate final documentado en §452 (`gate-final5.log`, árbol `1fad569`) sí repitió `e2e.sh` en verde con las diez plantillas (`crear: todo en orden (36 comprobaciones)`, `pestaña: 269 comprobaciones`, `e2e: todo en orden`); la fila se mantiene **en verificación** a la espera de reevaluar su estado con evidencia propia sobre el árbol final | `docs/evidencia.md` §292, §299 y §452, logs `~/.cache/apkc-web/e2e-final/e2e.log`, `~/.cache/apkc-web/tmp/pestana-focal-final.log` y `~/.cache/apkc-web/tmp/pestana-focal-final2.log` |
| fidelidad del emulador | **hecha**: el botón se alinea con ART, se escala antes de dibujarse y se recorta al marco (`ed7db79`); la prueba con CDP sale en verde (solo `ed7db79`/§293, no cubre §334-§339) | `docs/evidencia.md` §293 (fidelidad del emulador web frente a la captura real de Droidloom); commit `ed7db79` del submódulo `studio/`, CDP en verde solo sobre `ed7db79` |
| sección de dependencias de primer nivel sobre WISP | **hecha**: el editor incorpora una sección propia con parser de coordenadas y procedencia, construida sobre el módulo WISP (`3f2b0e9`) | `docs/evidencia.md` §294 (la sección de Dependencias pasa a primer nivel sobre WISP); commit `3f2b0e9` del submódulo `studio/` |
| `--locale` en `apkc preview` | **en verificación** (`b47a8ff`): el flag lee los valores del idioma pedido (`values-es`, `values-es-rMX`) sin cambiar ids, rutas ni drawables; sin flag conserva el contrato anterior. La punta Go está en verde (§290), pero la punta CDP (§326) exige una apk de fixture traducida y el gate con `APK_FIXTURE` quedó rojo; el gate final de §452 está en verde sobre el árbol integrado, pero corrió sin esa fixture y no cierra esta condición. No se da por hecho hasta repetirlo en verde con esa fixture | `docs/evidencia.md` §290 (`go test -run TestPreviewLeeValoresDelIdioma -v .` y `go test ./...` en verde, `preview --locale es` → `Hola!` y sin flag → `Hello!`), §326 (punta CDP) y §452 (gate final verde sin `APK_FIXTURE`) |
| stubs del intérprete de `preview` | **hechos** (`c80a837`): los stubs de `checkSelfPermission` e `invalidate` quitan los dos avisos sin cambiar los efectos observados | `docs/evidencia.md` §289: 1 → 0 avisos en `chatbt` y en `lienzo`, mismas cinco capturas y mismas 17 operaciones, `go test ./...` en verde |
| paneles flotantes para todos los módulos (§340-§347) | **hecha en la capa node**: la geometría pura, el registro de módulos, los envoltorios sin renombrar ids, la consola pequeña con aristas fijas, la persistencia versionada con migración y el z-order creciente se falsan con `node prueba.js` → `prueba: todo en orden` (código 0, sin `PRUEBA FALLA`), y cada una de las seis aserciones nuevas falla al retirar su cambio (§346). **En verificación**, sin ejecutar: la medición 1:1 con `getBoundingClientRect()` en `prueba-pestana.js`/`prueba-navegador.js`, el oráculo de Droidloom, `tools/entorno.sh gate` y la publicación; no se da por verde ninguna por analogía (regla 11) | `docs/evidencia.md` §346 y §347; commits `19d92b9`, `e31b073`, `08e747b`, `c0727b6`, `c2215f2`, `b0d16c9` y `12b98f9` del submódulo `studio/`; puntero del padre y push ejecutados (§358) |
| fidelidad 1:1 del emulador (§334-§339) | **en verificación**: F0-F4 tienen medición propia en node y Go (§334 integra el diff de la reserva vacía `§311`, que no es una medición; §335 pinta dos notas en la sesión viva sin el aviso del `getCount`; §336 refluye cinco botones dentro de 360 dp con no-intersección separada a 64 dp; §337 recorta la capa del campo; §338 pone al `EditText` el tema del aparato), pero la mitad CDP de §337/§338 y el oráculo Droidloom **no corrieron** sin autorización expresa —el usuario retiró la temperatura como bloqueo—; no se da por hecha por analogía con §293 | `docs/evidencia.md` §334-§339 y `docs/evidencia/21-emulador-fiel.md`; commits `248bd97`, `8969351`, `a72965d`, `4552426` del submódulo y `9026a80`, `6ca2341` del superproyecto; gate y publicación pendientes; `§311` es reserva vacía, no medición (`docs/evidencia.md:475-476`) |
| separación del emulador en `apkc-emulador/` (§350-§352) | **hecha en capa node/Go, en verificación CDP/gate**: 59 commits importados con `subtree split --ignore-joins`, 34 `preview*.go` materializados byte a byte por los seis hooks antes de cada build, `go test ./...` en 260.651 s, wasm byte a byte igual al de `HEAD` cuando se compila desde la misma ruta, el mismo JSON de `preview` (`pasos: 22`) y `node prueba.js` sin fallos. **No ejecutados**: gate, `prueba-pestana.js`, `prueba-sitio.js` y publicación; `git push` ejecutado en §358; el `ahead` de `studio` es 0 con gitlink `4a17f84` | `docs/evidencia.md` §350-§352 y `docs/evidencia/23-emulador-modulo.md`; gitlink anidado de `studio` en `be462d5141f3106e72b3e76a5cd8e0335324161c` (`7c73d6d…`, `c54e55114568b05947170a879f989e550b6766ee` y los posteriores, registros históricos fechados; regla 14, `AGENTS.md:125-126`; `563e991`, `4117a8f`, `a2a6c29`, `c448442`, `6a207cd`, `ec842d4`, `a83ebcd`, `bf7477e`, `2a42a84` y `0c01986` como registros históricos fechados), sin pin espejo en el padre. Actualización (integración final, commit `688a7ad`): el pin pasó a `a83ebcd…`. Actualización (esquema de colores de Termux, commit `84a7b90`): el pin pasó a `bf7477e…`. Actualización (lote Boolean/gestor, commit `c179a0b`): el pin pasó a `2a42a84…`. Actualización (filas del gestor, commit `69e798c`): el pin pasó a `0c01986…`. Actualización (LayoutParams de Termux, commit `acc7d44`): el pin pasó a `c54e551…`. Actualización (getLifecycle, fecha 2026-11-26): el pin pasó a `83560681816604d0445ae365c506e453196fff41`, vigilado con la guardia de arriba; `c54e55114568b05947170a879f989e550b6766ee` queda como registro histórico fechado. Actualización (saved state, fecha 2026-11-26): el pin pasó a `996ca07ea35735234713faaa4fc9ee8388720d02`, vigilado con la guardia de arriba; `83560681816604d0445ae365c506e453196fff41` queda como registro histórico fechado. Actualización (mLifecycleRegistry, fecha 2026-11-26): el pin pasó a `9a6ec572fc72dcb374e692d094b627b1960c8efc`, vigilado con la guardia de arriba; `996ca07ea35735234713faaa4fc9ee8388720d02` queda como registro histórico fechado. Actualización (FragmentActivity/getSavedStateRegistry, fecha 2026-11-26): el pin pasó a `c0e60ca39ee746abb5350fe4d6533de683d7467f`, vigilado con la guardia de arriba; `9a6ec572fc72dcb374e692d094b627b1960c8efc` queda como registro histórico fechado. Actualización (desreferencia de recursos, fecha 2026-11-26): el pin pasó a `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, vigilado con la guardia de arriba; `c0e60ca39ee746abb5350fe4d6533de683d7467f` queda como registro histórico fechado. Actualización (split de dos argumentos, fecha 2026-11-26): el pin pasó a `3627870852d551d954c59039de25c6c4b89048c0`, vigilado con la guardia de arriba; `26cf94ae33a85da82b05d7fc60e30a0307643ea6` queda como registro histórico fechado. Actualización (integración final de -trimpath, Services y SplashScreen, fecha 2026-11-26): el pin pasó a `bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, vigilado con la guardia de arriba; `3627870852d551d954c59039de25c6c4b89048c0` queda como registro histórico fechado. Actualización (servicios sin `os`, fecha 2026-11-26): el pin pasó a `8156934eb63d6e709d8a7f233be78634b981d015`, vigilado con la guardia de arriba; `bc4946ad599be3a986b4364b6d45a7c23ed7acd2` queda como registro histórico fechado. Actualización (seis familias ausentes, fecha 2026-11-26): el pin pasó a `b7854d6ad010518676e42f0090914c53eba89fda`, hoy registro histórico; `8156934eb63d6e709d8a7f233be78634b981d015` queda como registro histórico fechado. Actualización (altura de la lista y texto de ApkShare, fecha 2026-11-26): el pin pasó a `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac`, vigilado con la guardia de arriba; `b7854d6ad010518676e42f0090914c53eba89fda` queda como registro histórico fechado. Actualización (Stream.filter desde el dex, fecha 2026-11-26): el pin pasó a `c57446f33bfdb90b32b507929f19e7d6635b9582`, hoy registro histórico. Actualización (intención de red WISP, fecha 2026-11-27): el pin pasó a `be84e07518e2e7abb49a2285a7520dc17e311559`, hoy registro histórico. Actualización (layouts e iconos reales, fecha 2026-11-26): el pin pasó a `629bb82e5ce204cf57199f5b149df50b6eb26ef5`, hoy registro histórico. Actualización (modelo del gestor de la cell, fecha 2026-11-27): el pin pasó a `95c8929a912d7aa2befb9ef2aed4c2deb773ec7f`, hoy registro histórico. Actualización (reinicio de permisos y botón y diálogo de permisos en `studio`, fecha 2026-11-27): el pin pasó a `56ff007a2a7fd3b424f5c326ee44ee00e3e4ee69`, hoy registro histórico. Actualización (drawables muestreados y `findViewById` recursivo, fecha 2026-11-27): el pin pasó a `701546677a4980fda88e4a90dcc434049bce816d`, hoy registro histórico. Actualización (fusión de Compose con el gestor de permisos y tema oscuro, fecha 2026-11-27): el pin pasó a `32a3d511e9ec2b4ed64f2057ece7ec59c59d7a09`, hoy registro histórico. Actualización (entrega de permisos por callback y radio Bluetooth, fecha 2026-11-27): el pin pasó a `7c73d6d4a1b7ffe7d1ca9897a821783be8253793`, hoy registro histórico fechado; `32a3d511e9ec2b4ed64f2057ece7ec59c59d7a09` queda como registro histórico fechado. |
| apps reales, Fase C (§359) | **hecha en capa Go/node, en verificación CDP/gate**: lanzadora y layout leídos del manifiesto (`enabled` tipado con `tipoBooleano`, alias con `targetActivity`, prioridad `MAIN`+`LAUNCHER`+`DEFAULT`, orden `pedido` → `layoutID` → `activity_<Nombre>` y centinela `sin-layout-xml:` sin fallback alfabético); siete focales en verde, suite `460.631s`, F-Droid con `org.fdroid.MainActivity`/`layout=''`/un `FrameLayout` y el gestor con `res/R5.xml` de 30 nodos | `docs/evidencia.md` §359 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/fase-c-evidencia/` y `~/.cache/apkc-web/fase-c/` |
| apps reales, Fase B (§360) | **hecha en capa Go/node, en verificación CDP/gate**: `dexDelApk` descubre `classes.dex`, `classes2.dex`, … en orden numérico y rechaza descriptores duplicados; `ejecutaOnCreateConEventos(dxs, …)` exige `ejecucion.actividad == claseCorta(descriptorDeActividad(…))` con el descriptor del manifiesto **y** `met.dex == dx[1]`, sin campo JSON nuevo; cuatro focales en verde, suite `210.695s`, `dexdump` fija actividades en `classes2.dex`/`classes20.dex` | `docs/evidencia.md` §360 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/fase-b-evidencia/` |
| apps reales, Fase D (§361) | **hecha en capa Go/node, en verificación CDP/gate**: 12 stubs (`getAction` → `android.intent.action.MAIN`, `getClass` → `Class` sintético, `Dialog.setContentView` sin tocar `m.layoutID`, guardián de nulo intacto); en el cuarto APK avisos de la familia 12 → 0, `pasos` 162 → 1131, `error=None`, `res/R5.xml` de 30 nodos, SHA `f207c043…` → `28a6e68a…`, suite `438.144s`; otras tres sin regresión (13/8/3 avisos) | `docs/evidencia.md` §361 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/fase-d-evidencia/preview-post.json` |
| apps reales, Fase E (§362) | **hecha en capa Go/node, en verificación CDP/gate**: tema por id de atributo (`textColorPrimary`, `colorBackground`, `windowBackground`), sin campos nuevos, filas vía `expandeListas` (`preview.go:1019-1071`), test negativo `TestElModeloNoInventaColorSinTema`, suite `505.205s` con `tcr -r 256M` y `node prueba.js` → «prueba: todo en orden»; comparación visual en navegador y publicación pendientes | `docs/evidencia.md` §362 y `docs/evidencia/15-apps-reales.md`; commits `77dc8e5`/`a2a6c29` y studio `4d4dbd9` |
| apps reales, integración (§368) | **integrada y verificada en la capa Go**: C `98cedf1`, B `28c22de`, D `376def6`, E1 `77dc8e5` y E2 `a2a6c29` en el emulador y `4d4dbd9`+`6cf42c1` en studio, conflictos resueltos conservando los cinco frentes; `go test -count=1 ./...` → `ok … 196.940s`, rc 0, 0 FAIL; el recuento de funciones de test no se mide en este `§`: el comando imprime una línea `ok`; cinco JSON con el centinela de F-Droid, `res/v9.xml`/6 nodos en NewPipe, `activity_termux.xml`/13 nodos en Termux, `error=None`/0 avisos/`res/R5.xml`/30 nodos en el gestor y mismo error/6 avisos en Libre Memory Game. CDP, gate y publicación sin ejecutar | `docs/evidencia.md` §368 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/integracion/` |
| apps reales, ROM con permisos (§369) | **medida en el emulador y verificada en la capa Go/node, en verificación CDP/gate**: `03b772d`/`49a5726` en el lote `6a207cd`; `id/list` del gestor gana 2 filas con `/storage/emulated/0` solo con `READ` concedido, no con el clic; tres SHA (`28a6e68a…`/`e603739d…`/`88eb9f85…`), `checkSelfPermission` → `-1` y `MANAGE_EXTERNAL_STORAGE` denegado; sin CDP, gate ni publicación | `docs/evidencia.md` §369 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/rom-permisos/json/`; `studio/apkc-emulador/ROM-PERMISSOS.md` |
| apps reales, lote integrado (§370) | **integrada y verificada en la capa Go**: `99a4c3b`, `a7683be`, `157eab5`, `9c5ca8d`, `1fbaaa1`, `5b591ba`, `c3f1e55` y `6a207cd` sobre `c448442`, integración `1e1bb03`; `go test -count=1 ./...` → `ok … 257.828s`; cinco APK, base → lote, 468→700, 379→508, 223→284, 1131→1137 (`error=None`) y 333→547 pasos, con avisos 12→4 y 8→3; CDP, gate y publicación sin ejecutar | `docs/evidencia.md` §370 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/integracion-frentes/` |
| apps reales, colecciones y trazas (§371) | **medida en el checkout principal, en verificación CDP/gate**: `5676be4`/`8ef0b12`/`ec842d4`, 13 focales en verde; avisos integrados → deuda, 4→4 (`forName` queda), 3→3, 6→4, 7→6 y 1→1, con `layout`/`nodos` idénticos en las cinco; `copyOfRange` cotejado contra java 17; sin CDP, gate ni publicación | `docs/evidencia.md` §371 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/colecciones/salida-integrada/` y `salida-deuda/` |
| apps reales, recursos y preferencias de Termux (§372) | **integrada en el checkout principal con `688a7ad`, verificada en la capa Go/node y en verificación CDP/gate**: los cinco commits `af72d22`, `5558e02`, `4bdebeb`, `7162fdc` y `6366291` ya están en el árbol, con pin de emulador `a83ebcd…` en su día y pin de entonces `bf7477e…` tras el esquema de colores (cherry-pick `bf7477e…` en `studio/apkc-emulador`, gitlink de studio `ed39a58f`, padre `84a7b90`); pin vigente entonces `996ca07…`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`) (`bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, `3627870852d551d954c59039de25c6c4b89048c0`, `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, `c0e60ca39ee746abb5350fe4d6533de683d7467f` y `9a6ec572fc72dcb374e692d094b627b1960c8efc` quedan como registros históricos fechados); 223 → 64 → 408 → 503 → 719 → 3798 pasos como registro fechado y **4784** en la corrida final, con la frontera nueva `Set.iterator` en `TerminalColorScheme.updateWith`; el frente del color avanzó a **6599 pasos**, con `ejecucion.error` en `setTerminalToolbarView` (`ViewGroup$LayoutParams.height` nulo) y sin `Set.iterator`, suite `go test -count=1 ./...` → `ok … 170.448s`, 0 `FAIL`, y focales `ok … 0.041s`; tres APK byte-idénticas en el registro fechado y gestor solo con el aviso `preferencias-memoria:`; cero peticiones fuera del origen para Fase G; sin CDP, gate ni publicación | `docs/evidencia.md` §372 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/recursos/salida/`, `~/.cache/apkc-web/integracion-final/termux.json` y `~/.cache/apkc-web/integracion-color/termux.json` |
| relay WISP propio (§373) | **medido en la capa Go/node, en verificación CDP/gate**: DNS `163.192.151.24` y puertos 80/443 abiertos con `curl` → `Connection refused`; studio `ffcc49a`/`64eac8a`/`deda61c` y padre `18a564b`/`d15cf3c`/`682c6ec`, con `wss://wisp.dolci-vita.link/wisp/` precargado en `#wisp-url`, guarda en `relayActual` y aceptación por igualdad exacta sin `PermitirRelaysPersonalizados`; `sh tools/correr.sh wisp` rc 0, `wisp-externo` sin variable rc 2, `node prueba.js` en orden, test focal PASS y suite `205.713s`; `#wisp-selector` oculto, seis relays de terceros sin cambios y sin campo JSON nuevo; relay Go de `tools/wispd/` aprobado al medir, sin petición externa con el módulo apagado; despliegue y verificación remota en `§374`; sin CDP, gate externo, red ni publicación | `docs/evidencia.md` §373 y `docs/evidencia/15-apps-reales.md` |
| relay WISP propio desplegado (§374) | **desplegado y medido en remoto, no integrado en la página**: VM Oracle Ubuntu 22.04.5 en `163.192.151.24`, 80/443 persistidos con iptables, `~/wispd` con SHA `0c7f334b…` desde `tools/wispd/` (`a7ac8d2`, `a836010`, `3cc6ee7`), certificado Let's Encrypt `notAfter=2027-02-23` con `certbot.timer` activo, `wispd.service` `active`/`enabled` (`MemoryMax=640M`, capacidades conservadas por la clave `root:root 600` de certbot, `debug.SetMemoryLimit(512<<20)` como único mecanismo de memoria); handshake de 9 bytes y siete resultados Wisp v1, con `0x41` para el literal IP aceptado como comportamiento válido; módulo WISP apagado, `prueba-sitio.js`/CDP pendientes de autorización, sin gate con variable externa ni publicación | `docs/evidencia.md` §374 y `docs/evidencia/15-apps-reales.md` |
| lote Boolean y primeras filas del gestor (§375) | **integrado y verificado en la capa Go/node, en verificación CDP/gate**: cherry-picks `f33bfdb` (Boolean y opcode `0xd5`), `7213e25` (`listFiles` con filtro), `6d84fcf` (clic por índice sobre hijos con `onClick`) y `2a42a84` (`Callable.call` en `FutureTask`) sobre `bf7477e`; gitlinks studio `a4d8f43` y padre `c179a0b`, pin de entonces `2a42a846a87df44d66178ca9000aabdc764d9a04`; suite `go test -count=1 ./...` → `ok … 162.890s`, 11 focales PASS, 34 ficheros byte-idénticos y `diff --check` rc 0; en el gestor, sin clic 1137→1330 pasos y 30→33 nodos (`Loading...`, `Access Denied`), con `--pulsar id/menu_quick_switch --pulsar id/drive_list:0` entra en `MainActivity.k(File)` y con `--pulsar id/list:4` entra en `Download` y muestra `fotos` sin `leeme.txt` todavía; `error=None`, `layout=res/R5.xml`; F-Droid, NewPipe y Libre Memory Game byte-idénticos a `integracion-color/`, Termux sin regresión (6599 pasos, frontera `LayoutParams.height`). Sin CDP, gate ni publicación; el gestor no se da por funcionando | `docs/evidencia.md` §375 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/integracion-gestor-boolean/` |
| filas del gestor desde la ROM sembrada (§376) | **integrado y verificado en la capa Go/node, en verificación CDP/gate**: cherry-pick `0c01986d356c6eeb20a20809e5b96c74468d34ae` del commit `fd1e5ac` sobre `2a42a84`, gitlink de studio `a7e5ec847b934678aa3ab096a9d8cac077157555` y padre `69e798c`; pin de entonces de la regla 14 `0c01986d356c6eeb20a20809e5b96c74468d34ae`; pin vigente entonces `996ca07…`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`) (`bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, `3627870852d551d954c59039de25c6c4b89048c0`, `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, `c0e60ca39ee746abb5350fe4d6533de683d7467f` y `9a6ec572fc72dcb374e692d094b627b1960c8efc` quedan como registros históricos fechados); suite `go test -count=1 ./...` → `ok … 197.304s`, 12 focales PASS, 34 ficheros byte-idénticos y `diff --check` rc 0. Con `--rom studio/apkc-emulador/rom.json`, `--permiso android.permission.READ_EXTERNAL_STORAGE` y tres pulsos (`id/menu_quick_switch`, `id/drive_list:0`, `id/list:4`), 3596 pasos, `error=None`, `layout=res/R5.xml` e `id/list` con `fotos` y `leeme.txt`, frente a 1330/33 sin pulsos; las cuatro APK de control byte-idénticas a `integracion-gestor-boolean/`. Sin CDP, gate ni publicación; el gestor no se da por funcionando y el icono/extensión (`String.lastIndexOf`) queda sin resolver | `docs/evidencia.md` §376 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/integracion-filas/gestor-tres-pulsos.json` |
| LayoutParams de Termux y frontera `bindService` (§377) | **medido sobre el árbol final en la capa Go, en verificación CDP/gate**: cherry-pick `c54e55114568b05947170a879f989e550b6766ee` del commit `0c17130` sobre `0c01986`, gitlink de studio `b54a0b4342356657ecafbdf3d7e19293a332a6dc` y padre `acc7d4483339b8d6e3b2dca5ce7113194736fa42`; pin de entonces `c54e55114568b05947170a879f989e550b6766ee`; pin vigente entonces `996ca07…`; pin de entonces de la regla 14 `9a6ec57…`; pin vigente entonces `b7854d6ad010518676e42f0090914c53eba89fda`; pin vigente entonces `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` (hoy registro histórico; guardia vigente `be462d5141f3106e72b3e76a5cd8e0335324161c`, `AGENTS.md:125-126`); suite `go test -count=1 ./...` → `ok … 196.481s`, 17 focales PASS, 34 ficheros byte-idénticos y `diff --check` rc 0, sin `DEPURACION`. Con `apkc preview` del APK de Termux, 6944 pasos, 25 avisos (`avisos-recortados: 40`), `layout=res/layout/activity_termux.xml` y 13 nodos, con `com.termux.app.TermuxActivity.onCreate: java.lang.RuntimeException: bindService() failed`; el error anterior de `setTerminalToolbarView` (`LayoutParams.height` de un objeto nulo, 6599 pasos en `§372`) desaparece, aunque el aviso de `getLayoutParams` está recortado y no aparece entre los 25 visibles. Las otras cuatro APK byte-idénticas a `integracion-filas/`. Sin CDP, gate ni publicación; Termux no se da por funcionando | `docs/evidencia.md` §377 y `docs/evidencia/15-apps-reales.md`; `~/.cache/apkc-web/integracion-layout/termux.json` |
| apps instaladas, launcher y panel junto al teléfono (§398, §402) | **integradas y medidas en chromium con 0 peticiones fuera del origen**: launcher de la pestaña (`cb6f916`, studio `d490551`) con ids `#apps`, `#apps-sesion`, `#apps-estado`, `#apps-vacias`, `#apps-lista` y `#apps-abrir-N`, registro en OPFS `/sdk/instaladas/<sesion>/` y apertura con re-verificación SHA-256 (§398); panel `#lado-apps` junto al teléfono (`6b493e6`) con persistencia **de origen** (`localStorage` `v2:compartido` y OPFS `/sdk/instaladas/compartido/`), migración SHA-verificada desde `VENTANA` y borrados bajo `navigator.locks` con `borradoDelDisco === true` (§402); sonda CDP de cuatro estados: `persistencia: la recarga conserva la ficha y el sha`, `borrar una: bytes y ficha ausentes`, `borrar todas: manifiesto apps=[]`, `interleaved: manifiesto y bytes coherentes`, modelos del launcher iguales y panel visible, en viewport y sin solape en los cuatro, `peticiones: 44`, `fueraDeOrigen: 0`. Sin gate ni publicación; no se afirma que las apps funcionen (`getInstalledPackages` sigue vacío) | `docs/evidencia.md` §398 y §402; `docs/evidencia/27-launcher-y-apps-instaladas.md` y `docs/evidencia/30-panel-apps-instaladas.md` |
| WISP, dos niveles y túnel real (§399, §400, §403) | **medido en la capa Go/node y en el relay desplegado, no desde la pestaña**: 118 CAs del `cacert.pem` de curl en el propio origen, huella `69d60370…` y tope `MAX_CAS_BYTES = 256 * 1024` (§399); dos endpoints `/wisp/` (Maven por defecto) y `/wisp-general/` (solo con `-destinos general` y `-origenes-generales`), ocho CIDR no enrutables denegados, dos avisos de consentimiento sin herencia y 385 peticiones/0 websockets en CDP propio (§400); relay desplegado con binario sha `1e90114c…4cc00bfa1b`; túnel TCP real por `/wisp-general/` con cliente Go de caché: handshake 101, CONNECT `example.com:443`, TLS 1.3 `TLS_AES_128_GCM_SHA256`, HTTP 200 y cuerpo de 577 bytes sha `25ddf2c8…e484` idéntico byte a byte al directo Go, tres negativos con CLOSE limpio (§403). **Frontera**: el botón de red general ya se midió con CDP real (`§406`): 0 sockets al rechazar y 1 socket a `wss://wisp.dolci-vita.link/wisp-general/` al aceptar, con `status: 101` y cuerpo real de 577 bytes sha `25ddf2c8…e484` idéntico a `curl`; salvedades del conductor (`handshake101: false`, `cuerpoConLongitud: false`, `modeloCrudo` vacío), pasada intermitente con `marco chunked cortado: EOF` y reintento 200/577; no se afirma que las apps funcionen; la causa del truncamiento con `Connection: close` queda `incierto`; sin gate ni publicación; fase sin marcar como hecha (regla 11) | `docs/evidencia.md` §399, §400 y §403; `docs/evidencia/28-cas-wisp-118.md`, `docs/evidencia/29-dos-niveles-wisp.md` y `docs/evidencia/30-tunel-wisp-general.md` |
| WISP endurecimiento integral (§513) | **candidato en verificación**, rama exclusiva: TLS estricto, colas/EOF, aislamiento de DNS/TCP, HTTP CL/chunked, navegador Chromium y JAR auténtico en fixture; Studio 9/9, cero sockets externos. Maven remoto falló DNS en local y Firefox/WebKit no arrancaron. CI y perfiles amplios pendientes, sin despliegue. | [§513](evidencia/313-wisp-hardening-2026-12-31.md) |
| apps reales, Fase F (§363, §434) | **abierta; criterio Go en verde (2026-11-28, §434)**: el oráculo con `APK_FDROID` sobre el árbol final da dos `--- PASS`, `pasos=237477 error=""`, aviso `compose:Text:My apps`, `layout="compose:org.fdroid.MainActivity"` con `nodos=5` y `ok github.com/ajinasokan/apkc 3.534s`. La vía antes etiquetada «en curso, no ejecutada ni verificada aún» —`newUpdater`/`get`/`set` de `AtomicReferenceFieldUpdater` sobre `StateFlowImpl`, con valor atómico en el intérprete y enganche por identidad del `Function2`, sin `previewcompose.go`— quedó ejecutada y verificada; citas `archivo:línea` en §434. **Registro histórico del 2026-11-27, sin efecto y sin reescribir**: el cierre de `09c7750`, los intentos sin `compose:Text:` y «Compose sigue sin modelo tras diez intentos» (`docs/situacion.md:1062-1070`). La cláusula de la pestaña quedó medida en §438 (`textoDelModelo`, `prueba: todo en orden`, sonda 7/7) y la comparación visual de Fase G en §440, como **frontera visual medida, no fidelidad**; sin gate, suite completa, publicación ni afirmación de que F-Droid funcione. No se dice «Fase F hecha» ni «0 pendientes» (regla 11) | `docs/evidencia.md` §434, §438 y §440 y `docs/evidencia/39-compose-f0.md`; `docs/plan-compatibilidad-apps-pausado.md` (Fase F, §363), `docs/plan-fase-f-compose.md` y `docs/situacion.md:1062-1070` |
| apps reales, Fase G (§364) | **pendiente**: fidelidad en navegador y publicación, sujetas a autorización expresa; el gate completo no se ha corrido sobre este árbol. La comparación visual sí quedó medida en §440, pero como frontera (F-Droid real frente al lienzo con cuatro textos amontonados en `0,0`), no como fidelidad ni por analogía con el CDP puntual de §401 | `docs/plan-compatibilidad-apps-pausado.md` (Fase G, §364) y `docs/evidencia.md` §401, §407 y §440 (fidelidad visual ya medida por framebuffer del cell en display virtual, sin parecido 1:1, sin gate ni publicación y sin afirmar que las apps funcionen; la comparación visual en navegador quedó medida en §440 como frontera, no como fidelidad, y la publicación sigue pendiente; el estado de esta fila no cambia) |
| reparación del layout móvil y oráculo real de ART (§408-§416) | **en verificación**: nueve `§` medidos con sonda CDP y críticas (`docs/evidencia/34-reparacion-layout-movil.md`); la línea base al medir, la inversión de `escalaY`, la geometría móvil, C1, B1-B6 y la ausencia de vulnerabilidad tienen arreglo con commit verificado; el oráculo de ART quedó integrado en `08a8ae7`/`468e7d0` y **re-falsada por sonda CDP** (`~/.cache/apkc-web/sonda-layout.md:1,14`: `[texto] PASS … PULS/AR`, `[sonda] 6/6 casos en PASS`). Siguen pendientes B2/B4 de §413, I3, `launcher.js`, `autoSize*` y el noveno caso. Sin gate ni publicación (la CDP puntual ya está registrada); no se afirma «0 pendientes» | `docs/evidencia.md` §408-§416, `docs/situacion.md:1121-1180` y `docs/evidencia/34-reparacion-layout-movil.md` |
| opcodes largos y efecto de pila (§417) | **en verificación**: el emisor escribía `0x00` y el round-trip de dex fallaba (comandos y salida en §417); integrado en `75f7988`, `0441452`, `dabaa77` y `9a754cc`, con la tabla de seis opcodes y el efecto de pila medido en los marcos; revisado sin regresión de firma en `audit-firma-2.md`. Sin re-falsación de los tests nuevos, sin build real con los seis opcodes, sin ART, gate ni publicación | `docs/evidencia.md` §417, `docs/evidencia/35-fixes-recientes.md`, inventario 5.1 de este plan |
| plurales duplicados y fracciones negativas (§418) | **en verificación**: dos divergencias contra `aapt2` medidas en `audit-recursos-apkc.md`, corregidas en `valores.go` con `6b339a5` y dos tests; la fila 5.18 del inventario refleja el cambio. Sin re-ejecución de los tests nuevos ni build real, gate ni publicación | `docs/evidencia.md` §418, `docs/evidencia/35-fixes-recientes.md`, inventario 5.18 de este plan |
| vista previa flotante y reflow (§419) | **en verificación**: la captura del toque por el envoltorio de la flotante quedó falsada por CDP y corregida con `081f4e1`/`43fffe1`, `582bf75`/`257a0d2` y `a445527`/`e6aada2`; sonda final `[sonda] 6/6`, `[origen] PASS` (322 peticiones). Sin CDP de diálogos nativos, `node prueba.js` completo, gate ni publicación; no se afirma que ninguna app funcione | `docs/evidencia.md` §419 y `~/.cache/apkc-web/audit-clicks-movil.md`, `sonda-layout.md`, `critico-final.md` |
| WISP y servidor en lista blanca (§420) | **en verificación**: tres evasiones de consentimiento confirmadas y corregidas con `8faf5d3`/`809f193`; lista blanca del servidor `a445527`/`e6aada2` con MIME correcto y `.mjs` de sonda `403`, confirmado en `critico-final.md:26`. Sin sondeo en vivo de una variante `.mjs` permitida, sin gate ni publicación; la fase WISP sigue sin marcarse hecha (regla 11) | `docs/evidencia.md` §420 y la fila «WISP, dos niveles y túnel real» de este plan |
| apilamiento e historial (§421) | **en verificación**: `z=100000` frente a `siguienteZ=19` y editor `z:80` sobre la flotante `45`, más tres defectos de `historial.js`, con comandos y salida en §421; arreglo `2eb995c` integrado en `d0f088f`. Sin re-falsación CDP posterior al arreglo, gate ni publicación | `docs/evidencia.md` §421 y `docs/evidencia/35-fixes-recientes.md` |
| rendimiento del pintor (§422) | **en verificación**: 17200 `measureText` y 93,04 ms antes frente a 70 y 21,19 ms después del caché de medidas y la propagación acotada (`f8ea8b6`/`b0a6095`), sobre modelo sintético de 200 nodos; la métrica guía, no manda (regla 18). Sin medición con app real, frecuencia de repintado en reposo, gate ni publicación; no se afirma mejora visible | `docs/evidencia.md` §422, `~/.cache/apkc-web/perf-post.md`, `perf-texto-fix/antes.txt` y `despues.txt` |

**Fuera de este cierre**: la CI remota. El push de §358 está ejecutado (en §358 padre y studio quedaron a cero con `@{u}`; el push final dejó el árbol sin commits pendientes en §358; el recuento actual de commits locales lo da `git status -sb` (regla 11)). El gate final sobre el árbol integrado y la publicación ya están registrados en verde en §452 (`:149-168` del fichero de evidencia): `surge . publish` publicó la versión `243ba75925fe` y `prueba-sitio.js` dio `16 comprobaciones bien, 0 mal` con `103 peticiones, 0 fuera`, así que el sitio publicado sí se cuenta como hecho en la fila 6. La medición con la fixture traducida para `--locale` sigue en verificación en su fila; el gate verde corrió sin esa fixture. **Salvedad pendiente de autorización** (acta propuesta en R-2, no ejecutada): el oráculo invocado por `e2e.sh` no es innegociable en la configuración revisada, porque `EXIGIR_PESTANA=0` y un `zipcheck` ausente permiten un verde sin ejecutar la pestaña; R-2 no ejecutó ninguna de las dos vías —rebajar oficialmente el gate o dejar de considerar cerrada la fila por ese gate— y la salvedad queda registrada sin cambiar el estado de la fase.

**Riesgos WISP** (auditoría de seguridad: veredicto **SEGURO**, modo por defecto con 0 sockets y
`APKC_WISP_EXTERNO=1` como opt-in). (1) **Abierto, no bloqueante**: la allowlist sigue viviendo en
Go (`apkc/depswisp.go:329-396`), no en la página; la forma del relay ya se endureció en
`studio/wisp.js:25-45` (`2146846`) y la gate wasm demostró que versión ajena y relay no listado se
rechazan sin abrir `WebSocket`. (2) **Cubierto y medido**: la respuesta del núcleo se valida antes de
pintarse en `studio/wisp.js:222,294-323` (`de92a63`, `§295`): `Uint8Array` con tope de 64 MiB,
SHA-256 de 64 dígitos comparado con los bytes y `ruta` bajo `/deps/`; cuatro falsificaciones
rechazadas. No se deja como propuesta pendiente lo que ya tiene comando en verde.

**Fronteras del emulador, dichas en §203.** (a) `android:onClick` se enlaza **solo** en el layout
de la actividad lanzadora: no se siguen `include`, ni `menu`, ni el contexto de un Fragment o un
servicio. (b) La firma tiene que ser `(Landroid/view/View;)V`; si el método no existe o la vista no
lleva `android:id`, no se inventa el oyente y queda un aviso en el registro del emulador. (c) Las
**lambdas Java siguen fuera del subconjunto** del compilador propio: `v -> {…}` se rechaza al
compilar; el patrón anónimo, `this`, la clase interna y `android:onClick` sí se ejecutan. Y el sitio
publicado (**https://apkc-studio.surge.sh/**) sigue con la **build anterior**: estos cambios no se
han empaquetado ni publicado todavía.

**Trabajo decidido y todavía abierto** (cada plan lleva sus mediciones y su comando): `docs/plan-incremental-web.md` — un incremental propio para `build --linker go --compiler go` en la pestaña, con I1, I2 e I3 cerradas, I4 hecha en el camino nativo con el gate pendiente e I5 medida por debajo del criterio, y el `--inc` descartado con cifras; y `docs/plan-android-jar-propio.md` — un `android.jar` redistribuible generado desde fuentes Apache-2.0 de AOSP: el generador (`tools/androidjar/`) está implementado y validado en local (J2 y J3), el workflow de GitHub Actions ya corrió en verde en el run `45062792689` (J4 cerrada) y J5 quedó cerrada el 2026-11-29 con el stub full publicado en el sitio y el oráculo `18 comprobaciones bien, 0 mal` (§453; «J5 queda hecha en local, con la publicación del sitio pendiente» queda como registro histórico fechado). Ninguno de los dos cambia lo que hoy funciona: el recorrido completo se cierra con el `android.jar` de API 34 del SDK local o con el paquete oficial que la persona elige (§202).
---

## Fase 0 — apkc correcto (esto es de `../apkc`, pero lo manda este plan)

### 0.1 · nombrar la herramienta que falló — **hecha**

Seis sitios logueaban `string(out)` y descartaban `err`. Ahora pasan por `toolFailure(nombre, out,
err)`: si la salida está vacía, la línea dice qué herramienta no arrancó y por qué. Test propio en
`utils_test.go`.

### 0.2 · `apkc sign` y `apkc verify` sobre un apk existente

**Por qué importa**: la firma de apkc ya es Go y ya corre en hospedador de navegador, pero vive
dentro de `build`. Sin comando suelto no hay nada ejecutable del lado cliente.

- **0.2.1 `apkc sign <apk> --keystore ... --storepass ... [--out ...]`**
  - Qué: reempaqueta el apk dado con el escritor propio (`zipwriter.go`) y le escribe v1+v2
    (`v1sign.go`, `apksig.go`). Sin `aapt2`, sin `javac`, sin `d8`.
  - Aceptación: sobre `build/app.apk` generado por un build normal, el apk re-firmado verifica v1 y
    v2 con `apksigner verify --verbose`, y `zipcheck.py` no encuentra violaciones. Con `--keystore`
    inexistente, la negativa es la de `requireKeystore` (`e7bfd01`), no una pila de Java.
  - Oráculos: `apksigner verify`, `jarsigner -verify`, `zipcheck.py`.
  - Riesgo concreto a controlar: el plegado de 72 bytes de `java.util.jar` — el fallo que dejó 16 de
    82 entradas sin firmar vive aquí. Test de cobertura nombre a nombre contra `unzip -l`, como en el
    harness.
  - Esfuerzo: una sesión. Es mover llamadas existentes a un comando, no escribir formato.

**Hecha (apkc `a909214`), y tres cosas salieron distintas de como estaban escritas aquí:**

- El riesgo concreto del plegado de 72 bytes no reapareció: el re-firmado conserva las entradas
  originales y el manifiesto se comprueba nombre a nombre contra lo que se lee del archivo (test
  propio), que es la misma defensa que el build.
- Hay una regla nueva que el plan no preveía: **los directorios viajan en el paquete y fuera del
  manifiesto**, leída de `jarsigner` (§9 de evidencia). Un apk de otra procedencia siempre los
  lista; un plan de build nunca.
- Y otra: **el nombre del firmante no es `ANDROID`**, este keystore de debug hace escribir
  `ANDROIDD.SF` a `apksigner` (§9). Descartar la firma anterior por el nombre que apkc usa dejaría
  dos firmantes en un paquete.
- Criterio de aceptación cumplido, con un número que no estaba en el plan: **1,20 s firmando dentro
  de wasm** frente a 30 ms nativo, en el hospedador de forma-navegador (§8).

### 0.2.2 `apkc verify <apk>`
  - Qué: lee el APK Signing Block, comprueba los digests de las entradas y la firma v2 contra el
    certificado; imprime quién firmó y hasta cuándo es válido.
  - Aceptación: los tres apks de demostración dan el mismo resultado que `apksigner verify
    --verbose`; un apk alterado en un byte de un asset da negativo.
  - Esfuerzo: 2-3 sesiones (el parser del bloque ya existe para escribir; falta la ruta de lectura y
    la comprobación de firmas).

---

## Fase 1 y 2, reescritas el 2026-10-27

**Decisión que cambia el plan** (indicación del usuario, registrada abajo): la compilación tiene que
ocurrir **entera en el navegador, sin conexión y sin runtimes de terceros**. La ruta anterior —
prestar una JVM compilada a wasm para correr dentro de ella el `javac` y el `d8` reales— quedó
cerrada por eso, no por su resultado: nunca
se probó `d8` sobre una JVM wasm y ya no va a probarse así. Lo que queda es **que Go emita** lo que
hoy emiten esas dos herramientas, y por eso el orden del plan se reescribe desde el riesgo real.

Consecuencia de método: cada etapa nueva entra en `../apkc` con su propio commit, su test y su gate
(regla 3 del repo), y **nada se declara capaz de un subconjunto que no haya emitido**. Se escribe el
subconjunto del `studio/`, no "Java".

---

## Fase 2G — `classes.dex` en Go (la que decide todo ahora)

**Qué prueba**: que Go escriba un `classes.dex` a partir de los `.class` del proyecto del `studio/`,
con `d8` nativo como oráculo, y que ese dex quepa en un apk que se instala y arranca.

Objetivo medido (`docs/evidencia.md` §13): 6 `.class` (3333 bytes) -> **2844 bytes de dex**, 17 tipos
de sección, **217 objetos** (53 cadenas, 23 tipos, 9 protos, 4 campos, 17 métodos, 6 class defs,
9 code items, 7 class data, 6 debug info, 21 de anotaciones).

- **2G.1** Lector del `.class` y del `.dex`. **Hecha la mitad del dex** (apkc-web `18c9773`):
  `apkc/dexreader.go` lee cabecera, `map_list`, las cinco tablas de índices y `class_defs`, con el
  `classes.dex` real de `d8` de fixture y sus cuentas como aserciones (`docs/evidencia.md` §16; 98 a 105
  tests). **Hecha también la lectura de `code_item`** y del `class_data_item` (§20): los nueve cuerpos y
  los recuentos por clase casan con `javap`.
- **2G.2** Escritor de secciones: `string_ids`/`type_ids`/`proto_ids`/`field_ids`/`method_ids`, orden
  canónico (los índices salen de `d8`, no de un capricho nuestro) y `map_list`.
  **Hecho y medido**: internadas desde los `.class`, las tablas son iguales en contenido y en orden a
  las de `d8` (§19), y el fichero completo lo ensambla `apkc/dexarma.go` con su `map_list`, su firma
  `sha1` y su `adler32` (§22). Con el bloque de anotaciones emitido (§59) el fichero entero eran 2696 bytes;
  con los `type_list` internados por contenido (§60) son **2680 contra los 2844 de `d8`**, con las mismas
  17 entradas de `map_list` y las mismas cuentas de área.
- **2G.4** Comparación byte a byte con `d8` sobre **los mismos `.class`**. **Medida sección por
  sección** (§22): `type_ids`, `field_ids` y `method_ids` salen byte a byte iguales; `proto_ids`
  difiere solo en los offsets absolutos; cada `string_data_item` es idéntico. **Desde el §59 también el
  bloque de anotaciones: los ocho `annotation_item` son los mismos bytes y el volcado `dexdump -a` es
  idéntico línea por línea**, y **desde el §60 también el área de `type_list`: byte a byte igual, ocho
  listas con los mismos offsets**. Lo que falta para que el fichero entero sea igual son tres cosas, todas
  medidas y con la decisión escrita: (1) **la cadena con la que `d8` se firma a sí mismo**
  (`~~D8{…,"sha-1":"…","version":"9.2.4-dev"}`, §60) —se **descarta a propósito**: nombra otra herramienta
  y trae un digest del fichero que esa escribió; `TestLaMarcaDeOrigenDeD8NoSeCopia` vigilando está—;
  (2) **el orden de los ítems dentro del área de anotaciones** (mismos bytes, otra sucesión);
  (3) **la unidad dalvik de algunas posiciones de línea**, que es el reflejo de la diferencia de
  numeración de registros ya aceptada abajo. Las demás cuentas ya cuadran: **siete `debug_info_item` como
  los suyos** (§60 adoptó la política de posiciones del `--release`, que es el modo con el que `apkc`
  invoca a `d8`, y comprobó en el aparato que la traza de una excepción sigue diciendo la línea de la
  sentencia), 8 `type_list`, 52 cadenas, 23 tipos, 9 protos, 4 campos, 17 métodos, 6 `class_defs`.
  El fichero entero era 2384 bytes hasta el §56 y 2436 hasta el §58 (2392 con el relleno que
  quitó el §55). En los cuerpos la
  secuencia de instrucciones, los índices y el número de palabras coinciden en los nueve métodos;
  seis de nueve salen idénticos hasta los números de registro (§21). **El oráculo que cierra el
  paso**: `d8` lee el dex que escribimos y lo re-dexa sin un solo error (`rc 0`), y sobreviven las
  seis clases, los nueve cuerpos y las tres constantes de `R` leídas de nuestro `static_values`. La prueba de
  dispositivo llegó con la Fase 3 y está escrita en el §55: ART, en el propio aparato, lee nuestro dex con
  `dexdump rc 0` (después de corregir los cuatro defectos de layout que ese párrafo destapó) y el apk del
  navegador instala, arranca y ejecuta el `onClick`. Con las anotaciones puestas, la misma prueba vuelve a
  pasar: `dexdump` verificando, `pm install` en `Success`, actividad arrancada en frío y `dexdump -a`
  idéntico al de `d8` sobre el mismo proyecto (§59); y con la política de líneas del `--release`, otra vez
  y en los dos caminos de la herramienta (`§60`).
- **2G.3** `class_data_item`, `code_item` y `debug_info_item`: la codificación de instrucciones en sí.
  **Leídos y casados con `javap`** (§20): la cabecera del `code_item` son dieciséis bytes y las
  instrucciones empiezan en +16, con `ins_size` igual al `args_size` de `javap` en los nueve métodos,
  `registers_size` siempre por encima de sus `locals`, `outs_size` siempre por debajo de su
  `max_stack`, `tries_size` cero (ninguno tiene tabla de excepciones) y el `u32` de +8 cayendo dentro
  del área `debug_info_item` que declara el `map_list`. **Hecha también la traducción de las dieciséis
  operaciones JVM a sus quince formatos dalvik** (§21): los nueve cuerpos emiten la misma secuencia de
  instrucciones, sobre los mismos índices y con el mismo número de palabras que `d8`, y seis de nueve
  salen idénticos hasta los números de registro. **El `debug_info_item` está hecho y medido** (§56):
  formato casado contra las palabras de `d8` con una sonda propia y con `dexdump -d` del aparato, emisor
  en `apkc/dexdebug.go`, área `0x2003` en el mapa, items idénticos compartiendo offset (los nueve cuerpos
  del fixture dan siete items, los mismos que `d8`: ocho hasta el §59, que contaba la posición de la llave
  de cierre que el `--release` no escribe, corregido en el §60) y trazas con número de línea en el `logcat`
  del teléfono.
  **Hecho también el defecto de numeración encontrado de paso (§57)**: el traductor numeraba los locales
  como en el `.class`, así que un método con **más locales que argumentos** producía un dex que ART
  rechazaba con `instance field access on object that has non-reference type Undefined`. Corregido con una
  permutación en `local(n)` que es identidad cuando `locales == ins`.
  Con las tres estructuras del título —`class_data_item`, `code_item` y `debug_info_item`— **el punto está
  cerrado**, y **también está cerrado el bloque de anotaciones**, que se emite desde el §59 (`apkc/dexanota.go`)
  con sus tres áreas declaradas en el mapa y su volcado `dexdump -a` igual al de `d8`.
  **Sin medir a propósito**: `try_item` y `encoded_catch_handler`, porque ninguno de los nueve métodos
  del fixture los tiene; hará falta un fichero con `try` antes de escribirlos. Lo mismo con
  `move-result` de un primitivo, los métodos privados llamados con `invokespecial` y cualquier forma
  `/range` o `/from16`: el traductor los rechaza por nombre en vez de adivinar la palabra.
- **2G.4** Comparación byte a byte con `d8` sobre **los mismos `.class`**. Si difiere, `xxd` y escribir
  a qué sección corresponde; se acepta diferencia documentada **solo si el apk se instala y arranca**.
  **Diferencia escrita y condición cumplida**: tras el §60 la lista se queda en tres ítems, todos medidos y
  con su decisión escrita —la cadena `~~D8{…}` con la que `d8` se firma a sí mismo, **descartada a propósito
  porque nombra otra herramienta y trae un digest del fichero que esa escribió** (§60, con prueba
  vigilante), el orden de los ítems dentro del área de anotaciones y los offsets absolutos (`parameters_off`
  de `proto_ids` y alguna unidad de posición de línea), que son reflejo de la numeración de registros ya
  aceptada—. Ya **no son diferencia**: el bloque de anotaciones (sus ocho `annotation_item` son los mismos
  bytes, §59), el área de `type_list` (byte a byte igual, ocho listas, §60) y la cuenta de
  `debug_info_item` (siete como los suyos, porque adoptamos la política de posiciones del `--release` con la
  que `apkc` invoca a `d8`, §60). El apk con lo que queda se instala y arranca desde el §55, con las líneas
  de depuración leyendo en el `logcat` desde el §56 y **la traza de una excepción diciendo la misma línea en
  los dos caminos de la herramienta desde el §60**.
- **2G.5** La frontera declarada y probada por separado: lambdas, `invokedynamic`, default methods,
  y cualquier cosa que dependencias ajenas aporten. **Fuera del subconjunto**, con el motivo escrito.
  **Hecha y probada** (§21 y §23): el lector de `.class` rechaza `invokedynamic`, `dynamic` y los
  method handles por su nombre (`refuseOutsideSubset`), el caminante JVM se niega en el byte que no
  conoce y el traductor rechaza `move-result` de un primitivo, el `invokespecial` de un método
  privado, las llamadas de más de cinco argumentos y cualquier registro `v16` en un formato de cuatro
  bits. `apkc dex` falla **antes** de escribir, nunca a medias. **Sin prueba en dispositivo**: eso
  llega con la Fase 3, porque un dex suelto no se instala.

- **2G.6** La etapa como comando y en wasm (**hecha**, §23): `apkc dex [-o classes.dex] carpeta…`
  corre en el binario `GOOS=js` dentro del hospedador de navegador y su salida es **byte a byte
  idéntica** a la del binario nativo sobre las mismas clases; `d8` la acepta como entrada (`rc 0`).
  Con esto, el dex no necesita el equipo.

**Mata la fase**: si tras emitir `string_ids`+`type_ids`+`class_defs` el dex resultante no lo lee el
sistema (o `d8` no lo acepta como entrada en una ronda de ida y vuelta), no tiene sentido seguir: un
dex escrito a medias no es un compilador.

**Coste**: semanas, pero acotadas por el recuento medido. Es la primera que se abre ahora.

---

## Fase 1G — Java -> `.class` en Go, para el subconjunto del `studio/`

**Qué prueba**: que el `MainActivity.java` que genera la página se convierta en `.class` en la pestaña,
sin `javac` y sin conexión. Oráculo: `javap -c -p` sobre los `.class` que produce el `javac` nativo del
JDK 21 del teléfono, método por método e instrucción por instrucción.

- **1G.1 HECHA** — la lista se leyó de la plantilla y de la muestra del `studio/`, no se adivinó: paquete,
  imports con estrella, `class` con `extends`, `@Override`, `@SuppressWarnings` y `@Deprecated` sobre un método (§170, que sí deja atributos), medido en el
  §40), métodos con parámetros, `super.<metodo>()`, llamadas sin receptor, llamadas sobre un tipo
  (`Toast.makeText`) y sobre un valor (`menu.add`), `new Tipo(args)` y `new Tipo(args) { ... }`, literales de
  cadena y entero (hexo incluido), `this`, `Tipo.this`, acceso encadenado (`R.layout.main`), `return`. El
  léxico y el analizador están en `apkc/javafuente.go` con cinco pruebas; lo que no está medido se rechaza
  con nombre del fuente y su línea.
- **1G.2 HECHA para el subconjunto** — la resolución de tipos no recorta el `android.jar`: se lee el índice
  central una vez (`abrirBuscador`) y cada entrada `.class` que hace falta se descomprime y se pasa por el
  lector de la Fase 2, con caché (`buscadorDeClases`). Sobre la plantilla del §40 el emisor abre **cuatro**
  entradas del jar (`Activity`, `Bundle`, y las dos `R` propias vienen del otro fuente). El tamaño del jar
  sigue siendo el problema de 1G.4, no de ésta.
- **1G.3 HECHA para la plantilla** — `apkc/javaemisor.go` escribe el pool, los `field_info` con
  `ConstantValue`, los `method_info` con `Code` y `LineNumberTable`, el `SourceFile` y el `InnerClasses`, y
  sintetiza el `<init>`. Oráculo doble y medido en el §41: `javap -c -p` sobre lo que escribimos imprime las
  mismas líneas que sobre lo que escribe javac, y **el dex de nuestras clases es byte a byte idéntico al dex
  de las clases de javac** (mismo lector, mismo dexer, 1284 = 1284, cero diferencias).
- **1G.3b HECHA — la clase anónima**, con su medición previa (parrafo 42): campo `this$0` con
  `ACC_FINAL|ACC_SYNTHETIC`, constructor `(LExterior;)V` —con `MethodParameters` (`final mandated`,
  0x8010) en la medición de javac 21; `§273` fija que javac 17.0.21, el oráculo del repo, no lo
  escribe en ninguna anónima y el emisor dejó de escribirlo—, atributo `EnclosingMethod`, la fila
  del `InnerClasses` sin exterior ni nombre, y las menciones que javac
  apunta desde los descriptores. Oráculo: `javap -c -p` igual en las seis clases (solo cambian los números de
  pool) y `apkc dex` dando **2392 bytes idénticos** desde nuestras clases y desde las de javac.
- **1G.3c HECHA — el comando.** `apkc compile --android-jar android.jar [-o build/classes] [src...]`
  (parrafo 43), en la lista de comandos que no sondean el SDK. Medido en el binario nativo y dentro del
  hospedador con forma de navegador: 1,16 s con el jar de 26 MB montado, y las seis clases exportadas son
  idénticas byte a byte a las nativas.
- **1G.3d HECHA — enhebrado en `apkc build`.** `--compiler go` sustituye las dos etapas de código
  (`compileJava` y `bundleJava`) y salta `closeApiGap`, que es un remiendo de javac: aqui todos los fuentes
  se leen juntos. `build` acepta `--android-jar`, `--sdk-version` y `--codename` por la razon del §39, y
  `main()` no sondea el SDK cuando la linea pide `--linker go --compiler go`. Medido nativo (255 ms, apk de
  9868 bytes aprobado por `apksigner`, `zipalign`, `aapt2 dump badging`/`resources` y `zipcheck.py`) y dentro
  del hospedador: el mismo apk, **entrada por entrada con los mismos bytes**. Parrafo 44, con la nota de que
  el apk no es reproducible byte a byte por los tiempos del zip.
- **1G.4 HECHA — el `android.jar` entra en la pestaña por su propio origen.** La página lo pide una vez
  (`/android-jar` desde `servidor.js`, o el selector de fichero `#android-jar`) y lo guarda en OPFS como
  `/sdk/android.jar`; `compilarDelTodo()` se lo pasa a `build --compiler go`. Medido dentro de chromium:
  26361808 bytes escritos, releídos iguales, y el apk que sale es **de los mismos 9141 bytes y con los
  mismos bytes en cada entrada** que el build nativo del mismo proyecto (salvedad de §44: no es
  reproducible byte a byte; dos `build` separados por dos segundos difieren en 301 bytes por la hora
  del zip, así que la comparación es entrada por entrada). Párrafo 45, con los dos fallos del
  hospedador que aparecieron al cablear (carrera de arranque en `hospedador.js` y directorios intermedios
  que `fs-fragmento.js` no creaba en memoria).

- **1G.5 HECHA — el subconjunto admite un fuente que la página no genera** (§49 y §50): campos con los
  modificadores leídos de `javap -v`, sus inicializadores en el `<init>` (y los estáticos en un `<clinit>`
  que va al final), variables locales con `checkcast`, asignación a campo y aritmética entera. Medido dos
  veces: `javap -p -c -l` idéntico línea por línea contra javac 21, y `apkc dex` dando el mismo fichero byte
  a byte sobre nuestras clases que sobre las de javac (1960 bytes). End-to-end en Go: 834 ms y un apk de 9555
  bytes que `apksigner`, `zipalign`, `zipcheck`, `aapt2` y `apkc verify` aprueban, y cuyo dex relee `d8` con
  `rc 0`.
- **1G.6 HECHA — el `if` y su `else`** (§52): los anchos de las branquias del JVMS, las tres formas
  dalvik de rama (`10t`, `21t`, `22t`) más el `22s` que el anteojo leía como `22c`, la inversión de la
  condición que hace javac y el `goto` que solo aparece cuando el cuerpo no sale por su cuenta — y el
  encadenado por encima de una etiqueta vacía, que es lo que destapó el `if` anidado. Medido dos veces:
  `javap -p -c -l` idéntico línea por línea contra javac 21 (186 y 81 líneas en las dos sondas, 78 en el
  `MainActivity` de la página), y `apkc dex` dando el mismo fichero byte a byte sobre nuestras clases que
  sobre las de javac (1796 y 1684 bytes). Contra `d8`: quince de los veintiún cuerpos iguales instrucción
  por instrucción y con el mismo desplazamiento; los seis restantes, por optimizaciones suyas (plegado del
  `<clinit>`, fusión de colas idénticas, propagación de copias).
- **1G.7 HECHA — la concatenación de cadenas y el plegado de constantes** (§53): en la versión 52 javac
  pega cadenas con una cadena de `StringBuilder.append`, los literales adjacentes se doblan en una sola
  constante (`"hola" + " " + 3` es un `ldc "hola 3"`, y si no queda otra cosa no hay `StringBuilder`), y las
  cuentas de literales se doblan — salvo `1 / 0`, que javac deja `idiv` para que la excepción salte en
  ejecución. Añadido el paréntesis como agrupación en el analizador (con rechazo del molde ambiguo) y
  `areturn` (0xb0) a la tabla del caminante, que faltaba. Cuatro sondas con `javap` idéntico (134, 35, 206
  y 54 líneas), `apkc dex` igual byte a byte sobre las dos procedencias (3240 bytes) y `d8` releyendo el
  nuestro con `rc 0`; veinticinco de treinta y nueve cuerpos salen iguales a `d8` incluso con los ids, y los
  doce restantes difieren por reescritura de la cadena de `StringBuilder`, plegado de `<clinit>`, `/lit8`
  contra operando constante, `if-nez` en vez de comparar contra cero, y tres fusiones de cola.
- **1G.8 HECHA en la Fase 5** (actualizado el 2026-11-21; aquí estaba escrita como pendiente): los
  arreglos y los bucles que faltaban se cerraron en §63, §66, §69, §70 y §73, el `switch` en §64 y
  §129, el `try`/`catch` en §71, §75 y §76, la concatenación tipada en §53 y los `access$NNN` para
  campos privados del exterior en §72. El portero sigue rechazando por nombre lo que no tiene
  sonda (anónima dentro de anónima, `>>=`/`<<=`/`&=`, `arraycopy`, dos dimensiones), que es la
  frontera honesta y no un olvido de esta fila.
- **1G.9 HECHA — la app que hace algo al pulsar** (§54): anónima sobre `View$OnClickListener`, escritura del
  campo del exterior por la captura, `if` y concatenación dentro del mismo `onClick`. Cinco clases con
  `javap` idéntico (49 y 69 líneas las dos del contador), `apkc dex` igual byte a byte sobre las dos
  procedencias (2304 bytes), cinco de los ocho cuerpos iguales a `d8` instrucción por instrucción y el resto
  por sus tres optimizaciones conocidas. Compilada también dentro de la pestaña, con su apk verificado y su
  dex releído por `d8` (bloque 4e del gate).

**Cerrada la Fase 1G y el cableado**: `create`, editar, compilar recursos, compilar Java, dexar, empaquetar,
firmar y verificar ocurren dentro de la pestaña, sin conexión y sin un solo proceso. El emisor y el enlazador
siguen rechazando por nombre lo que no está medido (§41, §42, §38, §49): esa es la frontera honesta, no un
fallo del camino.

**Mata la fase**: el momento en que el subconjunto deje de ser un subconjunto honesto: si para
aceptar el fuente hay que implementar la semántica completa de Java (sobrecarga, inferencia,
jerarquías), esto deja de ser una fase y pasa a ser otro proyecto. Eso se escribe, no se disimula.

**Coste**: semanas. Va **después** de 2G y de 3 porque 2G tiene oráculo byte a byte sin dispositivo.

---

## Fase 3 — recursos sin `aapt2` (el trabajo gordo y el que queda para siempre)

**Qué prueba**: escribir en Go las cuatro salidas que apkc pide hoy a `aapt2`, para un proyecto con
`<TextView>` y `<Button>`, y que el apk resultante se instale y muestre la pantalla.

**Objetivo medido antes de escribir nada** (`docs/evidencia.md` §24, e instrumento de medición en
`apkc/recursos_dump_test.go`): sobre el proyecto que genera la página, `aapt2` deja en el apk
**2000 bytes de AXML de manifiesto, 1088 de `resources.arsc` y 784 del layout binario**: 3872 bytes,
que es lo que hay que emitir. El dex ya sale de este fork (§22) y el zip con firma también (§7).
El `.flat` intermedio (1076 + 536) **no viaja en el apk**, así que 3.5 se resuelve en "no hay que
emularlo" y se cierra.

**3-A HECHA** (§24 y §25): la estructura está medida trozo a trozo desde los offsets que el propio fichero
declara — encabezado comun de trozo, pool de cadenas en sus dos modos (UTF-16 en el manifiesto,
UTF-8 en la tabla), `XML_RESOURCE_MAP` con los ids del framework (12 en el manifiesto, 6 en el
layout), nodo de 16 con su `attrExt` de 20 y atributos de 20, y en la tabla: `TABLE` + pool global +
`PACKAGE` de cabecera 288 con dos pools de nombres, tres `TYPE_SPEC` y cuatro `TYPE`, con los offsets
de entrada **relativos a `entriesStart`** y un `ResTable_config` de **64 bytes**. Los dos ficheros
terminan clavados al tamano declarado, asi que no queda trozo sin explicar.

**3-B HECHA** (§26): `apkc/recursos.go` lee las dos estructuras. Los ficheros de `aapt2` están
fijados en base64 en `apkc/recursosfixture_test.go` (2000 y 1088 bytes, con la longitud asertada) y
el lector reproduce las cuentas del §24: 31 cadenas UTF-16 y los 12 ids del manifiesto, sus
**16** trozos de nodo y los siete atributos de `<manifest>` **por su nombre**, en el orden que
imprime `aapt2 dump xmltree`. Salió además la forma del valor complejo de un estilo, **corregida en
el parrafo 27**: cabecera de 16 bytes con el id del padre (`0x0103012b`) y el **número de registros**
dentro, y detrás exactamente esos registros de doce bytes (nombre `u32` + `Res_value` de ocho).
Medido con variantes sobre el proyecto de la página: 2 ítems dan recuento 2, 9 dan 9, y el proyecto
original 4 y 5 en sus dos configuraciones. La lectura del parrafo 26 ("cuatro en ambas") estaba
torcida una palabra y el lector exige ahora `registros == recuento` para que no vuelva a pasar. La
unica discrepancia que quedó (mismos bytes, dos lecturas del volcado) tenía causa en el instrumento —
recorría hasta el final del bloque en vez de hasta la entrada siguiente— y está cerrada en el
párrafo 27. Siete rechazos probados cambiando un byte del fixture. Y algo que hace falta saber para comparar: el
`resources.arsc` (1088) y el `AndroidManifest.xml` (2000) que construye el SDK de este teléfono son
**byte a byte iguales** a los del fixture (`4b2b7ec0…` y `31f39825…`), así que el oráculo es fijo.

Por formato, cada uno con su oraculo y su test:

- **3.1 AXML del layout** — binario de `res/layout/*.xml` (cabeceras, pool de strings, nodos,
  atributos con resource ids). Oráculo: `aapt2 dump xmltree` byte a byte contra nuestra salida sobre
  el layout del `studio/`.
  **HECHO** (párrafo 30): `apkc/axmlwriter.go` produce los **784 bytes** del layout del estudio
  **idénticos byte a byte**, leídos de vuelta por el lector de la 3-B y con el volcado de `aapt2`
  idéntico por fuera.
- **3.2 AXML del `AndroidManifest.xml`** — lo anterior más el mapa de recursos del paquete.
  **HECHO** (párrafo 30): los **2000 bytes** del manifiesto también salen idénticos. Queda medido y
  dicho en ese párrafo: el orden del pool (atributos con id por id, resto por ASCII), que el campo
  `ns` de nodo y atributo apunta al **URI**, los `idIndex`/`classIndex`/`styleIndex` como 1-based, que
  el valor crudo solo existe para las cadenas, y que `aapt2` **tira los atributos de los namespaces
  que no conoce** (`tools:` no llega al binario) — lo que se descarta lo decide el que enlaza.
- **3.3 `resources.arsc`** — tabla de recursos: paquetes, tipos, entradas, config flags, y el pool de
  strings con sus variantes. Oráculo: `aapt2 dump resources`. Es el que decide si el apk es
  instalable, así que su prueba final es el teléfono.
  **Decidido con medición** (parrafo 28): el pool de cadenas ya sale byte a byte; la tabla entera no
  puede salir byte a byte con una configuración porque `aapt2` parte los ítems de un estilo por el
  nivel de API del atributo (los dos bloques `id=3` difieren en un byte del `ResTable_config`: `+28`
  vale `0x00` y `0x17`, y el segundo trae el registro del atributo que nació en API 23). Se emite
  **una única configuración base** con todos los ítems; la diferencia queda en el número de
  configuraciones, no en ids, cadenas ni valores, y se comprueba con `aapt2 dump resources`.
  **3-C HECHA para la tabla** (párrafo 29): `apkc/arscwriter.go` escribe la tabla entera —cabecera,
  pool global, `PACKAGE` de 288 con sus dos pools, y por tipo un `TYPE_SPEC` de 16 + 4·entradas con su
  `TYPE` de cabecera 84— y los **primeros 752 bytes del `resources.arsc` son idénticos a los de
  `aapt2`** salvo los dos campos de tamaño que cambian al escribir una configuración en vez de dos.
  Después de ese punto el estilo sale con los cinco registros en la base, y `aapt2 dump resources`
  sobre nuestra tabla imprime el mismo listado que sobre la suya (`0x7f010000`, `0x7f020000`,
  `0x7f030000`). Con las variantes del párrafo 29 quedó medida la regla de las banderas (`id` →
  `0x0004`, estilo/attr → `0x0001`, `<public>` → `0x0002` y `0x40000000` en el spec, el `u16` del spec
  en `+10` cuenta configuraciones) y el orden: tipos alfabéticos con `id` = posición + 1, claves por
  tipo y dentro del tipo por nombre, registros de estilo por `id` de atributo.
- **3.4 `R.java`** — apkc ya lo genera hoy a partir de lo que enlaza `aapt2`; hay que alimentarlo del
  mismo mapa de ids que escribamos en 3.3, con los mismos números.
  **HECHO** (párrafo 31): `apkc/r.go` saca la `R` del mismo `tablaEscribir` que alimenta al escritor de
  la tabla, y el texto sale **idéntico byte a byte** a los 493 bytes que escribe `aapt2 link --java`
  sobre el proyecto del studio. Medido además: el id usa el **índice de la entrada** dentro del tipo
  (no un desplazamiento), los tipos van en orden alfabético y las entradas también, y todo carácter
  fuera de `[A-Za-z0-9_$]` pasa a `_` en el identificador.
- **3.5 `aapt2 compile` -> `.flat`** — **resuelto sin escribir código** (§24): los `.flat` no viajan
  en el apk; su único consumidor es `aapt2 link`, y si este fork hace el link, sobran.
- **3-E ensamblar y firmar** — **HECHO** (párrafo 32): `apkc/empaquetar.go` mete el AXML del
  manifiesto, el del layout, la tabla de recursos y el dex del §22 en un apk con el empaquetador y el
  firmante de apkc, sin `zipalign` ni `apksigner` por en medio. Son 9868 bytes con siete entradas que
  `apksigner verify` acepta por v1 **y** por v2, `zipalign -c -p 4` aprueba, `jarsigner -verify`
  verifica, `zipcheck.py` no encuentra ningún registro que se contradiga, y `aapt2 dump badging`
  dereferencia el manifiesto contra nuestra tabla y devuelve la activity lanzable.
  **Lo que falta para que `apkc build` prescinda de `aapt2`** está dicho en el mismo párrafo: leer el
  `res/values/*.xml`, el layout y el manifiesto **en texto** para producir los modelos, y sacar de
  `android.jar` la tabla de ids del framework (el lector de la 3-B hoy no anda paquetes múltiples).
- **3-F ids del framework desde `android.jar`** — **HECHO** (párrafo 33): `apkc/marco.go` lee el
  `resources.arsc` del SDK y da `nombre → id` del paquete `android`; los 28 ids copiados del volcado
  de `aapt2 dump resources` coinciden. Quedó medido que el jar trae **cuatro paquetes con id 1** (se
  corta en el primero), que el pool global trae 1.307 `styleCount` y no se materializa, que un tipo es
  **muchos bloques** y solo cuenta el que iguala la cuenta de su spec, y que la entrada ausente se
  marca con offset `0xFFFFFFFF`. De paso se arregló un panic de los tres lectores con ficheros cortos
  (`leeTabla`, `leeAXML`, `leeMarco` leían `u16re` dentro del mensaje de error).
  **Falta el último puente**: leer los XML **en texto** (`res/values/*.xml`, layout y manifiesto) y
  producir los modelos con este marco, que es lo que la página va a necesitar.
- **3-G del texto al modelo** — **MITAD HECHA** (párrafo 35): `apkc/valores.go` lee un
  `res/values/*.xml` en texto y produce la `tablaEscribir`; el modelo sale **igual campo a campo** que el
  escrito a mano, los bytes que escribe `arscwriter.go` siguen siendo los 752 idénticos del fixture y la
  `R` sigue siendo el texto de aapt2. Rechaza las siete formas no medidas (color que no es color, bool
  que no es booleano, tipo de recurso desconocido, item que no es `android:`, padre inexistente,
  `<string>` con hijos y referencia propia resuelta antes de numerar).
  **Y el árbol ya esta hecho** (párrafo 36): `apkc/arbol.go` lee layout y manifiesto en texto con nombres,
  **líneas**, prefijos y orden de hijos; comprueba las siete líneas del binario del manifiesto (la del
  `activity` es la 13, y el decodificador de Go informa la 17 porque `InputPos()` cae detrás del `>`),
  guarda los prefijos en las dos direcciones porque Go da el URI en los atributos y el prefijo en las
  declaraciones, y rechaza seis formas rotas.
  **Falta el ultimo paso**: unir las dos mitades —descubrir los `@+id/…` del árbol, numerar la tabla con
  ellos, y escribir los dos AXML y la R a partir de lo materializado.
  **HECHO, y con esto la Fase 3 se cierra** (párrafo 37): `apkc/enlazar.go` hace las dos pasadas y el
  proyecto del studio enlazado **desde sus tres ficheros de texto** reproduce byte a byte los 784 bytes
  del layout y los 2000 del manifiesto, la tabla con los 752 iniciales idénticos (la única diferencia es
  el número de configuraciones declarado en el §28) y los 493 bytes de la `R`. Dos mediciones salieron de
  las pruebas: `match_parent` es un item enum de `layout_width` con valor -1 (sin él el layout salía con
  472 bytes distintos), y `platformBuildVersionName` es la **versión de Android** como entero (14), no la
  API (34).
  **Restricciones de la otra mitad**, razonadas antes de escribir código (un par de intentos salieron
  ficheros que no compilaban; se deja aqui lo que cuesta):
  - **Hace falta dos pasadas sí o sí**: un layout declara ids con `@+id/pulsar`, esos ids entran en la
    tabla, y la tabla se numera por posición; por tanto las referencias (`@style/AppTheme`,
    `@android:style/TextAppearance.Large`) solo se pueden escribir cuando la tabla ya está ordenada.
    El orden de emision ya está medido (§29): tipos alfabéticos, claves por tipo y dentro del tipo por
    nombre, entradas por nombre, registros de estilo por id de atributo.
  - **La línea del nodo no la da el decodificador de Go**: `InputPos()` cae detrás del `>` cuando los
    atributos ocupan varias líneas (en el manifiesto `<activity` abre en la 13 y cierra en la 17, y
    aapt2 anota 13). Hay que localizar el `<nombre` siguiente a un cursor que solo avanza.
  - Los `xmlns:` de un namespace que no es `…/apk/res/android` **no dejan huella** en el binario
    (medido en el §30 con `tools:`), así que el lector los descarta al construir el modelo.
  - El manifiesto **gana cuatro atributos** que no están en el fuente (§30), y el valor de
    `platformBuildVersionName` sale como **entero**, no como cadena.
  - El tipo de cada valor **no se deduce del texto, se pide al atributo del framework** (`wrap_content`
    es entero -2, `center` es hexadecimal 0x11) — §34. Lo que no esté en los enum/flags del attr cae
    por orden: referencia `@…`, booleano, color `#…`, entero, y si no cadena con su crudo.

- **3-H enganche en `apkc build`** — **HECHO** (párrafo 38): `--linker go` sustituye a
  `aapt2 compile` + `aapt2 link` dentro de la pipeline de siempre; escribe los cuatro productos que
  `packagePlan` ya sabe tomar y deja el empaquetado y la firma intactos. Sobre el proyecto del studio
  salen **idénticos byte a byte** el manifiesto (2000), el layout (784) y la `R` (493), idéntico el dex, y
  el apk de 10194 bytes lo verifica `apksigner` por v1 y v2, lo aprueba `zipalign -c -p 4` y
  `aapt2 dump badging` lo entiende. El portero rechaza con nombre lo no medido (cualquier calificador
  como `res/layout-es`, drawables, subcarpetas, no-XML, `<permission>`, una API no medida).

**Criterio de abandono**: si tras 3.1 y 3.3 el apk no se instala y la diferencia no se localiza en
dos intentos, se para y se documenta. El formato no tiene spec pública: se trabaja contra las
fuentes de `frameworks/base/tools/aapt2` y contra el oráculo, y eso tiene un techo.

**El oráculo sí corre en este teléfono** (medido hoy): `aapt2 dump xmltree --file AndroidManifest.xml
build/app.apk` responde y casa con lo que se leyó de los bytes en §24 (`versionCode(0x0101021b)=1`,
`versionName(0x0101021c)="0.1"`, `minSdkVersion(0x0101020c)=21`). Lo que no es ejecutable aquí es
`dexdump` (sigue valiendo `d8` como lector del dex, §22). Así que la comprobación de 3.1 a 3.3 puede
ser **byte a byte contra la salida de `aapt2 dump`**, sin esperar a un dispositivo.

**Coste**: semanas. No se abre antes de que la Fase 2 viva.

---

## Fase 4 — la costura y la página

Solo si 1+2+3 vivieron.

- **4.1 Interfaz de etapas en apkc**: `os/exec` se usa en seis ficheros (`aab.go`, `apk.go`,
  `build.go`, `device.go`, `doctor.go`, `proc_*.go`). Cada etapa (recursos, compile, dex, empaquetado)
  pasa a una interfaz con dos implementaciones: **proceso** (la de hoy, nativa) y **módulo** (wasm).
  Sin esto no hay navegador posible: `js/wasm` no tiene `fork/exec`.
- **4.2 Hospedador real de navegador**: `shim/navegador-sim.js` ya demuestra la API que exige Go
  (24 funciones de `fs`, `fs.constants`, `path.resolve`, `process.*`, `fs.writeSync` para el runtime,
  los doce campos del `stat`). Falta respaldarlo en OPFS en vez de memoria, y probarlo en Chromium
  (no en node).
- **4.3 La página**: el `studio/` actual genera el proyecto y traduce salidas. Con 4.1 y 4.2 detrás,
  el mismo formulario añadiría "compilar aquí" y devolvería el apk.
- **4.4 Empaquetado y tamaño**: qué se baja a la pestaña y cuánto (android.jar, el runtime, el wasm de
  d8). Publicar el número en `docs/evidencia.md`; si el peso hace el flujo absurdo, eso es un
  resultado, no un detalle.

---

## Fase 5 — cerrar el subconjunto: de «lo que ya está medido» a «una app que se pueda escribir»

**Para qué sirve esta fase.** Lo que hay hoy compila en la pestaña apps del estilo del contador: campos,
`if`/`else`, cuentas enteras, cadenas con `StringBuilder` y una anónima de `View$OnClickListener`. Eso no es
un lenguaje: es el subconjunto que fuimos midiendo. La Fase 5 cierra lo que falta **con el mismo método**,
item por item, y el criterio de éxito no es «el parser lo acepta» sino: *la página compila y firma sin
procesos ni red una app con bucle sobre un arreglo, un `switch`, un `try/catch`, dos idiomas en `res/values`
y un icono en `res/drawable`, y esa app se instala y arranca en un teléfono real.*

### La plantilla, igual para todos los ítems (no hay excepciones)

1. **Sonda**: un fuente mínimo que use la construcción, escrito a mano en `$PREFIX/tmp`.
2. **Oráculos**: `javap -l -v -c` sobre el `.class` de javac 21; `d8 --release` sobre ese `.class`;
   `/apex/com.android.art/bin/dexdump` (con verificación) y `dexdump -d`/`-a` en el aparato por `rish`;
   `apksigner`, `zipalign -c -p 4`, `zipcheck.py` y `aapt2 dump` para el paquete; y **la ejecución**:
   `banco/banco.sh` corre el mismo fuente por los caminos (JVM, nuestro dex, `d8` sobre javac, `d8` sobre
   lo que emitimos y, desde el §66, nuestro dex con nuestro `main`) con `app_process64` en el aparato,
   sin instalar nada. Ese es el
   oráculo que destapó los tres primeros huecos del §61, ninguno visible comparando bytes.
3. **Emisor/traductor** solo con lo que dijo la medición; lo que la sonda no cubre se queda **rechazado por
   nombre** con un mensaje que diga qué falta.
4. **Prueba permanente** que compare contra las palabras/bytes del oráculo (el patrón de
   `dexinstr_test.go`, `dexdebug_test.go`, `dexanota_test.go` y `dexlayout_test.go`), y una prueba de
   layout ART que recorra el fichero entero.
5. **Gate**: un bloque nuevo en `studio/e2e.sh` (o en `prueba-pestana.js` si toca la pestaña) y, cuando el
   caso lo pide, **el teléfono**: instalar, arrancar y ver la traza o el `content-desc`.
6. **Registro**, en este orden y cada texto en su sitio: el párrafo nuevo en `docs/evidencia.md` con el
   comando que reproduce cada afirmación, y su commit; **la fila** del inventario de arriba si cambia lo
   que el subconjunto acepta o rechaza (y la tabla Estado si cambia el estado de una fase); `AGENTS.md`
   **solo** si cambia una regla, un muro del entorno o el gate — nunca un bullet de hallazgos (regla 7 de
   `AGENTS.md`; el recap de las mediciones es `docs/situacion.md`, que tampoco recibe bullets nuevos).

Orden recomendado abajo. Los **costes son hipótesis** (XS/S/M/L/XL), no mediciones: lo que manda este repo es
que la *tarea de medición* va siempre antes que la estimación de trabajo.

### Inventario, con el sitio exacto que rechaza hoy

| # | Qué falta | Dónde se rechaza ahora | Qué hay que medir antes | Coste |
| --- | --- | --- | --- | --- |
| 5.1 | `+=`, `-=`, `*=`, `/=`, `++`, `--` | **HECHO** (§67, §68 y §156): `++`/`--` con `iinc` en el local y lectura-cuenta-escritura en el campo; `x += lit` es `iinc` si el literal cabe en un byte y `x op= expr` se compone como `x = x op expr` (`*=`, `/=` y deltas grandes). **Como valor** (§156): prefijo y postfijo sobre local, campo de instancia y campo estático, con `javap` y dex byte a byte; el campo de instancia usa `dup_x1` en los dos sentidos. **HECHO además** (§157): `<<=`, `>>=`, `>>>=`, `&=`, `|=` y `^=` sobre local, campo de instancia y campo estático, con `javap` y dex byte a byte. Frontera: campo ajeno con base explícita y cuenta ancha. **HECHO además** (§417): con `75f7988` y `9a754cc` la cuenta ancha de `long` acepta `&`, `|`, `^`, `<<`, `>>` y `>>>` con los opcodes 0x7f/0x81/0x83/0x79/0x7b/0x7d, el desplazamiento consume un `int` y los marcos calculan su efecto de pila como javac; `0441452` y `dabaa77` corrigen el local re-leído y la coordenada `y` del emisor de lienzo. Los compuestos estrechos con variable y las comparaciones enteras como valor entran con los mismos commits. Queda como frontera la expresión a la derecha del desplazamiento que no sea literal ni variable | §156, §157 y §417 | hecho |
| 5.2 | literal `char` y escapes restantes | `javafuente.go:790` (más de un carácter), `:841` (escape no medido en un literal de `char`), `javaemisor.go:3477-3483` (`case 'c'`) | **HECHO** (§87): el `char` viaja como `int` en la pila del `.class` (`c + 1` es `iload_0; iconst_1; iadd`, sin conversión; `int n = c` no escribe nada) y estrechar es `i2c` **0x92** (el 0x91 es `i2b` y el 0x93 `i2s`, que siguen sin sonda). Formas propias: `caload` 0x34 y `castore` 0x55, que el traductor baja a `aget-char` **0x49** y `aput-char` **0x50**; el campo estático `C` usa `sget-char` **0x65** y `sput-char` **0x6c**, y la conversión es `int-to-char` **0x8e**. El léxico lee el caracter, los escapes `\n \t \r \b \f \' \" \\`, el octal (`'\101'` = 65), el unicode (`'\u0008'`, `'\uFFFF'` = `ldc` con 65535) y el UTF-8 suelto (`'á'` = `sipush 225`). `static final char` se dobla con `ConstantValue: int 90` y sin `putstatic`, igual que el `int`; la clave `case` de un `switch` es el punto de código. `new char[] {…}` sale con la cadena de javac (`dup`/`castore`), no con el `fill-array-data` de `d8` (§53). La elección `tableswitch`/`lookupswitch` queda escrita como diferencia: el criterio de este emisor es más conservador que el de javac, medido en la rejilla del §87 | — | hecho |
| 5.3 | literales de clase `X.class` | **HECHO** (§89): medidos `ldc` de `CONSTANT_Class` (tag 7) para `String.class`, `Object.class` y los arreglos (`[Ljava/lang/String;`, `[I`), y `getstatic Wrapper.TYPE:Ljava/lang/Class;` para `int.class`/`void.class` (no es `ldc`). En el dex es `const-class` **0x1c** (21c) y `sget-object` **0x62**. De paso entró la igualdad de referencias, que la sonda necesitaba como valor y como rama: `if_acmpne` **0xa6** / `if_acmpeq` **0xa5**, que bajan a `if-ne` **0x33** / `if-eq` **0x32**. El lector de clases no guardaba la etiqueta de `CONSTANT_Class` (fix en `classfile.go`). Nuestro dex sobre nuestras clases y sobre las de javac: **1412 bytes**, `cmp` mudo; `d8` da 1512 sobre las dos y las dos son idénticas. `Ver.clases()` da 2 por los cinco caminos del banco | §89 | hecho |
| 5.4 | llamadas de más de cinco argumentos y las formas `/range` | **HECHO** (§86 y §90): medidas sobre el fichero de `d8 --debug` y **emitidas** `move/from16` 0x02, `move-wide/from16` 0x05 y `move-object/from16` 0x08 —formato 22v—; `bajaAlto` ata el hueco alto a un temporal bajo una sola vez y `unidad23x` deja de recortar a nibbles sus dos últimos campos. El §90 cierra `invoke-*/range`: 3rc con `AA` = palabras, método y primer registro; `tomaBloque` reserva un bloque contiguo y `mueveRegistro` copia con 12x/22v, con el receptor primero (la primera versión lo puso al final y ART la rechazó con `tried to get class from non-reference register v0`). Las tres formas de la sonda (`7706`, `7708`, `7407`) dexa y corre el banco; nuestro dex es 1032 = 1032 y `d8` 1132 = 1132. Queda fuera el `/from16` de una cuenta (`const/16`, `add-int/lit16`), que el subconjunto no necesita. Prueba: `apkc/dex16_test.go` y `apkc/javaemisor_seis_test.go` | — | hecho |
| 5.5 | `private`/`protected` y los accesos sintéticos `access$…` | **HECHO** (§72): medidos los flags `0x0002`/`0x0004` y que un privado de la propia clase se llama con `invokespecial`. La anónima toca los privados del exterior por los `access$NNN` que javac escribe al final del `ClassFile` (flags `0x1008`): nombre = `access$` + posición del miembro × 100 + sentido (`0` leer/llamar, `2` escribir), posición por orden de primera creación y compartida por campos y métodos; cuerpos medidos para campo de instancia/estático y método de instancia/estático (el de escritura devuelve el valor y el llamador pone el `pop`). En el dex: privado de instancia = método **directo**, `invokespecial` = `invoke-direct`, y el `dup_x1` del accesor de escritura no emite nada. **HECHO además** (§179): la anidada con nombre sin `static` y `private` emite `this$0`, `initInner()` y ACC_PRIVATE, con dex byte a byte contra javac. **HECHO además** (§193): instanciar la privada desde fuera emite el constructor sintético y la clase marcador de javac, byte a byte. Frontera: la `protected` con nombre sigue rechazándose por nombre | §72, §179 y §193 | hecho |
| 5.6 | `throws`, el atributo `Exceptions`, métodos abstractos e interfaces propias | **HECHO** (§92): la interface sale con flags **0x0601** (sin `<init>` ni `ACC_SUPER`), sus campos con **0x0019** y `ConstantValue`, y sus métodos con **0x0401** y sin `Code`; la clase que la implementa lleva `interfaces: 1` y el `invokeinterface` se emite por el tipo de la interface (`Uso.usa`). `throws A, B` escribe `Exceptions` con uno y dos índices, después del `Code`; una clase abstracta conserva `ACC_SUPER` y suma `ACC_ABSTRACT`. Tres defectos del camino corregidos: `throws` no era palabra clave, un cuerpo `{ }` se confundía con abstracto y `accesosDe` no marcaba `ACC_INTERFACE` para una interface propia. Nuestro dex 1172 = 1172; `d8` 1504 = 1504; `Ver.usa(new Ver())` = 6 y `conThrows()` = 5 por los cinco caminos | §92 | hecho |
| 5.7 | constructores escritos a mano | **HECHO** (§91): medidos `this(...)` y `super(...)` (el parser no leía ninguno), el `super()` implícito con la línea de la firma, la delegación `this` que **no** baja inicializadores y el `super` explícito que sí los baja después. Un constructor vuelve `V` en el descriptor. El banco destapó que `areaCodigo`/`areaDebug` guardaban los mapas por `[clase, nombre]` sin descriptor: dos `<init>` compartían `code_item` y ART cortaba el dex (`Non-zero padding 3 before section of type 8195`); la clave lleva ahora el descriptor y `TestLosConstructoresSobrecargadosTienenCodeItemPropio` lo exige. Nuestro dex 860 = 860; `d8` 968 = 968; `new Ver().sumaCtor()` da 9 por los cinco caminos | §91 | hecho |
| 5.8 | `long`, `float`, `double` (dos huecos) | **HECHO `long`** (§74): en el `.class`, los dos huecos de local, las dos palabras de pila, la entrada `Long` del pool que reserva posición, `lconst_0/1`, `ldc2_w` y el `i2l` en el sitio del operando; en el dex, `const-wide/16|32|64`, `iget-wide`/`iput-wide`/`sget-wide`/`sput-wide`, `int-to-long`/`long-to-int`, `return-wide`, `move-result-wide` y los argumentos que valen dos registros. Nuestro dex sobre nuestras clases es **byte a byte** el que sale de las de javac, ART lo corre (`306`/`8`) y `d8` acepta las nuestras. **HECHO `float`/`double` en el `.class`** (§77): el léxico arma `2.5`/`1.5f`, el `Float` es tag 4 con un hueco y el `Double` tag 6 con dos, las cuentas `fadd`..`drem`, la conversión en el sitio del operando con la promoción doble > flotante > largo > entero, `fconst_*`/`dconst_*`, `freturn`/`dreturn`, la rejilla de casts numéricos y los marcos `ITEM_Float` 2 / `ITEM_Double` 3; los trece métodos salen como los de javac y **nuestra clase corre en la JVM con `-Xverify:all`**. **HECHO además**: la comprobación en ART del punto flotante (§82, con `sudo` porque el reset dejó sin `rish`), las cinco comparaciones anchas con `lcmp`/`fcmpl`/`fcmpg`/`dcmpl`/`dcmpg` y sus ramas (§81), `dup2`/`pop2` con los campos anchos privados (§83), `faload`/`fastore`/`daload`/`dastore` con `aget`/`aget-wide`/`aput`/`aput-wide` en los arreglos de `long`, `float` y `double` (§84 y §85) y el **plegado del literal promocionado** (§85: `f * 2` es `fconst_2`, `d + 1` es `dconst_1`, `l + 2` es `ldc2_w` porque no existe `lconst_2`, `d * 2` es `ldc2_w` porque javac nunca usa `dconst_2`, `f * -2` es `ldc -2.0f` con el signo dentro de la constante, `2.5f * 2` es una sola `ldc 5.0f`, el cero flotante de divisor se pliega a `Infinity`/`NaN` mientras `1 / 0` y `1L / 0` siguen dejando la excepción en ejecución, y la cuenta de `float` va en precisión de `float32`). **HECHO además** (§130): la forma de tres registros 23x de `float`/`double` cuando un operando no cabe en el nibble (destino en el operando muerto o en un par temporal) y el `ConstantValue` de `static final long`/`float`/`double`/`String` (tags 5, 4, 6 y 8, sin `putstatic` en el `<clinit>`) | el `parameters_count` del `debug_info_item` son parámetros declarados, no palabras (§74) | hecho |
| 5.9 | `try`/`catch`/`finally` | **HECHO** (§71, §75 y §76): medidos el rango exclusivo y que excluye un `return`/`goto` final pero incluye el `athrow`, el handler que empieza en el `astore` (y `catch_type` con el nombre interno), y en el dex el `try_item` + `encoded_catch_handler_list` con `move-exception` (0x0d) y `throw` (0x27). §75 añade el `finally` —copia del bloque al pie de cada camino, manejador `any` que guarda la excepción y la re-lanza, los huecos de local (el mismo para cada `catch`, el más alto para el `any`) y las filas de línea de la copia y de la llave— y los dos `catch` en el mismo `try`. §76 añade el **valor pendiente**: cada `return`/`break` que cruza el bloque cierra un trozo del rango y el siguiente empieza después del `return`/`goto`, con el valor en un hueco sin nombre. El dex de la sonda (doce métodos) sale byte a byte el de javac (2052) y el banco lo ejecuta. **HECHO además** (§132): el `continue` que sale de un `try` con `finally` y `catch (A \| B e)` (una fila por tipo y un solo manejador). **HECHO además** (§139): el `finally` anidado con `return`/`break`/`continue` copia los bloques de dentro a fuera, el rango exterior incluye la copia del interior y el dex normaliza las filas solapadas; el dex sale byte a byte el de javac y ART da el mismo resultado que la JVM. **HECHO además** (§167): un `try` con `catch` y `finally` cuyo cuerpo sale por dos trozos reparte las filas de tipo y las `any` por trozo; sin `finally` también se parte en cada `return`/`goto` | §167 | hecho |
| 5.10 | **bucles** `for`, `while`, `do` | **HECHO** (§63, §69 y §70): medido el `goto` 10t con desplazamiento negativo (`28f7`) y la forma de javac; el traductor ya acepta la rama hacia atrás, el analizador escribe `while`, `do-while` (condición directa) y `for` con nodo propio (`jpara`, para que `continue` salte al paso), todo con el **`Code` idéntico al de javac**; `break` y `continue` van a pilas de contextos (el fin del bucle o del switch; cabecera, condición o paso). Los dex de `Bucle`, `Doo` y `Corte` salen byte a byte los de javac y el banco los ejecuta en ART. **HECHO además** (§169): `goto_w` (0xc8) y su bajada a `goto/16` de Dalvik, con la inversión de la condición que hace javac para no alargar las branquias condicionales. El **`for` con dos puntos** (`for (String path : info.splitSourceDirs)`, sobre arreglo e `Iterable` y con `break`/`continue` dentro) se admite desde `074e0bc` (§241) | §169 y §241 | hecho |
| 5.11 | **arreglos** (`new int[n]`, `s[i]`, `length`, de referencia y multidimensional) | **HECHO** (§66): medidos `new-array` (0x23, 22c), `array-length` (0x21, 12x), `aget`/`aget-object` (0x44/0x46, 23x) y `aput`/`aput-object` (0x4b/0x4d); el analizador lee `T[]`, `new T[n]`, `v[i]` (lectura y destino) y `.length`; el dex de nuestra `Arreglos` es byte a byte el de javac. Ejecutar en ART destapó dos defectos: la cabecera con desplazamiento en una tabla vacía (`field_ids_off` tiene que ser 0) y la cuenta que pisaba un operando vivo (`v[i] = i + 1` daba 3), corregida con las tres formas que usa `d8` (`/2addr` izquierda, `/2addr` derecha conmutativa, 23x). Un `main(String[])` compilado y dexado solo por este fork corre en ART con la misma salida que la JVM. **HECHO además** (§168): `System.arraycopy` y arreglos de dos dimensiones (`new int[2][3]`, `m[i][j]`) con el bajado de d8 a `Array.newInstance`; ART pendiente de dispositivo. El **inicializador `new T[] {…}`** entró después (§73): el analizador lo lee y el emisor escribe la cadena de javac (largo, `newarray`, y por elemento `dup`/indice/valor/`iastore`), con los rechazos de `new T[]` sin inicializador, dos dimensiones y elemento de otro tipo. Los **elementos e inicializadores anchos** (`long[]`, `float[]`, `double[]`) llegaron con el §84 y el §85: en el `.class` son `laload`/`faload`/`daload` y `lastore`/`fastore`/`dastore`, el inicializador ancho baja **cuatro** palabras por elemento (arreglo, índice y las dos del valor) y no tres, y la sonda de diez métodos sale con el dex **byte a byte** el de javac (1496 bytes) | — | hecho |
| 5.12 | `switch` de entero | **HECHO** (§64): el dexer camina `tableswitch`/`lookupswitch` (relleno hasta el múltiplo de cuatro desde el principio del `Code`) y escribe `packed-switch`/`sparse-switch` con el payload al final (identes `0x0100`/`0x0200`; en el disperso **todas las claves y luego todos los destinos**), y el analizador lee `switch` del fuente, incluida la caída de un brazo al siguiente y el `default` en medio (§129: los cuerpos van en el orden del fuente y solo el brazo que acaba en `break` lleva `goto`) con el `.class` **idéntico al de javac** salvo el `StackMapTable` que se añadió en el §65, y el dex **byte a byte** el suyo. Ojo: ART exige `ACC_CONSTRUCTOR` en `<clinit>`, medido por su propio aviso | — | hecho |
| 5.13 | `instanceof` y cast entre referencias | **HECHO en el `.class` y en el dex nuestro** (§79): `aload; instanceof #k; ifeq` con la condición **sin invertir**, `0xc1` con indice de dos bytes, el marco `same` en el `else`; en el dex `instance-of` **0x20** en 22c, medido sobre el fichero de `d8` (`Ins2.f` da `4128 2` = `instance-of v0, v1, type@2`) con un temporal para el destino. Los cinco métodos de `Ins` salen iguales que javac, el dex es idéntico entre nuestras clases y las suyas, y la JVM con `-Xverify:all` ejecuta la nuestra dando `1|0|2|3|2|cadena|5`. **HECHO además** (§131 y §134): `x instanceof T[]` con el descriptor del arreglo, la forma negada (mismo `instanceof` y `ifne`) y la ejecución en ART con `app_process64` y `dexdump` (la sonda `Tipo` da 108 en la JVM y en el aparato) | §79 | hecho |
| 5.14 | anónima dentro de método `static` y captura de variables locales effectively-final | **HECHO** (§99 y §100): la anónima en `static` sin captura sale con constructor `()V`, sin `this$0`; la captura de un parámetro/local effectively-final baja a `val$x`, con constructor `(I)V` en static (sin `MethodParameters`) y `(LCaptura3;I)V` en instancia (dos filas con javac 21; javac 17 no lo escribe y el emisor tampoco desde `d123135`, §273), y asigna antes del `super`. Campos, `Code`, filas de línea y dex salen byte a byte los de javac en los dos casos. **HECHO además** (§193): la anónima dentro de otra anónima sale byte a byte (`Capa$1$1`, `Signature: ()V`, dos filas de `InnerClasses` y sin `MethodParameters` en el constructor de la interior) | §99, §100 y §193 | hecho |
| 5.15 | `Signature` (genéricos) en el dex | **HECHO** (§101): se leen `Signature` de clase, campo y método; `d8` lo copia a `Ldalvik/annotation/Signature;` con la firma troceada (cada `L…;`/`L…<` es un trozo y el resto `<T::`, `>`, `()`, `>;` va aparte). El directorio de anotaciones escribe también `fields_size` y los `field_idx`. `dexdump -a` del fichero de este fork y del de `d8` coinciden en clase, campo y método; `apkc/dexanota_firma_test.go` fija los cuatro troceados. Los **argumentos de tipo en `new`** —`new ArrayList<>()` y `new ArrayList<Apk>()`, con descriptor `Ljava/util/ArrayList;` y `new-instance` + `invoke-direct <init>`— se admiten desde `efbf139`, y los **comodines** (`?`, `? extends`, `? super` → `*`, `+cota`, `-cota` en la `Signature`, con el descriptor del borrado) desde `4c384dd`, los dos en §241 | §101 y §241 | hecho |
| 5.16 | **recursos**: `res/drawable*` con PNG, `mipmap` y `roundIcon` | **HECHO** (§93): el PNG se copia literal al apk y su entrada es un `Res_value` de tipo cadena con la ruta; `aapt2 dump resources` del apk que escribe este fork declara `drawable/icono (file) res/drawable/icono.png type=PNG` y `mipmap/ic_launcher`; el PNG del zip tiene el mismo `sha256sum` que el del proyecto. `roundIcon` es un atributo del manifiesto y no añade nada. El arsc mide 928 bytes frente a 1060 de `aapt2` por la segunda configuración `layout-v1` de los layouts, ya aceptada en el §28. `studio/e2e.sh` lo comprueba con `apksigner` y `zipalign` | §93 | hecho |
| 5.17 | **recursos**: calificadores (`values-es`, `values-rZZ`, `layout-land`, `drawable-hdpi`) y `config` por API | **HECHO** (§94 y §103): `values-xx` de dos letras con dos sondas byte a byte contra `aapt2` (728 y 716 bytes), `layout-land` (orientation 2 en +12, spec 0x0080) y `drawable-hdpi` (density 240 en +14, sdkVersion 4, spec 0x0500, ruta `-v4`): el arsc de las tres configuraciones sale **1204 bytes idéntico** al de `aapt2 link --no-auto-version`; `values-es-rMX` (país 'M','X' en +10/+11) da **680 bytes idénticos**. Medidos language, `spec_map`, offset 0xffffffff, claves sin base y orden del pool. **HECHO además** (§137): `layout-port` (orientation 1) y las densidades ldpi/mdpi/xhdpi/xxhdpi/xxxhdpi (120/160/320/480/640, sdkVersion 4), con el spec `0x0500` del drawable y `0x0080` del layout, y el arsc byte a byte el de aapt2. **HECHO además** (§159): `nodpi` (0xffff), `tvdpi` (213) y `sw600dp` (smallestScreenWidthDp 600), con arsc byte a byte contra aapt2. **HECHO además** (§171): el `--auto-version` de aapt2 se reproduce con `autoVersion` y sale byte a byte (copia `layout-v1` con sdkVersion 1). **HECHO además** (`8bb2749`, `135340d`, `8201478` y `a6bcfc2`): `values-rZZ` (región sin idioma) se escribe byte a byte como `aapt2`, con `TestValuesRZZEsByteAByteComoAapt2`. El oráculo con build-tools 34.0.0 quedó ejecutado en `TestValuesTresConfiguracionesOracle34` (proyecto con `values`, `values-es` y `values-rZZ`; comandos y fixtures en `apkc/valores_region_oracle34_test.go:9-33`), y `TestValuesEsRAAOrdenConAapt2` cierra el orden de `es-rAA` con el mismo oráculo (`apkc/valores_region_es_raa_test.go:9-34`). La única diferencia contra 34.0.0 es el u16 reservado de `TYPE_SPEC`: 34 lo deja a 0, 35.0.1 y nuestro escriben el número de bloques; está documentado y falsificado en el test. Los tres tests pasan sobre este árbol con `go test -run 'TestValuesRZZEsByteAByteComoAapt2|TestValuesTresConfiguracionesOracle34|TestValuesEsRAAOrdenConAapt2' -v .` → tres `--- PASS` y `ok github.com/ajinasokan/apkc 0.032s`. Frontera: un tipo sin entrada base y otros calificadores (`small`/`large`/`xlarge`) | §94, §103, §107, §137, §159 y §171; `apkc/valores_region_sin_idioma_test.go:9-22`, `apkc/valores_region_oracle34_test.go:9-34` y `apkc/valores_region_es_raa_test.go:9-35`; commits `8bb2749`, `135340d`, `8201478` y `a6bcfc2` | hecho |
| 5.18 | **recursos**: tipos que faltan en `values` (`color`, `integer-array`, `string-array`, `plurals`, `bool`, `fraction`, `attr`/`styleable`) | **HECHO** (§96, §105 y §106): `string-array`/`integer-array` (registros `0x01000000\|(índice+1)`), `plurals` (ids de cantidad en orden del fuente), `fraction` (radix 3/0/2 y bit `%p`, 796 bytes idénticos) y `attr`/`declare-styleable` (entrada compleja con el registro `0x01000000` y bits de formato; el styleable vive solo en `R.java`, con `new int[]`), arsc de 596 bytes idéntico. `bool`, `color` e `integer` ya estaban, y **`format="enum"`/`flags"` con hijos** (§135): cada hijo es un recurso `id` (booleano a cero), el mapa lleva la marca `0x00010000`/`0x00020000` y un registro por hijo con ese id, y el arsc sale byte a byte el de aapt2. **HECHO además** (§418): con `6b339a5` un `quantity` duplicado en `<plurals>` se rechaza como `aapt2` (`error: duplicate quantity 'one'.`) y una fracción negativa se codifica con su signo (`aapt2` da `rc=0` y `resource 0x7f010000 fraction/f`), en vez de rechazarse | §96, §105, §106, §135 y §418 | hecho |
| 5.19 | **recursos**: `menu`/`xml` (AXML con raíz que no es `layout`), `raw`, y el `<permission>` del manifiesto | **HECHO** (§97 y §102): `res/menu` y `res/xml` se enlazan como AXML con su raíz y `res/raw` viaja literal; la tabla declara `menu/principal`, `xml/prefs` y `raw/dato`. El `<permission android:name=…>` se recoge del manifiesto y `enlazarConGo` escribe `src/<paquete>/Manifest.java` byte a byte como aapt2 (cabecera, clase y constantes en el orden del manifiesto). **HECHO además** (§138): `label`, `description`, `icon` y `protectionLevel` salen en el AXML byte a byte como aapt2; los atributos de formato `flags` escriben el entero en hexadecimal (`0x11`) y los `enum` en decimal (`0x10`), con la máscara de formato del framework guardada. **HECHO además** (§158): `protectionLevel` compuesto (`signature|privileged`) se resuelve como OR de los ítems del framework y el AXML sale byte a byte el de aapt2. Frontera: solo `|` simple en atributos del manifiesto | §97, §102, §138 y §158 | hecho |
| 5.20 | versión de platform no medida y `--codename`/`--sdk-version` | **HECHO (§98)**: la tabla API→versión de Android es 27→8.1, 28→9, 29→10, 30→11, 31→12, 32→12L, 33→13, 34→14 y 35→15; con ella se escriben `android:compileSdkVersionCodename` y `platformBuildVersionName` (entero si el nombre es numérico, cadena para `8.1`/`12L`). Las APIs fuera de la tabla se rechazan por nombre y `--codename` sigue siendo la salida | §98 | hecho |
| 5.21 | keystore de release propio en la pestaña y banderas de firma (`v3`, `--min-sdk` del proyecto) | **HECHO (§104, §108 y §117)**: el paquete Go escribe los pares v2 y v3, y `apksigner verify` dice v1, v2 y v3 `true`; `apkc verify` sigue tolerando y anotando una v3 ajena. La pestaña pide la contraseña en cada firma, elige el alias entre los que declara el fichero (lo exige si hay más de uno), enseña sujeto, huella SHA-256 y validez, y pasa `--storepass`/`--keyalias` a `sign` y a `build`; «olvidar» borra el keystore de OPFS. v4, la rotación v3.1, las claves EC, el `.aab` y el `minSdk` del proyecto en el firmante v3 pasan a las filas 5.29-5.35 | §104, §108 y §117 | hecho |
| 5.23 | `StackMapTable` en el `.class` que emitimos | **HECHO** (§65): medido con `javap -v` dónde pone javac cada marco (sin ramas no hay; en cada destino de salto y tras cada salto incondicional o `return`; `offset_delta` del primero = su pc) y que `top` gana en la unión y que un destino puede ser el pc 0. `apkc/jvmframes.go` calcula los estados con un intérprete abstracto sobre el cuerpo parcheado y escribe `full_frame` (forma legal sin la compresión de javac); el analizador exige que el alto simulado quepa en `max_stack`. Oráculos: `TestLosMarcosSonLosDeJavac` (nuestros marcos expandidos dicen lo mismo que los de javac en `while`, `switch` y la cabecera en el pc 0) y el banco, que ahora ejecuta nuestra `Ver` con `java -Xverify:all` y la compara por texto y rc | — | hecho |
| 5.24 | `getstatic`/`putstatic` de una **referencia** (`System.out`) | **HECHO** (§62): medido `sget-object` `6200` y `sput-object` `6901` en el fichero de `d8`; `accesoEstatico` acepta `I` y `L` y el resto se rechaza por nombre. De paso, el internado no recorría los estáticos de otra clase y un campo ajeno nunca entraba en `field_ids` (corregido en `dextabla.go`) | — | hecho |
| 5.25 | temporales en el punto de unión de un `if` con `else` | **HECHO, y la causa no era la unión** (§62): cada `putstatic` pedía un temporal con `toma` y luego lo tiraba al sacar el registro de la pila, así que el marco se quedaba sin temporales; corregido. La unión de brazos no necesitó nada. Queda por medir el presupuesto cuando un bucle tenga valores vivos en la cabecera (5.10) | — | hecho |
| 5.26 | Resolución de sobrecargas (`println(String)` salía `println(Z)`) | **HECHO** (§62): candidatas por nombre y aridad de la jerarquía, exacta por descriptores, si no la aplicable más específica por cadena de padres e interfaces del jar (JVMS 15.12.2.5), y si no rechazo por nombre. **HECHO además** (§193): boxing, ensanchamiento y arreglos se resuelven byte a byte contra javac 17. **HECHO además** (§199): fase 3 de varargs (JVMS 15.12.2.4), `ACC_VARARGS`, empaquetado del resto de argumentos y boxing hacia una referencia (`String.format`, receptor explícito, estático cualificado) byte a byte contra javac 17. **HECHO además** (§262, `445f7fb`): la llamada **sin receptor escrito** deja de contar candidatas por nombre y aridad cuando el tipo del argumento decide; `unaCandidataPorTipos` (`apkc/javaemisor.go:5921`) elige con `elegirSobrecarga` (`:1491`), las mismas fases estricta a laxa de `buscarMetodo` (`:1479`), y `candidatasSinReceptor` (`:5889`) la aplica también a los métodos heredados del exterior dentro de una anónima. `usa(f("x"))` con `f(String)`/`f(int)` pasaba por el rechazo de `:6439` («hay 2 candidatas con 1 argumentos y el tipo lo decide la sobrecarga») y ahora emite lo de javac. Citas re-ancladas sobre el árbol actual; las de `2501f76` (`:5484`/`:1435`/`:1423`/`:5452`/`:5940`) quedan como registro histórico fechado. Fail-safe: si un argumento no se estima o las fases no dejan una sola candidata, se devuelve la lista original y se sigue rechazando; nunca se elige la primera. `javac 17 --release 8` elige `f:(Ljava/lang/String;)Ljava/lang/String;` y `usa:(Ljava/lang/String;)V`, y el `onClick` sale instrucción a instrucción y el dex byte a byte (`go test -run 'SobrecargaExterior' -count=1 .`). Fronteras: la sobrecarga **varargs** de igual nombre y los argumentos no estimables siguen en rechazo conservador | §62, §193, §199 y §262 | hecho |
| 5.27 | Llamar a un método **sin receptor** desde un `static` | **HECHO** (§62): javac escribe `invokestatic` contra la clase actual, que es la forma 35c ya medida; se rechaza si el método no es estático | — | hecho |
| 5.22 | `invokedynamic` (lambdas, references de método y concatenación) | **HECHO (§110-§116)**: se leen `CONSTANT_InvokeDynamic`, `BootstrapMethods`, `MethodHandle`/`MethodType` y se validan `LambdaMetafactory.metafactory`, `altMetafactory` y `StringConcatFactory.makeConcatWithConstants`. Se desugran la lambda estática con o sin capturas, la que captura `this`, `this::m`, `Tipo::m`, el SAM genérico (`Function<String,Integer>`), el borrado a una cota (`F<T extends Number>`), la serializable (`(Runnable & Serializable)`) y la intersección con marcadores (`Runnable & R & Serializable & Cloneable`). La clase sintética lleva un campo por captura, constructor con esos tipos, un SAM que los carga y, con `altMetafactory`, las interfaces de los marcadores y `Serializable` en el orden de `d8`; el dueño pierde `$deserializeLambda$`. La concatenación de JDK 9 se trocea por la receta (`\u0001` argumento, `\u0002` constante) y baja a `StringBuilder` con un `append` por tipo. Corre en ART con la salida de la JVM y `dexdump` lo verifica (`banco/lambda.sh`, trece casos). Fuera, rechazados por nombre: los puentes de `altMetafactory` con cuenta distinta de cero (javac los deja en cero) y las constantes dinámicas de la concatenación. Los **records** también se desugran desde `5f04c29` (§239): `ObjectMethods.bootstrap` baja a `toString`/`hashCode`/`equals` directos en la clase dueña, `$record$getFieldsAsObjects` con boxing por tipo y una `RecordTag` sintética sin exigir `min-api` 34; el rechazo nominado de §235 queda solo para los otros bootstraps | §109-§116 y §239 | hecho |
| 5.28 | keystore de release en la pestaña (contraseña, alias y certificado) | **HECHO (§117)**: `apkc keystore` lista alias, sujeto, SHA-256 y validez con los lectores de PKCS#12/JKS, sin JVM; la página pide la contraseña en cada firma, elige el alias entre los que declara el fichero (lo exige si hay más de uno), enseña el certificado y pasa `--storepass`/`--keyalias` a `sign` y `build`; «olvidar» borra el keystore de OPFS. `studio/e2e.sh` firma con un keystore de release de usar y tirar y `apksigner --print-certs` lee `CN=Release de prueba` y v1+v2+v3 | §117 | hecho |
| 5.29 | firmar un `.aab` en la pestaña | **HECHO (§118)**: `apkc sign` detecta el `.aab` por la extensión y escribe solo la v1 JAR, con el manifiesto primero para `JarInputStream` y sin bloque v2/v3; `jarsigner -verify` dice `jar verified` y `apkc verify` lo reconoce como bundle. La pestaña usa la misma sección (entrada `.aab`, destino `firmado.aab`) y verifica lo firmado | §118 | hecho |
| 5.30 | v4 (`.idsig`) | **HECHO (§119)**: `sign` y `build` escriben el `.idsig` al lado del apk (encendido por defecto, `--v4=false` lo apaga): árbol de verity de 4096, `SigningInfo` con el digest del bloque v3, la clave y la firma RSA, y el árbol serializado. `apksigner verify --v4-signature-file` y `apkc verify` lo aprueban, en los dos sentidos. La página tiene casilla y descarga del sidecar. **HECHO además** (§165): sal no vacía con `--v4-salt` (raíz y árbol idénticos a las clases de `apksigner`) y firmantes alternativos v3.1 ya verificados. Frontera: el CLI `apksigner verify` no confirma la sal con build-tools 34-36, así que no se afirma aceptación en dispositivo; un `.aab` no lleva v4 | §119 y §165 | hecho |
| 5.31 | v3.1 y rotación de clave | **HECHO (§121)**: `apkc rotate` escribe el linaje byte a byte como `apksigner rotate`; `apkc sign --lineage` firma v1/v2 con la vieja y v3/v3.1 con la nueva, con el `proof-of-rotation` y los rangos por `minSdk` (33 por defecto), y el `.idsig` V4.1 de dos firmantes. `apksigner` verifica v1/v2/v3/v3.1 y el sidecar; la página tiene la sección de rotación. **HECHO además**: `apkc verify` comprueba v3 y v3.1 (digest de los tres tramos y firma sobre `signedData`), con `apksigner` como oráculo. **HECHO además (§185)**: `apkc verify` valida la cadena de proof-of-rotation nodo a nodo, la pertenencia del firmante y los rangos `rotation-min-sdk`, y SourceStamp v1/v2/v3. Frontera: la rotación con claves EC no se ha medido con `apksigner`; el `.aab` no lleva v4 | §121, §164 y §185 | hecho |
| 5.32 | claves EC (P-256/P-384) | **HECHO (§123)**: `firmante` envuelve RSA/P-256/P-384 y elige `0x0103`/`0x0201`/`0x0202`, SHA-256/SHA-512 y el digest del contenido; `chunkedDigest` acepta los dos hashes; el PKCS#7 de la v1 firma con `ecdsa-with-SHA256`; el verificador propio acepta el OID y las firmas DER. `apksigner` verifica v1/v2/v3 y el `.idsig` con las dos curvas, y `apkc verify` lee v1/v2/v4. Frontera: la rotación con EC no se ha medido con `apksigner`; desde la auditoría R-1 se rechaza antes de escribir cuando la clave vieja y la nueva anuncian digests de longitud distinta (RSA/SHA-256 → P-384/SHA-512), sin dejar un APK a medias. RSA→P-256 (mismo hash) sigue permitido y sin medición | §122 y §123 | hecho |
| 5.33 | construir el `.aab` en Go | **HECHO (§128)**: `apkc/aab.go` lee el `bundle.zip` protobuf de aapt2, añade `BundleConfig.pb` (`0a08 1206 "1.18.3"`) y prefija `base/`, y firma el ZIP como JAR v1 con `resignBundleCon`, sin `bundletool` ni `jarsigner`. `bundletool validate` da rc 0, `jarsigner -verify` dice `jar verified` y `apkc verify` aprueba la v1. **HECHO además (§187)**: `aab_go.go` convierte el arsc y el AXML del enlazador Go a `resources.pb` y `XmlNode`, y `build.go` habilita `--aab` con `--linker go --compiler go`; el gate valida el bundle con bundletool y jarsigner. Frontera: los `CompoundValue` de estilos y `attr` no se traducen, ni `source_pool`/`tool_fingerprint` | `bundletool validate`, `jarsigner -verify` | hecho |
| 5.34 | SHA-1 para `minSdk < 18` | **HECHO (§126)**: `v1SHA1` escribe `SHA1-Digest`/`SHA1-Digest-Manifest`, `X-Android-APK-Signed: 2, 3` y el PKCS#7 con `sha1`; la v2/v3 siguen SHA-256. Los digests SHA-1 coinciden con los de `apksigner --min-sdk-version 17`, y `apkc verify` lee los dos (el propio y el de apksigner). Un build con `minSdk < 18` lo enciende solo; `--v1-sha1` lo fuerza | §125 y §126 | hecho |
| 5.35 | `minSdk` del proyecto en el firmante v3 | **HECHO (§124)**: medido con `apksigner --min-sdk-version` 21, 23, 24, 26, 28, 30, 33 y 34; en los ocho casos el firmante v3 sale con `minSdk 24` y `maxSdk 0x7fffffff`. El 24 fijo de `v3SignerBlock` ya es el valor de `apksigner` para un solo firmante; el `minSdk` solo mueve los rangos en una rotación (v3.0 hasta 32, v3.1 desde 33) | §124 | hecho |
| 5.36 | `switch (String)` | **HECHO (§179)**: se baja a `String.equals` más un `tableswitch` del índice del brazo; la JVM con `-Xverify:all` da `1, 2, 9`, igual que javac; el dexer acepta el resultado | §179 | hecho |
| 5.37 | `var` en variables locales | **HECHO (§179)**: el descriptor se infiere del inicializador; el dex es byte a byte el de `javac --release 11` (`--release 8` no conoce `var`). Requiere inicializador | §179 | hecho |
| 5.38 | `enum` simple | **HECHO (§179)**: ACC_ENUM, `java/lang/Enum`, campos, `$VALUES`, `values()`, `valueOf(String)`, `<init>`, `<clinit>` y `Signature`; dex byte a byte contra javac 17. Frontera: constantes con argumentos y cuerpos de enum | §179 | hecho |
| 5.39 | `try-with-resources` | **HECHO (§179)**: desugaring a `try`/`finally` con `close()` en orden inverso; equivalencia funcional para uno y dos recursos. **HECHO además**: con un recurso, patrón de javac 17 con `primary`, segundo rango para `close()`, `Throwable.addSuppressed` y `athrow`, dex byte a byte. **HECHO además** (§199): N recursos con niveles anidados, filas de dentro hacia fuera, reutilización del hueco del cuerpo, cuerpo vacío sin manejador y `addSuppressed`, byte a byte contra javac 17; `d8` acepta tres recursos. Frontera: `catch`/`finally` propios y salidas abruptas | §179, §193 y §199 | hecho |
| 5.40 | anotaciones con elementos | **HECHO (§179)**: `RuntimeVisibleAnnotations` en clase, campo y método con pares `nombre=valor`, arreglos, literales y constantes de enum; contenido semántico igual al de javac 17. `@Override`, `@SuppressWarnings` y `@Deprecated` siguen descartándose | §179 | hecho |
| 5.41 | `small`/`large`/`xlarge` y `-vN` | **HECHO (§179)**: `screenLayout` en +28 (1/3/4) con versión implícita 4, `-vN` en +24; `claveDeConfig` reescrita con el orden de `ResTable_config::compare`; arsc byte a byte contra aapt2 35.0.1 | §180 | hecho |
| 5.42 | fuzzing diferencial del emisor | **HECHO (§182)**: 20 fuentes con semilla fija, comparación byte a byte contra `javac --release 8` dexado por este fork y equivalencia vía d8; diferencias aceptadas documentadas en la cabecera del test | §182 | hecho |
| 5.43 | linaje v3.1 y SourceStamp en `verify` | **HECHO (§185)**: cadena de proof-of-rotation validada nodo a nodo, hoja = certificado del firmante, rangos `rotation-min-sdk` coherentes y SourceStamp v1/v2/v3 con `pairsOf([{4, SHA-256(MANIFEST.MF)}])`. Frontera: rotación con EC no medida con `apksigner`; la de digests dispares se rechaza fail-closed §122/§123 | §185 | hecho |
| 5.44 | `uiMode`, touchscreen, teclado, navegación y valores sin base | **HECHO (§186)**: uiMode en +29 (no +36), spec `0x1400`, touchscreen +13, keyboard +16, navigation +17, sdkVersion 8 implícito; arsc de 5052 bytes byte a byte contra aapt2 35.0.1 | §186 | hecho |
| 5.45 | `i2b` e `i2s` | **HECHO (§190)**: `jcast` acepta `B`/`S` con 0x91/0x93 y la conversión ancha previa; `expA` ensancha `B`/`S`/`Z` a `int` sin escribir nada; dex byte a byte contra el fixture de javac 17 | §190 | hecho |
| 5.46 | `ConstantValue` de `static final long` | **HECHO (§190)**: atributo tag 5 con valor 6, sin `putstatic` en `<clinit>` y dex idéntico al de javac | §190 | hecho |
| 5.47 | anidada privada instanciada desde fuera | **HECHO (§193)**: constructor sintético `(LCapa$1;)V`, clase marcador con `EnclosingMethod` e `InnerClasses` `0x1008`, llamada con `aconst_null` y soporte de `const/4` en el traductor; tres clases byte a byte contra javac 17 `--release 8` | §193 | hecho |
| 5.48 | resolución de sobrecargas con boxing, ensanchamiento y arreglos | **HECHO (§193)**: `Integer.valueOf`, `ldc2_w` sobre la constante y `int[]` frente a `Object`, byte a byte contra javac 17. **HECHO además (§199)**: boxing seguido de subida a `Object` en varargs, en las tres formas de llamada y en la asignación a un arreglo de referencias; la frontera que quedaba era el empaquetado en constructores, cerrado como rechazo por nombre | §193 y §199 | hecho |
| 5.49 | ART sobre aparato real | **HECHO (§192)**: tres dex ejecutados en la Blackview MEGA 3 por WiFi con `app_process64` y `dexdump`, rc y salida idénticos a la JVM. El job de CI sigue informativo con emulador | §192 | hecho |
| 5.50 | el **genérico del local** como argumento de una llamada encadenada (`usa(m.get(0))` sobre `List<Apk>`) | **HECHO** (§262, `45ec24a`): `void dame(List<Apk> m) { usa(m.get(0)); }` salía con el borrado en silencio —`usa(Object)` sin `check-cast`, seis instrucciones `2a2b03b900100200b60014b1`— frente a las siete de `javac 17` (`2a2b03b900070200c0000db6000fb1`, con `checkcast`). `localVar.generico` (`apkc/javaemisor.go:2684`) guarda el tipo declarado con sus argumentos; lo pone `reservaConGenerico` (`:3039`) para parámetros y para locales cuyo inicializador lo delata (`genericoDeLocal`, `:3055`), y `tipoSinEmitirCompleto` (`:5801`) lo devuelve cuando la expresión **es** la local. Fail-safe: si la vuelta declarada es un tipo variable (`List.get` declara `(I)TE;`), `vueltaConTipoVariable` (`:6052`) lo detecta y `vueltaSinEmitir` (`:5952`) no estima: rechazo explícito, nunca el borrado. Citas re-ancladas sobre el árbol actual; las de `2501f76` quedan como registro histórico fechado. Oráculo `javac 17 --release 8 -g:lines,source` y el mismo dexer byte a byte para `List<Apk>` y `Map<String,Apk>`, con `max_stack`/`locals` (`go test -run 'LlamadaEncadenadaDeLocalGenerico\|LlamadaEncadenadaDeMapaGenerico' -count=1 .`); los dos controles `TestLlamadaEncadenadaDeLocalSinArgumentosSeRechaza` y `TestLlamadaEncadenadaSinTipoSigueRechazando` fijan el rechazo. Fronteras abiertas: ver 5.52 | §262 | hecho |
| 5.51 | concatenación `String` como **argumento** (`new File(dir, apk.name + ".apk")`) | **HECHO** (`f064e5f`, §263; la medición vive en `apkc/javaemisor_concat_argumento_test.go:103`): `tipoEstimado` reconoce un `joperador` de `+` como concatenación cuando un lado es cadena (`esConcatenacion`, `apkc/javaemisor.go:3825`) y devuelve `Ljava/lang/String;` (`:6411`), que es lo que resuelve `File(File,String)`; `exp` manda el nodo a `concatenar`, así que estimar y emitir coinciden y el orden de evaluación no cambia. Antes caía al rechazo genérico de `tipoEstimado` (`:6413`, «el tipo de una expresion main.joperador no se puede estimar sin emitirla»). Falsificación con `estimaConcatEnArgumento` (`:5759`) y control negativo `TestCuentaEnteraEnFileSigueRechazando`: `int + int` en esa posición no se estima como cadena y se rechaza, igual que javac (`go test -run 'ConcatComoArgumento\|ConcatStringEntero' -count=1 .`). El `§262` dejaba ApkShare parado en `MainActivity.java:179`, que es justo este `joperador`; `§263` mide su cierre y `§265`, `§268` y `§269` cierran las paradas siguientes hasta el build completo con `rc=0` (`§269`) | `f064e5f` | hecho |
| 5.52 | fronteras de la **estimación de tipo de un argumento** (genérico del local y sobrecarga sin receptor) | **ABIERTAS, no bloqueantes** (§262 y `445f7fb`): 1) el local capturado `val$m` **sin `Signature`** en el campo sintético de la anónima; 2) un local `var` como receptor, cuyo tipo declarado no existe (`TestLlamadaEncadenadaDeLocalSinArgumentosSeRechaza`); 3) el `for` de dos puntos como contexto del receptor; 4) el `try` como contexto; 5) el comodín en la vuelta genérica; 6) la sobrecarga **varargs** de igual nombre; 7) los argumentos no estimables. La regla de las siete es la misma: rechazo explícito con el mensaje de `apkc/javaemisor.go:6413` o `:6447`, nunca el borrado silencioso ni elegir la primera candidata. Citas re-ancladas sobre el árbol actual; `:6236`/`:6210` eran las de `2501f76`, hoy registro histórico fechado. Ninguna se ha medido: son preguntas abiertas, no formas aceptadas | — | frontera |
| 5.53 | constante `String` **heredada** de otra clase del classpath (`Hijo extends Base { String dame(){ return V; } }`) | **HECHO** (§275, `c56c51f`): se dobla con su `ConstantValue` tag 8 (`ldc` + `sube()`) en vez de emitir `iconst_*` con descriptor de referencia. Antes se rechazaba y entre `98dd864` y `c56c51f` producía bytecode inválido (`pc 1 (areturn): se esperaba una referencia y hay entero`). Oráculo javac 17 byte a byte y `java -Xverify:all` (`go test -run 'CadenaEstaticaHeredada' -count=1 .`); el `static final int` heredado sigue plegado y el `String` sin `ConstantValue` sigue en `getstatic`. Frontera transferida **sin verificar**: §275 afirma que la constante heredada de clase **del fuente** sigue rechazándose limpio, pero el test que lo mediría (`TestSondaHeredadaFuente`) no existe en el árbol | §275 | hecho |
| 5.54 | método de `java/lang/Object` sobre un receptor de interfaz que no lo declara (`Editable.toString`) | **HECHO** (§280, `e96df44`; cierre en §286): si el tipo estático del receptor solo hereda la declaración, javac 17 escribe `invokevirtual java/lang/Object.toString`; si la interfaz la redeclara, sigue `invokeinterface`. `declaraElMismo` (`apkc/javaemisor.go:1360`) decide y `objetoEnInterfazVirtual` (`:1337`) lo falsifica —ambas citas siguen vigentes en `2501f76`—. Control `TestElToStringSobreUnaInterfazEsElDeJavac17`. El recuento pasó de 19 de 21 en el frente A y 20 de 21 en §280 a **21 de 21 clases byte a byte en dex por clase** (§286): `classes.dex` de 16504 B, igual al oráculo javac 17, y APK verificado con apksigner v1/v2/v3. Es **medición del builder, transferida, no re-ejecutada aquí**: la crítica no localizó el APK ni confirmó el recuento, así que no se da por verificada por crítica. La divergente que quedaba (`MainActivity`, fila `line 159: 155`) se cerró en §286; el orden del pool se documenta en 5.56 | §280 y §286 | hecho |
| 5.55 | reutilización del hueco local al cerrar un `try` y rango de excepciones partido | **HECHO** (§280, `27f1340`): `intenta` abre ámbito como bloque (cuerpo en `apkc/javaemisor.go:8120`, comentario en `:8116`, `e.abreAmbito()` en `:8171` y `e.cierraPico()` en `:8343`), `trozosDelCuerpo` (`:8362`) solo corta si el salto sale del rango y `podaHuecos` (`apkc/jvmframes.go:318`, sin moverse) poda marcos; `MainActivity$6` pasa a `astore_3` y una sola fila `59 119 122`. Dex del proyecto 16504 B = javac; falsificaciones `reutilizaHuecos` (`:3120`) y `cortaRangoEnTodoGoto` (`:8353`). Citas re-ancladas sobre el árbol actual; las de `2501f76` (`:8068`/`:8119`/`:8291`/`:8310`/`:8301`, y antes `:7881`/`:7932`/`:8107`/`:8123`) quedan como registro histórico fechado | §280 | hecho |
| 5.56 | orden del pool de constantes y última fila de `LineNumberTable` (`line 159: 155`) | **HECHO con medición transferida**. §282 cerró el **orden**: el implementador `lambda$…` se encola (`apkc/lambda_fuente.go:618`, interruptor `implementadorEnElSitio` en `:678`) y se emite al cerrar la clase (`apkc/javaemisor.go:9154`), entre los puentes covariantes y los `access$NNN`; la sonda es `javaemisor_ldc_pool_largo_test.go` con oráculo javac 17 y la crítica aprobó **20 de 21** clases, con `MainActivity` divergente por una fila `line 159: 155` que no era del pool. §286 cerró esa última fila: un local con rango vivo al cerrar el bloque `then`, con `branca` leyendo `e.filaDeCierre` (`:7134`) y el bloque escribiéndola (`:8709`/`:8711`), falsificado en `javaemisor_else_goto_paridad_test.go:208` y `:251`. Resultado: **21 de 21 byte a byte en dex por clase**, de nuevo **medición del builder no re-ejecutada aquí** (la crítica no verificó el artefacto ni el recuento). Citas re-ancladas sobre el árbol actual (las de `2501f76` y de §286, registro histórico fechado; `lambda_fuente.go:618`/`:678` siguen vigentes). Frontera abierta en §286: el stub AOSP crudo para en `Consumer.andThen` y el `checkcast` sobre `AdapterView<T>` sigue sin escribirse | §282 y §286 | hecho |

| 5.57 | conversión Go/WASM de módulos AAB seleccionados a APK de preview; ejecución de procesos nativos Termux y terminal desde su ruta normal | **PARCIAL (§498, §568-§641):** aab-apk --sdk fusiona manifests/ARSC, renumera DEX y copia recursos, assets y .so de features seleccionadas; Studio permite seleccionar módulos. Glide WebP pasa en fixtures (§573). Termux enlaza servicio/bootstrap con applets Go (§589-§610); §611 llega al prompt; §612-§622 miden PTY, Bionic, TLS y jemalloc; §623 corrige MNEG; §624 carga `LD_PRELOAD`; §625 corrige el ASR de Bionic; §626 inicia la APK real en sesión Go/WASM desde Chromium; §627 elimina el helper READ falso y prueba entrada UTF-8; §628 sincroniza el winsize desde el panel y Chromium confirma 59×11; §629 actualiza `TIOCGWINSZ` en un proceso suspendido; §630 entrega `SIGWINCH` y prueba el frame/retorno ARM64; §632 añade carga dinámica al linker de proceso; §633 mide `dlopen` desde la ruta DEX/JNI con una APK fixture. §634 ejecuta el strnlen real de libc Bionic API 26/arm64 desde el guest JNI. §635 carga libc.so con dlopen y ejecuta el mismo símbolo obtenido con dlsym. §636 carga el DEX y la DSO oficial de Termux con el perfil Bionic y ejecuta su flujo JNI/PTy; §637 añade libm.so Bionic real y comprueba sqrtf(4)=2 desde DEX/JNI; §638 ejecuta el wrapper dlopen de libdl.so Bionic API 26 y comprueba que el JUMP_SLOT apunte a esa exportación antes de cargar un plugin APK por el puente Go; §639 ejecuta también el wrapper dlsym real y resuelve un símbolo del plugin; §640 prueba dlerror tras una carga fallida y dlclose con retorno 0; §641 cuenta referencias por grafo y, al último cierre, ejecuta DT_FINI_ARRAY/DT_FINI y descarga DSOs dinámicas. La prueba pasa en Go nativo y WASM/Node. Chromium pasa 279 comprobaciones con Termux y perfil API 26. | El Terminal mapea teclas comunes, actualiza el winsize y envía `SIGWINCH` a procesos ARM64 suspendidos con manejador; aún no interpreta VT/ANSI ni ofrece edición completa y `termios` está incompleto. El runtime no interrumpe código invitado activo, y procesos/grupos múltiples, scheduler general y otras señales siguen pendientes. §635 prueba dlopen/dlsym contra libc.so Bionic del perfil desde DSOs fixture; §§638-§640 ejecutan los cuatro wrappers Bionic reales desde DEX/JNI; __loader_* cubiertos usan el puente Go. §641 mide conteos por grafo, finalizadores y descarga con ELF fixtures; no mide una APK externa ni Chromium. mmap file-backed, concurrencia y otras ABI siguen pendientes. El AAB importado aún no se instala en ART; siguen pendientes asset packs, condiciones de dispositivo, firma UI, colisiones y metadata universal. Evidencia Termux: [§630](evidencia/231-termux-pty-sigwinch.md), [§629](evidencia/230-termux-live-process-winsize.md), [§628](evidencia/229-termux-pty-resize-chromium.md), [§633](evidencia/234-guest-jni-dlopen-apk.md), [§634](evidencia/235-jni-guest-bionic-system-profile.md), [§635](evidencia/236-jni-libdl-bionic-profile.md), [§636](evidencia/237-termux-jni-bionic-profile.md), [§637](evidencia/238-jni-bionic-libm-profile.md), [§638](evidencia/239-jni-real-bionic-libdl-wrapper.md), [§639](evidencia/240-jni-real-bionic-dlsym-wrapper.md), [§640](evidencia/241-jni-real-bionic-dlerror-dlclose-wrappers.md), [§641](evidencia/242-dlclose-dso-fini-unload.md). | M |
| 5.58 | ámbito global del linker ELF para `dlsym` | **HECHO EN EL SUBCONJUNTO MEDIDO (§631):** `RTLD_DEFAULT` busca los preloads antes del ejecutable; `RTLD_NEXT` continúa después del objeto preload que contiene al caller; los handles de builtins Go exponen sus símbolos. La prueba con tres definiciones coincidentes fija el orden en Go nativo y WASM/Node. | La prueba de lookup usa imágenes sintéticas; no acredita ejecución de una APK que llame a `dlsym`. La carga de objetos nuevos por `dlopen` se cierra parcialmente en §632; §641 mide la descarga al último cierre con ELF fixtures; el linker64 Android y la integración con APKs externas siguen pendientes. | §631 | hecho |
| 5.59 | carga de DSOs durante la ejecución con `dlopen` | **PARCIAL MEDIDO (§632-§641):** el runtime Go carga un DSO ARM64 `ET_DYN` ausente del grafo inicial, resuelve su `DT_NEEDED` con detección de ciclos, aplica relocaciones compatibles, ejecuta constructores y devuelve handles. `RTLD_LOCAL`, `RTLD_GLOBAL`, `RTLD_NOLOAD` y `dlerror` tienen cobertura sintética; la `.so` AndroidX PathIterator real y su `libm.so` Bionic pasan bajo Go nativo/WASM. §637 importa además `sqrtf` de `libm.so` real por `DT_NEEDED` y comprueba el resultado desde DEX/JNI. El PIE Termux `update-alternatives --help` pasa como no regresión. §633 integra el `dlopen` en una APK fixture DEX/JNI/plugin en Go nativo y WASM/Node. §635 desde JNI abre libc.so del perfil y resuelve strnlen con dlsym; la función Bionic devuelve 9 a DEX. §638 enlaza el JUMP_SLOT de dlopen a la exportación de la libdl.so Bionic API 26 y carga un plugin de APK mediante el puente __loader_dlopen→Go. §639 enlaza dlsym a la exportación Bionic real y resuelve un símbolo del plugin por __loader_dlsym→Go; §641 prueba refs del grafo, DT_FINI_ARRAY/DT_FINI, descarga al último cierre, pin de JNI y RTLD_NODELETE con ELF fixtures. | No se ejecutó una APK externa que invoque dlopen ni Chromium. §635 usa DSOs fixture y los stubs Go de dlopen/dlsym; §636-§637 cargan el DEX/DSO oficial de Termux con el perfil, y §638-§640 ejecutan las exportaciones Bionic dlopen/dlsym/dlerror/dlclose; los consumidores JNI y plugin siguen siendo fixtures y Termux no prueba dlopen. Los imports cubiertos por stubs Go conservan esos stubs; `RTLD_LAZY` reubica eager, `RTLD_DEFAULT` solo busca el grupo global y §641 mide descarga y DT_FINI con ELF fixtures; no prueba semántica completa de linker64. Faltan linker64 y namespaces Android completos, cobertura amplia de relocaciones, TLS y concurrencia. | §§632-§641 | parcial |
| 5.60 | perfil Android/Bionic en el guest JNI | **PARCIAL MEDIDO (§§634-§641):** un perfil API 26/arm64 con libc.so, libm.so y libdl.so reales se selecciona antes de cargar las DSO; prepara TLS/KAB/stack guard y atiende syscalls de inicialización. DEX→JNI importa strnlen de Bionic y luego abre libc.so del perfil con dlopen, obtiene strnlen con dlsym y ejecuta el símbolo real; también importa sqrtf desde libm.so y verifica sqrtf(4)=2. §636-§637 cargan el DEX classes14.dex y libtermux.so oficiales con libc+libm y ejecutan sus métodos JNI de PTY; §638-§641 ejecutan dlopen, dlsym, dlerror y dlclose de libdl.so Bionic desde una APK fixture. Las pruebas pasan en Go nativo y WASM/Node. | El perfil probado solo admite API 26/arm64 y las DSO libc.so/libm.so/libdl.so; las funciones internas del linker y otros imports con stub Go conservan ese binding. No se probó TermuxActivity en Chromium como parte de §§638-641 ni una APK externa que importe dlopen; el linker64 y otros imports __loader_* no se ejecutan. El perfil sigue limitado a API 26/arm64 y los imports generales siguen abiertos. §641 cierra refcounts, descarga y finalizadores en ELF fixtures; falta verificar el texto de dlerror y ampliar símbolos/API/ABI. | §§634-§641 | parcial |

### Firma: alcance ampliado (decisión del usuario, 2026-11-09)

La pestaña tiene que **aceptar un keystore de release**, no solo el de depuración. Entran también en
la cuenta el `.aab`, la firma v4 y el resto de piezas que 5.21 dejaba fuera. Las credenciales de
release ya están (§117); lo demás sigue abierto y es lo que sigue. Las mediciones nuevas van a
`docs/evidencia.md` con su comando, como siempre.

| pieza | qué haría falta | oráculo | coste |
| --- | --- | --- | --- |
| credenciales de release en la pestaña | **HECHO (§117)**: `apkc keystore` lista alias/sujeto/huella; la página pide contraseña, elige alias y enseña el certificado | `apksigner verify --print-certs` sobre un keystore de release generado con `keytool` | bajo |
| `.aab` | firmarlo como JAR (v1) con el firmante de Go, sin `jarsigner`; **construirlo** exige `bundletool` y un `resources.pb`/manifiesto protobuf que no están medidos | `jarsigner -verify`, `unzip -l` | medio (firmar) / alto (construir) |
| v4 | escribir el `.idsig` al lado del apk: árbol de Merkle con el tamaño de bloque y la sal de `apksigner`, más el `V4Signature` | `apksigner verify --v4-signature-file` | medio |
| v3.1 y rotación | `proof-of-rotation` en el firmante, varios firmantes y rangos por `minSdk` | `apksigner verify` con una rotación de dos claves | alto |
| claves EC | firmar con ECDSA P-256/P-384 además de RSA; hoy `rsaKey` rechaza cualquier otra | `apksigner verify` | medio |
| formatos | JKS y PKCS#12 ya se leen; JCEKS/BKS se convierten con `keytool` y se rechazan por nombre | — | nulo |

Decisiones tomadas (2026-11-09):

1. **Contraseña**: se pide en cada firma; no se guarda.
2. **Alias**: se listan con `apkc keystore`; si hay más de uno, la página exige elegirlo.
3. **Keystore en OPFS**: se conserva con botón «olvidar» y aviso de que limpiar los datos lo borra.
4. **Confirmación de identidad**: se enseña sujeto, huella SHA-256 y validez antes de firmar.
5. **`.aab`**: primero firmar (5.29) y después construir el bundle en Go (5.33, §128).
6. **`.aab` con firma previa**: se vuelve a firmar, como `sign` con los apk.
7. **Upload key vs app signing key**: se aceptan las dos; la página dice cuál es cuál y no
   restringe, para que funcione en todos los casos.
8. **v4**: se implementa con selector, por defecto activado.
9. **v3.1/rotación**: se implementa en Go, sin depender de `apksigner`; el proyecto tiene que ser
   standalone.
10. **`minSdk` del proyecto en v3**: se sigue el `minSdkVersion` del manifiesto, después de medir qué
    escribe `apksigner`.
11. **EC**: se añade ECDSA P-256/P-384 además de RSA.
12. **`minSdk` menor que 18**: se implementa el v1 con SHA-1.
13. **Oráculo del gate**: keystore de usar y tirar generado con `keytool` dentro de la prueba; nunca
    se versiona una clave real.
14. **Promesa**: producción completa, sin debug, y 100% independiente en la pestaña, sea Play o no.

También entran, por indicación del usuario: las dos piezas que 5.8 deja (la cuenta ancha de flotante
de tres registros y el `ConstantValue` de un `static final long`), las fronteras de 5.9 (`continue`
que sale de `try`/`finally`, dos `finally` anidados y `catch (A | B e)`), la caída al siguiente brazo
de 5.12, la comprobación en ART y las formas que 5.13 deja (`instanceof T[]` y la negada), y ampliar
los recursos (más densidades/orientaciones, `format="enum"`/`"flags"` y atributos de
`<permission>`). La instalación en el teléfono va al final, con `virtual_screen` para no interrumpir
la pantalla principal.

### Dependencias y orden

- **Primer bloque (semana de cosas pequeñas, desbloquea escribir Java normal):** 5.1, 5.2, 5.3, 5.4, 5.13,
  5.20. No dependen de nada nuevo y cada uno se cierra con su sonda.
- **Segundo bloque (dos huecos antes de lo que los usa):** 5.8 **antes** de 5.9/5.10/5.11, porque los
  locales de dos huecos cambian la numeración de la frame (§57) y cualquier bucle que acumule un `long` la
  necesita.
- **Tercer bloque (control de flujo):** 5.10 (bucles) y 5.12 (`switch`) juntos —los dos son *ramas* y
  comparten el mecanismo de fusión y el `goto/16`—, después 5.9 (`try/catch`), que además toca el
  `code_item`.
- **Cuarto bloque (datos):** 5.11 (arreglos), **hecho sin 5.8** (§66): los tipos `[` entraron con el
  subconjunto que el fuente escribe (`int[]`, `String[]`) y la frame los nombra con su descriptor.
- **Quinto bloque (miembros y tipos):** 5.5, 5.6, 5.7, 5.14, 5.15.
- **Sexto bloque (recursos que hacen que la app parezca una app):** 5.16, 5.17, 5.18, 5.19.
- **Séptimo (opcional, el más caro):** 5.21, 5.22.
- **5.23 y 5.24 tocaron antes**: eran de la familia «el fuente real lo necesita» (`System.out` y el
  `.class` verificable), no de control de flujo; 5.25 es el preludio obligado de 5.10. Las dos están
  cerradas (§62 y §65).
- **Lo primero de todo fue el ejecutor** (§61): antes de tocar un ítem, `banco/banco.sh` corre el fuente
  por los cuatro caminos. En una tarde destapó cinco cosas que ningún oráculo de bytes veía (5.23 a
  5.27 y el `invokestatic` sin argumentos).
- **Lo que seguía aquí ya no sigue** (actualizado el 2026-11-21): la firma de release, el `.aab`,
  la v4, la rotación v3.1, las claves EC, la v1 SHA-1 y el `minSdk` están en las filas 5.21 y
  5.28-5.35 (§104, §117-§128); las dos piezas de 5.8, las fronteras de 5.9, la caída de 5.12 y
  las formas de 5.13 están en §80-§94, §129, §131-§134 y §139; más densidades, `enum`/`flags` y
  atributos de `<permission>` en §135, §137 y §138; la instalación en el teléfono en §55 y §136.
  Lo único abierto son las fronteras que el inventario de la Fase 5 sigue marcando y, fuera del
  subconjunto, la Fase 6 (publicación), cerrada en §155.

### Hitos con prueba en el teléfono

- **M1** (fin del primer bloque): el contador reescrito con `+=` y `++`, un literal `char`, un
  `MainActivity.class` y un método de seis argumentos; instalado, arrancado y con la traza de una excepción
  en la línea exacta. Todavía **sin bucles**: es el hito que deja el Java de todos los días salvo el control
  de flujo.
- **M2** (con 5.8): la misma app acumulando en `long` y mostrando un `double` formateado, con la traza de
  una excepción en la línea exacta (sonda del §60 ampliada).
- **M3** (con 5.10/5.12/5.11): **una lista de verdad**: arreglo de cadenas, bucle que lo recorre, `switch`
  por posición y `try/catch` alrededor; instalada, con dos `input tap` y el `content-desc` comprobado.
- **M4** (con 5.16/5.17): la app con icono en `res/drawable` y textos en `values-es`, instalada y con
  `aapt2 dump badging`/`resources` aprobando el apk que salió del navegador.

### Fuera de esta fase, con el motivo escrito

- **Kotlin** (el `apk` de kotlin que ve el gate sale del camino con JVM; en Go no hay frontend).
- **`multianewarray`, `synchronized`/`monitorenter`/`monitorexit`, `assert`, y reflexión** — ninguna sonda;
  siguen rechazados por nombre.
- **Más de 65 536 métodos (varios `classes.dex`)**: el reparto de **buckets de dependencias** está
  **hecho y medido en §223**: 700 clases y 70 000 métodos caben en 2 dex de dependencias (`classes2.dex` y
  `classes3.dex`), que junto al `classes.dex` de la app dan **tres dex en el apk**, y ninguno supera
  65 536 `method_id` (firma v1/v2/v3 y `zipalign ok`). El **dex de la app** también se reparte desde
  `e05213b`, medido en §228: una app de 70 000 métodos sale en `classes.dex` + `classes2.dex`, las apps
  pequeñas conservan su dex byte a byte y ningún dex pasa de 65 536 `method_id`. El **`.aab`
  multi-dex** también está cerrado: `0237e23` ensambla el bundle con `dexEntries`, la misma lista de dex
  que el APK, y `sh banco/aab-multidex/aab-multidex.sh --dependencias` lo deriva con `bundletool` en los
  modos `default` y `universal` con `classes.dex`…`classes4.dex`, firma v1/v2/v3 y `zipalign ok` (§229).
- **`.aab` con `split` por densidad/idioma**: sigue siendo fase propia y abierta, no ítem de ésta.
- **Interoperabilidad con Gradle**: no está en la ambición.
- **`d8` como referencia para lo optimizado**: no imitaremos las reescrituras de `d8` (fusiones de cadena,
  dead code). El oráculo manda sobre las *palabras y las estructuras*, no sobre el cuerpo optimizado, que ya
  está aceptado como diferencia en el 2G.4 y medido en el §53.

### Mata la fase (o la parte que toque)

- **5.10**: si la medición del punto de fusión sale que hace falta un **análisis de viveza completo** (un
  segundo asignador de registros con fusión por `StackMapTable`) para que un bucle verifique en ART, 5.10 deja
  de ser un ítem y es una fase aparte: se escribe el coste medido y se decide antes de seguir.
- **5.9/5.11**: si un caso razonable de `try`/arreglo exige estructuras que el formato define con
  variantes no observables en nuestras sondas (p. ej. `on-demand` de la tabla de handlers por versión de
  `dex`), se queda como diferencia escrita y el portero lo rechaza por nombre, como hasta ahora.
- **5.17**: si una segunda configuración con `spec_map` no sale byte a byte igual que `aapt2` en dos
  sondas distintas, se para y se escribe: los recursos con calificadores son mantenimiento eterno (§
  «Riesgos transversales»).

---

## Fase 6 — publicar el sitio en Surge (hecha el 2026-11-21)

**Criterio**: el sitio tiene que estar accesible en un host y compilar en un navegador que no es
la máquina que lo construyó; un zip en un artifacts no cuenta (regla 10 de `AGENTS.md`).

- **6.1 COOP/COEP sin servidor**: Surge no fija cabeceras, así que `studio/sw.js` las añade a
  todas las respuestas del mismo origen y `index.html` recarga una vez si no hay
  `crossOriginIsolated`. Sin terceros y sin una petición fuera del origen. Medido en §153.
- **6.2 Directorio para subir**: `tools/entorno.sh sitio` deja `sitio/` con solo el runtime,
  `apkc.wasm`, `wasm_exec.js`, `sw.js` versionado, `CNAME` y `404.html`; el zip es el respaldo.
  Medido en §155.
- **6.3 Publicar**: desde `sitio/`, `surge . publish` (esta CLI no acepta `surge .` solo). El
  dominio es `https://apkc-studio.surge.sh/` y el Release no se usa: publicación manual por
  decisión del usuario.
- **6.4 Verificar**: sobre el host real, `prueba-sitio.js` con `SITIO_URL` dio 9/9: recarga
  única, SW controlador, jar por selector de fichero, compilación y firma en la pestaña,
  `apksigner` v1/v2/v3 y cero peticiones fuera del origen (§155). `surge ... debug status`
  dice `live` y el hash del wasm servido coincide con el local.
- **6.5 Cierre**: la fila de estado solo se marcó «hecha» con esas cuatro pruebas en verde; el
  plan de producto sigue sin job de CI que publique (el usuario eligió publicación manual).

**Mata la fase**: si el SW no consiguiera `crossOriginIsolated` en el host (otro navegador o un
cambio de Surge), la alternativa escrita es un dominio propio detrás de un CDN que añada
COOP/COEP en el borde; la página no cambia, solo deja de necesitar la recarga.

## Riesgos transversales

- **Memoria**: los demos reales pesan 142 MB (assets) y 60 jars de dependencias. El plan solo
  promete el proyecto mínimo del `studio/`; decir más sin medirlo sería mentir.
- **Licencias**: la ruta de un runtime de terceros está cerrada por decisión, así que no hay nada
  que licenciar. Lo que queda: `d8` y `aapt2` son Apache-2.0 del árbol de Android y un derivado en Go
  mantiene la atribución; `android.jar` es de la SDK, cuya licencia no permite redistribuirlo como si
  fuera propio — hay que medir qué se lleva la pestaña y cómo.
- **Mantenimiento eterno**: la Fase 3 es format reverse-engineered. Cada versión nueva del formato
  puede romper lo que escribamos, y no hay upstream que nos avise.
- **Falsa verdes**: la lección del `studio/` (seis fallos que su test de node veía correctos) se
  aplica igual aquí: ninguna fase se cierra sin oráculo externo y, cuando cabe, sin dispositivo.

## Decisiones registradas

- **Sin conexión y sin runtimes de terceros** (decisión del usuario, 2026-10-27, que cierra las
  fases 1 y 2 tal como estaban escritas: prestar una JVM de terceros para correr `javac` y `d8`
  dentro). La compilación tiene que ocurrir entera en el navegador. Lo que eso implica escrito: `javac` y `d8` no se prestan, **se emiten en Go**; y la
  sentencia anterior de este plan ("escribir un dexer en Go es otro proyecto de otra escala") queda
  matizada por una medición — el objetivo del `studio/` son 217 objetos (§13) — pero no refutada para
  el caso general, que sigue sin estar en el plan.
- La página de fricción **vive dentro de este repo** (`studio/`), no en `~/Develop/Web`: todo lo
  relacionado con web va aquí, por indicación del usuario de 2026-10-26.
- El orden 1 -> 2 -> 3 es por riesgo, no por dependencia técnica: la Fase 2 puede matar la ambición en
  dos días, y la Fase 3 cuesta semanas.
- `apkc` no se modifican sus mensajes ni sus comandos desde aquí: se pide, se aprueba, y se commitea
  en `../apkc` con su propio gate.

## Deuda abierta tras esta ronda

No se marca como hecha: va con su medición y su comando en `docs/evidencia.md` §194. Los dos puntos
Java —varargs en resolución de sobrecargas y `try-with-resources` con varios recursos sin
`addSuppressed`— se cerraron con su medición en §199 y ya no están abiertos. También se cerraron el diagnóstico y la paleta con prueba versionada (§197) y la verificación del host
publicado, que pasó a 10/10 por HTTP/2 (§196 y §198), aunque la causa del truncamiento sigue siendo
del entorno. Siguen abiertos: jobs `art` y `safari` informativos en CI; el hash de `wasm_exec.js` sin
fijar (el nombre de la política de Trusted Types se fijó en `d5efe3d`: la CSP del sitio la nombra y
`sitio.sh` falla si falta, documentado en §237); un advisory del detector (contraste calculado;
§197, 0 warnings); las Actions por tag de los workflows, pendientes de red
(`.github/workflows/ENDURECER.md`). Cerrada después, la UI del hot swap del intérprete (§249, `9a61a23`),
con sus condiciones de nuclearidad, JSON y pools cerradas en `028bd0e`. Cerrados después: los puntos de unión y `"" + x`
(`eb680b3`/`2940e86`, §240), y el SourceStamp truncado, `verify` con `ReadAll` y los `ruta+".tmp"`
restantes (`a9043db`, sin `§` propio). La firma con linaje y SourceStamp de §181/§185 está cerrada.

# Paridad funcional APKC Emulator Web → GTK Linux

Rama de revisión independiente `review/linux-native-parity-20270102`.
No se mezclan cambios con main, Pages, Surge ni ramas activas.
Referencia de comparación: web `1cc3344fd46bcdc3f5aa994e4f2433fe0f3a52be`,
Studio `16fc3031c376faacc3e8be26d897d4c8c20afa` (ancestros de la revisión).
El núcleo continúa único en el submódulo Emulador; Linux solo consume su contrato y
usa GTK/Cairo/Pango para la composición nativa. El navegador se usa solamente como
oráculo externo, no en la aplicación Linux.

**No se declara paridad completa mientras quede una fila sin verificar.** Las
capacidades de compilador/editor de APKC Studio no se confunden con el emulador.
USB, Bluetooth físico, Wi-Fi físico, WISP, ADB completo y ART universal se mantienen
fuera del alcance acordado originalmente.

| Capacidad del emulador web | Estado GTK | Fuente de evidencia |
|---|---|---|
| Importar APK, instalar, abrir, inventario, iconos reales/fallback | PASS | Gate vertical anterior y XDND actual |
| Arrastrar APK, reinstalación, inválida no destruye sesión | PASS | `drop_ui_gate.py`, dos APK reales, gesto X11 |
| Ejecutar, cerrar y reabrir, registro persistente | PASS | Gate vertical y XDND |
| DEX / recursos / PackageManager | Mismo núcleo | Pin recursivo; no implica todas las apps |
| EditText, búsqueda, botones, ListView, diálogo custom | PASS demostrado para ApkShare | Gate vertical anterior; repetir tras cambios |
| Capturas de textos, último valor incluso vacío; filas sin ID | PASS parcial | Normalización de capturas y prueba texto vacío |
| CheckBox, RadioButton, Switch, ToggleButton | PASS funcional | Fixture de paridad UI firmada y X11 |
| Opciones de menú, ítems reales, Toast | PASS | Fixture menú, respuesta DEX y captura GTK |
| Canvas onDraw (color, línea, rectángulo, círculo, texto) | PASS para cinco ops | Fixture DEX real y traza Cairo/Pango |
| Diálogo editable, cursor y acción de aceptación | PASS para fixture | Escribir Dialog123 mediante teclado y callback real |
| Scroll vertical y clic en botón fuera de primera pantalla | PASS para fixture | Rueda X11 y botón inferior ejecutado |
| Recrear actividad | PASS | DEX real: guarda Bundle=1, onCreate restaura, siguiente pulsación=2 |
| Gestos táctiles/arrastre interno del guest | PASS | X11 real entrega ACTION_UP al listener DEX |
| Consentimiento, exportación y revocación de oferta | PASS previo | Gate vertical anterior, debe conservarse |
| Canal de actualización binaria, consentimiento y compatibilidad GNOME Arch x86_64 | PASS Arch CI en ee37 | ELF precompilado, PATH sin Git/Go, launcher GTK; ee37→be775 detectó/canceló; GitHub 403 límite anónimo impidió aceptar |
| Permisos declarados, persistencia por identidad, solicitudes | PASS panel manual y helper explícito | GTK, manifiesto, denegar/conceder/revocar; Little File Explorer real Grant → helper → Download y leeme.txt, sin persistir permiso helper |
| Importar y convertir AAB/perfil módulos | PASS base y multi-módulo local | XDND y selector de perfil; Go aab-plan/aab-apk |
| Hot swap DEX explícito y recursos | PASS | Selector GTK real, firma, DEX y recurso cambian; registro inalterado |
| Diagnósticos, consola, diagnóstico de nativos, registro | PASS consola y registro | Canales del mismo modelo, error inicial visible |
| Controles de reloj/pausa, reinicio, última APK, exportación | PASS | Device fixture, persistencia y exportación byte a byte |
| Idioma y características virtuales | PASS | es-MX y hasSystemFeature(watch) en guest DEX |
| Perfil Android y terminal PTY | PASS parcial equivalente al Web | Termux oficial ARM64 con libc Bionic API26, comando vía teclado GTK/VTE y resize real; error onGlobalLayout inicial permanece |
| Framebuffer configurable/pantalla completa | PASS escala 411×823 y modo teléfono fullscreen X11/Openbox | Escala presentación, no métricas del guest; F11/Esc restaura la ventana y sesión |
| Navegación y gestos/superficies avanzadas, listas complejas | NOT TESTED | Se necesitan apps de referencia y casos adversariales |
| Selector Android de aplicaciones (ResolverActivity) | NO IMPLEMENTADO en el núcleo | Puente de archivo no es ResolverActivity |
| Fid. visual exacta, estilos/mediciones, decor del sistema | NOT TESTED de forma general | GTK nativo aproximado, no igualdad de píxeles |
| USB/BT/Wi-Fi físicos, WISP, ADB completo, ART universal | Fuera de alcance | Instrucción original |

## Gate nuevo

```sh
# Desde la revisión con submódulos actualizados:
sh tools/materializar-emulador.sh "$PWD"
CGO_ENABLED=0 go test -C tools/desktop-native .
CGO_ENABLED=0 go build -C apkc -o /ruta/privada/apkc .
CGO_ENABLED=0 go build -C tools/desktop-native -o /ruta/privada/apkc-gtk .
# Copiar fixtures/parity-ui a ruta privada, crear un keystore fixture temporal y construirlo
# con el mismo comando documentado en REVIEW.md (no publicar el APK ni la clave).
xvfb-run -a -s '-screen 0 1100x950x24' python3 tools/desktop-native/parity_ui_gate.py \
  --gtk /ruta/privada/apkc-gtk --core /ruta/privada/apkc \
  --fixture /ruta/privada/parity-ui/build/app.apk \
  --icon studio/apkc-emulador/assets/android-default-app-icon-api34.png --out /ruta/privada/evidencia
```

Prueba local con ventana GTK real, fixture firmada, interacción X11 y modelo Go:
`PASS real GTK: draw operations, dynamic empty, marked widgets, options menu, Toast, dialog input, scroll and bottom action`.
Se encontró un rechazo real al pulsar el menú: el filtro de la sesión Linux
omitía `--menu-item`. Se corrigió en el único núcleo con lista cerrada de eventos
sin acceso a rutas host; las órdenes peligrosas siguen rechazadas. La prueba
unitaria y el gate visual son ambos necesarios. No se suben APK privadas.

CI usa solo fixtures sintéticas, no la APK del propietario.

## APK de regresión y límites compartidos

La APK de ApkShare del propietario volvió a pasar instalación, búsqueda, diálogo, cierre y exportación SHA-256 idéntica (archivo y huella exclusivamente privados).
F-Droid muestra la portada del modelo pero el núcleo informado no inicializa notificationManager; NewPipe falla en su inicializador Java; Libre Memory Game llega a GodotActivity y se corta en ArrayList.addAll, sin ejecutar las DSO del juego. Estas fronteras no son funciones falsas del frontend.
El importador ahora conserva el diagnóstico del loader; una tabla de recursos estructuralmente válida sin paquetes (admitida por aapt2) no debe confundirse con ZIP corrupto. La APK de prueba del propietario pasa metadata y onCreate con 14 nodos sin error; no se incluye en Git.

El control de texto wrap_content usa métricas Pango y conserva el centro de la caja; las filas custom del modelo con identidad y oyente son controles GTK pulsables, incluidos sus iconos reales. El diálogo programático reutiliza la misma proyección y RelativeLayout del núcleo, también para Web.

## Seguimiento de las apps del propietario
- El contador centrado se validó con fixture equivalente a Studio: 13 pulsaciones DEX y centro real de la tinta x=179 en una pantalla de 360; el cambio al framebuffer 411×823 conserva la misma sesión (14ª pulsación).
- Comparación con el consumidor Canvas de Studio sobre el mismo modelo: recuperada la cuadrícula real de píxeles cuando no coincide con las medidas dp (F-Droid); el color dominante del icono es sólo fondo de la vista preliminar (Godot).
- NewPipe muestra las barras de una vista aproximada no interactiva únicamente si el núcleo publica un error y contenedores sin datos. No son filas de vídeo ni reproducción. El error inicial se conserva en la consola. No se afirma ejecutar NewPipe ni Godot.
- El inventario de APK se desplaza de verdad cuando crece: los controles del anfitrión siguen accesibles.
- El inspector nativo filtra el registro por nivel, incluye capturas y pulsaciones, lista controles publicados y permite enviar una pulsación validada; la prueba del contador realizó la 15ª interacción real desde este panel. El botón de avance usa el mismo reloj lógico Go.

- Gestión del inventario: selector GTK, cancelación y eliminación explícita de copias instaladas, con comprobación de identidad. Los APK originales permanecen intactos; prueba local y gate CI añadido.
- Conversión AAB real multi-módulo: fixture público bundletool 1.18.3, módulos java e initialInstall seleccionados, salida idéntica al pipeline web (SHA-256 4ac3149eadf9650c004eda51f554efd0e8c59453e2b019603a9deda6764b9051). La conversión no demuestra ejecución de todos sus módulos.

- Modo teléfono: ventana GTK a pantalla completa, proporción preservada (492×876 en 1100×950), sidebar oculto, barra de salida, y regreso a la ventana 800×710 sin reiniciar el guest (tres pulsaciones DEX reales). Gate con Openbox EWMH en X11, no calificación GNOME/Wayland. WM_CLASS estable `apkc-emulator`, `apkc-gtk`; icono de tema registrado.
- El cliente de actualización conserva la oferta validada en memoria hasta seis horas y revalida HEAD, tag y assets al aceptar. Pruebas HTTP sintéticas con TLS verifican 8+3 llamadas, checksums, rechazo de alteraciones, caducidad, y reintento tras HTTP 403/429. El recorrido completo entre dos releases oficiales sigue pendiente de repetir tras el límite de GitHub; no se declara PASS real de instalación.

- Controles anidados: se reprodujo que GTK anterior enviaba el clic del hijo al padre. La corrección separa las zonas con oyente propio, manteniendo el área del padre. Gate DEX real: hijo → Parent: 0; Child: 1; padre → Parent: 1; Child: 1; hijo → Parent: 1; Child: 2. ApkShare del propietario volvió a pasar el gate de registro, búsqueda, diálogo y exportación idéntica sin subir el APK.
- XDND: gate espera fuente GTK visible, evento drag-end y dos eventos de importación diferenciados incluso para el mismo APK; cierran ventana exacta con foco verificado.
- Smoke Wayland añadido a CI Arch: Weston headless/pixman real y GDK_BACKEND=wayland, exige que el cliente envíe xdg_toplevel app-id y adjunte un buffer. El intento local se bloqueó por la política de sockets AF_UNIX del entorno, no por un diagnóstico de la aplicación. No equivale a calificación física GNOME ni prueba de entrada Wayland.

- Comparación adicional real del mismo Go compilado a WASM, ejecutado por el Worker de Studio en un navegador local de prueba con OPFS (no es el frontend Linux): F-Droid, NewPipe, Libre Memory Game y GBA2APK, cada ejecución terminó código 0 y su JSON canónico fue idéntico al Go nativo. Esto no elimina errores del guest. No se publicó ninguna APK privada.
- Tras salir de fullscreen, el viewport puede desplazarse aunque no cambie de tamaño. La traza registra la asignación de la ventana y el gate exige recuperar posición/controles originales antes del tercer clic; no se reduce ninguna aserción DEX.
- Texto fijo: el GtkLabel ya no puede crecer y superponerse a vistas contiguas. Se limita a las líneas que caben en la caja, usando Pango, elipsis y tooltip del texto completo si desborda, con la misma familia Roboto/Noto Sans/sans que Studio. GBA2APK real ya no superpone el texto inicial con el estado de la ROM; el modelo y los listeners son intactos.

- Entrada anidada: una capa GTK persistente de GtkEntry por encima de controles reconstruidos conserva foco, cursor y selección sin robar clics al padre; fixture real verifica dos EditText, Unicode, borrado, reinserción y dos callbacks independientes. No se afirma calificar composición IME completa.
- Las barras de diagnóstico de contenedores no resueltos siguen la decoración genérica medida en Studio, sin añadir vistas, datos ni oyentes. NewPipe conserva el mismo error. Comparación de viewport 360×640: 99.35% píxeles idénticos frente al renderer web real.

- Método exacto de Studio: inventario y búsqueda de firmas DEX del paquete activo mediante el lector Go existente, consentimiento de DEX propio, cambio solo del cuerpo en la sesión y deshacer exacto. Gate GTK real Original→Updated→Original sin modificar el registro ni reiniciar. Canal local acotado 2 MiB DEX bruto, sin lectura de rutas ni volcado del DEX a traza.

- Los permisos virtuales declarados admiten selección individual, Cancelar, Aplicar, Conceder todos y Denegar todos, con consentimiento por APK/huella y reinicio del guest; no conceden permisos del host. Gate GTK comprueba decisiones y persistencia reales.
- Los gates Unicode fijan una tecla física eacute en un Xvfb desechable con -noreset; la CI anterior reiniciaba el mapa entre llamadas a xmodmap antes de abrir la aplicación. Se conserva la aserción de la asignación y la entrada real al guest.

- CI de 2cfb2eb aprobó todas las puertas de GTK, núcleo y compilación WASM, incluido fullscreen y teclado Unicode, y generó el paquete. No se publicó porque el gate adicional PATH de Ubuntu terminó sin diagnóstico. Esta revisión califica PATH y el generador systemd real dentro del entorno Arch objetivo, con migración del archivo gestionado antiguo 90 al nombre posterior 99-zz (sin sustituir configuraciones ajenas y respetando overrides posteriores). Las pruebas locales del instalador con ELF real aprobaron diez criterios. Wayland y publicación continúan condicionadas al resultado CI.

- La revisión e589542b pasó todas las puertas GTK/Core/WASM y la prueba real X11/Wayland en Arch: xdg_toplevel publicó app-id apkc-emulator y adjuntó un buffer de superficie. No se publicó porque el Arch mínimo carecía de cmp. Instalación/desinstalación y comparaciones de propiedad ahora usan SHA-256 de coreutils; diez pruebas locales con ELF auténtico y cmp bloqueado pasan sin sudo. Se conserva la puerta PATH de Arch como requisito, no se omite. El smoke Wayland no certifica GNOME Shell en hardware físico.

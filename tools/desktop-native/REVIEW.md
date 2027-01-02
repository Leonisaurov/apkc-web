# Revisión adversarial del port GTK — 2027-01-02 UTC

Rama aislada: `review/linux-native-composition-20270102`. Origen comprobado:
web `a777afb4cefcf17baf0b3dee8cc91ae61a52a982`, Studio
`5adb809d09cab2933e9ba4ff5236279e119fbb3a`, emulador
`612d46c2f4da43f410dd62ce0c809e9e3009b99b`.
Pins de esta revisión: Studio `360076efc757a5254840eaed59f7a02b8e99f08b`,
emulador `26b76a75da98b9893cdd3d04f644d12ab68f8fda`.
No se toca la publicación del sitio ni ramas activas. Ninguna APK del propietario,
clave, digest propietario, modelo privado o captura del propietario se versiona.

## Resultado y fronteras

| Criterio | Estado | Evidencia propia |
|---|---|---|
| Composición dentro del viewport | PASS | GTK real: caja asignada al viewport (358,14,360,640), modal custom (388,294,300,80), dimming exactamente (358,14,360,640), coordenadas locales a la ventana. Modelo custom 300×80. |
| Falsación del anterior | PASS | El port anterior abre otra ventana de 324×138 en (388,406) de la pantalla X11; el viewport de pantalla empieza en (508,134). Invade el host 120 px y presenta «Cancelar» inexistente. El candidato no crea esa ventana. |
| Orden Z, toque fuera, sin click-through | PASS | Click real sobre una fila debajo de modal: sólo se envía `dialogo/afuera-N`, vuelve a la misma búsqueda; fixture no cancelable conserva modal ante click de fondo y Escape. |
| Atrás distinto de fuera | PASS | Token `dialogo/atras-N` generado/validado por Go según cancelable; fixture cancelable sin cierre por fuera no cierra con toque y sí con Escape. Test de generación obsoleta y callbacks DEX. Atrás de actividades sin diálogo no implementado aquí. |
| Controles, iconos, búsqueda, dos APK de mismo label | PASS | Dos fichas, dos paquetes y bytes distintos; reinstalación no duplica; búsqueda sin coincidencia y con ambas; toque elige paquetes distintos; icono real del fixture y fallback de la APK sin icono que la tabla resuelva. |
| Comparación con Studio | PASS parcial | Mismo APK y registro, modelo 360×640/160 dpi; renderer `studio/vista-previa.js` fijado (frontend web previo usado sólo como oráculo), canvas 360×640/dpr 1, caja relativa (30,280,300,80) y control (274,300,40,40) iguales. No es el sitio publicado ni Android físico; no se afirma igualdad de píxeles. |
| Consentimiento/guardar y revocar | PASS | Oferta real del guest; host cancela y no escribe APK; prueba de capacidad retirada rechaza lectura; guardar selecciona ruta con GTK y compara bytes de salida con APK original. No es ResolverActivity. |
| FileProvider y protección de ruta | PASS acotado | Tests del núcleo de raíces propias, capacidad y enlaces; DEX del fixture intenta abrir /proc/self/status y captura IOException. El host no hereda entorno al guest y limita lectura de APK al registro mediante OpenRoot. No se certifica sandbox OS frente a una explotación del intérprete. |
| Cierre y reinicio | PASS | Cierre de actividad y ventana con Ctrl+Q, Wait del proceso hijo, segundo arranque conserva únicamente los dos instalados. Pdeathsig adicional comprobado: al matar el host, el proceso hijo ya no estaba en /proc. |
| Tamaño y densidad | PASS parcial | Se redimensionó la ventana host; viewport y clipping siguen acotados. Test de geometría para tres tamaños lógicos. El núcleo de este perfil publica 360×640, 160 dpi; no ofrece cambio de resolución o densidad guest en la sesión. `--recrear` recrea ciclo de actividad, no prueba rotación física ni geometría de landscape. |
| Red y dependencias | PASS parcial | Dos ELF Go, proceso hijo `apkc preview --sesion`, descriptores y mapas observados; socket de X11 del host, tuberías privadas, no navegador/renderer web en ejecución GTK. strace bloqueado por ptrace; no se afirma auditoría exhaustiva de syscalls/red. |
| Selector Android del sistema (ResolverActivity) | NO IMPLEMENTADO | Se conserva Intent.createChooser → oferta real del puente; no se simulan destinatarios. Selección de ruta y consentimiento son UI host. |
| Importador por selector GTK | PASS fixture | Selección real del APK sintético en el selector GTK, pulsación Instalar y registro del package real. Las primeras automatizaciones teclearon mal la ruta; se verificó seleccionando el archivo en la lista. La APK del propietario se importó mediante `--import`. |
| Fidelidad general Android | NOT TESTED | Gravedad centrada y dim de 32% siguen la política del renderer Studio porque el núcleo no publica Window.LayoutParams, dimAmount ni decor exactos. Controles nativos/tema aproximados; listas complejas, clipping individual, campos de diálogo, rotación, ART, Wayland físico y arm64 no calificados. |
| CI | NOT TESTED al preparar este reporte | Workflow restringido a esta rama; usa únicamente fixture sintético. El estado del run debe consultarse, no inferirse del YAML. |

## Falsación adicional del reloj

El primer gate desde el clon nuevo descubrió un fallo intermitente: Search
no llegó al guest porque `--avanzar 50` reemplazaba todos los widgets incluso
cuando el árbol de vistas no cambiaba. Se compara ahora exclusivamente el
estado visual (raíz, diálogo, viewport y oferta); los pulsos lógicos siguen
llegando al núcleo y a la traza, pero no destruyen el botón entre press/release.
Prueba unitaria `TestRelojNoInvalidaControlesSinCambioVisual`.

## Reproducción

Linux Go 1.24.0, GTK 3 y X11. El launcher predeterminado sigue siendo nativo.
`--trace` crea un JSONL nuevo privado (O_EXCL, 0600): captura argv, respuesta
real del núcleo, composición y asignación GTK, y retirada de capacidad. No
usar en una ruta compartida ni publicar trazas de APK privadas.

```sh
git clone --branch review/linux-native-composition-20270102 --recurse-submodules \
  https://github.com/Leonisaurov/apkc-web.git apkc-linux-review
cd apkc-linux-review
sh tools/desktop-linux.sh --import /ruta/privada/ApkShare.apk
# Cerrar proceso host: Ctrl+Q; Escape cancela sólo diálogo guest cancelable.
```

Para construir fixture firmado propio y calificar las puertas sin APK privada:

```sh
ROOT="$PWD"
WORK=$(mktemp -d)
export CGO_ENABLED=0 APKC_ANDROID_JAR=/ruta/android-34/android.jar
sh tools/materializar-emulador.sh "$ROOT"
go test -C apkc -run 'Test(Dialogo(Fuera|Atras)|PuenteCompartir|ExternalFilesDirRespeta|LeeSourceDirPropio)' -v .
go test -C tools/desktop-native -v .
go vet -C tools/desktop-native .
go build -C apkc -o "$WORK/apkc" .
go build -C tools/desktop-native -o "$WORK/apkc-gtk" .
cp -r tools/desktop-native/fixtures/dialogs "$WORK/fixture"
keytool -genkeypair -keyalg RSA -keysize 2048 -validity 30 -alias androiddebugkey \
  -storetype PKCS12 -keystore "$WORK/fixture.p12" -storepass android \
  -keypass android -dname 'CN=Temporary Fixture'
(cd "$WORK/fixture" && "$WORK/apkc" build --linker go --compiler go --signer go \
  --android-jar "$APKC_ANDROID_JAR" --sdk-version 34 --keystore "$WORK/fixture.p12" \
  --keyalias androiddebugkey --storepass android)
xvfb-run -a -s '-screen 0 1100x950x24' python3 tools/desktop-native/native_ui_gate.py \
  --gtk "$WORK/apkc-gtk" --core "$WORK/apkc" --fixture "$WORK/fixture/build/app.apk" \
  --icon studio/apkc-emulador/assets/android-default-app-icon-api34.png --out "$WORK/fixture-evidence"
# Repetir con --owner /ruta/privada/ApkShare.apk y otro --out para puerta vertical.
# El script usa clicks y teclas X11, no invoca directamente el motor; la traza
# es el oráculo de la respuesta real. El caso con APK privada comprueba export byte a byte.
```

El oráculo visual opcional (no se usa para el runtime Linux) utiliza Python
Playwright + Chromium de pruebas y el frontend web previo que reutiliza el
renderer de Studio; `compare_studio.py --help` acepta rutas a ambas APK, núcleo,
Chromium y carpeta de evidencia privada. Sólo ajusta el contenedor del test a
360×640 para que el borde host no reste dos píxeles al canvas. No publica nada.

Ejemplo de salida local del gate de UI real:
```text
GTK ACTUAL {'dialogo': {'X': 388, 'Y': 294, 'Ancho': 300, 'Alto': 80}, 'dimming': {'X': 358, 'Y': 14, 'Ancho': 360, 'Alto': 640}, 'viewport': {'X': 358, 'Y': 14, 'Ancho': 360, 'Alto': 640}}
PASS ventana GTK, registro, composición, hit-test, Escape, fixture y cierre
```

Las capturas completas, hashes y trazas de la APK privada se entregan
privadamente al propietario. El workflow de la rama sólo sube evidencia
sintética, no la APK ni el keystore. El resultado anterior no califica
compatibilidad universal Android ni cambia el estado del plan integral.

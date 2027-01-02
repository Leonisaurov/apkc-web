# APKC Emulator: frontend GTK nativo de Linux

El paquete de escritorio contiene **dos ELF Go precompilados**: el APKC existente
y un frontend GTK 3 escrito en Go (purego v0.9.1, licencia Apache-2.0). No abre
Chrome, no arranca Node, no usa HTML/Wasm ni sirve HTTP. GTK es la biblioteca
nativa del sistema: widgets, foco, caret, teclado, ventana y selector de archivos.
No se duplica ni reescribe el intérprete. Esta revisión añade al contrato compartido el token de Atrás para diálogos; el frontend web histórico y el puente se conservan.
Los dos procesos se comunican solamente por las tuberías privadas stdin/stdout de
`apkc preview --sesion`; es el mismo núcleo fijado y materializado para Wasm.

## Canal de instalación Linux x86_64 (GNOME/Arch)

Las revisiones calificadas de la rama independiente se distribuyen como
binarios precompilados. Descarga el archivo **apkc-linux-x86_64.tar.gz** de
su prerelease `apkc-linux-review-<SHA>`. Es el paquete de usuario, no el ZIP
interno de actualización. Desde la carpeta extraída:

```sh
./install.sh
apkc-emulator
```

La instalación normal es por usuario, sin sudo ni Git/Go. Si falta GTK 3 en
Arch Linux, instala solamente el runtime con `sudo pacman -S gtk3 vte3`. El
instalador verifica SHA256SUMS y la revisión del ELF, instala el launcher
estable `~/.local/bin/apkc-emulator`, un acceso `apkc-emulator.desktop`
en XDG y el icono **studio/icons/icon-512.png** real del proyecto en hicolor
512x512/apps. El Exec del .desktop es el camino absoluto del mismo launcher.
Refresca update-desktop-database y gtk-update-icon-cache si existen. Si
~/.local/bin no está en PATH, el instalador avisa; el acceso del menú sigue
funcionando. La pregunta opcional de wrapper global en /usr/local/bin tiene
respuesta predeterminada **No**; sólo tras responder afirmativamente usa
sudo, instala un wrapper root-owned que delega al launcher del usuario actual,
y nunca ejecuta APKC como root. No enlaza un binario de otro usuario.
`./install.sh --no-global` es la variante sin pregunta; `./run.sh` prueba el
paquete sin instalar.

Para desinstalar, cierra el emulador y ejecuta
`~/.local/share/apkc-emulator/uninstall-apkc` (o la ubicación XDG anunciada).
Pide confirmación, conserva apps.json y installed/, elimina los binarios del
programa, launcher, icono y desktop, y por defecto conserva cualquier wrapper
global (su retirada afecta también a otros usuarios). Para automatización
explícita existe `--yes`. No toca paquetes de Android de otras instalaciones.

### Actualizar sin compilar

Tras arrancar, el host comprueba el SHA de la rama de revisión y ofrece
solamente el prerelease de ese SHA con binarios publicados, descendiente de la
revisión instalada. Si CI todavía no ha publicado el binario, informa
«Revisión nueva: binarios aún no publicados»; no intenta compilar nada.
El botón **Instalar actualización** muestra el SHA y tamaño; sólo después del
consentimiento descarga el ZIP precompilado. Verifica tag ligera exacta,
ascendencia GitHub, digest SHA-256 de ambos assets, manifiesto/arquitectura,
gitlinks Studio/Emulador, inventario ZIP de tres ficheros planos y hashes/ELF.
Rechaza redirecciones fuera de hosts GitHub autorizados, paths/ZIP peligrosos,
release cambiado, fallo de integridad o commit no descendiente. Nunca ejecuta
Git, Go, compiladores locales ni instaladores del ZIP. La descarga se prepara
en staging privado, se borra y el puntero se cambia atómicamente sólo después
de todas las verificaciones; un error preserva la versión anterior. Reiniciar
se hace al pulsar **Reiniciar APKC** y revalida los hashes; --no-updates
desactiva consultas y permite arrancar la base anterior conservada. No sube
APK, estado ni credenciales.

El release se publica **sólo** si las puertas de CI de revisión y la prueba
Arch Linux container pasan, nunca como latest estable. El test Arch utiliza
GTK/X11 virtual y la instalación no root; no equivale a una prueba de GNOME
Wayland en hardware físico del propietario. Sólo se distribuye Linux x86_64.


## Uso del guest

Importa APK/AAB o arrástralo, instala y abre desde su ficha. Se conserva el registro XDG; no se suben APK, claves ni datos del usuario. Terminal requiere VTE3.

## Qué se ejecuta

- El modelo/rectángulos y los píxeles reales proceden directamente de Go.
  GTK presenta EditText mediante GtkEntry real, botones, filas con iconos
  y textos, y el árbol de diálogo del guest. No se sintetizan filas ni se
  inventan acciones: cada toque envía el id publicado por el modelo. Se
  mantiene el GtkEntry al modificar las vistas, para no destruir cursor,
  selección o foco al escribir.
- El registro confinado entrega una ROM real con los paquetes y los bytes
  instalados. Solo se carga la APK especificada por la ficha.
- En un diálogo propio de Android, el árbol publicado por la máquina se
  compone dentro de GtkOverlay, centrado y recortado al viewport; el fondo
  bloquea los eventos a la actividad. Sólo se presentan controles del
  modelo; tocar fuera y Escape usan tokens independientes del núcleo.
- El bridge ACTION_SEND / ACTION_CHOOSER produce una oferta del guest.
  El panel de consentimiento es **del anfitrión**, no un Android ResolverActivity.
  Guardar exige elegir explícitamente el destino en el selector GTK y verifica
  longitud, SHA-256 y bloques antes de escribir. Cancelar no guarda.
- El modelo GTK es una representación del subconjunto de controles del
  emulador, no la totalidad de Android ni igualdad de píxeles con Studio.
  Dispositivos físicos, ART universal, apps arbitrarias, scroll y layouts
  complejos, accesibilidad Android completa y un ResolverActivity del sistema
  quedan sin calificar. No se inventa funcionalidad de sistema.

## Gate de Go reproducible (sin compartir la APK)

```sh
ROOT="$PWD"
WORK=$(mktemp -d)
sh tools/materializar-emulador.sh "$ROOT"
CGO_ENABLED=0 go build -C apkc -o "$WORK/apkc" .
CGO_ENABLED=0 go build -C tools/desktop-native -o "$WORK/apkc-gtk" .
APKC_NATIVE_GATE_BINARY="$WORK/apkc" \
APKC_NATIVE_GATE_APK=/ruta/privada/app.apk \
CGO_ENABLED=0 go test -C tools/desktop-native -v -count=1 .
```

Para comprobar un diálogo concreto suministrar `APKC_NATIVE_GATE_ROW` (id de
fila del modelo); para probar además exportación a memoria y comparación byte
a byte, suministrar `APKC_NATIVE_GATE_SHARE` (acción publicada en el diálogo).
Nunca se guarda la APK en el proyecto o el repositorio. El test registra
únicamente resultados generales (no contenidos ni digests de APK privada).
La puerta inicial sin esas dos variables mide instalación, deduplicación,
inicio, cierre y reapertura.

## Evidencia histórica del port inicial, Linux x86_64, 2027-01-02 UTC

Los resultados siguientes pertenecen a la revisión anterior, no son pruebas nuevas.
Consulta [la revisión adversarial](REVIEW.md) para los resultados actuales.

Go 1.24.0; ambos binarios ELF; GTK 3 del sistema; servidor X11 virtual
Xvfb 21.1.16. Se condujo la ventana GTK real con clicks/teclas X11, sin
navegador. El entorno restringe los sockets UNIX, por lo que el Xvfb de
la prueba funcionó en el ambiente aislado con cookie Xauthority y se
destruyó tras la prueba. No hay sockets de control de APKC en el frontend.

Con la APK de ApkShare aportada privadamente por el propietario:
- PASS: instalación desde bytes reales, manifiesto validado, registro
  sin duplicados y detección de su propia APK por PackageManager.
- PASS: icono Android predeterminado obtenido del asset canónico,
  hint, escritura en GtkEntry, pulsación Search, fila real.
- PASS: toque de fila genera el diálogo custom del guest con icono,
  nombre, paquete y botón de compartir real; cancelación y reapertura
  mantienen el filtro. La prueba de Go valida la misma sesión.
- PASS: el botón custom del guest prepara la oferta de archivo original,
  consentimiento explícito en GTK y selección de destino; comparación
  byte a byte con la APK de entrada, SHA-256 idéntico.
- PASS: cierre y reapertura, registro persistente, ruta de APK inválida
  rechazada; test Go con código 0.
- NO CALIFICADO: el chooser del sistema Android (ResolverActivity):
  el núcleo ya consume Intent.createChooser y ofrece el archivo mediante
  su bridge. El diálogo propio de ApkShare sí se renderizó. No se añadió
  una actividad del sistema falsa.

Las capturas y el hash de la APK real se entregan exclusivamente al
propietario, no en Git. Los pins de Studio y Emulador de ese port eran los de la revisión
inicial; esta nueva revisión añade la pequeña extensión compartida de Atrás.

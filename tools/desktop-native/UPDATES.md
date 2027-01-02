# Canal de revisión GTK: actualizaciones e importación por arrastre

La primera actualización de revisión conserva el núcleo Go fijado y la interfaz GTK.
La rama es `review/linux-native-parity-20270102`, separada de la rama de composición
anterior y de cualquier rama publicada. Es una entrega incremental, no paridad completa.

## Arrastre

Suelta un APK local sobre la ventana GTK: el registro existente valida, instala y
recién entonces abre la aplicación. Se conserva el origen; la misma identidad no
duplica fichas. Un APK inválido no cierra la aplicación activa. Se atiende un fichero
por gesto y se informa si había más, como en Studio. No acepta URI de red.
El gate `drop_ui_gate.py` genera eventos XDND GTK reales a través de X11, no importa
mediante una llamada interna.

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
instalador verifica SHA256SUMS y la revisión del ELF (usa coreutils, sin
requerir diffutils/cmp), instala el launcher
estable `~/.local/bin/apkc-emulator`, un acceso `apkc-emulator.desktop`
en XDG y el icono **studio/icons/icon-512.png** real del proyecto en hicolor
512x512/apps. El Exec del .desktop es el camino absoluto del mismo launcher.
Refresca update-desktop-database y gtk-update-icon-cache si existen. Si
`~/.local/bin` no está en PATH, crea sólo su archivo dedicado y gestionado
`$XDG_CONFIG_HOME/environment.d/99-zz-apkc-emulator-path.conf` (por defecto
`~/.config/...`), sin tocar perfiles de shell ni configuraciones existentes. El archivo se
procesa después de la compatibilidad con `/etc/environment`; sólo migra el
archivo anterior `90-apkc-emulator-path.conf` si conserva su contenido exacto.
GNOME/systemd lo importa al iniciar una sesión nueva; el instalador imprime
`export PATH="$HOME/.local/bin:$PATH"` para Bash/Zsh y el equivalente Fish
para la terminal actual. No puede cambiar el entorno de un shell padre. Si
una configuración del usuario posterior redefine PATH, se respeta; la ruta
absoluta y el acceso del menú funcionan. La pregunta opcional de wrapper global en /usr/local/bin tiene
respuesta predeterminada **No**; sólo tras responder afirmativamente usa
sudo, instala un wrapper root-owned que delega al launcher del usuario actual,
y nunca ejecuta APKC como root. No enlaza un binario de otro usuario.
`./install.sh --no-global` es la variante sin pregunta; `./run.sh` prueba el
paquete sin instalar.

Para desinstalar, cierra el emulador y ejecuta
`~/.local/share/apkc-emulator/uninstall-apkc` (o la ubicación XDG anunciada).
Pide confirmación, conserva apps.json y installed/, elimina los binarios del
programa, launcher, icono y desktop y sólo el archivo PATH gestionado si
conserva su contenido exacto. Por defecto conserva cualquier wrapper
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


Validación de desarrollo: `go test -C tools/desktop-native .`. El usuario final no compila nada.

### Límite de API
La oferta se valida en memoria (ascendencia, pines de submódulos, manifiesto y digest) y caduca tras seis horas. Antes de descargar se revalidan HEAD, tag y los dos assets publicados (3 consultas adicionales en vez de repetir las 8 iniciales). Si GitHub responde HTTP 403 con límite agotado o 429, la interfaz indica la hora local de reintento y espera el reset de la API; no rebaja la validación ni intenta descargar/activar por otro servidor.

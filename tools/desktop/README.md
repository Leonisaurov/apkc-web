# APKC Emulator para Linux (frontend web opcional de revisión)

El lanzador por defecto ahora abre GTK nativo. Véase [desktop-native](../desktop-native/README.md).
 
## Arranque

Requisitos: Linux, Go 1.24.0, Node 22 o superior, flock y Chromium/Chrome.
No requiere Android SDK para abrir APK existentes, ni ejecuta WebAssembly.

```sh
git clone --branch review/linux-native-apkc-20270102 --recurse-submodules https://github.com/Leonisaurov/apkc-web.git apkc-linux-review
cd apkc-linux-review
sh tools/desktop-linux.sh --web
```

El proceso imprime una URL local con una capacidad aleatoria. Abrirla en una ventana:
```sh
chromium --app='URL_IMPRESA_COMPLETA'
```

Seleccionar una APK, pulsar **Importar e instalar**, y después su ficha.
**Cerrar aplicación** mata la máquina invitada; abrir la ficha inicia otra instancia.
Los APK y el registro sobreviven al cierre del servidor, en
`$XDG_DATA_HOME/apkc-emulator` (o ~/.local/share/apkc-emulator).
Se puede usar `APKC_DESKTOP_DATA` para aislar cada prueba; no usar un directorio compartido.
El cierre de la terminal termina el servidor. No compartir la URL con su capacidad.

### Arquitectura y alcance
- Web base: c558debe099ee8777d9f2ce0cfa0a9c0e67915ef; Studio base:
  03b2e4935f5db08935cbc037083dbfb108a5cd0c; Emulador base:
  c5d87b1dc33b4c0f0bf0a32f3b4db1cec2caf68b.
- Pins de revisión: Studio 5adb809d09cab2933e9ba4ff5236279e119fbb3a;
  Emulador 612d46c2f4da43f410dd62ce0c809e9e3009b99b.
- El materializador existente verifica byte a byte las fuentes de emulador para ambos targets.
  El nuevo wrapper nativo despacha órdenes por stdin/stdout hacia la misma sesión Go
  y no repite el guion ni reimplementa Dalvik. La UI usa el pintor y hit-test de Studio.
- El servidor enlaza únicamente 127.0.0.1 con puerto efímero; exige Origin, Host y token aleatorio
  en rutas de control, sin CORS. Cada apertura reemplaza el lease, cada evento valida el lease,
  hay serialización, límite de cuerpo, lista cerrada de órdenes y bloqueo del directorio de datos.
  Las APK se leen por paquete/SHA-256 y el núcleo abre rutas de instaladas confinadas a su raíz.
  No hay endpoint para abrir rutas del host ni ejecutar comandos arbitrarios.
- Las filas de instalación salen del manifiesto real de `preview --sin-ejecutar`. Una por paquete,
  sin semillas ni duplicados, con digest comprobado en disco antes de iniciar el guest;
  los bytes se copian a /data/app/<paquete>/base.apk en la ROM invitada.
- El puente ofrece descarga solo tras el botón de consentimiento, lee sus bloques con la capacidad
  del guest y comprueba longitud y SHA-256. Cancelar retira la oferta sin descargar.
- Limitado al subconjunto APKC, no es un Android completo. El código existente de
  `Intent.createChooser` prepara una oferta en el puente; el panel local de consentimiento
  NO es el chooser Android del guest. No se inventó una actividad chooser. Validar el chooser real
  con ApkShare requiere el APK del propietario y, si el núcleo no lo presenta, trabajo de framework.
  USB, Bluetooth físico, Wi-Fi, WISP, ADB y ART universal quedan fuera.

## Gate reproducible (solo APK sintéticas)

Instalar Playwright para Python y proporcionar un Chromium local, JDK/keytool y un android.jar API 34.
Usar un directorio temporal y una clave sintética nunca versionada. Desde la raíz:

```sh
set -eu
ROOT="$PWD"
WORK=$(mktemp -d)
export APKC="$WORK/apkc"
export ANDROID_JAR=/ruta/android-34/android.jar
export APKC_TEST_KEYSTORE="$WORK/fixture.p12"
export APK_SHARE_FIXTURE_DIR="$WORK/share"
sh tools/materializar-emulador.sh "$ROOT"
go build -C apkc -o "$APKC" .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -C apkc -o "$WORK/apkc.wasm" .
keytool -genkeypair -storetype PKCS12 -keystore "$APKC_TEST_KEYSTORE" \
  -storepass android -keypass android -alias androiddebugkey -keyalg RSA -keysize 2048 \
  -validity 3650 -dname 'CN=Synthetic fixture' -noprompt
node studio/preparar-fixtures-apk-share.mjs
cp -r tools/desktop/fixture "$WORK/ui"
(cd "$WORK/ui" && "$APKC" build --linker go --compiler go --signer go \
  --android-jar "$ANDROID_JAR" --sdk-version 34 --codename 14 \
  --keystore "$APKC_TEST_KEYSTORE" --storepass android --keyalias androiddebugkey)
python3 tools/desktop/gate.py --apkc "$APKC" --share-apk "$WORK/share/alpha.apk" \
  --ui-apk "$WORK/ui/build/app.apk" --browser /ruta/chromium \
  --evidence "$WORK/evidence"
```

La prueba conduce la UI con clicks reales y campo de texto real; guarda cuatro PNG.
No se versionan las claves, APK, binarios, capturas ni datos de usuario.

## Evidencia medida, 2027-01-02 UTC

Linux x86_64, Go 1.24.0, Node v24.24.0, Chrome for Testing Headless 131.0.6778.85.
El build Go Linux y el build JS/Wasm terminaron con código 0. El gate anterior
terminó con código 0, sobre los mismos archivos fuente del emulador pinado. SHA-256
de los APK de ESA ejecución (las firmas de otra ejecución pueden diferir):
- Alpha: 5fed5ea377077aafbf50202eb2c1553c07d8f41383b7fe355a07f92969e35078
- UI: 36c8c8ad0fe2afa0729a7a35a4adef2e9fcd88a6dbc5189550ff18b9659c0ed9

Salida real:

```text
PASS: registro inicial vacío y acceso sin token rechazado
PASS: instalación real previa a ejecución, deduplicación, dos paquetes
PASS: puente ACTION_SEND de guest, cancelar/reabrir, consentimiento y SHA-256 idéntico 5fed5ea377077aafbf50202eb2c1553c07d8f41383b7fe355a07f92969e35078
PASS: icono nativo predeterminado y hint reales
PASS: detección de su APK, búsqueda EditText/caret, ListView, AlertDialog guest, cancelar y reabrir conserva filtro
PASS: cierre, reapertura, inventario persistente tras recarga, lease viejo rechazado
PASS: sin errores JS ni peticiones fuera del origen local
```

### Matriz de aceptación del propietario

| Criterio | Estado |
| --- | --- |
| Go nativo, mismo núcleo compatible con Wasm | PASS, los dos builds |
| Registro real, deduplicación, cierre y reapertura | PASS con dos APK sintéticas |
| Icono Android predeterminado, hint, cursor, búsqueda, lista y diálogo propio | PASS en fixture de UI, con captura |
| Detección de sí misma mediante PackageManager | PASS en fixture de UI, COUNT=2 y filtro únicamente de sí misma |
| Cancelar y reabrir diálogo conservando filtro | PASS en fixture de UI, no equivale al chooser Android |
| Bridge ACTION_SEND, consentimiento, hash idéntico | PASS en fixture Alpha (11174 bytes), no ApkShare |
| APK real de ApkShare, icono específico, fila y chooser guest | NO PROBADO: no se recibió el APK |
| Chooser Android real del guest | NO CALIFICADO: el puente existente prepara consentimiento del host, no actividad Android |
| Ventana gráfica Linux real | Render y clicks PASS en Chromium headless; ventana con compositor de escritorio no probada en este ambiente |

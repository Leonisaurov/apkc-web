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

## Actualizador

Un binario distribuido debe llevar el SHA exacto de su checkout, mediante
`-ldflags "-X main.releaseCommit=$SHA"`. Al abrir, consulta el ref GitHub fijo del canal
de revisión mediante HTTPS (host, no guest) y vuelve a consultar periódicamente.
Muestra la revisión remota si es distinta; no instala sin pulsar y confirmar.

La aplicación de la actualización requiere Git y Go 1.24 o posterior disponibles
en PATH, y acceso a GitHub y la caché de módulos Go. No necesita navegador,
entorno Android, WASM ni un servidor. El host clona en un directorio privado los
repos autorizados por nombre fijo, comprueba el commit exacto y los dos gitlinks
y exige que el objetivo descienda de la versión actual. Compila los dos ELF
nativos, valida arquitectura, comprueba los hashes y cambia un puntero atómico;
mantiene las versiones anteriores. Se pide reiniciar explícitamente. La base de
APK instaladas se conserva; ninguna APK o clave se incluye en la descarga.
El lanzamiento anterior consulta el puntero de versiones locales y sólo arranca la
cadena instalada con consentimiento, previa verificación de hashes.

`--no-updates` o `APKC_DESKTOP_OFFLINE=1` desactivan las consultas y selección de
actualizaciones. La ruta del guest sigue sin red X/HTTP de control: el acceso
HTTPS es únicamente del nuevo servicio host de actualizaciones autorizado.
No se prometen actualizaciones binarias descargables desde GitHub Releases;
mientras este canal sea de revisión la actualización se compila desde fuentes.
El paquete inicial precompilado puede ejecutarse sin Go, pero aplicarla desde
fuentes sí lo necesita.

Pruebas: `go test -C tools/desktop-native -run 'Test(Update|DroppedAPK)' -v .`;
`APKC_UPDATE_LIVE_CHECK=1 go test -C tools/desktop-native -run TestUpdateProductionCheckOptIn -v .`.
El gate de instalación real desde el canal se activa con APKC_UPDATE_LIVE_BASE y
APKC_UPDATE_LIVE_TARGET para dos commits verificados y ascendentes del canal.

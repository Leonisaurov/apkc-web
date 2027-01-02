# Preparación del canal Linux ARM64 (no publicación)

Las denominaciones amd64 históricas permanecen intactas:
`apkc-linux-x86_64.zip`, `apkc-linux-x86_64.json` y
`apkc-linux-x86_64.tar.gz`. Los assets ARM64 previstos tienen los mismos
formatos y sufijo `aarch64`; el directorio extraído del tar es
`apkc-linux-arm64`. El manifiesto distingue `arch: amd64` y `arch: arm64`.
La arquitectura se selecciona por el ELF que se ejecuta; no por una opción
del guest ni por un valor arbitrario del manifiesto.

Un release que contiene los assets de ambas arquitecturas es válido. Cada
cliente selecciona únicamente el ZIP y manifiesto de su arquitectura.
ARM64 espera si el release todavía sólo contiene assets amd64. Una pareja
incompleta/mezclada no se ofrece. Al verificar se exigen ELF64 little-endian
ejecutable/PIE y EM_X86_64 o EM_AARCH64 según el host, además de metadatos
Go GOOS/GOARCH concordantes. Se comprueban ambos binarios, no sólo GTK.

El registro Android, los datos y el icono/launcher conservan sus rutas.
Para HOME compartido, la base y el canal actualizado de amd64 conservan
`bootstrap/`, `bootstrap-current` y `updates/`. ARM64 utiliza
`bootstrap-arm64/`, `bootstrap-current-arm64` y `updates-arm64/`.
El launcher común selecciona por arquitectura de uname; el desinstalador
de esta versión sólo retira los binarios/puntero de la arquitectura local
y conserva la integración compartida mientras la otra esté instalada.
No se recomienda reinstalar manualmente una distribución amd64 anterior
que no conoce ARM64 sobre un HOME ya compartido. Los manifiestos locales
amd64 antiguos sin campo arch siguen siendo compatibles; no se aceptan en
ARM64.

El empaquetador requiere ejecutar nativamente la arquitectura objetivo,
valida ambos ELF y ejecuta `apkc-gtk --version`. En runner ARM64 con el
repositorio/pines exactos, compilación Go nativa y pruebas aprobadas:

```sh
python3 tools/desktop-native/distribution/package_release.py --arch arm64 \
  --repo "$PWD" --gtk /ruta/apkc-gtk --core /ruta/apkc --out /ruta/assets \
  --commit "$SHA_WEB" --studio "$SHA_STUDIO" --emulator "$SHA_EMULADOR"
tar -xf /ruta/assets/apkc-linux-aarch64.tar.gz -C /ruta/privada
sh tools/desktop-native/distribution/path_integration_test.sh /ruta/privada/apkc-linux-arm64
sh tools/desktop-native/distribution/architecture_integration_test.sh /ruta/privada/apkc-linux-arm64
```

La prueba de arquitectura rechaza un archivo verificado con SHA256SUMS
pero con ELF de la arquitectura opuesta y no ejecuta ese binario. Una
compilación cruzada o dicho rechazo no constituyen una prueba de ejecución
ARM64. Se debe esperar la calificación GTK y del paquete en un entorno
ARM64 nativo antes de publicar esos assets. No añade otra copia del núcleo.

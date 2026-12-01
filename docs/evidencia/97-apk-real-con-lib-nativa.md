# §496 — Build, firma y preview de un APK con `.so` real

Fecha: 2026-12-01.

Para comprobar el flujo completo de empaquetado se creó un proyecto temporal `org.example.fixture`
con `apkc create`, se copió la `.so` de §493 en `lib/x86_64/libfixture.so` y se generó el APK con
el enlazador, compilador y firmante Go:

```sh
apkc build --linker go --compiler go --signer go --sdk-version 34 \
  --android-jar /workspace/.android-sdk/platforms/android-34/android.jar \
  --keystore /workspace/.userhome/.android/debug.keystore \
  --storepass android --keyalias androiddebugkey
```

`build/app.apk` tiene SHA-256 `7ff82cf915dcd69751bab69f494071ae46a6ceae4c80bd2b4c7c71e403ce6ce6`.
`apkc verify build/app.apk` dio `ok` para firmas JAR v1, APK v2, APK v3 y `.idsig` v4. El SHA-256
de `unzip -p build/app.apk lib/x86_64/libfixture.so` es
`a40522ea447a6675d6f3b49d786e83a393bc53f02b71a7ec2bbb35705f0cc3fc`, idéntico al binario
original.

`apkc preview build/app.apk` publicó en `nativos`:

```json
{
  "ruta": "lib/x86_64/libfixture.so",
  "abi": "x86_64",
  "estado": "compatible",
  "analisis": "completo",
  "dependencias": ["libc.so.6"],
  "jniOnLoad": true,
  "simbolosJava": ["Java_org_example_Native_ping"]
}
```

Esto comprueba create/build/firma/preview y la salida que Studio recibe para el inventario. El APK
solo fue inspeccionado: no se instaló ni arrancó bajo ART. Además, la biblioteca es ELF x86-64 con
glibc del host, aunque va etiquetada en el APK bajo `x86_64`; su estado solo verifica la cabecera y
metadatos, y **no** implica que Android/Bionic la pueda cargar. El proyecto, APK, keystore y JSON de
esta medición permanecen en `/tmp/apkc-real-apk` y `/workspace/.userhome`; no son fixtures añadidos
al repo.

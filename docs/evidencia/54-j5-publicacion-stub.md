## §453 — J5: el stub `android.jar` se publica y se consume desde el sitio

Fecha: 2026-11-29. Sin gate y sin push. Cierra la parte de publicación de J5
(`docs/plan-android-jar-propio.md:802-816`), que hasta el 2026-11-28 estaba declarada pendiente
(§451). El jar servido es el full generado en J4 desde fuentes Apache-2.0 de AOSP; aquí no se
regenera ni se toca `apkc/` ni `studio/`.

### Empaquetado y publicación

```sh
PREFIX=$HOME/.cache/apkc-web/publicar-j5 ANDROID_STUB_JAR=$HOME/.cache/apkc-web/androidjar/android-stub-34-full.jar sh tools/correr.sh sitio
```

Salida: `sitio: /home/leonisauro/Develop/Go/apkc-web/sitio (76 ficheros, version d294de1febc4)`;
zip de 11672544 bytes.

```sh
cd sitio && surge . publish
```

`Success`, 76 files, 26.1 MB, en `https://apkc-studio.surge.sh/`.

### Oráculo sobre el sitio publicado

```sh
SITIO_URL=https://apkc-studio.surge.sh/ PREFIX=$HOME/.cache/apkc-web/publicar-j5 CHROME_BIN=/usr/bin/chromium ANDROID_JAR=/home/leonisauro/opt/android-sdk/platforms/android-34/android.jar APKSIGNER=/home/leonisauro/opt/android-sdk/build-tools/34.0.0/apksigner SITIO_APK=$HOME/.cache/apkc-web/publicar-j5/sitio-publicado.apk tcr node studio/prueba-sitio.js
```

`18 comprobaciones bien, 0 mal`. Entre las comprobaciones en verde: `android-stub.json se sirve
(no 404) — estado 200`, `android-stub-34.jar se sirve (no 404) — estado 200`, `el jar servido
coincide con su manifiesto — bytes 2916833, sha e2ddfb55b63b32890cb77e55d9249dabc521e78510fd35d0c2a3e639bd7c8827`,
`cero errores de Trusted Types/CSP`, `la política apkc-sw existe`, `no hay endpoints de desarrollo
— 404`, `compila y firma entero`, `apksigner v1/v2/v3` y `0 peticiones fuera del origen`.

### Consola con perfil limpio y cabeceras

Antes del oráculo, sonda CDP con perfil limpio: 0 errores, 0 `warnings`, 0 eventos HTTP >= 400 y
0 mensajes con `android-stub.json` o `android-jar-info`; `/android-stub.json` responde 200
(158 B) en cada carga, `/android-jar-info` no recibe ninguna petición y el SW sirve
`https://apkc-studio.surge.sh/sw.js?v=d294de1febc4`. Captura:
`~/.cache/apkc-web/consola-final-j5/390x844-pestana.png`.

```sh
curl -sI https://apkc-studio.surge.sh/android-stub.json
curl -sI https://apkc-studio.surge.sh/android-stub-34.jar
curl -sI https://apkc-studio.surge.sh/android-jar-info
```

`stub.json` 200, stub jar 200 con 2916833 bytes, `jar-info` 404 **por diseño**: lo exige
`studio/prueba-sitio.js:218`.

```sh
sh tools/verificar-publicacion.sh https://apkc-studio.surge.sh/ sitio/apkc.wasm.gz
```

`publicación verificada: sha256 e80031c303a7ca38d2787078ec03f45a05530877d6480d5515d358e9991b0c8d`.

### Procedencia del jar

`~/.cache/apkc-web/androidjar/android-stub-34-full.jar` (J4): 2916833 B, sha
`e2ddfb55b63b32890cb77e55d9249dabc521e78510fd35d0c2a3e639bd7c8827`, idéntico al servido.
`LICENSE` y `NOTICE.md` viajan en `sitio/`; el jar lleva `LICENSE` y `NOTICE` en su interior.

### Alcance

J5 queda cerrada para este sitio, este jar y este oráculo. No se afirma «0 pendientes» para
el proyecto ni se extiende el cierre a otras fases; el gate y la suite Go no se ejecutaron aquí.
